package main

import (
	"ticketing-api/config"
	"ticketing-api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.GET("/events", handlers.GetEvents)
		api.GET("/events/:id", handlers.GetEvent)
		api.POST("/bookings", handlers.CreateBooking)
		api.GET("/bookings", handlers.GetBookings)
		api.GET("/bookings/:id", handlers.GetBooking)
		api.GET("/tickets/:id", handlers.GetBooking)
	    api.POST("users/", handlers.CreateUser)
	    api.GET("users/", handlers.GetEvents)
	    api.GET("users/:id", handlers.GetUserByID)
	    api.PUT("users/:id", handlers.UpdateUser)
	    api.DELETE("users/:id", handlers.DeleteUser)
	}
	router.Run(":8080")
}
