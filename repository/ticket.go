package repository

import (
	"ditiketin-be/entity"

	"gorm.io/gorm"
)

type TicketRepository struct {
	DB *gorm.DB
}

func NewTicketRepository(db *gorm.DB) *TicketRepository {
	return &TicketRepository{DB: db}
}

func (tr *TicketRepository) CreateTicket(ticket *entity.Ticket) error {
	return tr.DB.Create(ticket).Error
}

func (tr *TicketRepository) CreateTicketWithTx(tx *gorm.DB, ticket *entity.Ticket) error {
	return tx.Create(ticket).Error
}

func (tr *TicketRepository) GetTicketsByUserID(userID uint64) ([]entity.Ticket, error) {
	var tickets []entity.Ticket
	if err := tr.DB.Where("user_id = ?", userID).
		Preload("User").
		Preload("Event").
		Find(&tickets).Error; err != nil {
		return nil, err
	}
	return tickets, nil
}

func (tr *TicketRepository) GetTicketByID(id uint64) (*entity.Ticket, error) {
	var ticket entity.Ticket
	if err := tr.DB.Preload("User").Preload("Event").First(&ticket, id).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (tr *TicketRepository) GetTickets(limit int, page int, userID uint64, eventID uint64, status string) ([]entity.Ticket, int64, error) {
	var tickets []entity.Ticket
	var totalItems int64

	query := tr.DB.Model(&entity.Ticket{})

	if userID != 0 {
		query = query.Where("user_id = ?", userID)
	}

	if eventID != 0 {
		query = query.Where("event_id = ?", eventID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Preload("User").Preload("Event").
		Limit(limit).Offset(offset).Find(&tickets).Error; err != nil {
		return nil, 0, err
	}

	return tickets, totalItems, nil
}
func (tr *TicketRepository) UpdateTicketStatus(id uint64, status string) error {
	return tr.DB.Model(&entity.Ticket{}).Where("id = ?", id).Update("status", status).Error
}
