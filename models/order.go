package models

import (
	"time"
)

// OrderStatus mendefinisikan tipe enum untuk status order.
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

// Order merepresentasikan tabel `orders` di database.
//
// Table: orders
// Fields:
//   - id               : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - user_id          : BIGINT UNSIGNED, Foreign Key -> users.id
//   - order_number     : VARCHAR(50), UNIQUE, Format: ORD-YYYYMMDD-XXXXXX
//   - status           : ENUM('pending','processing','shipped','delivered','cancelled')
//   - total_price      : DECIMAL(12,2)
//   - shipping_name    : VARCHAR(255)
//   - shipping_phone   : VARCHAR(20)
//   - shipping_address : TEXT
//   - notes            : TEXT, Nullable
//   - created_at       : TIMESTAMP
//   - updated_at       : TIMESTAMP
//
// Relations:
//   - BelongsTo User
//   - HasMany OrderItems
type Order struct {
	ID              uint        `gorm:"primaryKey;autoIncrement"                                                json:"id"`
	UserID          uint        `gorm:"not null;index"                                                          json:"user_id"`
	OrderNumber     string      `gorm:"type:varchar(50);uniqueIndex;not null"                                   json:"order_number"`
	Status          OrderStatus `gorm:"type:enum('pending','processing','shipped','delivered','cancelled');default:'pending'" json:"status"`
	TotalPrice      float64     `gorm:"type:decimal(12,2);not null"                                             json:"total_price"`
	ShippingName    string      `gorm:"type:varchar(255);not null"                                              json:"shipping_name"`
	ShippingPhone   string      `gorm:"type:varchar(20);not null"                                               json:"shipping_phone"`
	ShippingAddress string      `gorm:"type:text;not null"                                                      json:"shipping_address"`
	Notes           string      `gorm:"type:text"                                                               json:"notes,omitempty"`
	CreatedAt       time.Time   `                                                                               json:"created_at"`
	UpdatedAt       time.Time   `                                                                               json:"updated_at"`

	// Relations
	User       User        `gorm:"foreignKey:UserID"   json:"user,omitempty"`
	OrderItems []OrderItem `gorm:"foreignKey:OrderID"  json:"items,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}

// OrderItem merepresentasikan tabel `order_items` di database.
//
// Table: order_items
// Fields:
//   - id       : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - order_id : BIGINT UNSIGNED, Foreign Key -> orders.id
//   - book_id  : BIGINT UNSIGNED, Foreign Key -> books.id
//   - title    : VARCHAR(255), Snapshot judul saat checkout
//   - author   : VARCHAR(255), Snapshot penulis saat checkout
//   - price    : DECIMAL(12,2), Snapshot harga saat checkout
//   - quantity : INT UNSIGNED
//   - subtotal : DECIMAL(12,2), price * quantity
//
// Notes:
//   - title, author, price di-snapshot agar tidak berubah meski data buku diupdate.
//
// Relations:
//   - BelongsTo Order
//   - BelongsTo Book
type OrderItem struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"              json:"id"`
	OrderID   uint      `gorm:"not null;index"                        json:"order_id"`
	BookID    uint      `gorm:"not null"                              json:"book_id"`
	Title     string    `gorm:"type:varchar(255);not null"            json:"title"`
	Author    string    `gorm:"type:varchar(255);not null"            json:"author"`
	Price     float64   `gorm:"type:decimal(12,2);not null"          json:"price"`
	Quantity  uint      `gorm:"type:int unsigned;not null"            json:"quantity"`
	Subtotal  float64   `gorm:"type:decimal(12,2);not null"          json:"subtotal"`
	CreatedAt time.Time `                                             json:"created_at"`
	UpdatedAt time.Time `                                             json:"updated_at"`

	// Relations
	Order Order `gorm:"foreignKey:OrderID" json:"-"`
	Book  Book  `gorm:"foreignKey:BookID"  json:"book,omitempty"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
