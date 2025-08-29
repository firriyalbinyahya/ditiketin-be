package controller

import (
	"ditiketin-be/service"
	"ditiketin-be/utils/response"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ReportController struct {
	ReportService *service.ReportService
}

func NewReportController(reportService *service.ReportService) *ReportController {
	return &ReportController{ReportService: reportService}
}

func (rc *ReportController) GetSummaryReport(c *gin.Context) {
	report, err := rc.ReportService.GetSummaryReport()
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Success to get summary report", report, nil)
}

func (rc *ReportController) GetEventReport(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := strconv.ParseUint(eventIDStr, 10, 64)
	if err != nil {
		response.BuildErrorResponse(c, errors.New("event id not valid"))
		return
	}

	report, err := rc.ReportService.GetEventReport(eventID)
	if err != nil {
		response.BuildErrorResponse(c, err)
		return
	}

	response.BuildSuccessResponse(c, http.StatusOK, "Success to get event report", report, nil)
}
