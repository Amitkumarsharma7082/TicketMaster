package model

import "time"

type Event struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`        // Karan Aujla concert
	Description string    `json:"description"`                 // Delhi tour
	Date        time.Time `gorm:"not null" json:"time"`        // when it happens
	VenueID     int       `gorm:"not null" json:"venue_id"`    // Reference to venue
	PerformerID int       `gorm:"not null" json:"performer_id"` // Reference to performer
}

type Venue struct {
	ID      int    `gorm:"primaryKey" json:"id"`
	Name    string `gorm:"not null;unique" json:"name"`    // Jawaharlal Nehru Stadium
	Address string `gorm:"not null" json:"address"`        // Lodhi Road
	City    string `gorm:"not null" json:"city"`           // Delhi
}

type Performer struct {
	ID    int    `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"not null;unique" json:"name"`  // Karan Aujla
	Genre string `gorm:"not null" json:"genre"`        // Pop-culture
}

type Ticket struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	EventID    uint    `gorm:"not null" json:"event_id"`        // For reference
	SeatNumber string  `gorm:"not null" json:"seat_number"` // "A1", "B5"
	Section    string  `gorm:"not null" json:"section"`         // "Balcony"
	Row        string  `gorm:"not null" json:"row"`             // "A", "B", "C"
	Seat       string  `gorm:"not null" json:"seat"`            // "1", "2", "3"
	Price      float64 `gorm:"not null" json:"price"`           // 2500
	Status     string  `gorm:"not null;default:'available'" json:"status"` // "available" or "booked"
}