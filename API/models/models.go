package models

import (
	"time"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Email        string `gorm:"unique;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"not null;default:user"`
	CreatedAt    time.Time
}

type Trip struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"not null"`
	Description string
	Price       float64 `gorm:"not null"`
	Stock       int     `gorm:"not null;default:0"`
	Active      bool    `gorm:"not null;default:true"`
	CreatedAt   time.Time
}

type Order struct {
	ID        uint    `gorm:"primaryKey"`
	UserID    uint    `gorm:"not null"`
	User      User    `gorm:"foreignKey:UserID"`
	TripID    uint    `gorm:"not null"`
	Trip      Trip    `gorm:"foreignKey:TripID"`
	Quantity  int     `gorm:"not null"`
	Amount    float64 `gorm:"not null"`
	Status    string  `gorm:"not null"`
	CardMask  string
	CreatedAt time.Time
}
