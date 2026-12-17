// internal/handler/inventory_handler.go
package handler

import (
    "erp-backend/internal/domain"
    "erp-backend/pkg/utils"
    "net/http"


    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

// Inventory Handler
type InventoryHandler struct {
    service domain.InventoryService
}

func NewInventoryHandler(service domain.InventoryService) *InventoryHandler {
    return &InventoryHandler{service: service}
}

func (h *InventoryHandler) GetAllInventory(c *gin.Context) {
    filter := domain.InventoryFilter{}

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

    if status := c.Query("status"); status != "" {
        filter.Status = &status
    }

    if location := c.Query("location"); location != "" {
        filter.Location = &location
    }

    if search := c.Query("search"); search != "" {
        filter.Search = &search
    }

    inventories, err := h.service.GetAllInventory(filter)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get inventory", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Inventory retrieved successfully", inventories)
}

func (h *InventoryHandler) GetInventoryByID(c *gin.Context) {
    idParam := c.Param("id")
    id, err := uuid.Parse(idParam)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err.Error())
        return
    }

    inventory, err := h.service.GetInventoryByID(id)
    if err != nil {
        utils.NotFoundResponse(c, "Inventory not found")
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Inventory retrieved successfully", inventory)
}

func (h *InventoryHandler) CreateInventory(c *gin.Context) {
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

    var req domain.CreateInventoryRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ValidationErrorResponse(c, err.Error())
        return
    }

    inventory, err := h.service.CreateInventory(&req, createdBy)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create inventory", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusCreated, "Inventory created successfully", inventory)
}

func (h *InventoryHandler) UpdateInventory(c *gin.Context) {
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
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err.Error())
        return
    }

    var req domain.UpdateInventoryRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ValidationErrorResponse(c, err.Error())
        return
    }

    inventory, err := h.service.UpdateInventory(id, &req, uid)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update inventory", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Inventory updated successfully", inventory)
}

func (h *InventoryHandler) AdjustInventory(c *gin.Context) {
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
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err.Error())
        return
    }

    var req domain.AdjustInventoryRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ValidationErrorResponse(c, err.Error())
        return
    }

    inventory, err := h.service.AdjustInventory(id, &req, uid)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Failed to adjust inventory", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Inventory adjusted successfully", inventory)
}

func (h *InventoryHandler) DeleteInventory(c *gin.Context) {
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
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err.Error())
        return
    }

    err = h.service.DeleteInventory(id, uid)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete inventory", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Inventory deleted successfully", nil)
}

func (h *InventoryHandler) GetTransactionHistory(c *gin.Context) {
    idParam := c.Param("id")
    id, err := uuid.Parse(idParam)
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid inventory ID", err.Error())
        return
    }

    transactions, err := h.service.GetTransactionHistory(id)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get transaction history", err.Error())
        return
    }

    utils.SuccessResponse(c, http.StatusOK, "Transaction history retrieved successfully", transactions)
}

