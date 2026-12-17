package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type paymentService struct {
	paymentRepo domain.PaymentRepository
	lpbRepo     domain.LPBRepository
}

func NewPaymentService(
	paymentRepo domain.PaymentRepository,
	lpbRepo domain.LPBRepository,
) domain.PaymentService {
	return &paymentService{
		paymentRepo: paymentRepo,
		lpbRepo:     lpbRepo,
	}
}

// ============================================
// HELPER: Generate Payment Number
// ============================================

func (s *paymentService) generatePaymentNumber(year int, month int) (string, error) {
	lastPaymentNumber, err := s.paymentRepo.GetLastPaymentNumber(year, month)

	var sequence int
	if err != nil || lastPaymentNumber == "" {
		sequence = 1
	} else {
		parts := strings.Split(lastPaymentNumber, "-")
		if len(parts) != 3 {
			return "", fmt.Errorf("invalid payment number format: %s", lastPaymentNumber)
		}

		lastSeq, err := strconv.Atoi(parts[2])
		if err != nil {
			return "", fmt.Errorf("failed to parse sequence number: %w", err)
		}
		sequence = lastSeq + 1
	}

	paymentNumber := fmt.Sprintf("PAY-%d%02d-%03d", year, month, sequence)
	return paymentNumber, nil
}

// ============================================
// SERVICE METHODS
// ============================================

func (s *paymentService) GetAllPayments(filter domain.PaymentFilter) ([]domain.Payment, error) {
	payments, err := s.paymentRepo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	for i := range payments {
		lpbs, err := s.paymentRepo.GetLPBsByPaymentID(payments[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get LPBs for payment %s: %w", payments[i].PaymentNumber, err)
		}
		payments[i].LPBs = lpbs
	}

	return payments, nil
}

func (s *paymentService) GetPaymentByID(id uuid.UUID) (*domain.Payment, error) {
	payment, err := s.paymentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	lpbs, err := s.paymentRepo.GetLPBsByPaymentID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPBs: %w", err)
	}
	payment.LPBs = lpbs

	return payment, nil
}

func (s *paymentService) GetUnpaidLPBsGroupedBySupplier() ([]domain.SupplierPaymentSummary, error) {
	summaries, err := s.paymentRepo.GetUnpaidLPBsGroupedBySupplier()
	if err != nil {
		return nil, fmt.Errorf("failed to get unpaid LPBs grouped by supplier: %w", err)
	}
	return summaries, nil
}

func (s *paymentService) GetUnpaidLPBsBySupplier(supplierID uuid.UUID) ([]domain.UnpaidLPBInfo, error) {
	lpbs, err := s.paymentRepo.GetUnpaidLPBsBySupplier(supplierID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unpaid LPBs: %w", err)
	}
	return lpbs, nil
}

func (s *paymentService) CreatePayment(req *domain.CreatePaymentRequest, createdBy uuid.UUID) (*domain.Payment, error) {
	// Validate LPBs exist and unpaid
	var totalAmount float64
	supplierID := req.SupplierID

	for _, lpbID := range req.LPBIDs {
		lpb, err := s.lpbRepo.GetByID(lpbID)
		if err != nil {
			return nil, fmt.Errorf("LPB not found: %s", lpbID)
		}

		if lpb.Status != "completed" {
			return nil, fmt.Errorf("LPB %s is not completed yet", lpb.LPBNumber)
		}

		if lpb.PaymentStatus == "paid" {
			return nil, fmt.Errorf("LPB %s already paid", lpb.LPBNumber)
		}

		if lpb.SupplierID != supplierID {
			return nil, fmt.Errorf("LPB %s belongs to different supplier", lpb.LPBNumber)
		}

		if lpb.InvoiceAmount != nil {
			totalAmount += *lpb.InvoiceAmount
		} else {
			return nil, fmt.Errorf("LPB %s does not have invoice amount", lpb.LPBNumber)
		}
	}

	// Generate Payment Number
	now := time.Now()
	paymentNumber, err := s.generatePaymentNumber(now.Year(), int(now.Month()))
	if err != nil {
		return nil, fmt.Errorf("failed to generate payment number: %w", err)
	}

	// Create Payment
	payment := &domain.Payment{
		PaymentNumber:   paymentNumber,
		SupplierID:      supplierID,
		Amount:          totalAmount,
		DueDate:         req.DueDate,
		Status:          "pending",
		Method:          req.Method,
		ReferenceNumber: req.ReferenceNumber,
		Notes:           req.Notes,
	}

	err = s.paymentRepo.Create(payment)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Create Payment-LPB Mappings
	for _, lpbID := range req.LPBIDs {
		mapping := &domain.PaymentLPBMapping{
			PaymentID: payment.ID,
			LPBID:     lpbID,
		}
		err = s.paymentRepo.CreatePaymentLPBMapping(mapping)
		if err != nil {
			return nil, fmt.Errorf("failed to create payment-LPB mapping: %w", err)
		}
	}

	// Get created payment
	createdPayment, err := s.GetPaymentByID(payment.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created payment: %w", err)
	}

	return createdPayment, nil
}

