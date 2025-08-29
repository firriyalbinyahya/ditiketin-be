package repository

import (
	"ditiketin-be/entity"

	"gorm.io/gorm"
)

type ReportRepository struct {
	DB *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{DB: db}
}

func (rr *ReportRepository) GetSummaryReport() (*entity.SummaryReportResponse, error) {
	var summary entity.SummaryReportResponse

	err := rr.DB.Table("tickets").Where("status = ?", "sold").Count(&summary.TotalTicketsSold).Error
	if err != nil {
		return nil, err
	}

	var totalRevenue *float64
	err = rr.DB.Table("tickets").Select("SUM(events.price)").
		Joins("JOIN events ON tickets.event_id = events.id").
		Where("tickets.status = ?", "sold").
		Scan(&totalRevenue).Error
	if err != nil {
		return nil, err
	}

	if totalRevenue != nil {
		summary.TotalRevenue = *totalRevenue
	} else {
		summary.TotalRevenue = 0
	}

	return &summary, nil
}

func (rr *ReportRepository) GetEventReport(eventID uint64) (*entity.EventReportResponse, error) {
	var report entity.EventReportResponse

	var event entity.Event
	if err := rr.DB.First(&event, eventID).Error; err != nil {
		return nil, err
	}

	report.EventName = event.Name
	report.AvailableTickets = event.AvailableTickets

	err := rr.DB.Table("tickets").Where("event_id = ? AND status = ?", eventID, "sold").Count(&report.TicketsSold).Error
	if err != nil {
		return nil, err
	}

	var totalRevenue *float64
	err = rr.DB.Table("tickets").Select("SUM(events.price)").
		Joins("JOIN events ON tickets.event_id = events.id").
		Where("tickets.event_id = ? AND tickets.status = ?", eventID, "sold").
		Scan(&totalRevenue).Error
	if err != nil {
		return nil, err
	}

	if totalRevenue != nil {
		report.TotalRevenue = *totalRevenue
	} else {
		report.TotalRevenue = 0
	}

	return &report, nil
}
