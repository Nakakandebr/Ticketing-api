//package main

//import (
//"ticketing-api/handlers"

//"github.com/gin-gonic/gin"
//)

//func main() {
//router := gin.Default()

//api := router.Group("/api/v1")

//{
//api.POST("/tickets", handlers.CreateTicket)
//api.GET("/tickets", handlers.GetTickets)
//api.GET("/tickets/:id", handlers.GetTicket)
//api.PUT("/tickets/:id", handlers.UpdateTicket)
//api.DELETE("/tickets/:id", handlers.DeleteTicket)
//}

// router.Run(":8080")
// }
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
	}

	router.Run(":8080")
}
