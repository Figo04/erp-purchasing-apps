package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CategoryHandler struct {
	service domain.CategoryService
}

func NewCategoryHandler(service domain.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

func (h *CategoryHandler) GetAllCategories(c *gin.Context) {
	filter := domain.CategoryFilter{}

	if parentID := c.Query("parent_id"); parentID != "" {
		id, err := uuid.Parse(parentID)
		if err == nil {
			filter.ParentID = &id
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		filter.IsActive = &isActive
	}

	categories, err := h.service.GetAllCategories(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get categories", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Categories retrieved successful", categories)
}

func (h *CategoryHandler) GetCategoryTree(c *gin.Context) {
	categories, err := h.service.GetCategoryTree()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get category tree", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category tree retrieved successfully", categories)
}

func (h *CategoryHandler) GetCategoryByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid category ID", err.Error())
		return
	}

	category, err := h.service.GetCategoryByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Category not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category retrieved successfully", category)
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req domain.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	category, err := h.service.CreateCategory(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create category", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Category created successfully", category)
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid category ID", err.Error())
		return
	}

	var req domain.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	category, err := h.service.UpdateCategory(id, &req)
	if err != nil {
		utils.ErrorResponse(c,http.StatusBadRequest, "Failed to update category", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category updated successfully", category)
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid category ID", err.Error())
		return
	}

	err = h.service.DeleteCategory(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete category", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category deleted successfully", nil)
}