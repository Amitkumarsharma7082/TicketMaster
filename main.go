package main

import (
	"TicketMaster/db"
	"TicketMaster/model"
	"TicketMaster/router"
	"TicketMaster/seed"
	"log"
)

func main() {
	// Connect DB
	db.Connect()

	// Automigrate table
	db.GetDB().AutoMigrate(&model.Venue{}, &model.Performer{}, &model.Event{}, &model.Ticket{})

	// Seed data
	seed.SeedData()

	// Setup and run server
	r := router.SetupRouter()
	log.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
