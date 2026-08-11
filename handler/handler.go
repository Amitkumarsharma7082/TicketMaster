package handler

import (
	"net/http"
	"TicketMaster/service"
	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	service *service.EventService
}

func NewEventHandler() *EventHandler {
	return &EventHandler{
		service: service.NewEventService(),
	}
}

// GET /events/:1
func (h *EventHandler) GetEvent(c *gin.Context) {
	eventId := c.Param("eventId")
	
	response, err := h.service.GetEventByID(eventId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
	})
}