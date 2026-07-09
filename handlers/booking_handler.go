package handlers

import (
	"net/http"
	"strconv"
	"strings"

	// "ticketing-api/config"
	"ticketing-api/config"
	"ticketing-api/models"

	"github.com/gin-gonic/gin"
)

type CreateBookingRequest struct {
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	EventID         int    `json:"event_id"`
	NumberOfTickets int    `json:"number_of_tickets"`
}

func validateBookingInput(firstName, lastName, email string, numberOfTickets int, availableTickets int) (bool, bool, bool) {
	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(email, "@")
	isValidTicketNumber := numberOfTickets > 0 && numberOfTickets <= availableTickets

	return isValidName, isValidEmail, isValidTicketNumber
}

func CreateBooking(c *gin.Context) {
	var req CreateBookingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON request body"})
		return
	}

	// 1. Check event exists
	var event models.Event
	eventQuery := `SELECT id, title, description, event_date, event_time, total_tickets, available_tickets, price FROM events WHERE id = $1`
	err := config.DB.Get(&event, eventQuery, req.EventID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	// 2. Validate input
	isValidName, isValidEmail, isValidTicketNumber := validateBookingInput(
		req.FirstName,
		req.LastName,
		req.Email,
		req.NumberOfTickets,
		event.AvailableTickets,
	)

	if !isValidName {
		c.JSON(http.StatusBadRequest, gin.H{"error": "First name or last name is too short"})
		return
	}
	if !isValidEmail {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email address"})
		return
	}
	if !isValidTicketNumber {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid number of tickets or not enough tickets available"})
		return
	}

	// 3. Calculate total amount
	totalAmount := float64(req.NumberOfTickets) * event.Price

	// 4. Start transaction
	tx, err := config.DB.Beginx()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}
	defer tx.Rollback()

	// 5. Insert booking
	var bookingID int
	insertBookingQuery := `
		INSERT INTO bookings (first_name, last_name, email, event_id, number_of_tickets, total_amount, booking_status)
		VALUES ($1, $2, $3, $4, $5, $6, 'confirmed')
		RETURNING id
	`
	err = tx.QueryRow(
		insertBookingQuery,
		req.FirstName,
		req.Email,
		req.EventID,
		req.NumberOfTickets,
		totalAmount,
	).Scan(&bookingID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	// 6. Reduce available tickets
	updateEventQuery := `
		UPDATE events
		SET available_tickets = available_tickets - $1
		WHERE id = $2
	`
	_, err = tx.Exec(updateEventQuery, req.NumberOfTickets, req.EventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update remaining tickets"})
		return
	}

	// 7. Commit transaction
	if err = tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit booking transaction"})
		return
	}

	// 8. Fetch updated event info
	var updatedEvent models.Event
	_ = config.DB.Get(&updatedEvent, eventQuery, req.EventID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Booking created successfully",
		"booking": gin.H{
			"id":                bookingID,
			"first_name":        req.FirstName,
			"last_name":         req.LastName,
			"email":             req.Email,
			"event_id":          req.EventID,
			"number_of_tickets": req.NumberOfTickets,
			"total_amount":      totalAmount,
			"booking_status":    "confirmed",
		},
		"remaining_tickets": updatedEvent.AvailableTickets,
	})
}

func GetBookings(c *gin.Context) {
	type BookingWithUser struct {
		models.Booking
		UserFullName string `db:"user_full_name"`
		UserEmail     string `db:"user_email"`
	}

	var bookings []BookingWithUser

	query := `
		SELECT
			b.id,
			b.event_id,
			b.number_of_tickets,
			b.total_amount,
			b.booking_status,
			b.booked_at,
			u.full_name AS user_full_name,
			u.email AS user_email
		FROM bookings b
		LEFT JOIN users u ON b.user_id = u.id
		ORDER BY b.id
	`
	err := config.DB.Select(&bookings, query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bookings", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bookings fetched successfully",
		"data":    bookings,
	})
}

func GetBooking(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID"})
		return
	}

	var booking models.Booking
	query := `
		SELECT
			b.id,
			b.first_name,
			b.last_name,
			b.email,
			b.event_id,
			b.number_of_tickets,
			b.total_amount,
			b.booking_status,
			b.booked_at,
			u.id AS user_id,
			u.first_name AS user_first_name,
			u.last_name AS user_last_name,
			u.email AS user_email
		FROM bookings b
		LEFT JOIN users u ON b.email = u.email
		WHERE b.id = $1
	`
	err = config.DB.Get(&booking, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking fetched successfully",
		"data":    booking,
	})
}
