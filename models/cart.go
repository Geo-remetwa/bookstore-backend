package models

import (
	"time"
)

// Cart merepresentasikan tabel `carts` di database.
// Setiap user hanya memiliki satu cart (one-to-one).
//
// Table: carts
// Fields:
//   - id         : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - user_id    : BIGINT UNSIGNED, UNIQUE, Foreign Key -> users.id
//   - created_at : TIMESTAMP
//   - updated_at : TIMESTAMP
//
// Relations:
//   - BelongsTo User
//   - HasMany CartItems
type Cart struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"    json:"id"`
	UserID    uint      `gorm:"uniqueIndex;not null"        json:"user_id"`
	CreatedAt time.Time `                                   json:"created_at"`
	UpdatedAt time.Time `                                   json:"updated_at"`

	// Relations
	User      User       `gorm:"foreignKey:UserID"   json:"user,omitempty"`
	CartItems []CartItem `gorm:"foreignKey:CartID"   json:"items,omitempty"`
}

func (Cart) TableName() string {
	return "carts"
}

// CartItem merepresentasikan tabel `cart_items` di database.
//
// Table: cart_items
// Fields:
//   - id         : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - cart_id    : BIGINT UNSIGNED, Foreign Key -> carts.id
//   - book_id    : BIGINT UNSIGNED, Foreign Key -> books.id
//   - quantity   : INT UNSIGNED, Default 1
//   - created_at : TIMESTAMP
//   - updated_at : TIMESTAMP
//
// Constraints:
//   - UNIQUE (cart_id, book_id) — satu buku hanya 1x per cart
//
// Relations:
//   - BelongsTo Cart
//   - BelongsTo Book
type CartItem struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"                           json:"id"`
	CartID    uint      `gorm:"not null;uniqueIndex:idx_cart_book"                  json:"cart_id"`
	BookID    uint      `gorm:"not null;uniqueIndex:idx_cart_book"                  json:"book_id"`
	Quantity  uint      `gorm:"type:int unsigned;default:1;not null"               json:"quantity"`
	CreatedAt time.Time `                                                           json:"created_at"`
	UpdatedAt time.Time `                                                           json:"updated_at"`

	// Relations
	Cart Cart `gorm:"foreignKey:CartID" json:"-"`
	Book Book `gorm:"foreignKey:BookID" json:"book,omitempty"`
}

func (CartItem) TableName() string {
	return "cart_items"
}
