package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductAssessmentHandler struct {
	service domain.ProductAssessmentService
}

func NewProductAssessmentHandler(service domain.ProductAssessmentService) *ProductAssessmentHandler {
	return &ProductAssessmentHandler{service: service}
}

func (h *ProductAssessmentHandler) GetAllProductAssessments(c *gin.Context) {
	// Parse query parameters
	filter := domain.ProductAssessmentFilter{}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if categoryID := c.Query("category_id"); categoryID != "" {
		id, err := uuid.Parse(categoryID)
		if err == nil {
			filter.CategoryID = &id
		}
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

	assessments, err := h.service.GetAllProductAssessments(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get product assessments", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessments retrieved successfully", assessments)
}

func (h *ProductAssessmentHandler) GetProductAssessmentByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	assessment, err := h.service.GetProductAssessmentByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Product assessment not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessment retrieved successfully", assessment)
}

func (h *ProductAssessmentHandler) CreateProductAssessment(c *gin.Context) {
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

	var req domain.CreateProductAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.CreateProductAssessment(&req, requesterID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create product assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product assessment created successfully", assessment)
}

func (h *ProductAssessmentHandler) UpdateProductAssessment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	var req domain.UpdateProductAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.UpdateProductAssessment(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update product assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessment updated successfully", assessment)
}

func (h *ProductAssessmentHandler) DeleteProductAssessment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid assessment ID", err.Error())
		return
	}

	err = h.service.DeleteProductAssessment(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete product assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessment deleted successfully", nil)
}

func (h *ProductAssessmentHandler) VerifyProductAssessment(c *gin.Context) {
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

	var req domain.VerifyProductAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, err := h.service.VerifyProductAssessment(id, verifierID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to verify product assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessment verified successfully", assessment)
}

func (h *ProductAssessmentHandler) ApproveProductAssessment(c *gin.Context) {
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

	var req domain.ApproveProductAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assessment, product, err := h.service.ApproveProductAssessment(id, approverID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to approve product assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessment approved and product created successfully", gin.H{
		"assessment": assessment,
		"product":    product,
	})
}

func (h *ProductAssessmentHandler) RejectProductAssessment(c *gin.Context) {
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

	assessment, err := h.service.RejectProductAssessment(id, rejectorID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to reject product assessment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product assessment rejected", assessment)
}