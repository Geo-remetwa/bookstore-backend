package repositories

import (
	"bookstore-api/models"
	"bookstore-api/utils"

	"gorm.io/gorm"
)

// BookFilter menyimpan parameter filter dan search untuk query buku.
type BookFilter struct {
	Search     string
	CategoryID uint
	InStock    bool
	SortBy     string
	SortOrder  string
}

// BookRepository mendefinisikan kontrak untuk operasi database Book.
type BookRepository interface {
	Create(book *models.Book) error
	FindAll(filter BookFilter, pagination utils.PaginationParams) ([]models.Book, int64, error)
	FindByID(id uint) (*models.Book, error)
	FindBySlug(slug string) (*models.Book, error)
	FindByISBN(isbn string) (*models.Book, error)
	Update(book *models.Book) error
	Delete(id uint) error
	DecrementStock(bookID uint, quantity uint) error
}

// bookRepository adalah implementasi konkret dari BookRepository.
type bookRepository struct {
	db *gorm.DB
}

// NewBookRepository membuat instance baru bookRepository.
func NewBookRepository(db *gorm.DB) BookRepository {
	return &bookRepository{db: db}
}

// Create menyimpan buku baru ke database.
func (r *bookRepository) Create(book *models.Book) error {
	return r.db.Create(book).Error
}

// FindAll mengambil daftar buku dengan filter, search, sorting, dan pagination.
// Mengembalikan slice buku, total count, dan error.
func (r *bookRepository) FindAll(filter BookFilter, pagination utils.PaginationParams) ([]models.Book, int64, error) {
	var books []models.Book
	var total int64

	// Mulai query dengan preload category
	query := r.db.Model(&models.Book{}).Preload("Category")

	// Filter pencarian: judul, penulis, atau ISBN
	if filter.Search != "" {
		searchPattern := "%" + filter.Search + "%"
		query = query.Where(
			"title LIKE ? OR author LIKE ? OR isbn LIKE ?",
			searchPattern, searchPattern, searchPattern,
		)
	}

	// Filter berdasarkan kategori
	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}

	// Filter hanya buku yang ada stok
	if filter.InStock {
		query = query.Where("stock > 0")
	}

	// Hitung total data sebelum pagination (untuk meta)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	allowedSortFields := map[string]bool{"title": true, "price": true, "created_at": true, "stock": true}
	sortBy := "created_at"
	if allowedSortFields[filter.SortBy] {
		sortBy = filter.SortBy
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query = query.Order(sortBy + " " + sortOrder)

	// Pagination
	if err := query.Limit(pagination.PerPage).Offset(pagination.Offset).Find(&books).Error; err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

// FindByID mencari buku berdasarkan ID beserta data kategorinya.
func (r *bookRepository) FindByID(id uint) (*models.Book, error) {
	var book models.Book
	if err := r.db.Preload("Category").First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

// FindBySlug mencari buku berdasarkan slug.
func (r *bookRepository) FindBySlug(slug string) (*models.Book, error) {
	var book models.Book
	if err := r.db.Preload("Category").Where("slug = ?", slug).First(&book).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

// FindByISBN mencari buku berdasarkan ISBN.
func (r *bookRepository) FindByISBN(isbn string) (*models.Book, error) {
	var book models.Book
	if err := r.db.Where("isbn = ?", isbn).First(&book).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

// Update menyimpan perubahan data buku ke database.
func (r *bookRepository) Update(book *models.Book) error {
	return r.db.Save(book).Error
}

// Delete menghapus buku berdasarkan ID.
func (r *bookRepository) Delete(id uint) error {
	return r.db.Delete(&models.Book{}, id).Error
}

// DecrementStock mengurangi stok buku secara atomik menggunakan SQL UPDATE.
// Menggunakan raw UPDATE agar thread-safe dan mencegah race condition.
func (r *bookRepository) DecrementStock(bookID uint, quantity uint) error {
	result := r.db.Model(&models.Book{}).
		Where("id = ? AND stock >= ?", bookID, quantity).
		UpdateColumn("stock", gorm.Expr("stock - ?", quantity))

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
