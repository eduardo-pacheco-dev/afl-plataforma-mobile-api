package models

import "time"

type ERB struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Code       string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
	SiteID     string    `gorm:"column:site_id;size:50;not null" json:"site_id"`
	EndID      string    `gorm:"column:end_id;size:50;not null" json:"end_id"`
	Name       string    `gorm:"size:120;not null" json:"name"`
	Operator   string    `gorm:"size:80;not null" json:"operator"`
	Technology string    `gorm:"size:20;not null" json:"technology"`
	Latitude   float64   `gorm:"not null" json:"latitude"`
	Longitude  float64   `gorm:"not null" json:"longitude"`
	Address    string    `gorm:"size:255" json:"address"`
	City       string    `gorm:"size:120" json:"city"`
	State      string    `gorm:"size:2" json:"state"`
	Status     string    `gorm:"size:20;not null;default:active" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
