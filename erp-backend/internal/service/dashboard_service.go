package service

import (
	"erp-backend/internal/domain"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// dashboardService implements dashboard-specific queries
type dashboardService struct {
	db *gorm.DB
}

// NewDashboardService creates a new dashboard service
func NewDashboardService(db *gorm.DB) *dashboardService {
	return &dashboardService{db: db}
}

// GetDashboardStats returns comprehensive dashboard statistics
func (s *dashboardService) GetDashboardStats(filter domain.DashboardStatsFilter) (*domain.DashboardStats, error) {
	stats := &domain.DashboardStats{
		GeneratedAt: time.Now(),
		DivisionID:  filter.DivisionID,
	}

	// Helper function for date filtering
	buildDateFilter := func(query *gorm.DB, dateField string) *gorm.DB {
		if filter.FromDate != nil {
			query = query.Where(dateField+" >= ?", filter.FromDate)
		}
		if filter.ToDate != nil {
			query = query.Where(dateField+" <= ?", filter.ToDate)
		}
		return query
	}

	// 1. TOTAL PR
	prQuery := s.db.Table("purchase_requisitions")
	if filter.DivisionID != nil {
		prQuery = prQuery.Where("division_id = ?", filter.DivisionID)
	}
	prQuery = buildDateFilter(prQuery, "created_at")
	var totalPR int64
	if err := prQuery.Count(&totalPR).Error; err != nil {
		return nil, fmt.Errorf("failed to count PR: %w", err)
	}
	stats.TotalPR = int(totalPR)

	// 2. TOTAL PO
	poQuery := s.db.Table("purchase_orders")
	poQuery = buildDateFilter(poQuery, "created_at")
	var totalPO int64
	if err := poQuery.Count(&totalPO).Error; err != nil {
		return nil, fmt.Errorf("failed to count PO: %w", err)
	}
	stats.TotalPO = int(totalPO)

	// 3. TOTAL LPB
	lpbQuery := s.db.Table("lpbs")
	lpbQuery = buildDateFilter(lpbQuery, "received_date")
	var totalLPB int64
	if err := lpbQuery.Count(&totalLPB).Error; err != nil {
		return nil, fmt.Errorf("failed to count LPB: %w", err)
	}
	stats.TotalLPB = int(totalLPB)

	// 4. TOTAL PAYMENTS
	paymentQuery := s.db.Table("payments")
	paymentQuery = buildDateFilter(paymentQuery, "created_at")
	var totalPayments int64
	if err := paymentQuery.Count(&totalPayments).Error; err != nil {
		return nil, fmt.Errorf("failed to count payments: %w", err)
	}
	stats.TotalPayments = int(totalPayments)

	// 5. PENDING PR
	pendingPRQuery := s.db.Table("purchase_requisitions").Where("status = ?", "pending")
	if filter.DivisionID != nil {
		pendingPRQuery = pendingPRQuery.Where("division_id = ?", filter.DivisionID)
	}
	pendingPRQuery = buildDateFilter(pendingPRQuery, "created_at")
	var pendingPR int64
	if err := pendingPRQuery.Count(&pendingPR).Error; err != nil {
		return nil, fmt.Errorf("failed to count pending PR: %w", err)
	}
	stats.PendingPR = int(pendingPR)

	// 6. PENDING PO
	pendingPOQuery := s.db.Table("purchase_orders").Where("status = ?", "pending")
	pendingPOQuery = buildDateFilter(pendingPOQuery, "created_at")
	var pendingPO int64
	if err := pendingPOQuery.Count(&pendingPO).Error; err != nil {
		return nil, fmt.Errorf("failed to count pending PO: %w", err)
	}
	stats.PendingPO = int(pendingPO)

	// 7. PENDING PAYMENTS
	pendingPaymentQuery := s.db.Table("payments").Where("status = ?", "pending")
	pendingPaymentQuery = buildDateFilter(pendingPaymentQuery, "created_at")
	var pendingPayments int64
	if err := pendingPaymentQuery.Count(&pendingPayments).Error; err != nil {
		return nil, fmt.Errorf("failed to count pending payments: %w", err)
	}
	stats.PendingPayments = int(pendingPayments)

	// 8. OVERDUE PAYMENTS
	overduePaymentQuery := s.db.Table("payments").
		Where("due_date < ? AND status NOT IN ?", time.Now(), []string{"completed", "verified", "cancelled"})
	overduePaymentQuery = buildDateFilter(overduePaymentQuery, "created_at")
	var overduePayments int64
	if err := overduePaymentQuery.Count(&overduePayments).Error; err != nil {
		return nil, fmt.Errorf("failed to count overdue payments: %w", err)
	}
	stats.OverduePayments = int(overduePayments)

	// 9. LOW STOCK ITEMS
	var lowStockItems int64
	if err := s.db.Table("inventory").
		Where("current_stock < minimum_stock OR current_stock <= 0").
		Count(&lowStockItems).Error; err != nil {
		stats.LowStockItems = 0
	} else {
		stats.LowStockItems = int(lowStockItems)
	}

	// 10. INCOMING SHIPMENTS
	incomingShipmentsQuery := s.db.Table("shipments").
		Where("status IN ?", []string{"in_transit", "pending", "shipped"})
	incomingShipmentsQuery = buildDateFilter(incomingShipmentsQuery, "created_at")
	var incomingShipments int64
	if err := incomingShipmentsQuery.Count(&incomingShipments).Error; err != nil {
		return nil, fmt.Errorf("failed to count incoming shipments: %w", err)
	}
	stats.IncomingShipments = int(incomingShipments)

	// 11. TOTAL SPENDING
	spendingQuery := s.db.Table("payments").
		Where("status IN ?", []string{"completed", "verified"})
	spendingQuery = buildDateFilter(spendingQuery, "payment_date")
	var totalSpending float64
	if err := spendingQuery.Select("COALESCE(SUM(amount), 0)").Scan(&totalSpending).Error; err != nil {
		poSpendingQuery := s.db.Table("purchase_orders").
			Where("status NOT IN ?", []string{"cancelled", "rejected"})
		poSpendingQuery = buildDateFilter(poSpendingQuery, "created_at")
		if err := poSpendingQuery.Select("COALESCE(SUM(total_amount), 0)").Scan(&totalSpending).Error; err != nil {
			totalSpending = 0
		}
	}
	stats.TotalSpending = totalSpending

	return stats, nil
}