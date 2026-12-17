package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DashboardHandler struct {
	trackingService domain.TrackingService
	trackingHelper  *utils.TrackingHelper
}

func NewDashboardHandler(trackingService domain.TrackingService) *DashboardHandler {
	return &DashboardHandler{
		trackingService: trackingService,
		trackingHelper:  utils.NewTrackingHelper(trackingService),
	}
}

// ============================================
// DASHBOARD STATISTICS
// ============================================

func (h *DashboardHandler) GetDashboardStats(c *gin.Context) {
	var divisionID *uuid.UUID
	if divID := c.Query("division_id"); divID != "" {
		id, err := uuid.Parse(divID)
		if err == nil {
			divisionID = &id
		}
	}

	fromDate := c.Query("from_date")
	toDate := c.Query("to_date")

	var fromDatePtr, toDatePtr *string
	if fromDate != "" {
		fromDatePtr = &fromDate
	}
	if toDate != "" {
		toDatePtr = &toDate
	}

	stats, err := h.trackingHelper.GetDashboardStats(divisionID, fromDatePtr, toDatePtr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get dashboard stats", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Dashboard statistics retrieved successfully", stats)
}

// ============================================
// TRACKING OVERVIEW
// ============================================

func (h *DashboardHandler) GetTrackingOverview(c *gin.Context) {
	// Get purchase flow summary
	flowFilter := domain.PurchaseFlowFilter{}

	if divisionID := c.Query("division_id"); divisionID != "" {
		id, err := uuid.Parse(divisionID)
		if err == nil {
			flowFilter.DivisionID = &id
		}
	}

	summary, err := h.trackingService.GetPurchaseFlowSummary(flowFilter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get tracking overview", err.Error())
		return
	}

	// Calculate statistics
	overview := map[string]interface{}{
		"total_requests": len(summary),
		"by_status": map[string]int{
			"pending":   0,
			"approved":  0,
			"ordered":   0,
			"shipped":   0,
			"receiving": 0,
			"completed": 0,
		},
		"by_division":        make(map[string]int),
		"by_processing_type": make(map[string]int),
		"recent_flows":       []domain.PurchaseFlowSummary{},
	}

	statusMap := overview["by_status"].(map[string]int)
	divisionMap := overview["by_division"].(map[string]int)
	processingMap := overview["by_processing_type"].(map[string]int)

	for _, flow := range summary {
		statusMap[flow.OverallStatus]++
		divisionMap[flow.DivisionName]++
		processingMap[flow.ProcessingType]++
	}

	// Get recent 10 flows
	if len(summary) > 10 {
		overview["recent_flows"] = summary[:10]
	} else {
		overview["recent_flows"] = summary
	}

	utils.SuccessResponse(c, http.StatusOK, "Tracking overview retrieved successfully", overview)
}

// ============================================
// ACTIVITY SUMMARY
// ============================================

func (h *DashboardHandler) GetActivitySummary(c *gin.Context) {
	filter := domain.ActivityLogFilter{}

	if userID := c.Query("user_id"); userID != "" {
		id, err := uuid.Parse(userID)
		if err == nil {
			filter.UserID = &id
		}
	}

	activities, err := h.trackingService.GetAllActivityLogs(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get activity summary", err.Error())
		return
	}

	// Group activities by action
	summary := map[string]interface{}{
		"total_activities":  len(activities),
		"by_action":         make(map[string]int),
		"by_entity_type":    make(map[string]int),
		"by_user":           make(map[string]int),
		"recent_activities": []domain.ActivityLog{},
	}

	actionMap := summary["by_action"].(map[string]int)
	entityMap := summary["by_entity_type"].(map[string]int)
	userMap := summary["by_user"].(map[string]int)

	for _, activity := range activities {
		actionMap[activity.Action]++
		entityMap[activity.EntityType]++
		userMap[activity.UserEmail]++
	}

	// Get recent 20 activities
	if len(activities) > 20 {
		summary["recent_activities"] = activities[:20]
	} else {
		summary["recent_activities"] = activities
	}

	utils.SuccessResponse(c, http.StatusOK, "Activity summary retrieved successfully", summary)
}

// ============================================
// ITEM TRACKING SUMMARY
// ============================================

