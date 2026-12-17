package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	service domain.PaymentService
}

func NewPaymentHandler(service domain.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

func (h *PaymentHandler) GetAllPayments(c *gin.Context) {
	filter := domain.PaymentFilter{}

	if supplierID := c.Query("supplier_id"); supplierID != "" {
		id, err := uuid.Parse(supplierID)
		if err == nil {
			filter.SupplierID = &id
		}
	}

	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if paidBy := c.Query("paid_by"); paidBy != "" {
		id, err := uuid.Parse(paidBy)
		if err == nil {
			filter.PaidBy = &id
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

	payments, err := h.service.GetAllPayments(filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get payments", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payments retrieved succesfully", payments)
}

func (h *PaymentHandler) GetPaymentByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invlaid payment ID", err.Error())
		return
	}

	payment, err := h.service.GetPaymentByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Payment not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment retrieved succesfully", payment)
}

func (h *PaymentHandler) GetUnpaidLPBsGrouped(c *gin.Context) {
	summaries, err := h.service.GetUnpaidLPBsGroupedBySupplier()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get unpaid LPBs", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Unpaid LPBs grouped by supplier retrieved successfully", summaries)
}

func (h *PaymentHandler) GetUnpaidLPBsBySupplier(c *gin.Context) {
	supplierIDParam := c.Param("supplier_id")
	supplierID, err := uuid.Parse(supplierIDParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid supplier ID", err.Error())
		return
	}

	lpbs , err := h.service.GetUnpaidLPBsBySupplier(supplierID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get unpaid LPBs", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Unpaid LPBs retrieved succesfully", lpbs)
}

func (h *PaymentHandler) CreatePayment(c *gin.Context) {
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

	var req domain.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	payment, err := h.service.CreatePayment(&req, createdBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create payment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Payment created successfully", payment)
}

func (h *PaymentHandler) UpdatePayment(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err.Error())
		return
	}

	var req domain.UpdatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	payment, err := h.service.UpdatePayment(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed upated payment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment updated successfully", payment)
}

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	paidBy, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID formant", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err.Error())
		return
	}

	var req domain.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	payment, err := h.service.ProcessPayment(id, &req, paidBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to process payment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment processed successfully", payment)
}

 func (h *PaymentHandler) VerifyPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	verifiedBy, ok := userID.(uuid.UUID)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", nil)
		return
	}

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err.Error())
		return
	}

	var req domain.VerifyPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = domain.VerifyPaymentRequest{}
	}

	payment, err := h.service.VerifyPayment(id, &req, verifiedBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to verify payment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment verified successfully", payment)
}

func (h *PaymentHandler) CancelPayment(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err.Error())
		return
	}

	var req domain.CancelPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	payment, err := h.service.CancelPayment(id, &req, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to cancel payment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment cancelled", payment)
}

func (h *PaymentHandler) DeletePayment(c *gin.Context) {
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
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err.Error())
		return
	}

	err = h.service.DeletePayment(id, uid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete payment", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Payment deleted successfully", nil)
}