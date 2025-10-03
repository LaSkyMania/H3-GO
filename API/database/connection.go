package database


import (
"gorm.io/driver/postgres"
"gorm.io/gorm"
"log"
"h3-travel/config"
"h3-travel/models"
)


var DB *gorm.DB


func Connect() {
db, err := gorm.Open(postgres.Open(config.DatabaseURL), &gorm.Config{})
if err != nil { log.Fatal(err) }
DB = db
// auto-migrate
DB.AutoMigrate(&models.User{}, &models.Trip{}, &models.Order{})
}