// internal/repository/database.go
package repository

import (
	"fmt"
	"log"

	"github.com/ghasasira/abanonya_back/config"
	"github.com/ghasasira/abanonya_back/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto migrate models
	err = db.AutoMigrate(
		&models.User{},
		&models.ProfilePhoto{},
		&models.Like{},
		&models.Pass{},
		&models.DateMatch{},
		&models.MatchConversation{},
		&models.Message{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to auto migrate: %w", err)
	}

	log.Println("Database connected successfully")
	return db, nil
}
