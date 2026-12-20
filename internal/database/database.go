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

	migrateLegacyERBColumns(db)

	log.Printf("conectado ao MySQL (banco: %s)", cfg.DBName)
	return db
}

// migrateLegacyERBColumns ajusta tabelas "erbs" criadas com o contrato antigo
// (operator, technology, city, state) para o contrato atual usado pelo app mobile.
func migrateLegacyERBColumns(db *gorm.DB) {
	migrator := db.Migrator()
	legacy := false

	migrateColumn := func(oldName, newName, copySQL string) {
		if !migrator.HasColumn(&models.ERB{}, oldName) {
			return
		}
		legacy = true
		if migrator.HasColumn(&models.ERB{}, newName) && copySQL != "" {
			if err := db.Exec(copySQL).Error; err != nil {
				log.Printf("aviso: erro ao copiar coluna %s para %s: %v", oldName, newName, err)
			}
		}
		if err := migrator.DropColumn(&models.ERB{}, oldName); err != nil {
			log.Fatalf("erro ao remover coluna legada %s da tabela erbs: %v", oldName, err)
		}
		log.Printf("coluna legada %s removida da tabela erbs", oldName)
	}

	migrateColumn("name", "", "")
	migrateColumn("operator", "operator_name", "UPDATE erbs SET operator_name = operator WHERE operator_name IS NULL OR operator_name = ''")
	migrateColumn("technology", "technologies", "UPDATE erbs SET technologies = JSON_ARRAY(technology) WHERE technologies IS NULL OR JSON_LENGTH(technologies) = 0")
	migrateColumn("city", "municipality", "UPDATE erbs SET municipality = city WHERE municipality IS NULL OR municipality = ''")
	migrateColumn("state", "uf", "UPDATE erbs SET uf = UPPER(state) WHERE uf IS NULL OR uf = ''")

	if legacy {
		// Colunas antigas de coordenadas eram NOT NULL; no contrato atual são opcionais.
		if err := db.Exec("ALTER TABLE erbs MODIFY COLUMN latitude DOUBLE NULL, MODIFY COLUMN longitude DOUBLE NULL").Error; err != nil {
			log.Printf("aviso: erro ao tornar latitude/longitude opcionais: %v", err)
		}
	}
}
