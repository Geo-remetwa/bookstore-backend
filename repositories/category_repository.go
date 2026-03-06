package repositories

import (
	"bookstore-api/models"

	"gorm.io/gorm"
)

// CategoryRepository mendefinisikan kontrak untuk operasi database Category.
type CategoryRepository interface {
	Create(category *models.Category) error
	FindAll() ([]models.Category, error)
	FindByID(id uint) (*models.Category, error)
	FindByName(name string) (*models.Category, error)
	FindBySlug(slug string) (*models.Category, error)
	Update(category *models.Category) error
	Delete(id uint) error
	CountBooks(id uint) (int64, error)
}

// categoryRepository adalah implementasi konkret dari CategoryRepository.
type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository membuat instance baru categoryRepository.
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

// Create menyimpan kategori baru ke database.
func (r *categoryRepository) Create(category *models.Category) error {
	return r.db.Create(category).Error
}

// FindAll mengambil semua kategori diurutkan berdasarkan nama.
func (r *categoryRepository) FindAll() ([]models.Category, error) {
	var categories []models.Category
	if err := r.db.Order("name ASC").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

// FindByID mencari kategori berdasarkan ID.
func (r *categoryRepository) FindByID(id uint) (*models.Category, error) {
	var category models.Category
	if err := r.db.First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// FindByName mencari kategori berdasarkan nama (exact match).
func (r *categoryRepository) FindByName(name string) (*models.Category, error) {
	var category models.Category
	if err := r.db.Where("name = ?", name).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// FindBySlug mencari kategori berdasarkan slug.
func (r *categoryRepository) FindBySlug(slug string) (*models.Category, error) {
	var category models.Category
	if err := r.db.Where("slug = ?", slug).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// Update menyimpan perubahan data kategori ke database.
func (r *categoryRepository) Update(category *models.Category) error {
	return r.db.Save(category).Error
}

// Delete menghapus kategori berdasarkan ID.
func (r *categoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.Category{}, id).Error
}

// CountBooks menghitung jumlah buku dalam kategori tertentu.
// Digunakan untuk validasi sebelum menghapus kategori.
func (r *categoryRepository) CountBooks(id uint) (int64, error) {
	var count int64
	if err := r.db.Model(&models.Book{}).Where("category_id = ?", id).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
