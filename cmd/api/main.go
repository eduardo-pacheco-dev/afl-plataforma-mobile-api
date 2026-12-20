package main

import (
	"log"

	"afl-plataforma-mobile-api/internal/config"
	"afl-plataforma-mobile-api/internal/database"
	"afl-plataforma-mobile-api/internal/router"
)

// @title           AFL Plataforma Mobile API
// @version         1.0
// @description     API de cadastro, autenticação e usuários da plataforma AFL.
// @termsOfService  http://swagger.io/terms/

// @contact.name   AFL
// @contact.email  suporte@afl.com.br

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Informe o token no formato: Bearer {token} (ou apenas {token})
func main() {
	cfg := config.Load()
	db := database.Connect(cfg)
	if err := database.SeedAdmin(db, cfg); err != nil {
		log.Fatalf("erro ao criar usuário administrador: %v", err)
	}
	if err := database.SeedERBs(db); err != nil {
		log.Fatalf("erro ao criar estações ERB de exemplo: %v", err)
	}
	r := router.New(cfg, db)

	log.Printf("servidor rodando em http://localhost:%s", cfg.AppPort)
	log.Printf("swagger disponível em http://localhost:%s/swagger/index.html", cfg.AppPort)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