func (h *DashboardHandler) GetItemTrackingSummary(c *gin.Context) {
	filter := domain.ItemTrackingFilter{}

	if categoryID := c.Query("category_id"); categoryID != "" {
		id, err := uuid.Parse(categoryID)
		if err == nil {
			filter.CategoryID = &id
		}
	}

	if stage := c.Query("current_stage"); stage != "" {
		filter.CurrentStage = &stage
	}

	trackings, err := h.trackingService.GetAllItemTracking(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get item tracking summary", err.Error())
		return
	}

	// Calculate summary
	summary := map[string]interface{}{
		"total_items": len(trackings),
		"by_stage": map[string]int{
			"requested": 0,
			"ordered":   0,
			"shipped":   0,
			"received":  0,
			"in_stock":  0,
		},
		"by_category":     make(map[string]int),
		"completed_items": 0,
		"pending_items":   0,
	}

	stageMap := summary["by_stage"].(map[string]int)
	categoryMap := summary["by_category"].(map[string]int)

	for _, tracking := range trackings {
		stageMap[tracking.CurrentStage]++
		categoryMap[tracking.CategoryName]++

		if tracking.IsComplete {
			summary["completed_items"] = summary["completed_items"].(int) + 1
		} else {
			summary["pending_items"] = summary["pending_items"].(int) + 1
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Item tracking summary retrieved successfully", summary)
}

// ============================================
// PERFORMANCE METRICS
// ============================================

func (h *DashboardHandler) GetPerformanceMetrics(c *gin.Context) {
	flowFilter := domain.PurchaseFlowFilter{}

	summary, err := h.trackingService.GetPurchaseFlowSummary(flowFilter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get performance metrics", err.Error())
		return
	}

	// Calculate average processing time
	var totalDays float64
	var count int
	var fastestDays float64 = 999999
	var slowestDays float64 = 0

	for _, flow := range summary {
		if flow.DaysSincePR != nil {
			days := *flow.DaysSincePR
			totalDays += days
			count++

			if days < fastestDays {
				fastestDays = days
			}
			if days > slowestDays {
				slowestDays = days
			}
		}
	}

	avgDays := float64(0)
	if count > 0 {
		avgDays = totalDays / float64(count)
	}

	metrics := map[string]interface{}{
		"average_processing_days": avgDays,
		"fastest_processing_days": fastestDays,
		"slowest_processing_days": slowestDays,
		"total_processed":         count,
		"processing_by_status":    map[string]float64{},
	}

	// Calculate average by status
	statusDays := make(map[string][]float64)
	for _, flow := range summary {
		if flow.DaysSincePR != nil {
			statusDays[flow.OverallStatus] = append(statusDays[flow.OverallStatus], *flow.DaysSincePR)
		}
	}

	processingMap := metrics["processing_by_status"].(map[string]float64)
	for status, days := range statusDays {
		if len(days) > 0 {
			sum := float64(0)
			for _, d := range days {
				sum += d
			}
			processingMap[status] = sum / float64(len(days))
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Performance metrics retrieved successfully", metrics)
}

// ============================================
// TRENDS ANALYSIS
// ============================================

func (h *DashboardHandler) GetTrends(c *gin.Context) {
	flowFilter := domain.PurchaseFlowFilter{}

	summary, err := h.trackingService.GetPurchaseFlowSummary(flowFilter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get trends", err.Error())
		return
	}

	// Group by month
	monthlyData := make(map[string]map[string]int)

	for _, flow := range summary {
		monthKey := flow.PRCreatedAt.Format("2006-01")

		if monthlyData[monthKey] == nil {
			monthlyData[monthKey] = map[string]int{
				"total":     0,
				"completed": 0,
				"pending":   0,
			}
		}

		monthlyData[monthKey]["total"]++

		if flow.OverallStatus == "completed" {
			monthlyData[monthKey]["completed"]++
		} else {
			monthlyData[monthKey]["pending"]++
		}
	}

	trends := map[string]interface{}{
		"monthly_data": monthlyData,
		"total_months": len(monthlyData),
	}

	utils.SuccessResponse(c, http.StatusOK, "Trends retrieved successfully", trends)
}
