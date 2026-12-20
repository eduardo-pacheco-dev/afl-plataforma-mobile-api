package database

import (
	"errors"
	"log"
	"strings"

	"afl-plataforma-mobile-api/internal/config"
	"afl-plataforma-mobile-api/internal/models"
	"afl-plataforma-mobile-api/internal/utils"

	"gorm.io/gorm"
)

// SeedAdmin cria (ou promove) o usuário administrador definido por ADMIN_EMAIL/ADMIN_PASSWORD.
func SeedAdmin(db *gorm.DB, cfg *config.Config) error {
	email := strings.ToLower(strings.TrimSpace(cfg.AdminEmail))
	password := cfg.AdminPassword
	if email == "" || password == "" {
		return nil
	}

	var user models.User
	err := db.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		hash, hashErr := utils.HashPassword(password)
		if hashErr != nil {
			return hashErr
		}
		name := strings.TrimSpace(cfg.AdminName)
		if name == "" {
			name = "Administrador"
		}
		admin := models.User{
			Name:     name,
			Email:    email,
			Password: hash,
			Status:   models.UserStatusActive,
			Role:     models.UserRoleAdmin,
		}
		if createErr := db.Create(&admin).Error; createErr != nil {
			return createErr
		}
		log.Printf("usuário administrador criado: %s", email)
		return nil
	}
	if err != nil {
		return err
	}

	if user.Role != models.UserRoleAdmin || user.Status != models.UserStatusActive {
		if updateErr := db.Model(&user).Updates(map[string]any{
			"role":   models.UserRoleAdmin,
			"status": models.UserStatusActive,
		}).Error; updateErr != nil {
			return updateErr
		}
		log.Printf("usuário promovido a administrador: %s", email)
	}
	return nil
}
