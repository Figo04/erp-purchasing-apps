package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PurchaseOrderHandler struct {
	service domain.PurchaseOrderService
}

func NewPurchaseOrderHandler(service domain.PurchaseOrderService) *PurchaseOrderHandler {
	return &PurchaseOrderHandler{service: service}
}

func (h *PurchaseOrderHandler) GetAllPOs(c *gin.Context) {
	filter := domain.POFilter{}

	if supplierID := c.Query("supplier_id"); supplierID != "" {
		id, err := uuid.Parse(supplierID)
		if err == nil {
			filter.SupplierID = &id
		}
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if shipmentStatus := c.Query("shipment_status"); shipmentStatus != "" {
		filter.ShipmentStatus = &shipmentStatus
	}

	if createdBy := c.Query("created_by"); createdBy != "" {
		id, err := uuid.Parse(createdBy)
		if err == nil {
			filter.CreatedBy = &id
		}
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if fromDate := c.Query("from_date"); fromDate != "" {
		t, err := time.Parse("2006-01-02", fromDate)
		if err == nil {
			filter.FromDate = &t
		}
	}

	if toDate := c.Query("to_date"); toDate != "" {
		t, err := time.Parse("2006-01-02", toDate)
		if err == nil {
			filter.ToDate = &t
		}
	}

	pos, err := h.service.GetAllPOs(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get purchase orders", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase orders retrieved successfully", pos)
}

func (h *PurchaseOrderHandler) GetPOByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	po, err := h.service.GetPOByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Purchase order not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase order retrieved successfully", po)
}

func (h *PurchaseOrderHandler) CreatePO(c *gin.Context) {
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

	var req domain.CreatePORequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	po, err := h.service.CreatePO(&req, createdBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create purchase order", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Purchase order created successfully", po)
}

func (h *PurchaseOrderHandler) UpdatePO(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	var req domain.UpdatePORequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	po, err := h.service.UpdatePO(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update purchase order", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase order updated successfully", po)
}

func (h *PurchaseOrderHandler) DeletePO(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	err = h.service.DeletePO(id, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete purchase order", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase order deleted successfully", nil)
}

func (h *PurchaseOrderHandler) ApprovePO(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	var req domain.ApprovePORequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = domain.ApprovePORequest{}
	}

	po, err := h.service.ApprovePO(id, approverID, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to approve purchase order", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase order approved successfully", po)
}

func (h *PurchaseOrderHandler) CancelPO(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	var req domain.RejectPORequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	po, err := h.service.CancelPO(id, uid, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to cancel purchase order", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase order cancelled", po)
}

func (h *PurchaseOrderHandler) GetPRGroupingsBySupplier(c *gin.Context) {
	groups, err := h.service.GetPRGroupingsBySupplier()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get PR groupings by supplier", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "PR groupings retrieved successfully", groups)
}


func (h *PurchaseOrderHandler) GetPOsBySupplier(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	userRole, _ := c.Get("user_role")
	if userRole != "supplier" {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "Only suppliers can access this endpoint")
		return
	}

	supplierID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	filter := domain.POFilter{
		SupplierID: &supplierID,
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	pos, err := h.service.GetAllPOs(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get purchase orders", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Purchase orders retrieved successfully", pos)
}