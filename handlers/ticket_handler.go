package handlers

import (
	"net/http"
	"strconv"

	"ticketing-api/models"

	"github.com/gin-gonic/gin"
)

var tickets []models.Ticket
var nextID = 1

// Create Ticket
func CreateTicket(c *gin.Context) {
	var ticket models.Ticket

	if err := c.ShouldBindJSON(&ticket); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ticket.ID = nextID
	nextID++

	tickets = append(tickets, ticket)

	c.JSON(http.StatusCreated, ticket)
}

// Get All Tickets
func GetTickets(c *gin.Context) {
	c.JSON(http.StatusOK, tickets)
}

// Get Ticket By ID
func GetTicket(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for _, ticket := range tickets {
		if ticket.ID == id {
			c.JSON(http.StatusOK, ticket)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "ticket not found",
	})
}

// Update Ticket
func UpdateTicket(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var updatedTicket models.Ticket

	if err := c.ShouldBindJSON(&updatedTicket); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	for i, ticket := range tickets {
		if ticket.ID == id {
			updatedTicket.ID = id
			tickets[i] = updatedTicket

			c.JSON(http.StatusOK, updatedTicket)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "ticket not found",
	})
}

// Delete Ticket
func DeleteTicket(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for i, ticket := range tickets {
		if ticket.ID == id {
			tickets = append(tickets[:i], tickets[i+1:]...)

			c.JSON(http.StatusOK, gin.H{
				"message": "ticket deleted",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "ticket not found",
	})
}
