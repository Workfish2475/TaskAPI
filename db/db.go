package db

import (
	"log"
	"os"
	"todoAPI/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "app.db"
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	if err := db.AutoMigrate(&models.List{}, &models.Tag{}, &models.Task{}); err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	return db
}

func PrepDB(db *gorm.DB) {
	db.AutoMigrate(&models.List{})
}
