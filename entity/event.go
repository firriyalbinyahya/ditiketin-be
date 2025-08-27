package entity

import "time"

type CreateEventRequest struct {
	Name          string    `json:"name" binding:"required"`
	Description   string    `json:"description"`
	StartDate     time.Time `json:"start_date" binding:"required"`
	EndDate       time.Time `json:"end_date" binding:"required"`
	Location      string    `json:"location" binding:"required"`
	TotalCapacity int       `json:"total_capacity" binding:"required,gt=0"`
	Price         float64   `json:"price" binding:"required,gte=0"`
}

type Event struct {
	ID               uint64    `gorm:"primaryKey" json:"id"`
	Name             string    `gorm:"type:varchar(255);not null;unique" json:"name"`
	Description      string    `gorm:"type:text" json:"description"`
	StartDate        time.Time `gorm:"type:datetime;not null" json:"start_date"`
	EndDate          time.Time `gorm:"type:datetime;not null" json:"end_date"`
	Location         string    `gorm:"type:varchar(255);not null" json:"location"`
	TotalCapacity    int       `gorm:"type:int;not null" json:"total_capacity"`
	AvailableTickets int       `gorm:"type:int;not null" json:"available_tickets"`
	Price            float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Status           string    `gorm:"type:enum('active','ongoing','completed');not null" json:"status"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type UpdateEventRequest struct {
	Name          *string    `json:"name,omitempty"`
	Description   *string    `json:"description,omitempty"`
	StartDate     *time.Time `json:"start_date,omitempty"`
	EndDate       *time.Time `json:"end_date,omitempty"`
	Location      *string    `json:"location,omitempty"`
	TotalCapacity *int       `json:"total_capacity,omitempty" binding:"omitempty,gt=0"`
	Price         *float64   `json:"price,omitempty" binding:"omitempty,gte=0"`
	Status        *string    `json:"status,omitempty"`
}

type PaginatedEvents struct {
	Items       []Event `json:"items"`
	TotalItems  int64   `json:"total_items"`
	TotalPages  int     `json:"total_pages"`
	CurrentPage int     `json:"current_page"`
}
