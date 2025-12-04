package domain

type Contact struct {
	ID    int    `gorm:"primaryKey;autoIncrement"`
	Nom   string `gorm:"size:255;not null"`
	Email string `gorm:"size:255;not null"`
}
