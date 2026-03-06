package controllers

import (
	"net/http"

	"bookstore-api/middleware"
	"bookstore-api/services"
	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// CartController menangani semua request terkait cart.
type CartController struct {
	cartService services.CartService
}

// NewCartController membuat instance baru CartController.
func NewCartController(cartService services.CartService) *CartController {
	return &CartController{cartService: cartService}
}

// GetCart godoc
// @Summary      Lihat isi cart
// @Description  Mengambil semua item dalam cart user yang sedang login
// @Tags         cart
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  utils.APIResponse
// @Router       /cart [get]
func (ctrl *CartController) GetCart(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	cart, err := ctrl.cartService.GetCart(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	// Hitung total harga cart
	var totalPrice float64
	var totalItems uint
	for _, item := range cart.CartItems {
		totalPrice += item.Book.Price * float64(item.Quantity)
		totalItems += item.Quantity
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart retrieved successfully", gin.H{
		"id":                  cart.ID,
		"user_id":             cart.UserID,
		"items":               cart.CartItems,
		"total_items":         totalItems,
		"total_price":         totalPrice,
		"total_price_display": formatRupiah(totalPrice),
	})
}

// AddItem godoc
// @Summary      Tambah buku ke cart
// @Description  Menambahkan buku ke cart user, jika sudah ada maka quantity ditambah
// @Tags         cart
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      services.AddToCartInput  true  "Cart item data"
// @Success      200   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      422   {object}  utils.APIResponse
// @Router       /cart/items [post]
func (ctrl *CartController) AddItem(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	var input services.AddToCartInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	cart, err := ctrl.cartService.AddItem(userID, input)
	if err != nil {
		switch err.Error() {
		case "book not found":
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		case "insufficient stock for this book", "total quantity exceeds available stock":
			utils.ErrorResponse(c, http.StatusUnprocessableEntity, err.Error())
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item added to cart successfully", cart)
}

// UpdateItem godoc
// @Summary      Update quantity cart item
// @Description  Mengubah jumlah buku di dalam cart
// @Tags         cart
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                          true  "Cart Item ID"
// @Param        body  body      services.UpdateCartItemInput true  "Quantity data"
// @Success      200   {object}  utils.APIResponse
// @Failure      404   {object}  utils.APIResponse
// @Router       /cart/items/{id} [put]
func (ctrl *CartController) UpdateItem(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	itemID, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid item ID")
		return
	}

	var input services.UpdateCartItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	cart, err := ctrl.cartService.UpdateItem(userID, itemID, input)
	if err != nil {
		switch err.Error() {
		case "cart item not found":
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		case "insufficient stock for this book":
			utils.ErrorResponse(c, http.StatusUnprocessableEntity, err.Error())
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart item updated successfully", cart)
}

// RemoveItem godoc
// @Summary      Hapus item dari cart
// @Description  Menghapus satu buku dari cart
// @Tags         cart
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Cart Item ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /cart/items/{id} [delete]
func (ctrl *CartController) RemoveItem(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	itemID, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid item ID")
		return
	}

	cart, err := ctrl.cartService.RemoveItem(userID, itemID)
	if err != nil {
		if err.Error() == "cart item not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item removed from cart successfully", cart)
}

// ClearCart godoc
// @Summary      Kosongkan cart
// @Description  Menghapus semua item dari cart user
// @Tags         cart
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  utils.APIResponse
// @Router       /cart [delete]
func (ctrl *CartController) ClearCart(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	if err := ctrl.cartService.ClearCart(userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart cleared successfully", nil)
}

// formatRupiah memformat angka float64 ke string format Rupiah Indonesia.
func formatRupiah(amount float64) string {
	return "Rp " + formatNumber(int64(amount))
}

// formatNumber memformat angka dengan separator titik ribuan.
func formatNumber(n int64) string {
	s := ""
	neg := n < 0
	if neg {
		n = -n
	}
	for n >= 1000 {
		s = "." + padLeft(n%1000, 3) + s
		n /= 1000
	}
	s = intToStr(n) + s
	if neg {
		s = "-" + s
	}
	return s
}

func padLeft(n int64, width int) string {
	s := intToStr(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

func intToStr(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
