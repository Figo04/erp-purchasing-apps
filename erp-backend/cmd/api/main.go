package main

import (
	"erp-backend/config"
	"erp-backend/internal/handler"
	"erp-backend/internal/repository"
	"erp-backend/internal/service"
	"erp-backend/pkg/middleware"
	"erp-backend/pkg/utils"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()
	log.Println("Configuration loaded")

	// Initialize database
	db, err := config.NewDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	database, err := config.NewDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Initialize repositories
	categoryRepo := repository.NewCategoryRepository(database.DB)
	productRepo := repository.NewProductRepository(database.DB)
	supplierRepo := repository.NewSupplierRepository(database.DB)
	divisionRepo := repository.NweDivisionRepository(database.DB)
	authRepo := repository.NewAuthRepository(database.DB)
	userRepo := repository.NewUserRepository(database.DB)

	// Assessment repositories
	productAssessmentRepo := repository.NewProductAssessmentRepository(database.DB)
	supplierAssessmentRepo := repository.NewSupplierAssessmentRepository(database.DB)

	// Purchase Requisition repository
	prRepo := repository.NewPurchaseRequisitionRepository(database.DB)

	// Purchase Order repository
	poRepo := repository.NewPurchaseOrderRepository(database.DB)

	// Shipment repository
	shipmentRepo := repository.NewShipmentRepository(database.DB)

	// LPB repository
	lpbRepo := repository.NewLPBRepository(database.DB)

	// Payment repository
	paymentRepo := repository.NewPaymentRepository(database.DB)

	// invent and asset repository
	inventoryRepo := repository.NewInventoryRepository(database.DB)
	assetRepo := repository.NewAssetRepository(database.DB)
	assetTransactionRepo := repository.NewAssetTransactionRepository(database.DB)

	// Tracking repositories
	docTrackingRepo := repository.NewDocumentTrackingRepository(database.DB)
	activityLogRepo := repository.NewActivityLogRepository(database.DB)
	itemTrackingRepo := repository.NewItemTrackingRepository(database.DB)
	flowRepo := repository.NewPurchaseFlowRepository(database.DB)

	// Initialize services
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo, categoryRepo, supplierRepo, divisionRepo)
	supplierService := service.NewSupplierService(supplierRepo)
	divisionService := service.NweDivisionService(divisionRepo)
	userService := service.NewUserService(userRepo, authRepo, divisionRepo)
	authService := service.NewAuthService(authRepo, userRepo, supplierRepo, cfg)

	// Assessment services
	productAssessmentService := service.NewProductAssessmentService(
		productAssessmentRepo,
		productRepo,
		categoryRepo,
		productService,
		supplierRepo,
		divisionRepo,
	)
	supplierAssessmentService := service.NewSupplierAssessmentService(supplierAssessmentRepo, supplierRepo)

	// Purchase Requisition service
	prService := service.NewPurchaseRequisitionService(prRepo, productRepo, categoryRepo, divisionRepo)

	// Purchase Order service
	poService := service.NewPurchaseOrderService(poRepo, prRepo, productRepo, supplierRepo, categoryRepo)

	// Shipment service
	shipmentService := service.NewShipmentService(shipmentRepo, poRepo)

	// inventory and asset service
	inventoryService := service.NewInventoryService(inventoryRepo, lpbRepo, productRepo, categoryRepo)
	assetService := service.NewAssetService(
		assetRepo,
		lpbRepo,
		productRepo,
		categoryRepo,
		divisionRepo,
	)
	assetTransactionService := service.NewAssetTransactionService(
		assetRepo,
		assetTransactionRepo,
	)

	// LPB service
	lpbService := service.NewLPBService(lpbRepo, poRepo, shipmentRepo, inventoryService, assetService)

	// Payment service
	paymentService := service.NewPaymentService(paymentRepo, lpbRepo)

	// Tracking service
	trackingService := service.NewTrackingService(
		docTrackingRepo,
		activityLogRepo,
		itemTrackingRepo,
		flowRepo,
		userRepo,
		categoryRepo,
		productRepo,
	)

	// Initialize handlers
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService)
	supplierHandler := handler.NewSupplierHandler(supplierService)
	divisionHandler := handler.NewDivisionHandler(divisionService)
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService, supplierRepo)

	// Assessment handlers
	productAssessmentHandler := handler.NewProductAssessmentHandler(productAssessmentService)
	supplierAssessmentHandler := handler.NewSupplierAssessmentHandler(supplierAssessmentService)

	// Purchase Requisition handler
	prHandler := handler.NewPurchaseRequisitionHandler(prService)

	// Purchase Order handler
	poHandler := handler.NewPurchaseOrderHandler(poService)

	// Shipment handler
	shipmentHandler := handler.NewShipmentHandler(shipmentService)

	// LPB handler
	lpbHandler := handler.NewLPBHandler(lpbService)

	// Payment handler
	paymentHandler := handler.NewPaymentHandler(paymentService)

	// inventory and asset handler
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	assetHandler := handler.NewAssetHandler(assetService)
	assetTransactionHandler := handler.NewAssetTransactionHandler(assetTransactionService)

	// Tracking handler
	trackingHandler := handler.NewTrackingHandler(trackingService)

	// Dashboard handler
	dashboardHandler := handler.NewDashboardHandler(trackingService)

	// Initialize Gin router
	router := gin.Default()

	// Apply middleware
	router.Use(middleware.CORSMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		utils.SuccessResponse(c, 200, "Server is running", gin.H{
			"status":   "ok",
			"database": "connected",
		})
	})

	// API v1 routes group
	v1 := router.Group("/api/v1")
	{
		// Test endpoint
		v1.GET("/ping", func(c *gin.Context) {
			utils.SuccessResponse(c, 200, "pong", nil)
		})

		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", middleware.AuthMiddleware(authService), authHandler.GetProfile)
		}

		// Apply activity logging middleware (for automatic tracking)
		router.Use(middleware.ActivityLoggingMiddleware(trackingService))

		// Protected routes (require authentication)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			// Master Category routes
			categories := protected.Group("/categories")
			{
				categories.GET("", categoryHandler.GetAllCategories)
				categories.GET("/tree", categoryHandler.GetCategoryTree)
				categories.GET("/:id", categoryHandler.GetCategoryByID)
				categories.POST("", middleware.RoleMiddleware("admin", "purchasing"), categoryHandler.CreateCategory)
				categories.PUT("/:id", middleware.RoleMiddleware("admin", "purchasing"), categoryHandler.UpdateCategory)
				categories.DELETE("/:id", middleware.RoleMiddleware("admin"), categoryHandler.DeleteCategory)
			}

			// Master Product routes
			products := protected.Group("/products")
			{
				products.GET("", productHandler.GetAllProducts)
				products.GET("/:id", productHandler.GetProductByID)
				products.GET("/supplier/:supplier_id", productHandler.GetProductsBySupplier)
				products.GET("/check-name", productHandler.CheckProductNameExists)
				products.POST("/generate-code", productHandler.GenerateProductCode)
				products.GET("/validate-code", productHandler.ValidateProductCode)
				products.POST("", middleware.RoleMiddleware("admin", "purchasing"), productHandler.CreateProduct)
				products.PUT("/:id", middleware.RoleMiddleware("admin", "purchasing"), productHandler.UpdateProduct)
				products.DELETE("/:id", middleware.RoleMiddleware("admin"), productHandler.DeleteProduct)
			}

			// Master Supplier routes
			suppliers := protected.Group("/suppliers")
			{
				suppliers.GET("", supplierHandler.GetAllSuppliers)
				suppliers.GET("/:id", supplierHandler.GetSupplierByID)
				suppliers.POST("", middleware.RoleMiddleware("admin", "purchasing"), supplierHandler.CreateSupplier)
				suppliers.PUT("/:id", middleware.RoleMiddleware("admin", "purchasing"), supplierHandler.UpdateSupplier)
				suppliers.DELETE("/:id", middleware.RoleMiddleware("admin"), supplierHandler.DeleteSupplier)
			}

			// Master Division routes
			divisions := protected.Group("/divisions")
			{
				divisions.GET("", divisionHandler.GetAllDivisions)
				divisions.GET("/:id", divisionHandler.GetDivisionByID)
				divisions.POST("", middleware.RoleMiddleware("admin"), divisionHandler.CreateDivision)
				divisions.PUT("/:id", middleware.RoleMiddleware("admin"), divisionHandler.UpdateDivision)
				divisions.DELETE("/:id", middleware.RoleMiddleware("admin"), divisionHandler.DeleteDivision)
			}

			// User management routes
			users := protected.Group("/users")
			{
				users.GET("", middleware.RoleMiddleware("admin"), userHandler.GetAllUsers)
				users.GET("/:id", middleware.RoleMiddleware("admin"), userHandler.GetUserByID)
				users.POST("", middleware.RoleMiddleware("admin"), userHandler.CreateUser)
				users.PUT("/:id", middleware.RoleMiddleware("admin"), userHandler.UpdateUser)
				users.DELETE("/:id", middleware.RoleMiddleware("admin"), userHandler.DeleteUser)
			}

			// ============================================
			// ASSESSMENT ROUTES
			// ============================================

			// Product Assessment routes
			productAssessments := protected.Group("/assessments/products")
			{
				// List & detail - accessible by all authenticated users
				productAssessments.GET("", productAssessmentHandler.GetAllProductAssessments)
				productAssessments.GET("/:id", productAssessmentHandler.GetProductAssessmentByID)

				// Create - all authenticated users can request new product
				productAssessments.POST("", productAssessmentHandler.CreateProductAssessment)

				// Update/Delete - only requester can update/delete (implement check in service layer)
				productAssessments.PUT("/:id", productAssessmentHandler.UpdateProductAssessment)
				productAssessments.DELETE("/:id", productAssessmentHandler.DeleteProductAssessment)

				// Verify - warehouse/logistik role
				productAssessments.POST("/:id/verify",
					middleware.RoleMiddleware("admin", "warehouse"),
					productAssessmentHandler.VerifyProductAssessment)

				// Approve - admin only=
				productAssessments.POST("/:id/approve",
					middleware.RoleMiddleware("admin", "kadiv"),
					productAssessmentHandler.ApproveProductAssessment)

				// Reject - admin or warehouse
				productAssessments.POST("/:id/reject",
					middleware.RoleMiddleware("admin", "warehouse"),
					productAssessmentHandler.RejectProductAssessment)
			}

			// Supplier Assessment routes
			supplierAssessments := protected.Group("/assessments/suppliers")
			{
				// List & detail - accessible by all authenticated users
				supplierAssessments.GET("", supplierAssessmentHandler.GetAllSupplierAssessments)
				supplierAssessments.GET("/:id", supplierAssessmentHandler.GetSupplierAssessmentByID)

				// Create - all authenticated users can request new supplier
				supplierAssessments.POST("", supplierAssessmentHandler.CreateSupplierAssessment)

				// Update/Delete - only requester can update/delete
				supplierAssessments.PUT("/:id", supplierAssessmentHandler.UpdateSupplierAssessment)
				supplierAssessments.DELETE("/:id", supplierAssessmentHandler.DeleteSupplierAssessment)

				// Verify - warehouse/logistik role
				supplierAssessments.POST("/:id/verify",
					middleware.RoleMiddleware("admin", "warehouse"),
					supplierAssessmentHandler.VerifySupplierAssessment)

				// Approve - admin only
				supplierAssessments.POST("/:id/approve",
					middleware.RoleMiddleware("admin"),
					supplierAssessmentHandler.ApproveSupplierAssessment)

				// Reject - admin or warehouse
				supplierAssessments.POST("/:id/reject",
					middleware.RoleMiddleware("admin", "warehouse"),
					supplierAssessmentHandler.RejectSupplierAssessment)
			}

			// ============================================
			// PURCHASE REQUISITION ROUTES
			// ============================================

			// Purchase Requisition (PR) routes
			prs := protected.Group("/purchase-requisitions")
			{
				// List & detail - accessible by all authenticated users
				prs.GET("", prHandler.GetAllPRs)
				prs.GET("/:id", prHandler.GetPRByID)

				// Create - all authenticated users can create PR
				prs.POST("", prHandler.CreatePR)

				// Update/Delete - only requester (checked in service layer)
				prs.PUT("/:id", prHandler.UpdatePR)
				prs.DELETE("/:id", prHandler.DeletePR)

				// Approve - kadiv or admin
				prs.POST("/:id/approve",
					middleware.RoleMiddleware("admin", "kadiv"),
					prHandler.ApprovePR)

				// Reject - kadiv or admin
				prs.POST("/:id/reject",
					middleware.RoleMiddleware("admin", "kadiv"),
					prHandler.RejectPR)

				// Close - purchasing or admin (after PO created)
				prs.POST("/:id/close",
					middleware.RoleMiddleware("admin", "purchasing"),
					prHandler.ClosePR)
			}

			// ============================================
			// PURCHASE ORDER ROUTES
			// ============================================

			// Purchase Order (PO)
			pos := protected.Group("/purchase-orders")
			{
				pos.GET("", middleware.RoleMiddleware("admin", "purchasing", "kadiv"), poHandler.GetAllPOs)
				pos.GET("/:id", middleware.RoleMiddleware("admin", "purchasing"), poHandler.GetPOByID)
				pos.POST("", middleware.RoleMiddleware("admin", "purchasing"), poHandler.CreatePO)
				pos.PUT("/:id", middleware.RoleMiddleware("admin", "purchasing"), poHandler.UpdatePO)
				pos.DELETE("/:id", middleware.RoleMiddleware("admin", "purchasing"), poHandler.DeletePO)
				pos.POST("/:id/approve", middleware.RoleMiddleware("admin", "kadiv"), poHandler.ApprovePO)
				pos.POST("/:id/cancel", middleware.RoleMiddleware("admin", "purchasing"), poHandler.CancelPO)
				pos.GET("/helpers/pr-groupings-by-supplier",
					middleware.RoleMiddleware("admin", "kadiv"),
					poHandler.GetPRGroupingsBySupplier)
			}

			// Shipment
			shipments := protected.Group("/shipments")
			{
				shipments.GET("",
					middleware.RoleMiddleware("admin", "purchasing", "warehouse"),
					shipmentHandler.GetAllShipments)

				shipments.GET("/:id",
					middleware.RoleMiddleware("admin", "purchasing", "warehouse"),
					shipmentHandler.GetShipmentByID)

				shipments.GET("/po/:po_id",
					middleware.RoleMiddleware("admin", "purchasing", "warehouse"),
					shipmentHandler.GetShipmentsByPOID)
				shipments.POST("", shipmentHandler.CreateShipment)
				shipments.PUT("/:id", shipmentHandler.UpdateShipment)
				shipments.DELETE("/:id", shipmentHandler.DeleteShipment)
				shipments.POST("/scan-qr",
					middleware.RoleMiddleware("admin", "warehouse"),
					shipmentHandler.ScanQRCode)
				shipments.POST("/:id/regenerate-qr",
					middleware.RoleMiddleware("admin", "purchasing"),
					shipmentHandler.RegenerateQRCode)
			}

			// ============================================
			// LPB (Laporan Penerimaan Barang) ROUTES
			// ============================================

			lpbs := protected.Group("/lpbs")
			{
				lpbs.GET("", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), lpbHandler.GetAllLPBs)
				lpbs.GET("/:id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), lpbHandler.GetLPBByID)
				lpbs.GET("/po/:po_id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), lpbHandler.GetLPBsByPOID)
				lpbs.POST("", middleware.RoleMiddleware("admin", "warehouse"), lpbHandler.CreateLPB)
				lpbs.GET("/search/beacukai",
					middleware.RoleMiddleware("admin", "purchasing", "warehouse"),
					lpbHandler.SearchLPBByBeacukai)
				lpbs.POST("/from-shipment/:shipment_id", middleware.RoleMiddleware("admin", "warehouse"), lpbHandler.CreateLPBFromShipment)
				lpbs.PUT("/:id", middleware.RoleMiddleware("admin", "warehouse"), lpbHandler.UpdateLPB)
				lpbs.DELETE("/:id", middleware.RoleMiddleware("admin", "warehouse"), lpbHandler.DeleteLPB)
				lpbs.POST("/:id/complete", middleware.RoleMiddleware("admin", "warehouse"), lpbHandler.CompleteLPB)
			}

			// ============================================
			// PAYMENT ROUTES
			// ============================================

			payments := protected.Group("/payments")
			{
				// List & detail
				payments.GET("", middleware.RoleMiddleware("admin", "finance"), paymentHandler.GetAllPayments)
				payments.GET("/:id", middleware.RoleMiddleware("admin", "finance"), paymentHandler.GetPaymentByID)

				// Helper endpoints untuk payment creation
				payments.GET("/unpaid-lpbs/grouped", middleware.RoleMiddleware("admin", "finance"), paymentHandler.GetUnpaidLPBsGrouped)
				payments.GET("/unpaid-lpbs/supplier/:supplier_id", middleware.RoleMiddleware("admin", "finance"), paymentHandler.GetUnpaidLPBsBySupplier)

				// CRUD
				payments.POST("", middleware.RoleMiddleware("admin", "finance"), paymentHandler.CreatePayment)
				payments.PUT("/:id", middleware.RoleMiddleware("admin", "finance"), paymentHandler.UpdatePayment)
				payments.DELETE("/:id", middleware.RoleMiddleware("admin", "finance"), paymentHandler.DeletePayment)

				// Actions
				payments.POST("/:id/process", middleware.RoleMiddleware("admin", "finance"), paymentHandler.ProcessPayment)
				payments.POST("/:id/verify", middleware.RoleMiddleware("admin"), paymentHandler.VerifyPayment)
				payments.POST("/:id/cancel", middleware.RoleMiddleware("admin", "finance"), paymentHandler.CancelPayment)
			}

			// ============================================
			// WAREHOUSE/INVENTORY ROUTES
			// ============================================

			// Inventory Management
			inventories := protected.Group("/inventory")
			{
				inventories.GET("", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.GetAllInventory)
				inventories.GET("/:id", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.GetInventoryByID)
				inventories.POST("", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.CreateInventory)
				inventories.PUT("/:id", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.UpdateInventory)
				inventories.POST("/:id/adjust", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.AdjustInventory)
				inventories.DELETE("/:id", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.DeleteInventory)
				inventories.GET("/:id/transactions", middleware.RoleMiddleware("admin", "warehouse"), inventoryHandler.GetTransactionHistory)
			}

			// Asset Management
			assets := protected.Group("/assets")
			{
				// Get all assets with filters
				assets.GET("",
					middleware.RoleMiddleware("admin", "warehouse", "user"),
					assetHandler.GetAllAssets)

				// Get asset by ID
				assets.GET("/:id",
					middleware.RoleMiddleware("admin", "warehouse", "user"),
					assetHandler.GetAssetByID)

				// Create asset manual (Milik Customer)
				assets.POST("",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetHandler.CreateAssetManual)

				// Update asset
				assets.PUT("/:id",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetHandler.UpdateAsset)

				// Delete asset
				assets.DELETE("/:id",
					middleware.RoleMiddleware("admin"),
					assetHandler.DeleteAsset)

				// Assign asset to user
				assets.POST("/:id/assign",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetHandler.AssignAsset)

				// Get transaction history
				assets.GET("/:id/transactions",
					middleware.RoleMiddleware("admin", "warehouse", "user"),
					assetHandler.GetAssetTransactionHistory)
			}

			// ============================================
			// ASSET TRANSACTION ROUTES (NEW)
			// ============================================

			assetTransactions := protected.Group("/asset-transactions")
			{
				assetTransactions.POST("/in",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetTransactionHandler.CreateTransactionIn)

				// Transaction OUT (Sale / Loan Out / Return)
				assetTransactions.POST("/out",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetTransactionHandler.CreateTransactionOut)

				// Transaction DISPOSED
				assetTransactions.POST("/disposed",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetTransactionHandler.CreateTransactionDisposed)

				// Get transaction history for specific asset
				assetTransactions.GET("/asset/:asset_id",
					middleware.RoleMiddleware("admin", "warehouse", "user"),
					assetTransactionHandler.GetTransactionHistory)

				// Get all transactions (with filters)
				assetTransactions.GET("",
					middleware.RoleMiddleware("admin", "warehouse"),
					assetTransactionHandler.GetAllTransactions)
			}

			// ============================================
			// TRACKING & HISTORY ROUTES
			// ============================================

			// Document Tracking
			tracking := protected.Group("/tracking")
			{
				// Document tracking
				tracking.GET("/documents", middleware.RoleMiddleware("admin", "purchasing", "warehouse", "user"), trackingHandler.GetAllDocumentTracking)
				tracking.GET("/documents/:id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.GetDocumentTrackingByID)
				tracking.GET("/timeline/:pr_id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.GetTrackingTimeline)
				tracking.POST("/documents", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.TrackDocumentChange)

				// Activity logs
				tracking.GET("/activities", middleware.RoleMiddleware("admin"), trackingHandler.GetAllActivityLogs)
				tracking.GET("/activities/user/:user_id", trackingHandler.GetUserActivityHistory) // User bisa lihat history sendiri
				tracking.POST("/activities", trackingHandler.LogActivity)

				// Item tracking
				tracking.GET("/items", middleware.RoleMiddleware("admin", "purchasing", "warehouse", "user"), trackingHandler.GetAllItemTracking)
				tracking.GET("/items/:id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.GetItemTrackingByID)
				tracking.GET("/items/product/:product_id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.GetItemTrackingByProduct)
				tracking.POST("/items", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.CreateItemTracking)
				tracking.PUT("/items/:id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.UpdateItemTracking)

				// Purchase flow summary (dashboard)
				tracking.GET("/flow/summary", middleware.RoleMiddleware("admin", "purchasing", "kadiv", "user"), trackingHandler.GetPurchaseFlowSummary)
				tracking.GET("/flow/pr/:pr_id", middleware.RoleMiddleware("admin", "purchasing", "warehouse"), trackingHandler.GetFlowDetailsByPR)
			}

			// ============================================
			// DASHBOARD ROUTES
			// ============================================

			dashboard := protected.Group("/dashboard")
			{
				// Main dashboard statistics - Allow all authenticated users
				dashboard.GET("/stats", dashboardHandler.GetDashboardStats)

				// Tracking overview - Allow all except regular user
				dashboard.GET("/overview",
					middleware.RoleMiddleware("admin", "kadiv", "purchasing", "finance", "warehouse", "user"),
					dashboardHandler.GetTrackingOverview)

				// Activity summary - Admin & Kadiv only
				dashboard.GET("/activities",
					middleware.RoleMiddleware("admin", "kadiv"),
					dashboardHandler.GetActivitySummary)

				// Item tracking summary - Admin, Warehouse, Purchasing
				dashboard.GET("/items",
					middleware.RoleMiddleware("admin", "warehouse", "purchasing", "user"),
					dashboardHandler.GetItemTrackingSummary)

				// Performance metrics - Admin & Kadiv only
				dashboard.GET("/performance",
					middleware.RoleMiddleware("admin", "kadiv"),
					dashboardHandler.GetPerformanceMetrics)

				// Trends analysis - Admin & Kadiv only
				dashboard.GET("/trends",
					middleware.RoleMiddleware("admin", "kadiv"),
					dashboardHandler.GetTrends)
			}

			// ============================================
			// SUPPLIER PORTAL ROUTES
			// ============================================

			// Supplier routes - hanya bisa diakses oleh role "supplier"
			supplier := protected.Group("/supplier")
			supplier.Use(middleware.RoleMiddleware("supplier")) // Only suppliers
			{
				// Get POs for this supplier
				supplier.GET("/pos", poHandler.GetPOsBySupplier)
				supplier.GET("/pos/:id", poHandler.GetPOByID) // Supplier bisa lihat detail PO

				// Get & manage shipments for this supplier
				supplier.GET("/shipments", shipmentHandler.GetShipmentsBySupplier)
				supplier.GET("/shipments/:id", shipmentHandler.GetShipmentByID)
				supplier.POST("/shipments", shipmentHandler.CreateShipment)
				supplier.PUT("/shipments/:id", shipmentHandler.UpdateShipment)
				supplier.DELETE("/shipments/:id", shipmentHandler.DeleteShipment)
			}

		}
	}

	// Start server
	serverAddr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("🚀 Server starting on http://%s\n", serverAddr)

	if err := router.Run(serverAddr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
