package models

type Event struct {
	ID               int     `db:"id" json:"id"`
	Title            string  `db:"title" json:"title"`
	Description      string  `db:"description" json:"description"`
	EventDate        string  `db:"event_date" json:"event_date"`
	EventTime        string  `db:"event_time" json:"event_time"`
	TotalTickets     int     `db:"total_tickets" json:"total_tickets"`
	AvailableTickets int     `db:"available_tickets" json:"available_tickets"`
	Price            float64 `db:"price" json:"price"`
}