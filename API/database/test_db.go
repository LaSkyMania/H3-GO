package database

import (
	"h3-travel/models"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var TestDB *gorm.DB

func ConnectTest() {
	var err error
	TestDB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to test database:", err)
	}

	TestDB.AutoMigrate(&models.User{}, &models.Trip{}, &models.Order{})
}
