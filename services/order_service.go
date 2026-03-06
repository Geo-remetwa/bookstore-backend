package services

import (
	"errors"
	"fmt"
	"time"

	"bookstore-api/models"
	"bookstore-api/repositories"
	"bookstore-api/utils"
)

// CheckoutInput adalah DTO untuk input proses checkout.
type CheckoutInput struct {
	ShippingName    string `json:"shipping_name"    binding:"required,min=2,max=100"`
	ShippingPhone   string `json:"shipping_phone"   binding:"required,min=8,max=20"`
	ShippingAddress string `json:"shipping_address" binding:"required,min=10"`
	Notes           string `json:"notes"`
}

// OrderListInput adalah DTO untuk parameter list order.
type OrderListInput struct {
	Page    int
	PerPage int
}

// OrderListResult adalah DTO untuk hasil list order dengan pagination.
type OrderListResult struct {
	Orders []models.Order
	Total  int64
}

// OrderService mendefinisikan kontrak untuk logika bisnis order.
type OrderService interface {
	Checkout(userID uint, input CheckoutInput) (*models.Order, error)
	FindAllByUserID(userID uint, input OrderListInput) (*OrderListResult, error)
	FindAll(input OrderListInput) (*OrderListResult, error)
	FindByID(userID, orderID uint) (*models.Order, error)
	FindByIDAdmin(orderID uint) (*models.Order, error)
	UpdateStatus(orderID uint, status string) (*models.Order, error)
}

// orderService adalah implementasi konkret dari OrderService.
type orderService struct {
	orderRepo repositories.OrderRepository
	cartRepo  repositories.CartRepository
	bookRepo  repositories.BookRepository
}

// NewOrderService membuat instance baru orderService.
func NewOrderService(
	orderRepo repositories.OrderRepository,
	cartRepo repositories.CartRepository,
	bookRepo repositories.BookRepository,
) OrderService {
	return &orderService{
		orderRepo: orderRepo,
		cartRepo:  cartRepo,
		bookRepo:  bookRepo,
	}
}

// Checkout memproses pembelian dari cart user.
func (s *orderService) Checkout(userID uint, input CheckoutInput) (*models.Order, error) {
	// Ambil cart beserta items
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("cart not found, please add items first")
	}

	if len(cart.CartItems) == 0 {
		return nil, errors.New("cart is empty, please add items before checkout")
	}

	// Validasi stok semua buku sebelum memproses
	var stockErrors []string
	for _, item := range cart.CartItems {
		if !item.Book.HasEnoughStock(item.Quantity) {
			stockErrors = append(stockErrors, fmt.Sprintf(
				"insufficient stock for '%s': need %d, available %d",
				item.Book.Title, item.Quantity, item.Book.Stock,
			))
		}
	}
	if len(stockErrors) > 0 {
		return nil, fmt.Errorf("checkout failed due to stock issues: %v", stockErrors)
	}

	// Hitung total harga
	var totalPrice float64
	for _, item := range cart.CartItems {
		totalPrice += item.Book.Price * float64(item.Quantity)
	}

	// Generate nomor order unik
	orderNumber := fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), utils.GenerateOrderNumber())

	// Buat order baru
	order := &models.Order{
		UserID:          userID,
		OrderNumber:     orderNumber,
		Status:          models.OrderStatusPending,
		TotalPrice:      totalPrice,
		ShippingName:    input.ShippingName,
		ShippingPhone:   input.ShippingPhone,
		ShippingAddress: input.ShippingAddress,
		Notes:           input.Notes,
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, errors.New("failed to create order")
	}

	// Buat OrderItems dan kurangi stok
	for _, item := range cart.CartItems {
		subtotal := item.Book.Price * float64(item.Quantity)

		orderItem := &models.OrderItem{
			OrderID:  order.ID,
			BookID:   item.BookID,
			Title:    item.Book.Title,
			Author:   item.Book.Author,
			Price:    item.Book.Price,
			Quantity: item.Quantity,
			Subtotal: subtotal,
		}

		if err := s.orderRepo.CreateOrderItem(orderItem); err != nil {
			return nil, errors.New("failed to create order item")
		}

		// Kurangi stok buku secara atomik
		if err := s.bookRepo.DecrementStock(item.BookID, item.Quantity); err != nil {
			return nil, fmt.Errorf("failed to update stock for book '%s'", item.Book.Title)
		}
	}

	// Kosongkan cart setelah checkout berhasil
	if err := s.cartRepo.ClearItems(cart.ID); err != nil {
		fmt.Printf("Warning: failed to clear cart for user %d: %v\n", userID, err)
	}

	return s.orderRepo.FindByID(order.ID)
}

// FindAllByUserID mengambil semua order milik user dengan pagination.
func (s *orderService) FindAllByUserID(userID uint, input OrderListInput) (*OrderListResult, error) {
	orders, total, err := s.orderRepo.FindAllByUserID(userID, input.Page, input.PerPage)
	if err != nil {
		return nil, errors.New("failed to fetch orders")
	}
	return &OrderListResult{Orders: orders, Total: total}, nil
}

// FindByID mencari order berdasarkan ID dan memvalidasi kepemilikan.
func (s *orderService) FindByID(userID, orderID uint) (*models.Order, error) {
	order, err := s.orderRepo.FindByIDAndUserID(orderID, userID)
	if err != nil {
		return nil, errors.New("order not found")
	}
	return order, nil
}

// FindAll mengambil semua order (admin only).
func (s *orderService) FindAll(input OrderListInput) (*OrderListResult, error) {
	orders, total, err := s.orderRepo.FindAll(input.Page, input.PerPage)
	if err != nil {
		return nil, errors.New("failed to fetch orders")
	}
	return &OrderListResult{Orders: orders, Total: total}, nil
}

// FindByIDAdmin mencari order berdasarkan ID tanpa cek kepemilikan (admin).
func (s *orderService) FindByIDAdmin(orderID uint) (*models.Order, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}
	return order, nil
}

// UpdateStatus mengubah status order (admin only).
func (s *orderService) UpdateStatus(orderID uint, status string) (*models.Order, error) {
	allowedStatus := map[string]models.OrderStatus{
		"pending":    models.OrderStatusPending,
		"processing": models.OrderStatusProcessing,
		"shipped":    models.OrderStatusShipped,
		"delivered":  models.OrderStatusDelivered,
		"cancelled":  models.OrderStatusCancelled,
	}

	orderStatus, valid := allowedStatus[status]
	if !valid {
		return nil, errors.New("invalid status, allowed: pending, processing, shipped, delivered, cancelled")
	}

	if _, err := s.orderRepo.FindByID(orderID); err != nil {
		return nil, errors.New("order not found")
	}

	if err := s.orderRepo.UpdateStatus(orderID, orderStatus); err != nil {
		return nil, errors.New("failed to update order status")
	}

	return s.orderRepo.FindByID(orderID)
}
