package db

import (
	"charge/internal/config"
	"charge/internal/model"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DB struct {
	*gorm.DB
}

func New(cfg *config.Config) (*DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", cfg.DbHost, cfg.DbUsername, cfg.DbPassword, cfg.DbName, cfg.DbPort)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	log.Println("database connected successfully")

	// run db migrations
	if err := db.AutoMigrate(
		&model.User{},
		&model.Session{},
		&model.Payment{},
	); err != nil {
		log.Println("failed to run migrations: ", err)
		return nil, err
	}

	return &DB{db}, nil
}
