package repositories

import (
	"bookstore-api/models"

	"gorm.io/gorm"
)

// OrderRepository mendefinisikan kontrak untuk operasi database Order.
type OrderRepository interface {
	Create(order *models.Order) error
	CreateOrderItem(item *models.OrderItem) error
	FindAllByUserID(userID uint, page, perPage int) ([]models.Order, int64, error)
	FindAll(page, perPage int) ([]models.Order, int64, error)
	FindByID(id uint) (*models.Order, error)
	FindByIDAndUserID(id, userID uint) (*models.Order, error)
	UpdateStatus(id uint, status models.OrderStatus) error
}

// orderRepository adalah implementasi konkret dari OrderRepository.
type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository membuat instance baru orderRepository.
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create menyimpan order baru ke database.
func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

// CreateOrderItem menyimpan satu OrderItem ke database.
func (r *orderRepository) CreateOrderItem(item *models.OrderItem) error {
	return r.db.Create(item).Error
}

// FindAllByUserID mengambil semua order milik user dengan pagination.
func (r *orderRepository) FindAllByUserID(userID uint, page, perPage int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	offset := (page - 1) * perPage

	if err := r.db.Model(&models.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Where("user_id = ?", userID).
		Preload("User").
		Preload("OrderItems.Book.Category").
		Order("created_at DESC").
		Limit(perPage).
		Offset(offset).
		Find(&orders).Error

	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// FindAll mengambil semua order dari semua user (admin only).
func (r *orderRepository) FindAll(page, perPage int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	offset := (page - 1) * perPage

	if err := r.db.Model(&models.Order{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Preload("User").
		Preload("OrderItems.Book.Category").
		Order("created_at DESC").
		Limit(perPage).
		Offset(offset).
		Find(&orders).Error

	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// FindByID mencari order berdasarkan ID beserta semua items-nya.
func (r *orderRepository) FindByID(id uint) (*models.Order, error) {
	var order models.Order
	err := r.db.
		Preload("User").
		Preload("OrderItems.Book.Category").
		First(&order, id).Error

	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByIDAndUserID mencari order berdasarkan ID dan memastikan order milik user tersebut.
func (r *orderRepository) FindByIDAndUserID(id, userID uint) (*models.Order, error) {
	var order models.Order
	err := r.db.
		Where("id = ? AND user_id = ?", id, userID).
		Preload("User").
		Preload("OrderItems.Book.Category").
		First(&order).Error

	if err != nil {
		return nil, err
	}
	return &order, nil
}

// UpdateStatus mengubah status order.
func (r *orderRepository) UpdateStatus(id uint, status models.OrderStatus) error {
	return r.db.Model(&models.Order{}).
		Where("id = ?", id).
		Update("status", status).Error
}
