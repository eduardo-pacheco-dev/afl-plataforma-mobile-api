package dto

import "time"

type CreateProfileRequest struct {
	Phone        string `json:"phone" binding:"required,max=30" example:"(11) 99999-9999"`
	Document     string `json:"document" binding:"max=30" example:"123.456.789-00"`
	BirthDate    string `json:"birth_date" binding:"max=10" example:"1990-05-15"` // formato YYYY-MM-DD
	AvatarURL    string `json:"avatar_url" binding:"max=500" example:"https://exemplo.com/avatar.png"`
	Bio          string `json:"bio" binding:"max=500" example:"Engenheiro de telecomunicações"`
	Street       string `json:"street" binding:"max=150" example:"Av. Paulista"`
	Number       string `json:"number" binding:"max=20" example:"1000"`
	Complement   string `json:"complement" binding:"max=100" example:"Apto 101"`
	Neighborhood string `json:"neighborhood" binding:"max=120" example:"Bela Vista"`
	City         string `json:"city" binding:"max=120" example:"São Paulo"`
	State        string `json:"state" example:"SP"` // UF com 2 letras
	ZipCode      string `json:"zip_code" example:"01310-100"`
}

type UpdateProfileRequest struct {
	Phone        string `json:"phone" binding:"required,max=30" example:"(11) 98888-8888"`
	Document     string `json:"document" binding:"max=30" example:"123.456.789-00"`
	BirthDate    string `json:"birth_date" binding:"max=10" example:"1990-05-15"` // formato YYYY-MM-DD
	AvatarURL    string `json:"avatar_url" binding:"max=500" example:"https://exemplo.com/avatar.png"`
	Bio          string `json:"bio" binding:"max=500" example:"Engenheiro de telecomunicações"`
	Street       string `json:"street" binding:"max=150" example:"Av. Paulista"`
	Number       string `json:"number" binding:"max=20" example:"1000"`
	Complement   string `json:"complement" binding:"max=100" example:"Apto 101"`
	Neighborhood string `json:"neighborhood" binding:"max=120" example:"Bela Vista"`
	City         string `json:"city" binding:"max=120" example:"São Paulo"`
	State        string `json:"state" example:"SP"` // UF com 2 letras
	ZipCode      string `json:"zip_code" example:"01310-100"`
}

type ProfileData struct {
	ID           uint      `json:"id" example:"1"`
	UserID       uint      `json:"user_id" example:"1"`
	Phone        string    `json:"phone" example:"(11) 99999-9999"`
	Document     string    `json:"document" example:"123.456.789-00"`
	BirthDate    string    `json:"birth_date" example:"1990-05-15"`
	AvatarURL    string    `json:"avatar_url" example:"https://exemplo.com/avatar.png"`
	Bio          string    `json:"bio" example:"Engenheiro de telecomunicações"`
	Street       string    `json:"street" example:"Av. Paulista"`
	Number       string    `json:"number" example:"1000"`
	Complement   string    `json:"complement" example:"Apto 101"`
	Neighborhood string    `json:"neighborhood" example:"Bela Vista"`
	City         string    `json:"city" example:"São Paulo"`
	State        string    `json:"state" example:"SP"`
	ZipCode      string    `json:"zip_code" example:"01310-100"`
	CreatedAt    time.Time `json:"created_at" example:"2026-01-01T12:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" example:"2026-01-01T12:00:00Z"`
}

type ProfileResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"Perfil salvo com sucesso"`
	Data    ProfileData `json:"data"`
}
