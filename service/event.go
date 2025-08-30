package service

import (
	"ditiketin-be/entity"
	"ditiketin-be/repository"
	"errors"
	"fmt"
	"math"
	"time"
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

	existingEvent, _ := es.EventRepository.GetEventByName(request.Name)
	if existingEvent != nil {
		return nil, fmt.Errorf("nama event '%s' sudah ada", request.Name)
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

func (es *EventService) UpdateEvent(id uint64, request *entity.UpdateEventRequest) (*entity.Event, error) {
	event, err := es.EventRepository.GetEventByID(id)
	if err != nil {
		return nil, fmt.Errorf("event dengan ID %d tidak ditemukan", id)
	}

	if event.Status == "ongoing" || event.Status == "completed" {
		return nil, fmt.Errorf("event yang sudah berlangsung atau selesai tidak bisa diubah")
	}

	ticketsSold := event.TotalCapacity - event.AvailableTickets
	if request.TotalCapacity != nil && *request.TotalCapacity < ticketsSold {
		return nil, fmt.Errorf("kapasitas baru tidak boleh kurang dari jumlah tiket yang sudah terjual (%d)", ticketsSold)
	}

	if request.Status != nil {
		newStatus := *request.Status
		now := time.Now()

		if newStatus == "ongoing" {
			if now.Before(event.StartDate) {
				return nil, fmt.Errorf("tidak bisa mengubah status ke 'ongoing' karena event belum dimulai")
			}
		}

		if newStatus == "completed" {
			if now.Before(event.EndDate) {
				return nil, fmt.Errorf("tidak bisa mengubah status ke 'completed' karena event belum selesai")
			}
		}

		event.Status = newStatus
	}

	if request.Name != nil {
		event.Name = *request.Name
	}
	if request.Description != nil {
		event.Description = *request.Description
	}
	if request.StartDate != nil {
		event.StartDate = *request.StartDate
	}
	if request.EndDate != nil {
		event.EndDate = *request.EndDate
	}
	if request.Location != nil {
		event.Location = *request.Location
	}
	if request.TotalCapacity != nil {
		event.TotalCapacity = *request.TotalCapacity
		event.AvailableTickets = *request.TotalCapacity - ticketsSold
	}
	if request.Price != nil {
		event.Price = *request.Price
	}

	return es.EventRepository.UpdateEvent(event)
}

func (es *EventService) DeleteEvent(id uint64) error {
	event, err := es.EventRepository.GetEventByID(id)
	if err != nil {
		return fmt.Errorf("event dengan ID %d tidak ditemukan", id)
	}

	if event.TotalCapacity != event.AvailableTickets {
		return fmt.Errorf("event tidak dapat dihapus karena sudah ada tiket yang terjual")
	}

	return es.EventRepository.DeleteEvent(id)
}
