package handlers

import (
	"net/http"
	"strconv"

	"ticketing-api/config"
	"ticketing-api/models"

	"github.com/gin-gonic/gin"
)

func GetEvents(c *gin.Context) {
	var events []models.Event

	query := `SELECT id, title, description, event_date, event_time, total_tickets, available_tickets, price FROM events ORDER BY id`
	err := config.DB.Select(&events, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Events fetched successfully",
		"data":    events,
	})
}

func GetEvent(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var event models.Event
	query := `SELECT id, title, description, event_date, event_time, total_tickets, available_tickets, price FROM events WHERE id = $1`
	err = config.DB.Get(&event, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Event fetched successfully",
		"data":    event,
	})
}