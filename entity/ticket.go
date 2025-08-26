package entity

import "time"

type PurchaseTicketRequest struct {
	EventID uint64 `json:"event_id" binding:"required"`
}

type Ticket struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	UserID      uint64    `gorm:"not null" json:"user_id"`
	EventID     uint64    `gorm:"not null" json:"event_id"`
	TicketCode  string    `gorm:"type:varchar(50);not null;unique" json:"ticket_code"`
	Status      string    `gorm:"type:enum('sold','cancelled');not null" json:"status"`
	PurchasedAt time.Time `gorm:"autoCreateTime" json:"purchased_at"`

	User  User  `gorm:"foreignKey:UserID;references:ID" json:"user"`
	Event Event `gorm:"foreignKey:EventID;references:ID" json:"event"`
}

type TicketResponse struct {
	ID          uint64    `json:"id"`
	UserID      uint64    `json:"user_id"`
	EventID     uint64    `json:"event_id"`
	TicketCode  string    `json:"ticket_code"`
	Status      string    `json:"status"`
	PurchasedAt time.Time `json:"purchased_at"`
}

type PaginatedTicket struct {
	Items       []TicketResponse `json:"items"`
	TotalItems  int64            `json:"total_items"`
	TotalPages  int              `json:"total_pages"`
	CurrentPage int              `json:"current_page"`
}
