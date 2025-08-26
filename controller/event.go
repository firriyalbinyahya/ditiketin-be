package controller

import (
	"ditiketin-be/entity"
	"ditiketin-be/service"
	"ditiketin-be/utils/response"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type EventController struct {
	EventService *service.EventService
}

func NewEventController(eventService *service.EventService) *EventController {
	return &EventController{EventService: eventService}
}

func (ec *EventController) CreateEvent(c *gin.Context) {
	var request entity.CreateEventRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		response.BuildErrorResponse(c, errors.New("invalid request body"))
	}

	event, err := ec.EventService.CreateEvent(&request)
	if err != nil {
		response.BuildErrorResponse(c, err)
	}

	response.BuildSuccessResponse(c, http.StatusCreated, "Event created successfully", event, nil)
}

func (c *EventController) GetEvents(ctx *gin.Context) {
	role, exists := ctx.Get("user_role")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	limitStr := ctx.DefaultQuery("limit", "10")
	pageStr := ctx.DefaultQuery("page", "1")
	status := ctx.Query("status")
	search := ctx.Query("search")
	sortBy := ctx.Query("sort_by")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "limit harus angka positif"})
		return
	}
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "page harus angka positif"})
		return
	}

	validStatuses := map[string]bool{"active": true, "ongoing": true, "completed": true, "": true}
	if !validStatuses[strings.ToLower(status)] {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak valid"})
		return
	}

	validSorts := map[string]bool{"price": true, "-price": true, "date": true, "-date": true, "": true}
	if !validSorts[strings.ToLower(sortBy)] {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "sort_by tidak valid"})
		return
	}

	events, err := c.EventService.GetEvents(limit, page, status, search, sortBy, role.(string))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve events", "details": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, events)
}
