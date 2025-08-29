package routes

import (
	"ditiketin-be/controller"
	"ditiketin-be/middleware"
	"ditiketin-be/repository"
	"ditiketin-be/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupReportRoutes(router *gin.RouterGroup, db *gorm.DB) {
	reportRepository := repository.NewReportRepository(db)
	eventRepository := repository.NewEventRepository(db)
	reportService := service.NewReportService(reportRepository, eventRepository)
	reportController := controller.NewReportController(reportService)

	report := router.Group("/report")
	{
		report.GET("/summary", middleware.AdminOnly(), reportController.GetSummaryReport)
		report.GET("/event/:id", middleware.AdminOnly(), reportController.GetEventReport)
	}
}
