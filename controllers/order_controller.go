package controllers

import (
	"net/http"

	"bookstore-api/middleware"
	"bookstore-api/services"
	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// OrderController menangani semua request terkait order.
type OrderController struct {
	orderService services.OrderService
}

// NewOrderController membuat instance baru OrderController.
func NewOrderController(orderService services.OrderService) *OrderController {
	return &OrderController{orderService: orderService}
}

// Checkout
func (ctrl *OrderController) Checkout(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	var input services.CheckoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	order, err := ctrl.orderService.Checkout(userID, input)
	if err != nil {
		switch err.Error() {
		case "cart not found, please add items first", "cart is empty, please add items before checkout":
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		default:
			utils.ErrorResponse(c, http.StatusUnprocessableEntity, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Checkout successful, your order is being processed", order)
}

// GetOrders
func (ctrl *OrderController) GetOrders(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	pagination := utils.GetPaginationParams(c)

	input := services.OrderListInput{
		Page:    pagination.Page,
		PerPage: pagination.PerPage,
	}

	result, err := ctrl.orderService.FindAllByUserID(userID, input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	meta := utils.CalculatePaginationMeta(pagination.Page, pagination.PerPage, result.Total)
	utils.PaginatedSuccessResponse(c, "Orders retrieved successfully", result.Orders, meta)
}

// GetOrderByID
func (ctrl *OrderController) GetOrderByID(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	orderID, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID")
		return
	}

	order, err := ctrl.orderService.FindByID(userID, orderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order retrieved successfully", order)
}

// GetAllOrders (Admin)
func (ctrl *OrderController) GetAllOrders(c *gin.Context) {
	pagination := utils.GetPaginationParams(c)

	input := services.OrderListInput{
		Page:    pagination.Page,
		PerPage: pagination.PerPage,
	}

	result, err := ctrl.orderService.FindAll(input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	meta := utils.CalculatePaginationMeta(pagination.Page, pagination.PerPage, result.Total)
	utils.PaginatedSuccessResponse(c, "All orders retrieved successfully", result.Orders, meta)
}

// GetOrderByIDAdmin (Admin)
func (ctrl *OrderController) GetOrderByIDAdmin(c *gin.Context) {
	orderID, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID")
		return
	}

	order, err := ctrl.orderService.FindByIDAdmin(orderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order retrieved successfully", order)
}

// UpdateOrderStatus (Admin)
func (ctrl *OrderController) UpdateOrderStatus(c *gin.Context) {
	orderID, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	order, err := ctrl.orderService.UpdateStatus(orderID, input.Status)
	if err != nil {
		switch err.Error() {
		case "order not found":
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		case "invalid status, allowed: pending, processing, shipped, delivered, cancelled":
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order status updated successfully", order)
}
