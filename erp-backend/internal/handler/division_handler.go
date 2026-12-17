package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DivisionHandler struct {
	service domain.DivisionService
}

func NewDivisionHandler(service domain.DivisionService) *DivisionHandler {
	return &DivisionHandler{service: service}
}

func (h *DivisionHandler) GetAllDivisions(c *gin.Context) {
	filter := domain.DivisionFilter{}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		filter.IsActive = &isActive
	}

	divisions, err := h.service.GetAllDivisions(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Faile to get divisions", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Divisions retrieved successfully", divisions)
}

func (h *DivisionHandler) GetDivisionByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid division ID", err.Error())
		return
	}

	division, err := h.service.GetDivisionByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Division not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Division retrieved successfully", division)
}

func (h *DivisionHandler) CreateDivision(c *gin.Context) {
	var req domain.CreateDivisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	division, err := h.service.CreateDivision(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create division", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Division created successfully", division)
}

func (h *DivisionHandler) UpdateDivision(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid division ID", err.Error())
		return
	}

	var req domain.UpdateDivisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	division, err := h.service.UpdateDivision(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update division", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Division updated successfully", division)
}

func (h *DivisionHandler) DeleteDivision(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid division ID", err.Error())
		return
	}

	err = h.service.DeleteDivision(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete division", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Division deleted successfully", nil)
}
