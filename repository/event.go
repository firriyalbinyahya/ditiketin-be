package repository

import (
	"ditiketin-be/entity"
	"strings"

	"gorm.io/gorm"
)

type EventRepository struct {
	DB *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{DB: db}
}

func (er *EventRepository) CreateEvent(event *entity.Event) (*entity.Event, error) {
	if err := er.DB.Create(event).Error; err != nil {
		return nil, err
	}
	return event, nil
}

func (er *EventRepository) GetFilteredAndPaginatedEvents(
	limit int,
	page int,
	status string,
	search string,
	sortBy string,
) ([]entity.Event, int64, error) {
	var events []entity.Event
	var totalItems int64

	query := er.DB.Model(&entity.Event{})

	// Filter berdasarkan status
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Pencarian berdasarkan nama, deskripsi, atau lokasi
	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(location) LIKE ?", searchTerm, searchTerm, searchTerm)
	}

	// Hitung total item sebelum paginasi
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// Urutkan (sort)
	order := "created_at DESC" // Default order
	if sortBy != "" {
		switch sortBy {
		case "price":
			order = "price ASC"
		case "-price":
			order = "price DESC"
		case "date":
			order = "start_date ASC"
		case "-date":
			order = "start_date DESC"
		}
	}
	query = query.Order(order)

	// Paginasi
	offset := (page - 1) * limit
	if err := query.Limit(limit).Offset(offset).Find(&events).Error; err != nil {
		return nil, 0, err
	}

	return events, totalItems, nil
}
