package routes

import (
	"ditiketin-be/controller"
	"ditiketin-be/middleware"
	"ditiketin-be/repository"
	"ditiketin-be/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupEventRoutes(router *gin.RouterGroup, db *gorm.DB) {
	eventRepository := repository.NewEventRepository(db)
	eventService := service.NewEventService(eventRepository)
	eventController := controller.NewEventController(eventService)

	event := router.Group("/events")
	{
		event.POST("", middleware.AdminOnly(), eventController.CreateEvent)
		event.GET("", middleware.AuthUserMiddleware(), eventController.GetEvents)
		event.PUT("/:id", middleware.AdminOnly(), eventController.UpdateEvent)
		event.DELETE("/:id", middleware.AdminOnly(), eventController.DeleteEvent)
	}
}
