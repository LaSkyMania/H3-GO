package config

import (
	"log"
	"os"
)

var (
	Port          string
	DatabaseURL   string
	JWTSecret     string
	TokenExpHours int
)

func Load() {
	Port = getEnv("PORT", "8080")
	DatabaseURL = getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=h3_travel port=5432 sslmode=disable")
	JWTSecret = getEnv("JWT_SECRET", "change_me")
	TokenExpHours = 72
	log.Println("Config loaded")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
