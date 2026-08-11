package router

import (
	"TicketMaster/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	eventHandler := handler.NewEventHandler()

	// routes
	api := r.Group("/api")
	{
		api.GET("/events/:eventId", eventHandler.GetEvent)
	}

	return r
}
