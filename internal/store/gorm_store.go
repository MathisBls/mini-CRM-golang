package store

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"tp1/internal/domain"
)

type GORMStore struct {
	db *gorm.DB
}

func NewGORM(dbPath string) *GORMStore {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erreur ouverture SQLite : %v", err)
	}

	if err := db.AutoMigrate(&domain.Contact{}); err != nil {
		log.Fatalf("Erreur migration : %v", err)
	}

	return &GORMStore{db: db}
}

func (s *GORMStore) Ajouter(contact *domain.Contact) {
	if err := s.db.Create(contact).Error; err != nil {
		log.Printf("Erreur ajout : %v\n", err)
	}
}

func (s *GORMStore) Lister() map[int]*domain.Contact {
	var contacts []domain.Contact
	if err := s.db.Find(&contacts).Error; err != nil {
		log.Printf("Erreur listage : %v\n", err)
		return map[int]*domain.Contact{}
	}
	res := make(map[int]*domain.Contact)
	for i := range contacts {
		c := contacts[i]
		res[c.ID] = &c
	}
	return res
}

func (s *GORMStore) ProchainID() int {
	var last domain.Contact
	if err := s.db.Order("id DESC").First(&last).Error; err != nil {
		return 1
	}
	return last.ID + 1
}

func (s *GORMStore) Supprimer(id int) bool {
	r := s.db.Delete(&domain.Contact{}, id)
	return r.RowsAffected > 0
}

func (s *GORMStore) Modifier(id int, nom, email string) bool {
	var c domain.Contact
	if err := s.db.First(&c, id).Error; err != nil {
		return false
	}
	if nom != "" {
		c.Nom = nom
	}
	if email != "" {
		c.Email = email
	}
	return s.db.Save(&c).Error == nil
}
