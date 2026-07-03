package main

import (
	"ticketing-api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	api := router.Group("/api/v1")

	{
		api.POST("/tickets", handlers.CreateTicket)
		api.GET("/tickets", handlers.GetTickets)
		api.GET("/tickets/:id", handlers.GetTicket)
		api.PUT("/tickets/:id", handlers.UpdateTicket)
		api.DELETE("/tickets/:id", handlers.DeleteTicket)
	}

	router.Run(":8080")
}
