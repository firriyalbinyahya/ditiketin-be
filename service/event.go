package service

import (
	"ditiketin-be/entity"
	"ditiketin-be/repository"
	"errors"
	"fmt"
	"math"
)

type EventService struct {
	EventRepository *repository.EventRepository
}

func NewEventService(eventRepository *repository.EventRepository) *EventService {
	return &EventService{EventRepository: eventRepository}
}

func (es *EventService) CreateEvent(request *entity.CreateEventRequest) (*entity.Event, error) {
	if request.TotalCapacity <= 0 {
		return nil, fmt.Errorf("total_capacity harus lebih dari 0")
	}

	event := &entity.Event{
		Name:             request.Name,
		Description:      request.Description,
		StartDate:        request.StartDate,
		EndDate:          request.EndDate,
		Location:         request.Location,
		TotalCapacity:    request.TotalCapacity,
		AvailableTickets: request.TotalCapacity,
		Price:            request.Price,
		Status:           "active",
	}

	return es.EventRepository.CreateEvent(event)
}
func (es *EventService) GetEvents(limit int, page int, status string, search string, sortBy string, role string) (*entity.PaginatedEvents, error) {
	if role == "user" && status == "" {
		status = "active"
	}

	events, totalItems, err := es.EventRepository.GetFilteredAndPaginatedEvents(limit, page, status, search, sortBy)
	if err != nil {
		return nil, errors.New("failed to get data of events")
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))

	return &entity.PaginatedEvents{
		Items:       events,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		CurrentPage: page,
	}, nil
}
