package service

import (
	"ditiketin-be/entity"
	"ditiketin-be/repository"
	"fmt"
)

type ReportService struct {
	ReportRepository *repository.ReportRepository
	EventRepository  *repository.EventRepository
}

func NewReportService(reportRepository *repository.ReportRepository, eventRepository *repository.EventRepository) *ReportService {
	return &ReportService{ReportRepository: reportRepository, EventRepository: eventRepository}
}

func (rs *ReportService) GetSummaryReport() (*entity.SummaryReportResponse, error) {
	return rs.ReportRepository.GetSummaryReport()
}

func (rs *ReportService) GetEventReport(eventID uint64) (*entity.EventReportResponse, error) {
	_, err := rs.EventRepository.GetEventByID(eventID)
	if err != nil {
		return nil, fmt.Errorf("event dengan ID %d tidak ditemukan", eventID)
	}
	return rs.ReportRepository.GetEventReport(eventID)
}
