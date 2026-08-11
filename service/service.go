package service

import (
	"errors"
	"TicketMaster/db"
	"TicketMaster/model"
)

type EventService struct{}

func NewEventService() *EventService {
	return &EventService{}
}

// CombinedResponse - Event with Venue, Performer, and Tickets
type CombinedResponse struct {
	Event     model.Event     `json:"event"`
	Venue     model.Venue     `json:"venue"`
	Performer model.Performer `json:"performer"`
	Tickets   []model.Ticket  `json:"tickets"`
}

func (s *EventService) GetEventByID(id string) (*CombinedResponse, error) {
	var event model.Event

	//event
	err := db.GetDB().
		Table("events").
		Where("id = ?", id).
		First(&event).Error

	if err != nil {
		return nil, errors.New("event not found")
	}

	// Venue
	var venue model.Venue
	db.GetDB().Where("id = ?", event.VenueID).First(&venue)

	// Load Performer
	var performer model.Performer
	db.GetDB().Where("id = ?", event.PerformerID).First(&performer)

	//Tickets
	var tickets []model.Ticket
	db.GetDB().Where("event_id = ?", event.ID).Find(&tickets)

	// Create response
	response := &CombinedResponse{
		Event:     event,
		Venue:     venue,
		Performer: performer,
		Tickets:   tickets,
	}

	return response, nil
}