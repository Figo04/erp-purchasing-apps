package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AssetTransactionHandler struct {
	service domain.AssetTransactionService
}

func NewAssetTransactionHandler(service domain.AssetTransactionService) *AssetTransactionHandler {
	return &AssetTransactionHandler{service: service}
}

// ============================================
// TRANSACTION IN (Barang Masuk dari External)
// ============================================

func (h *AssetTransactionHandler) CreateTransactionIn(c *gin.Context) {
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

	var req domain.CreateAssetTransactionInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	assets, err := h.service.CreateTransactionIn(&req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create transaction IN", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Asset transaction IN created successfully", gin.H{
		"assets": assets,
		"count":  len(assets),
	})
}

// ============================================
// TRANSACTION OUT (Barang Keluar)
// ============================================

func (h *AssetTransactionHandler) CreateTransactionOut(c *gin.Context) {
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

	var req domain.CreateAssetTransactionOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	asset, err := h.service.CreateTransactionOut(&req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create transaction", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset transaction OUT created successfully", asset)
}

// ============================================
// TRANSACTION DISPOSED
// ============================================

func (h *AssetTransactionHandler) CreateTransactionDisposed(c *gin.Context) {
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

	var req domain.CreateAssetTransactionDisposedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	asset, err := h.service.CreateTransactionDisposed(&req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to dispose asset", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset disposed successfully", asset)
}

// ============================================
// GET TRANSACTION HISTORY
// ============================================

func (h *AssetTransactionHandler) GetTransactionHistory(c *gin.Context) {
	assetIDParam := c.Param("asset_id")
	assetID, err := uuid.Parse(assetIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err.Error())
		return
	}

	transactions, err := h.service.GetTransactionHistory(assetID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get transaction history", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Transaction history retrieved successfully", transactions)
}

// ============================================
// GET ALL TRANSACTIONS (WITH FILTERS)
// ============================================

func (h *AssetTransactionHandler) GetAllTransactions(c *gin.Context) {
	filter := domain.AssetTransactionFilter{}

	if assetID := c.Query("asset_id"); assetID != "" {
		id, err := uuid.Parse(assetID)
		if err == nil {
			filter.AssetID = &id
		}
	}

	if transactionType := c.Query("transaction_type"); transactionType != "" {
		filter.TransactionType = &transactionType
	}

	if transactionSubtype := c.Query("transaction_subtype"); transactionSubtype != "" {
		filter.TransactionSubtype = &transactionSubtype
	}

	if performedBy := c.Query("performed_by"); performedBy != "" {
		id, err := uuid.Parse(performedBy)
		if err == nil {
			filter.PerformedBy = &id
		}
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		t, err := time.Parse(time.RFC3339, fromDate)
		if err == nil {
			filter.FromDate = &t
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		t, err := time.Parse(time.RFC3339, toDate)
		if err == nil {
			filter.ToDate = &t
		}
	}

	transactions, err := h.service.GetAllTransactions(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get transactions", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Transactions retrieved successfully", transactions)
}
