package main

import (
	"h3-travel/config"
	"h3-travel/database"
	_ "h3-travel/docs"
	"h3-travel/routes"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title H3-Travel API
// @version 1.0
// @description API pour gérer des voyages et commandes
// @host localhost:8080
// @BasePath /api
func main() {
	config.Load()
	database.Connect()
	r := routes.SetupRouter()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Run(":" + config.Port)
}
