package db

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"log"
	"todoAPI/models"
)

func Connect() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	return db
}

func PrepDB(db *gorm.DB) {
	db.AutoMigrate(&models.List{})
}
