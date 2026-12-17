package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AssetHandler struct {
	service domain.AssetService
}

func NewAssetHandler(service domain.AssetService) *AssetHandler {
	return &AssetHandler{service: service}
}

// ============================================
// GET ALL ASSETS
// ============================================

func (h *AssetHandler) GetAllAssets(c *gin.Context) {
	filter := domain.AssetFilter{}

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

	if ownership := c.Query("ownership"); ownership != "" {
		filter.Ownership = &ownership
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if assetType := c.Query("asset_type"); assetType != "" {
		filter.AssetType = &assetType
	}

	if sourceType := c.Query("source_type"); sourceType != "" {
		filter.SourceType = &sourceType
	}

	if divisionID := c.Query("division_id"); divisionID != "" {
		id, err := uuid.Parse(divisionID)
		if err == nil {
			filter.DivisionID = &id
		}
	}

	if assignedTo := c.Query("assigned_to"); assignedTo != "" {
		id, err := uuid.Parse(assignedTo)
		if err == nil {
			filter.AssignedTo = &id
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if beacukaiNo := c.Query("beacukai_no"); beacukaiNo != "" {
		filter.BeacukaiNo = &beacukaiNo
	}

	if beacukaiAju := c.Query("beacukai_no_aju"); beacukaiAju != "" {
		filter.BeacukaiNoAju = &beacukaiAju
	}

	assets, err := h.service.GetAllAssets(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get assets", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Assets retrieved successfully", assets)
}

// ============================================
// GET ASSET BY ID
// ============================================

func (h *AssetHandler) GetAssetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err.Error())
		return
	}

	asset, err := h.service.GetAssetByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Asset not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset retrieved successfully", asset)
}

// ============================================
// CREATE ASSET MANUAL (Milik Customer)
// ============================================

func (h *AssetHandler) CreateAssetManual(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	createdBy, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	var req domain.CreateAssetManualRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	asset, err := h.service.CreateAssetManual(&req, createdBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create asset", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Asset created successfully", asset)
}

// ============================================
// UPDATE ASSET
// ============================================

func (h *AssetHandler) UpdateAsset(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err.Error())
		return
	}

	var req domain.UpdateAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	asset, err := h.service.UpdateAsset(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update asset", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset updated successfully", asset)
}

// ============================================
// ASSIGN ASSET
// ============================================

func (h *AssetHandler) AssignAsset(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err.Error())
		return
	}

	var req domain.AssignAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	asset, err := h.service.AssignAsset(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to assign asset", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset assigned successfully", asset)
}

// ============================================
// DELETE ASSET
// ============================================

func (h *AssetHandler) DeleteAsset(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err.Error())
		return
	}

	err = h.service.DeleteAsset(id, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete asset", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset deleted successfully", nil)
}

// ============================================
// GET TRANSACTION HISTORY
// ============================================

func (h *AssetHandler) GetAssetTransactionHistory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err.Error())
		return
	}

	transactions, err := h.service.GetTransactionHistory(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get transaction history", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Transaction history retrieved successfully", transactions)
}