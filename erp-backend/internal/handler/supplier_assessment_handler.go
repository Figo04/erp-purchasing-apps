package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SupplierAssessmentHandler struct {
	service domain.SupplierAssessmentService
}

func NewSupplierAssessmentHandler(service domain.SupplierAssessmentService) *SupplierAssessmentHandler {
	return &SupplierAssessmentHandler{service: service}
}

func (h *SupplierAssessmentHandler) GetAllSupplierAssessments(c *gin.Context) {
	// Parse query parameters
	filter := domain.SupplierAssessmentFilter{}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if requesterID := c.Query("requester_id"); requesterID != "" {
		id, err := uuid.Parse(requesterID)
		if err == nil {
			filter.RequesterID = &id
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	assessments, err := h.service.GetAllSupplierAssessments(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get supplier assessments", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessments retrieved successfully", assessments)
}

func (h *SupplierAssessmentHandler) GetSupplierAssessmentByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	assessment, err := h.service.GetSupplierAssessmentByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Supplier assessment not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessment retrieved successfully", assessment)
}

func (h *SupplierAssessmentHandler) CreateSupplierAssessment(c *gin.Context) {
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

	var req domain.CreateSupplierAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.CreateSupplierAssessment(&req, requesterID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create supplier assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Supplier assessment created successfully", assessment)
}

func (h *SupplierAssessmentHandler) UpdateSupplierAssessment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	var req domain.UpdateSupplierAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.UpdateSupplierAssessment(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update supplier assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessment updated successfully", assessment)
}

func (h *SupplierAssessmentHandler) DeleteSupplierAssessment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	err = h.service.DeleteSupplierAssessment(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete supplier assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessment deleted successfully", nil)
}

func (h *SupplierAssessmentHandler) VerifySupplierAssessment(c *gin.Context) {
	// Get verifier ID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	verifierID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	var req domain.VerifySupplierAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.VerifySupplierAssessment(id, verifierID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to verify supplier assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessment verified successfully", assessment)
}

func (h *SupplierAssessmentHandler) ApproveSupplierAssessment(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	var req domain.ApproveSupplierAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, supplier, err := h.service.ApproveSupplierAssessment(id, approverID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to approve supplier assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessment approved and supplier created successfully", gin.H{
		"assessment": assessment,
		"supplier":   supplier,
	})
}

func (h *SupplierAssessmentHandler) RejectSupplierAssessment(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	var req domain.RejectAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.RejectSupplierAssessment(id, rejectorID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to reject supplier assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier assessment rejected", assessment)
}