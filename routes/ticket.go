package routes

import (
	"ditiketin-be/controller"
	"ditiketin-be/middleware"
	"ditiketin-be/repository"
	"ditiketin-be/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupTicketRoutes(router *gin.RouterGroup, db *gorm.DB) {
	ticketRepository := repository.NewTicketRepository(db)
	eventRepository := repository.NewEventRepository(db)
	ticketService := service.NewTicketService(ticketRepository, eventRepository)
	ticketController := controller.NewTicketController(ticketService)

	ticket := router.Group("/tickets")
	{
		ticket.POST("", middleware.AuthUserMiddleware(), ticketController.PurchaseTicket)
		ticket.GET("", middleware.AuthUserMiddleware(), ticketController.GetTickets)
		ticket.PATCH("/:id", middleware.AuthUserMiddleware(), ticketController.CancelTicket)
		ticket.GET("/:id", middleware.AuthUserMiddleware(), ticketController.GetTicketByID)
	}
}
