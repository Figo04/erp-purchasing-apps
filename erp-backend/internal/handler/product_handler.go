package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductHandler struct {
	service domain.ProductService
}

func NewProductHandler(service domain.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	// Parse query parameters
	filter := domain.ProductFilter{}

	if categoryID := c.Query("category_id"); categoryID != "" {
		id, err := uuid.Parse(categoryID)
		if err == nil {
			filter.CategoryID = &id
		}
	}

	// Filter by supplier
	if supplierID := c.Query("supplier_id"); supplierID != "" {
		id, err := uuid.Parse(supplierID)
		if err == nil {
			filter.SupplierID = &id
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		filter.IsActive = &isActive
	}

	products, err := h.service.GetAllProducts(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get products", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Products retrieved successfully", products)
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err.Error())
		return
	}

	product, err := h.service.GetProductByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Product not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product retrieved successfully", product)
}

// Get products by supplier
func (h *ProductHandler) GetProductsBySupplier(c *gin.Context) {
	supplierIDParam := c.Param("supplier_id")
	supplierID, err := uuid.Parse(supplierIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid supplier ID", err.Error())
		return
	}

	products, err := h.service.GetProductsBySupplier(supplierID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get products", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Products retrieved successfully", products)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req domain.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	product, err := h.service.CreateProduct(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create product", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product created successfully", product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err.Error())
		return
	}

	var req domain.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	product, err := h.service.UpdateProduct(id, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update product", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product updated successfully", product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID", err.Error())
		return
	}

	err = h.service.DeleteProduct(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete product", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product deleted successfully", nil)
}

// CheckProductNameExists - Check if product name already exists
func (h *ProductHandler) CheckProductNameExists(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Product name is required", nil)
		return
	}

	exists, existingProduct, err := h.service.CheckProductNameExists(name)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to check product name", err.Error())
		return
	}

	if exists {
		utils.SuccessResponse(c, http.StatusOK, "Product name already exists", gin.H{
			"exists":  true,
			"product": existingProduct,
		})
	} else {
		utils.SuccessResponse(c, http.StatusOK, "Product name is available", gin.H{
			"exists":  false,
			"product": nil,
		})
	}
}

// Request DTO for generate product code
type GenerateProductCodeRequest struct {
	CategoryID uuid.UUID `json:"category_id" binding:"required"`
	DivisionID uuid.UUID `json:"division_id" binding:"required"`
}

// GenerateProductCode - Generate product code suggestion (UPPERCASE)
func (h *ProductHandler) GenerateProductCode(c *gin.Context) {
	var req GenerateProductCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	// Generate code suggestion
	code, err := h.service.GenerateProductCodeSuggestion(req.CategoryID, req.DivisionID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to generate product code", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product code generated", gin.H{
		"product_code": code,
		"category_id":  req.CategoryID,
		"division_id":  req.DivisionID,
	})
}

// ValidateProductCode - Check if product code is available (UPPERCASE)
func (h *ProductHandler) ValidateProductCode(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Product code is required", nil)
		return
	}

	isAvailable, err := h.service.ValidateProductCode(code)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to validate code", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Validation result", gin.H{
		"available": isAvailable,
		"code":      code,
	})
}
