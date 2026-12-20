package models

import "time"

type Profile struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	Phone        string    `gorm:"size:30;not null" json:"phone"`
	Document     string    `gorm:"size:30" json:"document"`
	BirthDate    string    `gorm:"size:10" json:"birth_date"`
	AvatarURL    string    `gorm:"size:500" json:"avatar_url"`
	Bio          string    `gorm:"size:500" json:"bio"`
	Street       string    `gorm:"size:150" json:"street"`
	Number       string    `gorm:"size:20" json:"number"`
	Complement   string    `gorm:"size:100" json:"complement"`
	Neighborhood string    `gorm:"size:120" json:"neighborhood"`
	City         string    `gorm:"size:120" json:"city"`
	State        string    `gorm:"size:2" json:"state"`
	ZipCode      string    `gorm:"size:10" json:"zip_code"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
