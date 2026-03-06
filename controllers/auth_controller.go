package controllers

import (
	"net/http"

	"bookstore-api/services"
	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// AuthController menangani semua request terkait autentikasi.
type AuthController struct {
	authService services.AuthService
}

// NewAuthController membuat instance baru AuthController.
func NewAuthController(authService services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var input services.RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	// Paksa role jadi user, tidak bisa diubah dari request
	input.Role = "user"

	result, err := ctrl.authService.Register(input)
	if err != nil {
		if err.Error() == "email already registered" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Registration successful", result)
}

func (ctrl *AuthController) RegisterAdmin(c *gin.Context) {
	var input services.RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	// Paksa role jadi admin
	input.Role = "admin"

	result, err := ctrl.authService.Register(input)
	if err != nil {
		if err.Error() == "email already registered" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Admin registration successful", result)
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var input services.LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	result, err := ctrl.authService.Login(input)
	if err != nil {
		if err.Error() == "invalid email or password" {
			utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", result)
}

func (ctrl *AuthController) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userRole, _ := c.Get("user_role")
	userEmail, _ := c.Get("user_email")

	utils.SuccessResponse(c, http.StatusOK, "User profile", gin.H{
		"id":    userID,
		"email": userEmail,
		"role":  userRole,
	})
}
