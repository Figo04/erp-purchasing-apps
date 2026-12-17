package middleware

import (
	"bytes"
	"encoding/json"
	"erp-backend/internal/domain"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ActivityLoggingMiddleware logs user activities automatically
func ActivityLoggingMiddleware(trackingService domain.TrackingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip for GET requests (read operations)
		if c.Request.Method == "GET" {
			c.Next()
			return
		}

		// Skip for certain paths
		skipPaths := []string{
			"/api/v1/auth/login",
			"/api/v1/tracking/activities", // Skip logging activity log itself
			"/health",
			"/ping",
		}

		for _, path := range skipPaths {
			if strings.HasPrefix(c.Request.URL.Path, path) {
				c.Next()
				return
			}
		}

		// Get user info
		userID, exists := c.Get("user_id")
		if !exists {
			c.Next()
			return
		}

		uid, ok := userID.(uuid.UUID)
		if !ok {
			c.Next()
			return
		}

		// Read request body
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		var requestData map[string]interface{}
		if len(bodyBytes) > 0 {
			json.Unmarshal(bodyBytes, &requestData)
		}

		// Process request
		c.Next()


		// Only log if request was successful (2xx status)
		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			// Determine action and entity from path and method
			action, entityType, entityName := parseActionFromRequest(c)

			// Get entity ID from response if available
			var entityID *uuid.UUID
			if c.Keys != nil {
				if id, exists := c.Get("entity_id"); exists {
					if parsedID, ok := id.(uuid.UUID); ok {
						entityID = &parsedID
					}
				}
			}

			// Create activity log request
			description := createDescription(action, entityType, entityName, c.Request.Method, c.Request.URL.Path)
			req := &domain.CreateActivityLogRequest{
				Action:      action,
				EntityType:  entityType,
				EntityID:    entityID,
				EntityName:  &entityName,
				Description: &description,
				NewData:     requestData,
			}

			// Log activity (non-blocking)
			go func() {
				ipAddress := c.ClientIP()
				userAgent := c.GetHeader("User-Agent")
				trackingService.LogActivity(req, uid, ipAddress, userAgent)
			}()
		}
	}
}

// parseActionFromRequest determines action and entity type from request
func parseActionFromRequest(c *gin.Context) (action, entityType, entityName string) {
	path := c.Request.URL.Path
	method := c.Request.Method

	// Determine action
	switch method {
	case "POST":
		if strings.Contains(path, "/approve") {
			action = "approve"
		} else if strings.Contains(path, "/reject") {
			action = "reject"
		} else if strings.Contains(path, "/complete") {
			action = "complete"
		} else if strings.Contains(path, "/close") {
			action = "close"
		} else if strings.Contains(path, "/cancel") {
			action = "cancel"
		} else if strings.Contains(path, "/verify") {
			action = "verify"
		} else {
			action = "create"
		}
	case "PUT":
		action = "update"
	case "PATCH":
		action = "update"
	case "DELETE":
		action = "delete"
	default:
		action = "unknown"
	}

	// Determine entity type from path
	entityType = "unknown"
	entityName = "Unknown Entity"

	if strings.Contains(path, "/purchase-requisitions") || strings.Contains(path, "/prs") {
		entityType = "pr"
		entityName = "Purchase Requisition"
	} else if strings.Contains(path, "/purchase-orders") || strings.Contains(path, "/pos") {
		entityType = "po"
		entityName = "Purchase Order"
	} else if strings.Contains(path, "/shipments") {
		entityType = "shipment"
		entityName = "Shipment"
	} else if strings.Contains(path, "/lpbs") {
		entityType = "lpb"
		entityName = "LPB"
	} else if strings.Contains(path, "/payments") {
		entityType = "payment"
		entityName = "Payment"
	} else if strings.Contains(path, "/products") {
		entityType = "product"
		entityName = "Product"
	} else if strings.Contains(path, "/suppliers") {
		entityType = "supplier"
		entityName = "Supplier"
	} else if strings.Contains(path, "/users") {
		entityType = "user"
		entityName = "User"
	} else if strings.Contains(path, "/inventory") {
		entityType = "inventory"
		entityName = "Inventory"
	} else if strings.Contains(path, "/assets") {
		entityType = "asset"
		entityName = "Asset"
	} else if strings.Contains(path, "/categories") {
		entityType = "category"
		entityName = "Category"
	} else if strings.Contains(path, "/divisions") {
		entityType = "division"
		entityName = "Division"
	}

	return action, entityType, entityName
}

// createDescription creates human-readable description
func createDescription(action, entityType, entityName, method, path string) string {
	actionText := ""
	switch action {
	case "create":
		actionText = "Created"
	case "update":
		actionText = "Updated"
	case "delete":
		actionText = "Deleted"
	case "approve":
		actionText = "Approved"
	case "reject":
		actionText = "Rejected"
	case "complete":
		actionText = "Completed"
	case "close":
		actionText = "Closed"
	case "cancel":
		actionText = "Cancelled"
	case "verify":
		actionText = "Verified"
	default:
		actionText = "Performed action on"
	}

	return actionText + " " + entityName
}

// Helper to set entity ID in context (call this in handlers after create/update)
func SetEntityIDInContext(c *gin.Context, id uuid.UUID) {
	c.Set("entity_id", id)
}