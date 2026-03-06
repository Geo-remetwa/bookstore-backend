package models

import (
	"time"
)

// Category merepresentasikan tabel `categories` di database.
//
// Table: categories
// Fields:
//   - id          : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - name        : VARCHAR(255), UNIQUE, Nama kategori
//   - slug        : VARCHAR(255), UNIQUE, URL-friendly name
//   - description : TEXT, Nullable
//   - created_at  : TIMESTAMP
//   - updated_at  : TIMESTAMP
//
// Relations:
//   - HasMany Books
type Category struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"                       json:"id"`
	Name        string    `gorm:"type:varchar(255);uniqueIndex;not null"         json:"name"`
	Slug        string    `gorm:"type:varchar(255);uniqueIndex;not null"         json:"slug"`
	Description string    `gorm:"type:text"                                      json:"description,omitempty"`
	CreatedAt   time.Time `                                                      json:"created_at"`
	UpdatedAt   time.Time `                                                      json:"updated_at"`

	// Relations
	Books []Book `gorm:"foreignKey:CategoryID" json:"books,omitempty"`
}

func (Category) TableName() string {
	return "categories"
}
