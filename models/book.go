package models

import (
	"time"
)

// Book merepresentasikan tabel `books` di database.
//
// Table: books
// Fields:
//   - id           : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - category_id  : BIGINT UNSIGNED, Foreign Key -> categories.id
//   - title        : VARCHAR(255), Judul buku
//   - slug         : VARCHAR(255), UNIQUE, URL-friendly title
//   - author       : VARCHAR(255), Nama penulis
//   - publisher    : VARCHAR(255), Nama penerbit
//   - isbn         : VARCHAR(20), UNIQUE, Nullable
//   - description  : TEXT, Nullable
//   - price        : DECIMAL(12,2), Harga buku
//   - stock        : INT UNSIGNED, Default 0
//   - cover_image  : VARCHAR(255), Nullable, URL/path cover
//   - published_at : DATE, Nullable
//   - created_at   : TIMESTAMP
//   - updated_at   : TIMESTAMP
//
// Relations:
//   - BelongsTo Category
//   - HasMany CartItems
//   - HasMany OrderItems
type Book struct {
	ID          uint       `gorm:"primaryKey;autoIncrement"                       json:"id"`
	CategoryID  uint       `gorm:"not null;index"                                 json:"category_id"`
	Title       string     `gorm:"type:varchar(255);not null;index"               json:"title"`
	Slug        string     `gorm:"type:varchar(255);uniqueIndex;not null"         json:"slug"`
	Author      string     `gorm:"type:varchar(255);not null"                     json:"author"`
	Publisher   string     `gorm:"type:varchar(255);not null"                     json:"publisher"`
	ISBN        string     `gorm:"type:varchar(20);uniqueIndex"                   json:"isbn,omitempty"`
	Description string     `gorm:"type:text"                                      json:"description,omitempty"`
	Price       float64    `gorm:"type:decimal(12,2);not null"                    json:"price"`
	Stock       uint       `gorm:"type:int unsigned;default:0;not null"           json:"stock"`
	CoverImage  string     `gorm:"type:varchar(255)"                              json:"cover_image,omitempty"`
	PublishedAt *time.Time `gorm:"type:date"                                      json:"published_at,omitempty"`
	CreatedAt   time.Time  `                                                      json:"created_at"`
	UpdatedAt   time.Time  `                                                      json:"updated_at"`

	// Relations
	Category   Category    `gorm:"foreignKey:CategoryID"  json:"category,omitempty"`
	CartItems  []CartItem  `gorm:"foreignKey:BookID"      json:"-"`
	OrderItems []OrderItem `gorm:"foreignKey:BookID"      json:"-"`
}

func (Book) TableName() string {
	return "books"
}

// HasEnoughStock memeriksa apakah stok buku mencukupi untuk quantity tertentu.
func (b *Book) HasEnoughStock(quantity uint) bool {
	return b.Stock >= quantity
}
