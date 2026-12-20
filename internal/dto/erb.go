package dto

import "time"

type CreateERBRequest struct {
	SiteID       string   `json:"site_id" binding:"required,max=50" example:"SP-VMAR-001"`
	EndID        string   `json:"end_id" binding:"required,max=50" example:"END-SP-01001"`
	OperatorName string   `json:"operator_name" binding:"required,max=80" example:"Vivo"`
	Technologies []string `json:"technologies" binding:"required,min=1" example:"4G,5G"` // 2G, 3G, 4G e/ou 5G
	Status       string   `json:"status" binding:"omitempty" example:"active"`           // active, maintenance, inactive ou planned
	Municipality string   `json:"municipality" binding:"required,max=120" example:"São Paulo"`
	UF           string   `json:"uf" binding:"required" example:"SP"`
	Latitude     *float64 `json:"latitude" binding:"omitempty,min=-90,max=90" example:"-23.5893"`
	Longitude    *float64 `json:"longitude" binding:"omitempty,min=-180,max=180" example:"-46.6341"`
	Address      string   `json:"address" binding:"max=255" example:"Rua Domingos de Morais, 1200"`
	Notes        string   `json:"notes" binding:"max=1000" example:"Substituição de módulo rádio agendada."`
}

type UpdateERBRequest struct {
	SiteID       string   `json:"site_id" binding:"required,max=50" example:"SP-VMAR-001"`
	EndID        string   `json:"end_id" binding:"required,max=50" example:"END-SP-01001"`
	OperatorName string   `json:"operator_name" binding:"required,max=80" example:"Vivo"`
	Technologies []string `json:"technologies" binding:"required,min=1" example:"4G,5G"` // 2G, 3G, 4G e/ou 5G
	Status       string   `json:"status" binding:"omitempty" example:"maintenance"`      // active, maintenance, inactive ou planned
	Municipality string   `json:"municipality" binding:"required,max=120" example:"São Paulo"`
	UF           string   `json:"uf" binding:"required" example:"SP"`
	Latitude     *float64 `json:"latitude" binding:"omitempty,min=-90,max=90" example:"-23.5893"`
	Longitude    *float64 `json:"longitude" binding:"omitempty,min=-180,max=180" example:"-46.6341"`
	Address      string   `json:"address" binding:"max=255" example:"Rua Domingos de Morais, 1200"`
	Notes        string   `json:"notes" binding:"max=1000" example:"Substituição de módulo rádio agendada."`
}

type ERBData struct {
	ID           uint      `json:"id" example:"1"`
	Code         string    `json:"code" example:"ERB-SP-0101"`
	SiteID       string    `json:"site_id" example:"SP-VMAR-001"`
	EndID        string    `json:"end_id" example:"END-SP-01001"`
	OperatorName string    `json:"operator_name" example:"Vivo"`
	Technologies []string  `json:"technologies" example:"4G,5G"`
	Status       string    `json:"status" example:"active"`
	Municipality string    `json:"municipality" example:"São Paulo"`
	UF           string    `json:"uf" example:"SP"`
	Latitude     *float64  `json:"latitude" example:"-23.5893"`
	Longitude    *float64  `json:"longitude" example:"-46.6341"`
	Address      string    `json:"address" example:"Rua Domingos de Morais, 1200"`
	Notes        string    `json:"notes" example:"Substituição de módulo rádio agendada."`
	CreatedAt    time.Time `json:"created_at" example:"2026-01-01T12:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" example:"2026-01-01T12:00:00Z"`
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
