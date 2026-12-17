package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TrackingHandler struct {
	service domain.TrackingService
}

func NewTrackingHandler(service domain.TrackingService) *TrackingHandler {
	return &TrackingHandler{service: service}
}

// ============================================
// DOCUMENT TRACKING HANDLERS
// ============================================

func (h *TrackingHandler) GetAllDocumentTracking(c *gin.Context) {
	filter := domain.DocumentTrackingFilter{}

	if prID := c.Query("pr_id"); prID != "" {
		id, err := uuid.Parse(prID)
		if err == nil {
			filter.PRID = &id
		}
	}

	if poID := c.Query("po_id"); poID != "" {
		id, err := uuid.Parse(poID)
		if err == nil {
			filter.POID = &id
		}
	}

	if shipmentID := c.Query("shipment_id"); shipmentID != "" {
		id, err := uuid.Parse(shipmentID)
		if err == nil {
			filter.ShipmentID = &id
		}
	}

	if lpbID := c.Query("lpb_id"); lpbID != "" {
		id, err := uuid.Parse(lpbID)
		if err == nil {
			filter.LPBID = &id
		}
	}

	if docType := c.Query("document_type"); docType != "" {
		filter.DocumentType = &docType
	}

	if status := c.Query("current_status"); status != "" {
		filter.CurrentStatus = &status
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		t, err := time.Parse("2006-01-02", fromDate)
		if err == nil {
			filter.FromDate = &t
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		t, err := time.Parse("2006-01-02", toDate)
		if err == nil {
			filter.ToDate = &t
		}
	}

	trackings, err := h.service.GetAllDocumentTracking(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get document tracking", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Document tracking retrieved successfully", trackings)
}

func (h *TrackingHandler) GetDocumentTrackingByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tracking ID", err.Error())
		return
	}

	tracking, err := h.service.GetDocumentTrackingByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Document tracking not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Document tracking retrieved successfully", tracking)
}

func (h *TrackingHandler) GetTrackingTimeline(c *gin.Context) {
	prIDParam := c.Param("pr_id")
	prID, err := uuid.Parse(prIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	timeline, err := h.service.GetTrackingTimeline(prID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get tracking timeline", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Tracking timeline retrieved successfully", timeline)
}

func (h *TrackingHandler) TrackDocumentChange(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	changedBy, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	var req domain.CreateDocumentTrackingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	tracking, err := h.service.TrackDocumentChange(&req, changedBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to track document change", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Document change tracked successfully", tracking)
}

// ============================================
// ACTIVITY LOG HANDLERS
// ============================================

func (h *TrackingHandler) GetAllActivityLogs(c *gin.Context) {
	filter := domain.ActivityLogFilter{}

	if userID := c.Query("user_id"); userID != "" {
		id, err := uuid.Parse(userID)
		if err == nil {
			filter.UserID = &id
		}
	}

	if action := c.Query("action"); action != "" {
		filter.Action = &action
	}

	if entityType := c.Query("entity_type"); entityType != "" {
		filter.EntityType = &entityType
	}

	if entityID := c.Query("entity_id"); entityID != "" {
		id, err := uuid.Parse(entityID)
		if err == nil {
			filter.EntityID = &id
		}
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		t, err := time.Parse("2006-01-02", fromDate)
		if err == nil {
			filter.FromDate = &t
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		t, err := time.Parse("2006-01-02", toDate)
		if err == nil {
			filter.ToDate = &t
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	logs, err := h.service.GetAllActivityLogs(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get activity logs", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Activity logs retrieved successfully", logs)
}

func (h *TrackingHandler) GetUserActivityHistory(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err.Error())
		return
	}

	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 100
	}

	logs, err := h.service.GetUserActivityHistory(userID, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user activity history", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User activity history retrieved successfully", logs)
}

func (h *TrackingHandler) LogActivity(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	uid, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	var req domain.CreateActivityLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	err := h.service.LogActivity(&req, uid, ipAddress, userAgent)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to log activity", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Activity logged successfully", nil)
}

// ============================================
// ITEM TRACKING HANDLERS
// ============================================

func (h *TrackingHandler) GetAllItemTracking(c *gin.Context) {
	filter := domain.ItemTrackingFilter{}

	if productID := c.Query("product_id"); productID != "" {
		id, err := uuid.Parse(productID)
		if err == nil {
			filter.ProductID = &id
		}
	}

	if categoryID := c.Query("category_id"); categoryID != "" {
		id, err := uuid.Parse(categoryID)
		if err == nil {
			filter.CategoryID = &id
		}
	}

	if stage := c.Query("current_stage"); stage != "" {
		filter.CurrentStage = &stage
	}

	if isCompleteStr := c.Query("is_complete"); isCompleteStr != "" {
		isComplete := isCompleteStr == "true"
		filter.IsComplete = &isComplete
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	trackings, err := h.service.GetAllItemTracking(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get item tracking", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item tracking retrieved successfully", trackings)
}

func (h *TrackingHandler) GetItemTrackingByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tracking ID", err.Error())
		return
	}

	tracking, err := h.service.GetItemTrackingByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Item tracking not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item tracking retrieved successfully", tracking)
}

func (h *TrackingHandler) GetItemTrackingByProduct(c *gin.Context) {
	productIDParam := c.Param("product_id")
	productID, err := uuid.Parse(productIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err.Error())
		return
	}

	trackings, err := h.service.GetItemTrackingByProduct(productID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get item tracking", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item tracking retrieved successfully", trackings)
}

func (h *TrackingHandler) CreateItemTracking(c *gin.Context) {
	var req domain.CreateItemTrackingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	tracking, err := h.service.CreateItemTracking(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create item tracking", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Item tracking created successfully", tracking)
}

func (h *TrackingHandler) UpdateItemTracking(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid tracking ID", err.Error())
		return
	}

	var req domain.UpdateItemTrackingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	tracking, err := h.service.UpdateItemTracking(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update item tracking", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item tracking updated successfully", tracking)
}

// ============================================
// PURCHASE FLOW SUMMARY HANDLERS
// ============================================

func (h *TrackingHandler) GetPurchaseFlowSummary(c *gin.Context) {
	filter := domain.PurchaseFlowFilter{}

	if divisionID := c.Query("division_id"); divisionID != "" {
		id, err := uuid.Parse(divisionID)
		if err == nil {
			filter.DivisionID = &id
		}
	}

	if processingType := c.Query("processing_type"); processingType != "" {
		filter.ProcessingType = &processingType
	}

	if overallStatus := c.Query("overall_status"); overallStatus != "" {
		filter.OverallStatus = &overallStatus
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		t, err := time.Parse("2006-01-02", fromDate)
		if err == nil {
			filter.FromDate = &t
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		t, err := time.Parse("2006-01-02", toDate)
		if err == nil {
			filter.ToDate = &t
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	summaries, err := h.service.GetPurchaseFlowSummary(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get purchase flow summary", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase flow summary retrieved successfully", summaries)
}

func (h *TrackingHandler) GetFlowDetailsByPR(c *gin.Context) {
	prIDParam := c.Param("pr_id")
	prID, err := uuid.Parse(prIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	summary, err := h.service.GetFlowDetailsByPR(prID)
	if err != nil {
		utils.NotFoundResponse(c, "Purchase flow not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase flow details retrieved successfully", summary)
}