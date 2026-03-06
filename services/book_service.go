package services

import (
	"errors"
	"time"

	"bookstore-api/models"
	"bookstore-api/repositories"
	"bookstore-api/utils"

	"gorm.io/gorm"
)

// CreateBookInput adalah DTO untuk input pembuatan buku.
type CreateBookInput struct {
	CategoryID  uint    `json:"category_id"  binding:"required"`
	Title       string  `json:"title"        binding:"required,min=1,max=255"`
	Author      string  `json:"author"       binding:"required,min=1,max=255"`
	Publisher   string  `json:"publisher"    binding:"required,min=1,max=255"`
	ISBN        string  `json:"isbn"`
	Description string  `json:"description"`
	Price       float64 `json:"price"        binding:"required,gt=0"`
	Stock       uint    `json:"stock"        binding:"gte=0"`
	CoverImage  string  `json:"cover_image"`
	PublishedAt string  `json:"published_at"`
}

// UpdateBookInput adalah DTO untuk input update buku.
type UpdateBookInput struct {
	CategoryID  uint    `json:"category_id"`
	Title       string  `json:"title"        binding:"omitempty,min=1,max=255"`
	Author      string  `json:"author"       binding:"omitempty,min=1,max=255"`
	Publisher   string  `json:"publisher"    binding:"omitempty,min=1,max=255"`
	ISBN        string  `json:"isbn"`
	Description string  `json:"description"`
	Price       float64 `json:"price"        binding:"omitempty,gt=0"`
	Stock       *uint   `json:"stock"`
	CoverImage  string  `json:"cover_image"`
	PublishedAt string  `json:"published_at"`
}

// BookListInput adalah DTO untuk parameter list buku.
type BookListInput struct {
	Search     string
	CategoryID uint
	InStock    bool
	SortBy     string
	SortOrder  string
	Page       int
	PerPage    int
}

// BookListResult adalah DTO untuk hasil list buku dengan pagination.
type BookListResult struct {
	Books []models.Book
	Total int64
}

// BookService mendefinisikan kontrak untuk logika bisnis buku.
type BookService interface {
	Create(input CreateBookInput) (*models.Book, error)
	FindAll(input BookListInput) (*BookListResult, error)
	FindByID(id uint) (*models.Book, error)
	Update(id uint, input UpdateBookInput) (*models.Book, error)
	Delete(id uint) error
}

// bookService adalah implementasi konkret dari BookService.
type bookService struct {
	bookRepo     repositories.BookRepository
	categoryRepo repositories.CategoryRepository
}

// NewBookService membuat instance baru bookService.
func NewBookService(bookRepo repositories.BookRepository, categoryRepo repositories.CategoryRepository) BookService {
	return &bookService{
		bookRepo:     bookRepo,
		categoryRepo: categoryRepo,
	}
}

// Create membuat buku baru dengan validasi dan auto-generate slug.
func (s *bookService) Create(input CreateBookInput) (*models.Book, error) {
	// Validasi kategori ada
	if _, err := s.categoryRepo.FindByID(input.CategoryID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, errors.New("failed to validate category")
	}

	// Validasi ISBN unik jika diisi
	if input.ISBN != "" {
		if _, err := s.bookRepo.FindByISBN(input.ISBN); err == nil {
			return nil, errors.New("ISBN already used by another book")
		}
	}

	// Generate slug unik dari judul
	slug := utils.GenerateSlugWithSuffix(input.Title)

	book := &models.Book{
		CategoryID:  input.CategoryID,
		Title:       input.Title,
		Slug:        slug,
		Author:      input.Author,
		Publisher:   input.Publisher,
		ISBN:        input.ISBN,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		CoverImage:  input.CoverImage,
	}

	// Parse tanggal published_at jika diisi
	if input.PublishedAt != "" {
		t, err := time.Parse("2006-01-02", input.PublishedAt)
		if err != nil {
			return nil, errors.New("invalid published_at format, use YYYY-MM-DD")
		}
		book.PublishedAt = &t
	}

	if err := s.bookRepo.Create(book); err != nil {
		return nil, errors.New("failed to create book")
	}

	// Reload dengan relasi category
	return s.bookRepo.FindByID(book.ID)
}

// FindAll mengambil daftar buku dengan filter, search, dan pagination.
func (s *bookService) FindAll(input BookListInput) (*BookListResult, error) {
	filter := repositories.BookFilter{
		Search:     input.Search,
		CategoryID: input.CategoryID,
		InStock:    input.InStock,
		SortBy:     input.SortBy,
		SortOrder:  input.SortOrder,
	}

	pagination := utils.PaginationParams{
		Page:    input.Page,
		PerPage: input.PerPage,
		Offset:  (input.Page - 1) * input.PerPage,
	}

	books, total, err := s.bookRepo.FindAll(filter, pagination)
	if err != nil {
		return nil, errors.New("failed to fetch books")
	}

	return &BookListResult{Books: books, Total: total}, nil
}

// FindByID mencari buku berdasarkan ID.
func (s *bookService) FindByID(id uint) (*models.Book, error) {
	book, err := s.bookRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("book not found")
		}
		return nil, errors.New("failed to fetch book")
	}
	return book, nil
}

// Update mengubah data buku yang ada.
func (s *bookService) Update(id uint, input UpdateBookInput) (*models.Book, error) {
	book, err := s.bookRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("book not found")
		}
		return nil, errors.New("failed to fetch book")
	}

	// Validasi kategori baru jika diubah
	if input.CategoryID > 0 {
		if _, err := s.categoryRepo.FindByID(input.CategoryID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			return nil, errors.New("failed to validate category")
		}
		book.CategoryID = input.CategoryID
	}

	// Update field yang diisi
	if input.Title != "" {
		book.Title = input.Title
		book.Slug = utils.GenerateSlugWithSuffix(input.Title)
	}
	if input.Author != "" {
		book.Author = input.Author
	}
	if input.Publisher != "" {
		book.Publisher = input.Publisher
	}
	if input.ISBN != "" && input.ISBN != book.ISBN {
		// Validasi ISBN unik
		existing, err := s.bookRepo.FindByISBN(input.ISBN)
		if err == nil && existing.ID != id {
			return nil, errors.New("ISBN already used by another book")
		}
		book.ISBN = input.ISBN
	}
	if input.Description != "" {
		book.Description = input.Description
	}
	if input.Price > 0 {
		book.Price = input.Price
	}
	if input.Stock != nil {
		book.Stock = *input.Stock
	}
	if input.CoverImage != "" {
		book.CoverImage = input.CoverImage
	}
	if input.PublishedAt != "" {
		t, err := time.Parse("2006-01-02", input.PublishedAt)
		if err != nil {
			return nil, errors.New("invalid published_at format, use YYYY-MM-DD")
		}
		book.PublishedAt = &t
	}

	if err := s.bookRepo.Update(book); err != nil {
		return nil, errors.New("failed to update book")
	}

	return s.bookRepo.FindByID(book.ID)
}

// Delete menghapus buku berdasarkan ID.
func (s *bookService) Delete(id uint) error {
	if _, err := s.bookRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("book not found")
		}
		return errors.New("failed to fetch book")
	}

	if err := s.bookRepo.Delete(id); err != nil {
		return errors.New("failed to delete book")
	}
	return nil
}
