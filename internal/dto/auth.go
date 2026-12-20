package dto

import "time"

type SignupRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=120" example:"Maria Silva"`
	Email    string `json:"email" binding:"required,max=190" example:"maria@exemplo.com"`
	Password string `json:"password" binding:"required,min=8,max=72" example:"secret123"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required" example:"maria@exemplo.com"`
	Password string `json:"password" binding:"required" example:"secret123"`
}

type UserData struct {
	ID        uint      `json:"id" example:"1"`
	Name      string    `json:"name" example:"Maria Silva"`
	Email     string    `json:"email" example:"maria@exemplo.com"`
	Status    string    `json:"status" example:"pending"` // pending, active ou rejected
	Role      string    `json:"role" example:"user"`      // user ou admin
	CreatedAt time.Time `json:"created_at" example:"2026-01-01T12:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-01-01T12:00:00Z"`
}

type AuthResponse struct {
	Success bool     `json:"success" example:"true"`
	Message string   `json:"message" example:"Autenticado com sucesso"`
	Data    AuthData `json:"data"`
}

type AuthData struct {
	Token string   `json:"token" example:"eyJhbGciOiJIUzI1NiIs..."`
	User  UserData `json:"user"`
}

type UserResponse struct {
	Success bool     `json:"success" example:"true"`
	Message string   `json:"message" example:"Usuário carregado com sucesso"`
	Data    UserData `json:"data"`
}

type UpdateUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=120" example:"Maria Souza"`
	Email string `json:"email" binding:"required,max=190" example:"maria.souza@exemplo.com"`
}

type UpdateUserRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=user admin" example:"admin"` // user ou admin
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required" example:"secret123"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72" example:"newsecret123"`
}

type MessageResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Operação realizada com sucesso"`
}

type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"Mensagem de erro"`
}

type UsersResponse struct {
	Success bool       `json:"success" example:"true"`
	Message string     `json:"message" example:"Usuários listados com sucesso"`
	Data    []UserData `json:"data"`
	Meta    Pagination `json:"meta"`
}

type Pagination struct {
	Page  int   `json:"page" example:"1"`
	Limit int   `json:"limit" example:"10"`
	Total int64 `json:"total" example:"42"`
}
