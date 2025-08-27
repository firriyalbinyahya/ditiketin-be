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
		return
	}

	event, err := ec.EventService.CreateEvent(&request)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusCreated, "Event created successfully", event, nil)
}

func (ec *EventController) GetEvents(c *gin.Context) {
	role, exists := c.Get("user_role")
	if !exists {
		response.BuildErrorResponse(c, errors.New("Unauthorized"))
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	pageStr := c.DefaultQuery("page", "1")
	status := c.Query("status")
	search := c.Query("search")
	sortBy := c.Query("sort_by")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit harus angka positif"})
		return
	}
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		response.BuildErrorResponse(c, errors.New("page harus angka positif"))
		return
	}

	validStatuses := map[string]bool{"active": true, "ongoing": true, "completed": true, "": true}
	if !validStatuses[strings.ToLower(status)] {
		response.BuildErrorResponse(c, errors.New("status tidak valid"))
		return
	}

	validSorts := map[string]bool{"price": true, "-price": true, "date": true, "-date": true, "": true}
	if !validSorts[strings.ToLower(sortBy)] {
		response.BuildErrorResponse(c, errors.New("sort by tidak valid"))
		return
	}

	events, err := ec.EventService.GetEvents(limit, page, status, search, sortBy, role.(string))
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Successful get data of events", events, nil)
}

func (ec *EventController) UpdateEvent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BuildErrorResponse(c, errors.New("id tidak valid"))
		return
	}

	var request entity.UpdateEventRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BuildErrorResponse(c, errors.New("invalid request body"))
		return
	}

	event, err := ec.EventService.UpdateEvent(id, &request)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Event updated successfully", event, nil)
}

func (ec *EventController) DeleteEvent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BuildErrorResponse(c, errors.New("id tidak valid"))
		return
	}

	err = ec.EventService.DeleteEvent(id)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Event deleted successfully", nil, nil)
}
