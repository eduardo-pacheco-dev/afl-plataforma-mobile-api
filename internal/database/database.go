package database

import (
	"fmt"
	"log"

	"afl-plataforma-mobile-api/internal/config"
	"afl-plataforma-mobile-api/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config) *gorm.DB {
	baseDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort)

	// Conecta sem selecionar banco para garantir que ele exista.
	bootstrap, err := gorm.Open(mysql.Open(baseDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("erro ao conectar no MySQL: %v", err)
	}

	createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", cfg.DBName)
	if err := bootstrap.Exec(createSQL).Error; err != nil {
		log.Fatalf("erro ao criar banco %s: %v", cfg.DBName, err)
	}

	if sqlDB, err := bootstrap.DB(); err == nil {
		_ = sqlDB.Close()
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	logLevel := logger.Warn
	if cfg.AppEnv == "development" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		log.Fatalf("erro ao conectar no banco %s: %v", cfg.DBName, err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.ERB{}, &models.Profile{}); err != nil {
		log.Fatalf("erro ao executar migrations: %v", err)
	}

	// Remove a coluna legada "code" de bancos criados antes da remoção do campo.
	if db.Migrator().HasColumn(&models.ERB{}, "code") {
		if err := db.Migrator().DropColumn(&models.ERB{}, "code"); err != nil {
			log.Fatalf("erro ao remover coluna code da tabela erbs: %v", err)
		}
		log.Println("coluna code removida da tabela erbs")
	}

	log.Printf("conectado ao MySQL (banco: %s)", cfg.DBName)
	return db
}
