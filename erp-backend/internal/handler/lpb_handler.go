package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LPBHandler struct {
	service domain.LPBService
}

func NewLPBHandler(service domain.LPBService) *LPBHandler {
	return &LPBHandler{service: service}
}

func (h *LPBHandler) GetAllLPBs(c *gin.Context) {
	filter := domain.LPBFilter{}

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

	if receivedBy := c.Query("received_by"); receivedBy != "" {
		id, err := uuid.Parse(receivedBy)
		if err == nil {
			filter.ReceivedBy = &id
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

	if beacukaiFrom := c.Query("beacukai_from"); beacukaiFrom != "" {
		t, err := time.Parse("2006-01-02", beacukaiFrom)
		if err == nil {
			filter.BeacukaiFrom = &t
		}
	}

	if beacukaiTo := c.Query("beacukai_to"); beacukaiTo != "" {
		t, err := time.Parse("2006-01-02", beacukaiTo)
		if err == nil {
			filter.BeacukaiTo = &t
		}
	}

	lpbs, err := h.service.GetAllLPBs(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get LPBs", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPBs retrieved successfully", lpbs)
}

// Search LPB by Beacukai
func (h *LPBHandler) SearchLPBByBeacukai(c *gin.Context) {
	var beacukaiNo *string
	var beacukaiAju *string
	var fromDate *time.Time
	var toDate *time.Time

	if no := c.Query("beacukai_no"); no != "" {
		beacukaiNo = &no
	}

	if aju := c.Query("beacukai_no_aju"); aju != "" {
		beacukaiAju = &aju
	}

	if from := c.Query("from_date"); from != "" {
		t, err := time.Parse("2006-01-02", from)
		if err == nil {
			fromDate = &t
		}
	}

	if to := c.Query("to_date"); to != "" {
		t, err := time.Parse("2006-01-02", to)
		if err == nil {
			toDate = &t
		}
	}

	// Validate at least one parameter
	if beacukaiNo == nil && beacukaiAju == nil && fromDate == nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "At least one search parameter required", "Provide beacukai_no, beacukai_no_aju, or from_date")
		return
	}

	lpbs, err := h.service.SearchLPBByBeacukai(beacukaiNo, beacukaiAju, fromDate, toDate)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to search LPBs", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPBs found", lpbs)
}

func (h *LPBHandler) GetLPBByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid LPB ID", err.Error())
		return
	}

	lpb, err := h.service.GetLPBByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "LPB not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPB retrieved successfully", lpb)
}

func (h *LPBHandler) GetLPBsByPOID(c *gin.Context) {
	poIDParam := c.Param("po_id")
	poID, err := uuid.Parse(poIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid PO ID", err.Error())
		return
	}

	lpbs, err := h.service.GetLPBsByPOID(poID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get LPBs", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPBs retrieved successfully", lpbs)
}

func (h *LPBHandler) CreateLPB(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	receivedBy, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	var req domain.CreateLPBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	lpb, err := h.service.CreateLPB(&req, receivedBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create LPB", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "LPB created successfully", lpb)
}

func (h *LPBHandler) CreateLPBFromShipment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	receivedBy, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	shipmentIDParam := c.Param("shipment_id")
	shipmentID, err := uuid.Parse(shipmentIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid shipment ID", err.Error())
		return
	}

	lpb, err := h.service.CreateLPBFromShipment(shipmentID, receivedBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create LPB from shipment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "LPB created from shipment successfully", lpb)
}

func (h *LPBHandler) UpdateLPB(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid LPB ID", err.Error())
		return
	}

	var req domain.UpdateLPBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	lpb, err := h.service.UpdateLPB(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update LPB", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPB updated successfully", lpb)
}

func (h *LPBHandler) DeleteLPB(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid LPB ID", err.Error())
		return
	}

	err = h.service.DeleteLPB(id, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete LPB", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPB deleted successfully", nil)
}

func (h *LPBHandler) CompleteLPB(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid LPB ID", err.Error())
		return
	}

	var req domain.CompleteLPBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = domain.CompleteLPBRequest{}
	}

	lpb, err := h.service.CompleteLPB(id, uid, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to complete LPB", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "LPB completed successfully", lpb)
}