package database

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"pr5-incident-tracker/model"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func Connect(cfg Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.DBName, cfg.Port, cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	log.Printf("[GORM] Connected to PostgreSQL successfully (host=%s:%s, db=%s)", cfg.Host, cfg.Port, cfg.DBName)

	if err := db.AutoMigrate(&model.Incident{}); err != nil {
		return nil, fmt.Errorf("auto-migrate: %w", err)
	}
	log.Println("[GORM] Auto-migration completed: 'incidents' table is up to date.")

	return db, nil
}
