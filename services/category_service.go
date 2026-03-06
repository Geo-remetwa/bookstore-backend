package services

import (
	"errors"

	"bookstore-api/models"
	"bookstore-api/repositories"
	"bookstore-api/utils"

	"gorm.io/gorm"
)

// CreateCategoryInput adalah DTO untuk input pembuatan kategori.
type CreateCategoryInput struct {
	Name        string `json:"name"        binding:"required,min=2,max=100"`
	Description string `json:"description"`
}

// UpdateCategoryInput adalah DTO untuk input update kategori.
type UpdateCategoryInput struct {
	Name        string `json:"name"        binding:"omitempty,min=2,max=100"`
	Description string `json:"description"`
}

// CategoryService mendefinisikan kontrak untuk logika bisnis kategori.
type CategoryService interface {
	Create(input CreateCategoryInput) (*models.Category, error)
	FindAll() ([]models.Category, error)
	FindByID(id uint) (*models.Category, error)
	Update(id uint, input UpdateCategoryInput) (*models.Category, error)
	Delete(id uint) error
}

// categoryService adalah implementasi konkret dari CategoryService.
type categoryService struct {
	categoryRepo repositories.CategoryRepository
}

// NewCategoryService membuat instance baru categoryService.
func NewCategoryService(categoryRepo repositories.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

// Create membuat kategori baru dengan validasi nama unik dan auto-generate slug.
func (s *categoryService) Create(input CreateCategoryInput) (*models.Category, error) {
	// Cek apakah nama kategori sudah ada
	_, err := s.categoryRepo.FindByName(input.Name)
	if err == nil {
		return nil, errors.New("category name already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("failed to check category name")
	}

	slug := utils.GenerateSlug(input.Name)

	// Pastikan slug unik, tambahkan suffix jika perlu
	if _, err := s.categoryRepo.FindBySlug(slug); err == nil {
		slug = utils.GenerateSlugWithSuffix(input.Name)
	}

	category := &models.Category{
		Name:        input.Name,
		Slug:        slug,
		Description: input.Description,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, errors.New("failed to create category")
	}

	return category, nil
}

// FindAll mengambil semua kategori.
func (s *categoryService) FindAll() ([]models.Category, error) {
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		return nil, errors.New("failed to fetch categories")
	}
	return categories, nil
}

// FindByID mencari kategori berdasarkan ID.
func (s *categoryService) FindByID(id uint) (*models.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, errors.New("failed to fetch category")
	}
	return category, nil
}

// Update mengubah data kategori yang ada.
// Validasi nama unik (kecuali nama milik kategori itu sendiri).
func (s *categoryService) Update(id uint, input UpdateCategoryInput) (*models.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, errors.New("failed to fetch category")
	}

	// Jika nama berubah, validasi keunikan
	if input.Name != "" && input.Name != category.Name {
		existing, err := s.categoryRepo.FindByName(input.Name)
		if err == nil && existing.ID != id {
			return nil, errors.New("category name already exists")
		}
		category.Name = input.Name
		category.Slug = utils.GenerateSlug(input.Name)
	}

	if input.Description != "" {
		category.Description = input.Description
	}

	if err := s.categoryRepo.Update(category); err != nil {
		return nil, errors.New("failed to update category")
	}

	return category, nil
}

// Delete menghapus kategori berdasarkan ID.
// Tidak bisa dihapus jika masih ada buku yang menggunakan kategori ini.
func (s *categoryService) Delete(id uint) error {
	// Pastikan kategori ada
	if _, err := s.categoryRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("category not found")
		}
		return errors.New("failed to fetch category")
	}

	// Cek apakah masih ada buku dalam kategori ini
	count, err := s.categoryRepo.CountBooks(id)
	if err != nil {
		return errors.New("failed to check category books")
	}
	if count > 0 {
		return errors.New("cannot delete category: it still has associated books")
	}

	if err := s.categoryRepo.Delete(id); err != nil {
		return errors.New("failed to delete category")
	}

	return nil
}
