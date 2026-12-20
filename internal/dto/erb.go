package dto

import "time"

type CreateERBRequest struct {
	SiteID     string   `json:"site_id" binding:"required,max=50" example:"SITE-SP-0001"`
	EndID      string   `json:"end_id" binding:"required,max=50" example:"END-SP-0001"`
	Name       string   `json:"name" binding:"required,min=2,max=120" example:"Estação Paulista"`
	Operator   string   `json:"operator" binding:"required,max=80" example:"Claro"`
	Technology string   `json:"technology" binding:"required" example:"4G"` // 2G, 3G, 4G ou 5G
	Latitude   *float64 `json:"latitude" binding:"required,min=-90,max=90" example:"-23.561684"`
	Longitude  *float64 `json:"longitude" binding:"required,min=-180,max=180" example:"-46.655981"`
	Address    string   `json:"address" binding:"max=255" example:"Av. Paulista, 1000"`
	City       string   `json:"city" binding:"max=120" example:"São Paulo"`
	State      string   `json:"state" example:"SP"`
	Status     string   `json:"status" binding:"omitempty" example:"active"` // active, inactive ou maintenance
}

type UpdateERBRequest struct {
	SiteID     string   `json:"site_id" binding:"required,max=50" example:"SITE-SP-0001"`
	EndID      string   `json:"end_id" binding:"required,max=50" example:"END-SP-0001"`
	Name       string   `json:"name" binding:"required,min=2,max=120" example:"Estação Paulista"`
	Operator   string   `json:"operator" binding:"required,max=80" example:"Claro"`
	Technology string   `json:"technology" binding:"required" example:"5G"`
	Latitude   *float64 `json:"latitude" binding:"required,min=-90,max=90" example:"-23.561684"`
	Longitude  *float64 `json:"longitude" binding:"required,min=-180,max=180" example:"-46.655981"`
	Address    string   `json:"address" binding:"max=255" example:"Av. Paulista, 1000"`
	City       string   `json:"city" binding:"max=120" example:"São Paulo"`
	State      string   `json:"state" example:"SP"`
	Status     string   `json:"status" binding:"omitempty" example:"maintenance"` // active, inactive ou maintenance
}

type ERBData struct {
	ID         uint      `json:"id" example:"1"`
	Code       string    `json:"code" example:"ERB-3F9A2C1B"`
	SiteID     string    `json:"site_id" example:"SITE-SP-0001"`
	EndID      string    `json:"end_id" example:"END-SP-0001"`
	Name       string    `json:"name" example:"Estação Paulista"`
	Operator   string    `json:"operator" example:"Claro"`
	Technology string    `json:"technology" example:"4G"`
	Latitude   float64   `json:"latitude" example:"-23.561684"`
	Longitude  float64   `json:"longitude" example:"-46.655981"`
	Address    string    `json:"address" example:"Av. Paulista, 1000"`
	City       string    `json:"city" example:"São Paulo"`
	State      string    `json:"state" example:"SP"`
	Status     string    `json:"status" example:"active"`
	CreatedAt  time.Time `json:"created_at" example:"2026-01-01T12:00:00Z"`
	UpdatedAt  time.Time `json:"updated_at" example:"2026-01-01T12:00:00Z"`
}

type ERBResponse struct {
	Success bool    `json:"success" example:"true"`
	Message string  `json:"message" example:"ERB criada com sucesso"`
	Data    ERBData `json:"data"`
}

type ERBsResponse struct {
	Success bool       `json:"success" example:"true"`
	Message string     `json:"message" example:"ERBs listadas com sucesso"`
	Data    []ERBData  `json:"data"`
	Meta    Pagination `json:"meta"`
}
