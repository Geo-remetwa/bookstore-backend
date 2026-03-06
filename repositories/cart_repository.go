package repositories

import (
	"bookstore-api/models"

	"gorm.io/gorm"
)

// CartRepository mendefinisikan kontrak untuk operasi database Cart dan CartItem.
type CartRepository interface {
	// Cart operations
	FindOrCreateByUserID(userID uint) (*models.Cart, error)
	FindByUserID(userID uint) (*models.Cart, error)
	ClearItems(cartID uint) error

	// CartItem operations
	FindCartItemByID(itemID uint) (*models.CartItem, error)
	FindCartItemByCartAndBook(cartID, bookID uint) (*models.CartItem, error)
	CreateCartItem(item *models.CartItem) error
	UpdateCartItem(item *models.CartItem) error
	DeleteCartItem(itemID uint) error
}

// cartRepository adalah implementasi konkret dari CartRepository.
type cartRepository struct {
	db *gorm.DB
}

// NewCartRepository membuat instance baru cartRepository.
func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db: db}
}

// FindOrCreateByUserID mencari cart user, jika tidak ada maka dibuat baru.
func (r *cartRepository) FindOrCreateByUserID(userID uint) (*models.Cart, error) {
	var cart models.Cart
	result := r.db.Where(models.Cart{UserID: userID}).FirstOrCreate(&cart)
	if result.Error != nil {
		return nil, result.Error
	}

	// Load user setelah create
	r.db.Preload("User").First(&cart, cart.ID)

	return &cart, nil
}

// FindByUserID mencari cart user beserta semua items dan data buku.
func (r *cartRepository) FindByUserID(userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.
		Where("user_id = ?", userID).
		Preload("User").
		Preload("CartItems.Book.Category").
		First(&cart).Error

	if err != nil {
		return nil, err
	}
	return &cart, nil
}

// ClearItems menghapus semua CartItem dalam sebuah cart.
func (r *cartRepository) ClearItems(cartID uint) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}

// FindCartItemByID mencari CartItem berdasarkan ID beserta data buku.
func (r *cartRepository) FindCartItemByID(itemID uint) (*models.CartItem, error) {
	var item models.CartItem
	if err := r.db.Preload("Book").First(&item, itemID).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// FindCartItemByCartAndBook mencari CartItem berdasarkan kombinasi cart_id dan book_id.
func (r *cartRepository) FindCartItemByCartAndBook(cartID, bookID uint) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.
		Where("cart_id = ? AND book_id = ?", cartID, bookID).
		Preload("Book").
		First(&item).Error

	if err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateCartItem menambahkan item baru ke cart.
func (r *cartRepository) CreateCartItem(item *models.CartItem) error {
	return r.db.Create(item).Error
}

// UpdateCartItem menyimpan perubahan data CartItem.
func (r *cartRepository) UpdateCartItem(item *models.CartItem) error {
	return r.db.Save(item).Error
}

// DeleteCartItem menghapus CartItem berdasarkan ID.
func (r *cartRepository) DeleteCartItem(itemID uint) error {
	return r.db.Delete(&models.CartItem{}, itemID).Error
}
