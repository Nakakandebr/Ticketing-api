package models

type Booking struct {
	ID              int     `db:"id" json:"id"`
	FullName       string  `db:"full_name" json:"first_name"`
	EventID         int     `db:"event_id" json:"event_id"`
	NumberOfTickets int     `db:"number_of_tickets" json:"number_of_tickets"`
	TotalAmount     float64 `db:"total_amount" json:"total_amount"`
	BookingStatus   string  `db:"booking_status" json:"booking_status"`
	BookedAt        string  `db:"booked_at" json:"booked_at"`
}
