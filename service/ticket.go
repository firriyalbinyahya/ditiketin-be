package service

import (
	"ditiketin-be/entity"
	"ditiketin-be/repository"
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm/clause"
)

type TicketService struct {
	TicketRepository *repository.TicketRepository
	EventRepository  *repository.EventRepository
}

func NewTicketService(ticketRepo *repository.TicketRepository, eventRepo *repository.EventRepository) *TicketService {
	return &TicketService{TicketRepository: ticketRepo, EventRepository: eventRepo}
}

func (ts *TicketService) GetTickets(limit int, page int, userID uint64, eventID uint64, status string) (*entity.PaginatedTicket, error) {
	tickets, totalItems, err := ts.TicketRepository.GetTickets(limit, page, userID, eventID, status)
	if err != nil {
		return nil, errors.New("failed to get data of events")
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))

	return &entity.PaginatedTicket{
		Items:       tickets,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		CurrentPage: page,
	}, nil
}

func (ts *TicketService) PurchaseTicket(userID uint64, eventID uint64) (*entity.Ticket, error) {
	tx := ts.EventRepository.DB.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %v", tx.Error)
	}

	defer tx.Rollback()

	var event entity.Event
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&event, eventID).Error; err != nil {
		return nil, fmt.Errorf("event dengan ID %d tidak ditemukan", eventID)
	}

	now := time.Now()
	if now.After(event.StartDate) {
		return nil, fmt.Errorf("tiket tidak dapat dibeli karena event sudah dimulai")
	}
	if now.After(event.EndDate) {
		return nil, fmt.Errorf("tiket tidak dapat dibeli karena event sudah selesai")
	}

	if event.AvailableTickets <= 0 {
		return nil, fmt.Errorf("tiket untuk event ini sudah habis")
	}

	event.AvailableTickets--
	if err := tx.Save(&event).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui ketersediaan tiket: %v", err)
	}

	newTicket := &entity.Ticket{
		UserID:     userID,
		EventID:    eventID,
		TicketCode: fmt.Sprintf("TKT-%d-%d-%d", eventID, userID, time.Now().Unix()),
		Status:     "sold",
	}

	if err := ts.TicketRepository.CreateTicketWithTx(tx, newTicket); err != nil {
		return nil, fmt.Errorf("gagal membuat tiket: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("gagal meng-commit transaksi: %v", err)
	}

	var fullTicket entity.Ticket
	if err := ts.TicketRepository.DB.Preload("User").Preload("Event").First(&fullTicket, newTicket.ID).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil detail tiket: %v", err)
	}

	return &fullTicket, nil
}

func (ts *TicketService) GetTicketsByUserID(userID uint64) ([]entity.Ticket, error) {
	return ts.TicketRepository.GetTicketsByUserID(userID)
}

func (ts *TicketService) GetTicketByID(id uint64) (*entity.Ticket, error) {
	return ts.TicketRepository.GetTicketByID(id)
}

func (ts *TicketService) CancelTicket(ticketID uint64, userID uint64, userRole string) (*entity.Ticket, error) {
	// Mulai transaksi
	tx := ts.EventRepository.DB.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("gagal memulai transaksi: %v", tx.Error)
	}

	defer tx.Rollback()

	var ticket entity.Ticket
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&ticket, ticketID).Error; err != nil {
		return nil, fmt.Errorf("tiket tidak ditemukan")
	}

	if ticket.UserID != userID && userRole != "admin" {
		return nil, fmt.Errorf("anda tidak berhak membatalkan tiket ini")
	}

	if ticket.Status != "sold" {
		return nil, fmt.Errorf("tiket tidak dapat dibatalkan, status saat ini: %s", ticket.Status)
	}

	if err := tx.Model(&entity.Ticket{}).Where("id = ?", ticketID).Update("status", "cancelled").Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui status tiket: %v", err)
	}

	var event entity.Event
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&event, ticket.EventID).Error; err != nil {
		return nil, fmt.Errorf("event terkait tiket tidak ditemukan: %v", err)
	}

	// KONDISI PENTING: Validasi H-2 sebelum event
	if time.Until(event.StartDate) <= 48*time.Hour {
		return nil, fmt.Errorf("pembatalan tiket hanya bisa dilakukan maksimal 2 hari sebelum event dimulai")
	}

	event.AvailableTickets++
	if err := tx.Save(&event).Error; err != nil {
		return nil, fmt.Errorf("gagal mengembalikan tiket ke event: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("gagal meng-commit transaksi: %v", err)
	}

	var fullTicket entity.Ticket
	if err := ts.TicketRepository.DB.Preload("User").Preload("Event").First(&fullTicket, ticket.ID).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil detail tiket setelah pembatalan: %v", err)
	}

	return &fullTicket, nil
}
