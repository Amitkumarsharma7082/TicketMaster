package seed

import (
	"TicketMaster/db"
	"TicketMaster/model"
	"log"
	"time"
)

func SeedData() {
	// Check if data exists
	var count int64
	db.GetDB().Model(&model.Event{}).Count(&count)
	if count > 0 {
		return
	}

	log.Println("Seeding sample data...")

	// Create Venue
	venue := model.Venue{
		Name:    "Jawaharlal Nehru Stadium",
		Address: "Lodhi Road",
		City:    "Delhi",
	}
	db.GetDB().Create(&venue)

	// Create Performer
	performer := model.Performer{
		Name:  "Karan Aujla",
		Genre: "Pop-culture",
	}
	db.GetDB().Create(&performer)

	// Create Event
	event := model.Event{
		Name:        "Karan Aujla Concert",
		Description: "Delhi Tour 2026",
		Date:        time.Now().AddDate(0, 1, 0),
		VenueID:     venue.ID,
		PerformerID: performer.ID,
	}
	db.GetDB().Create(&event)

	// Create Tickets
	tickets := []model.Ticket{
		{EventID: uint(event.ID), SeatNumber: "A1", Section: "Balcony", Row: "A", Seat: "1", Price: 2500, Status: "available"},
		{EventID: uint(event.ID), SeatNumber: "A2", Section: "Balcony", Row: "A", Seat: "2", Price: 2500, Status: "available"},
		{EventID: uint(event.ID), SeatNumber: "A3", Section: "Balcony", Row: "A", Seat: "3", Price: 2500, Status: "booked"},
		{EventID: uint(event.ID), SeatNumber: "B1", Section: "Balcony", Row: "B", Seat: "1", Price: 2000, Status: "available"},
		{EventID: uint(event.ID), SeatNumber: "B2", Section: "Balcony", Row: "B", Seat: "2", Price: 2000, Status: "available"},
	}
	db.GetDB().Create(&tickets)

	log.Println("Sample data seeded!")
}
