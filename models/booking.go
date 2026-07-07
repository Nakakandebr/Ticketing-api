//package models

//type Ticket struct {
	//ID             int    `json:"id"`
	//Name           string `json:"name"`
	//PassportNumber string `json:"passport_number"`
	//Email          string `json:"email"`
//}
package models

type Booking struct {
	ID              int     `db:"id" json:"id"`
	FirstName       string  `db:"first_name" json:"first_name"`
	LastName        string  `db:"last_name" json:"last_name"`
	Email           string  `db:"email" json:"email"`
	EventID         int     `db:"event_id" json:"event_id"`
	NumberOfTickets int     `db:"number_of_tickets" json:"number_of_tickets"`
	TotalAmount     float64 `db:"total_amount" json:"total_amount"`
	BookingStatus   string  `db:"booking_status" json:"booking_status"`
	BookedAt        string  `db:"booked_at" json:"booked_at"`
}
