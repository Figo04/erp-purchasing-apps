package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SupplierHandler struct {
	service domain.SupplierService
}

func NewSupplierHandler(service domain.SupplierService) *SupplierHandler {
	return &SupplierHandler{service: service}
}

func (h *SupplierHandler) GetAllSuppliers(c *gin.Context) {
	// Parse query parameters
	filter := domain.SupplierFilter{}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		filter.IsActive = &isActive
	}

	if canLoginStr := c.Query("can_login"); canLoginStr != "" {
		canLogin := canLoginStr == "true"
		filter.CanLogin = &canLogin
	}

	suppliers, err := h.service.GetAllSuppliers(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get suppliers", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Suppliers retrieved successfully", suppliers)
}

func (h *SupplierHandler) GetSupplierByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid supplier ID", err.Error())
		return
	}

	supplier, err := h.service.GetSupplierByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Supplier not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier retrieved successfully", supplier)
}

func (h *SupplierHandler) CreateSupplier(c *gin.Context) {
	var req domain.CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	supplier, err := h.service.CreateSupplier(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create supplier", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Supplier created successfully", supplier)
}

func (h *SupplierHandler) UpdateSupplier(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid supplier ID", err.Error())
		return
	}

	var req domain.UpdateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	supplier, err := h.service.UpdateSupplier(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update supplier", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier updated successfully", supplier)
}

// @Router /api/v1/suppliers/{id} [delete]
func (h *SupplierHandler) DeleteSupplier(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid supplier ID", err.Error())
		return
	}

	err = h.service.DeleteSupplier(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete supplier", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Supplier deleted successfully", nil)
}
