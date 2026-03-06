package services

import (
	"errors"

	"bookstore-api/models"
	"bookstore-api/repositories"

	"gorm.io/gorm"
)

// AddToCartInput adalah DTO untuk input menambahkan buku ke cart.
type AddToCartInput struct {
	BookID   uint `json:"book_id"  binding:"required"`
	Quantity uint `json:"quantity" binding:"required,min=1,max=100"`
}

// UpdateCartItemInput adalah DTO untuk input update quantity cart item.
type UpdateCartItemInput struct {
	Quantity uint `json:"quantity" binding:"required,min=1,max=100"`
}

// CartService mendefinisikan kontrak untuk logika bisnis cart.
type CartService interface {
	GetCart(userID uint) (*models.Cart, error)
	AddItem(userID uint, input AddToCartInput) (*models.Cart, error)
	UpdateItem(userID uint, itemID uint, input UpdateCartItemInput) (*models.Cart, error)
	RemoveItem(userID uint, itemID uint) (*models.Cart, error)
	ClearCart(userID uint) error
}

// cartService adalah implementasi konkret dari CartService.
type cartService struct {
	cartRepo repositories.CartRepository
	bookRepo repositories.BookRepository
}

// NewCartService membuat instance baru cartService.
func NewCartService(cartRepo repositories.CartRepository, bookRepo repositories.BookRepository) CartService {
	return &cartService{
		cartRepo: cartRepo,
		bookRepo: bookRepo,
	}
}

// GetCart mengambil cart user beserta semua item-nya.
// Jika user belum punya cart, buat cart baru lalu kembalikan cart kosong.
func (s *cartService) GetCart(userID uint) (*models.Cart, error) {
	// Pastikan cart ada
	if _, err := s.cartRepo.FindOrCreateByUserID(userID); err != nil {
		return nil, errors.New("failed to get or create cart")
	}

	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("failed to fetch cart")
	}
	return cart, nil
}

// AddItem menambahkan buku ke cart user.
// Jika buku sudah ada di cart, quantity akan dijumlahkan.
// Validasi stok buku sebelum menambahkan.
func (s *cartService) AddItem(userID uint, input AddToCartInput) (*models.Cart, error) {
	// Validasi buku ada dan cek stok
	book, err := s.bookRepo.FindByID(input.BookID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("book not found")
		}
		return nil, errors.New("failed to fetch book")
	}

	if !book.HasEnoughStock(input.Quantity) {
		return nil, errors.New("insufficient stock for this book")
	}

	// Dapatkan atau buat cart
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, errors.New("failed to get cart")
	}

	// Cek apakah buku sudah ada di cart
	existingItem, err := s.cartRepo.FindCartItemByCartAndBook(cart.ID, input.BookID)
	if err == nil {
		// Buku sudah ada di cart — tambahkan quantity
		newQuantity := existingItem.Quantity + input.Quantity

		// Cek total quantity tidak melebihi stok
		if !book.HasEnoughStock(newQuantity) {
			return nil, errors.New("total quantity exceeds available stock")
		}

		existingItem.Quantity = newQuantity
		if err := s.cartRepo.UpdateCartItem(existingItem); err != nil {
			return nil, errors.New("failed to update cart item")
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// Buku belum ada di cart — tambahkan item baru
		newItem := &models.CartItem{
			CartID:   cart.ID,
			BookID:   input.BookID,
			Quantity: input.Quantity,
		}
		if err := s.cartRepo.CreateCartItem(newItem); err != nil {
			return nil, errors.New("failed to add item to cart")
		}
	} else {
		return nil, errors.New("failed to check cart item")
	}

	// Return cart terbaru dengan semua items
	return s.cartRepo.FindByUserID(userID)
}

// UpdateItem mengubah quantity CartItem tertentu milik user.
func (s *cartService) UpdateItem(userID uint, itemID uint, input UpdateCartItemInput) (*models.Cart, error) {
	// Dapatkan cart user
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, errors.New("failed to get cart")
	}

	// Dapatkan cart item
	item, err := s.cartRepo.FindCartItemByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("cart item not found")
		}
		return nil, errors.New("failed to fetch cart item")
	}

	// Pastikan item milik cart user ini (mencegah akses antar user)
	if item.CartID != cart.ID {
		return nil, errors.New("cart item not found")
	}

	// Validasi stok mencukupi
	if !item.Book.HasEnoughStock(input.Quantity) {
		return nil, errors.New("insufficient stock for this book")
	}

	item.Quantity = input.Quantity
	if err := s.cartRepo.UpdateCartItem(item); err != nil {
		return nil, errors.New("failed to update cart item")
	}

	return s.cartRepo.FindByUserID(userID)
}

// RemoveItem menghapus satu CartItem dari cart user.
func (s *cartService) RemoveItem(userID uint, itemID uint) (*models.Cart, error) {
	// Dapatkan cart user
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, errors.New("failed to get cart")
	}

	// Dapatkan cart item
	item, err := s.cartRepo.FindCartItemByID(itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("cart item not found")
		}
		return nil, errors.New("failed to fetch cart item")
	}

	// Pastikan item milik cart user ini
	if item.CartID != cart.ID {
		return nil, errors.New("cart item not found")
	}

	if err := s.cartRepo.DeleteCartItem(itemID); err != nil {
		return nil, errors.New("failed to remove cart item")
	}

	return s.cartRepo.FindByUserID(userID)
}

// ClearCart mengosongkan semua item di cart user.
func (s *cartService) ClearCart(userID uint) error {
	cart, err := s.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return errors.New("failed to get cart")
	}

	if err := s.cartRepo.ClearItems(cart.ID); err != nil {
		return errors.New("failed to clear cart")
	}
	return nil
}
