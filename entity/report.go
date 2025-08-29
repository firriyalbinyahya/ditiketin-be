package entity

type SummaryReportResponse struct {
	TotalTicketsSold int64   `json:"total_tickets_sold"`
	TotalRevenue     float64 `json:"total_revenue"`
}

type EventReportResponse struct {
	EventName        string  `json:"event_name"`
	TicketsSold      int64   `json:"tickets_sold"`
	AvailableTickets int     `json:"available_tickets"`
	TotalRevenue     float64 `json:"total_revenue"`
}
