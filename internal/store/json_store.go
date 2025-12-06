package store

import (
	"encoding/json"
	"os"
	"tp1/internal/domain"
)

type JSONStore struct {
	filepath   string
	contacts   map[int]*domain.Contact
	prochainID int
}

func NewJSONStore(filepath string) (*JSONStore, error) {
	store := &JSONStore{
		filepath:   filepath,
		contacts:   make(map[int]*domain.Contact),
		prochainID: 1,
	}

	if err := store.load(); err != nil {
		return nil, err
	}

	return store, nil
}

type jsonData struct {
	Contacts   map[int]*domain.Contact `json:"contacts"`
	ProchainID int                     `json:"prochain_id"`
}

func (s *JSONStore) load() error {
	data, err := os.ReadFile(s.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var jd jsonData
	if err := json.Unmarshal(data, &jd); err != nil {
		return err
	}

	if jd.Contacts == nil {
		s.contacts = make(map[int]*domain.Contact)
	} else {
		s.contacts = jd.Contacts
	}

	if jd.ProchainID > 0 {
		s.prochainID = jd.ProchainID
	}

	return nil
}

func (s *JSONStore) save() error {
	jd := jsonData{
		Contacts:   s.contacts,
		ProchainID: s.prochainID,
	}

	data, err := json.MarshalIndent(jd, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filepath, data, 0644)
}

func (s *JSONStore) Ajouter(contact *domain.Contact) {
	s.contacts[contact.ID] = contact
	s.save()
}

func (s *JSONStore) Lister() map[int]*domain.Contact {
	return s.contacts
}

func (s *JSONStore) ProchainID() int {
	id := s.prochainID
	s.prochainID++
	return id
}

func (s *JSONStore) Supprimer(id int) bool {
	_, existe := s.contacts[id]
	if existe {
		delete(s.contacts, id)
		s.save()
		return true
	}
	return false
}

func (s *JSONStore) Modifier(id int, nom string, email string) bool {
	contact, existe := s.contacts[id]
	if !existe {
		return false
	}

	if nom != "" {
		contact.Nom = nom
	}
	if email != "" {
		contact.Email = email
	}
	s.contacts[id] = contact
	s.save()
	return true
}