func (s *paymentService) UpdatePayment(id uuid.UUID, req *domain.UpdatePaymentRequest, userID uuid.UUID) (*domain.Payment, error) {
	existing, err := s.paymentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if existing.Status != "pending" {
		return nil, fmt.Errorf("cannot update payment with status: %s", existing.Status)
	}

	payment := &domain.Payment{
		ID:              id,
		DueDate:         req.DueDate,
		Method:          req.Method,
		ReferenceNumber: req.ReferenceNumber,
		Notes:           req.Notes,
	}

	err = s.paymentRepo.Update(payment)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	updatedPayment, err := s.GetPaymentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated payment: %w", err)
	}

	return updatedPayment, nil
}

//  Process Payment (
func (s *paymentService) ProcessPayment(id uuid.UUID, req *domain.ProcessPaymentRequest, paidBy uuid.UUID) (*domain.Payment, error) {
	existing, err := s.paymentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}


	if existing.Status != "pending" {
		return nil, fmt.Errorf("payment already processed (current status: %s)", existing.Status)
	}


	err = s.paymentRepo.UpdateStatus(id, "paid", &paidBy, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to process payment: %w", err)
	}


	lpbs, err := s.paymentRepo.GetLPBsByPaymentID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get LPBs: %w", err)
	}


	for _, lpb := range lpbs {
		err = s.lpbRepo.UpdatePaymentStatus(lpb.LPBID, "paid", &id)
		if err != nil {
			return nil, fmt.Errorf("failed to update LPB payment status: %w", err)
		}
	}

	processedPayment, err := s.GetPaymentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get processed payment: %w", err)
	}

	return processedPayment, nil
}


func (s *paymentService) VerifyPayment(id uuid.UUID, req *domain.VerifyPaymentRequest, verifiedBy uuid.UUID) (*domain.Payment, error) {
	existing, err := s.paymentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}


	if existing.Status != "paid" {
		return nil, fmt.Errorf("can only verify completed payments (current status: %s)", existing.Status)
	}

	// Check if already verified
	if existing.VerifiedBy != nil {
		return nil, fmt.Errorf("payment already verified by %s", *existing.VerifiedByName)
	}

	// Add verification info (status tetap PAID)
	err = s.paymentRepo.UpdateStatus(id, "paid", nil, &verifiedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to verify payment: %w", err)
	}

	verifiedPayment, err := s.GetPaymentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified payment: %w", err)
	}

	return verifiedPayment, nil
}

func (s *paymentService) CancelPayment(id uuid.UUID, req *domain.CancelPaymentRequest, userID uuid.UUID) (*domain.Payment, error) {
	existing, err := s.paymentRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if existing.Status == "paid" {
		return nil, fmt.Errorf("cannot cancel paid payment")
	}

	err = s.paymentRepo.UpdateStatus(id, "cancelled", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel payment: %w", err)
	}

	cancelledPayment, err := s.GetPaymentByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get cancelled payment: %w", err)
	}

	return cancelledPayment, nil
}

func (s *paymentService) DeletePayment(id uuid.UUID, userID uuid.UUID) error {
	existing, err := s.paymentRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}

	if existing.Status != "pending" {
		return fmt.Errorf("cannot delete payment with status: %s", existing.Status)
	}

	err = s.paymentRepo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete payment: %w", err)
	}

	return nil
}
