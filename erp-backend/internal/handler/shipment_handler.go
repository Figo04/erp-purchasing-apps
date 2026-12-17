package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ShipmentHandler struct {
	service domain.ShipmentService
}

func NewShipmentHandler(service domain.ShipmentService) *ShipmentHandler {
	return &ShipmentHandler{service: service}
}

func (h *ShipmentHandler) GetAllShipments(c *gin.Context) {
	filter := domain.ShipmentFilter{}

	if poID := c.Query("po_id"); poID != "" {
		id, err := uuid.Parse(poID)
		if err == nil {
			filter.POID = &id
		}
	}

	if supplierID := c.Query("supplier_id"); supplierID != "" {
		id, err := uuid.Parse(supplierID)
		if err == nil {
			filter.SupplierID = &id
		}
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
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

	// Beacukai Filter Parameters
	if beacukaiNo := c.Query("beacukai_no"); beacukaiNo != "" {
		filter.BeacukaiNo = &beacukaiNo
	}

	if beacukaiAju := c.Query("beacukai_no_aju"); beacukaiAju != "" {
		filter.BeacukaiNoAju = &beacukaiAju
	}

	shipments, err := h.service.GetAllShipments(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get shipments", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shipments retrieved successfully", shipments)
}

func (h *ShipmentHandler) GetShipmentByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	shipment, err := h.service.GetShipmentByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Shipment not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shipment retrieved successfully", shipment)
}

func (h *ShipmentHandler) GetShipmentsByPOID(c *gin.Context) {
	poIDParam := c.Param("po_id")
	poID, err := uuid.Parse(poIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	shipments, err := h.service.GetShipmentsByPOID(poID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get shipments", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shipments retrieved successfully", shipments)
}

func (h *ShipmentHandler) CreateShipment(c *gin.Context) {
	// Get supplier ID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	supplierID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	var req domain.CreateShipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	shipment, err := h.service.CreateShipment(&req, supplierID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create shipment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Shipment created successfully", shipment)
}

func (h *ShipmentHandler) UpdateShipment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	supplierID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	var req domain.UpdateShipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	shipment, err := h.service.UpdateShipment(id, &req, supplierID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update shipment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shipment updated successfully", shipment)
}

func (h *ShipmentHandler) DeleteShipment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	supplierID, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	err = h.service.DeleteShipment(id, supplierID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete shipment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shipment deleted successfully", nil)
}

func (h *ShipmentHandler) ScanQRCode(c *gin.Context) {
	var req domain.ScanQRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	response, err := h.service.ScanQRCode(req.QRCodeData)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to scan QR code", err.Error())
		return
	}

	if !response.Valid {
		utils.ErrorResponse(c, http.StatusBadRequest, response.Message, nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, response.Message, response.Shipment)
}

func (h *ShipmentHandler) RegenerateQRCode(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	shipment, err := h.service.RegenerateQRCode(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to regenerate QR code", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "QR code regenerated successfully", shipment)
}

// GetShipmentsBySupplier - Get all shipments for authenticated supplier
func (h *ShipmentHandler) GetShipmentsBySupplier(c *gin.Context) {
	// Get supplier ID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	// Check if user is supplier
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

	// Parse query parameters
	filter := domain.ShipmentFilter{
		SupplierID: &supplierID, // Force filter by supplier ID
	}

	// Allow supplier to filter by status
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	shipments, err := h.service.GetAllShipments(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get shipments", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Shipments retrieved successfully", shipments)
}