package routes

import (
	"h3-travel/controllers"
	"h3-travel/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/api/auth/signup", controllers.SignUp)
	r.POST("/api/auth/login", controllers.Login)

	r.GET("/api/trips", controllers.ListTrips)
	r.GET("/api/trips/:id", controllers.GetTrip)

	auth := r.Group("/api")
	auth.Use(middleware.Auth())
	{
		auth.POST("/orders", controllers.CreateOrder)
		auth.GET("/orders", controllers.ListUserOrders)
	}

	admin := r.Group("/api/admin")
	admin.Use(middleware.Auth(), middleware.RequireRole("admin"))
	{
		admin.POST("/trips", controllers.CreateTrip)
		admin.PUT("/trips/:id", controllers.UpdateTrip)
		admin.DELETE("/trips/:id", controllers.DeleteTrip)
	}

	return r
}
