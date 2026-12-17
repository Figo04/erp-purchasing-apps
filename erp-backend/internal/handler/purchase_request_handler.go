package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PurchaseRequisitionHandler struct {
	service domain.PurchaseRequisitionService
}

func NewPurchaseRequisitionHandler(service domain.PurchaseRequisitionService) *PurchaseRequisitionHandler {
	return &PurchaseRequisitionHandler{service: service}
}

func (h *PurchaseRequisitionHandler) GetAllPRs(c *gin.Context) {
	// Parse query parameters
	filter := domain.PRFilter{}

	if divisionID := c.Query("division_id"); divisionID != "" {
		id, err := uuid.Parse(divisionID)
		if err == nil {
			filter.DivisionID = &id
		}
	}

	if requesterID := c.Query("requester_id"); requesterID != "" {
		id, err := uuid.Parse(requesterID)
		if err == nil {
			filter.RequesterID = &id
		}
	}

	if processingType := c.Query("processing_type"); processingType != "" {
		filter.ProcessingType = &processingType
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if yearStr := c.Query("year"); yearStr != "" {
		year, err := strconv.Atoi(yearStr)
		if err == nil {
			filter.Year = &year
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	prs, err := h.service.GetAllPRs(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get purchase requisitions", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisitions retrieved successfully", prs)
}

func (h *PurchaseRequisitionHandler) GetPRByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	pr, err := h.service.GetPRByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Purchase requisition not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisition retrieved successfully", pr)
}

func (h *PurchaseRequisitionHandler) CreatePR(c *gin.Context) {
	// Get requester ID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	requesterID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	var req domain.CreatePRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	pr, err := h.service.CreatePR(&req, requesterID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create purchase requisition", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Purchase requisition created successfully", pr)
}

func (h *PurchaseRequisitionHandler) UpdatePR(c *gin.Context) {
	// Get user ID from JWT context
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

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	var req domain.UpdatePRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	pr, err := h.service.UpdatePR(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update purchase requisition", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisition updated successfully", pr)
}

func (h *PurchaseRequisitionHandler) DeletePR(c *gin.Context) {
	// Get user ID from JWT context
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

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	err = h.service.DeletePR(id, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete purchase requisition", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisition deleted successfully", nil)
}

func (h *PurchaseRequisitionHandler) ApprovePR(c *gin.Context) {
	// Get approver ID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	approverID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	var req domain.ApprovePRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Notes is optional, allow empty body
		req = domain.ApprovePRRequest{}
	}

	pr, err := h.service.ApprovePR(id, approverID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to approve purchase requisition", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisition approved successfully", pr)
}

func (h *PurchaseRequisitionHandler) RejectPR(c *gin.Context) {
	// Get rejector ID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	rejectorID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	var req domain.RejectPRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	pr, err := h.service.RejectPR(id, rejectorID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to reject purchase requisition", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisition rejected", pr)
}

func (h *PurchaseRequisitionHandler) ClosePR(c *gin.Context) {
	// Get user ID from JWT context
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

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PR ID", err.Error())
		return
	}

	pr, err := h.service.ClosePR(id, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to close purchase requisition", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase requisition closed successfully", pr)
}