package controller

import (
	"ditiketin-be/entity"
	"ditiketin-be/service"
	"ditiketin-be/utils/response"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TicketController struct {
	TicketService *service.TicketService
}

func NewTicketController(ticketService *service.TicketService) *TicketController {
	return &TicketController{TicketService: ticketService}
}

func (tc *TicketController) PurchaseTicket(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var request entity.PurchaseTicketRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		response.BuildErrorResponse(c, errors.New("invalid request body"))
		return
	}

	ticket, err := tc.TicketService.PurchaseTicket(userID.(uint64), request.EventID)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusCreated, "Success to purchase a ticket", ticket, nil)
}

func (tc *TicketController) GetTicketByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BuildErrorResponse(c, errors.New("id tidak valid"))
		return
	}

	ticket, err := tc.TicketService.GetTicketByID(id)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	userID, _ := c.Get("user_id")
	userRole, _ := c.Get("user_role")
	if ticket.UserID != userID.(uint64) && userRole != "admin" {
		response.BuildErrorResponse(c, errors.New("you don't have access to get this data"))
		return
	}

	response.BuildSuccessResponse(c, http.StatusCreated, "Success to get data of ticket", ticket, nil)
}

func (tc *TicketController) GetTickets(c *gin.Context) {
	userID := uint64(0) // Default: 0 untuk admin (semua user)
	role, exists := c.Get("user_role")
	if !exists || role == "user" {
		userIDStr, _ := c.Get("user_id")
		userID, _ = userIDStr.(uint64)
	}

	limitStr := c.DefaultQuery("limit", "10")
	pageStr := c.DefaultQuery("page", "1")
	eventIDStr := c.Query("event_id")
	status := c.Query("status")

	limit, _ := strconv.Atoi(limitStr)
	page, _ := strconv.Atoi(pageStr)

	if limit <= 0 || page <= 0 {
		response.BuildErrorResponse(c, errors.New("limit and page must be more than 0"))
		return
	}

	eventID := uint64(0)
	if eventIDStr != "" {
		parsedEventID, err := strconv.ParseUint(eventIDStr, 10, 64)
		if err != nil {
			response.BuildErrorResponse(c, errors.New("invalid event id"))
			return
		}
		eventID = parsedEventID
	}

	tickets, err := tc.TicketService.GetTickets(limit, page, userID, eventID, status)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Successful to get data of tickets", tickets, nil)
}

func (tc *TicketController) CancelTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BuildErrorResponse(c, errors.New("id tidak valid"))
		return
	}

	userID, _ := c.Get("user_id")
	userRole, _ := c.Get("user_role")

	ticket, err := tc.TicketService.CancelTicket(id, userID.(uint64), userRole.(string))
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Success to cancel a ticket", ticket, nil)
}
