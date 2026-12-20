package models

import "time"

const (
	ERBStatusActive      = "active"
	ERBStatusMaintenance = "maintenance"
	ERBStatusInactive    = "inactive"
	ERBStatusPlanned     = "planned"
)

type ERB struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	SiteID       string    `gorm:"column:site_id;size:50;not null" json:"site_id"`
	EndID        string    `gorm:"column:end_id;size:50;not null" json:"end_id"`
	OperatorName string    `gorm:"column:operator_name;size:80;not null" json:"operator_name"`
	Technologies []string  `gorm:"serializer:json;type:json" json:"technologies"`
	Status       string    `gorm:"size:20;not null;default:active" json:"status"`
	Municipality string    `gorm:"size:120;not null" json:"municipality"`
	UF           string    `gorm:"column:uf;size:2;not null;index" json:"uf"`
	Latitude     *float64  `json:"latitude"`
	Longitude    *float64  `json:"longitude"`
	Address      string    `gorm:"size:255" json:"address"`
	Notes        string    `gorm:"size:1000" json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
