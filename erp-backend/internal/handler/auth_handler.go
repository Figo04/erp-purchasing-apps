package handler

import (
	"erp-backend/internal/domain"
	"erp-backend/pkg/utils"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	service      domain.AuthService
	supplierRepo domain.SupplierRepository 
}

func NewAuthHandler(service domain.AuthService, supplierRepo domain.SupplierRepository) *AuthHandler {
	return &AuthHandler{
		service:      service,
		supplierRepo: supplierRepo,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	response, err := h.service.Register(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Registration failed", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Registration successful", response)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	fmt.Printf("🔵 Login handler called: %s\n", req.Email)

	response, err := h.service.Login(&req)
	if err != nil {
		fmt.Printf(" Login failed: %v\n", err)
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	fmt.Printf("Login success: role=%s\n", response.Role)
	utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	// Get user from middleware
	user, exists := c.Get("user")
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	// Get role from middleware
	role, _ := c.Get("user_role")
	userRole := role.(string)

	// If supplier, return supplier data
	if userRole == "supplier" {
		domainUser := user.(*domain.User)
		supplierID, err := uuid.Parse(domainUser.ID.String())
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid supplier ID", err.Error())
			return
		}

		supplier, err := h.supplierRepo.GetByID(supplierID)
		if err != nil {
			utils.ErrorResponse(c, http.StatusNotFound, "Supplier not found", err.Error())
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", gin.H{
			"role":     "supplier",
			"supplier": supplier,
		})
		return
	}

	// If internal user, return user data
	utils.SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", gin.H{
		"role": userRole,
		"user": user,
	})
}
