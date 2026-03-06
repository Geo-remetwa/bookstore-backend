package models

import (
	"time"
)

// UserRole mendefinisikan tipe enum untuk role user.
type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

// User merepresentasikan tabel `users` di database.
//
// Table: users
// Fields:
//   - id         : BIGINT UNSIGNED, Primary Key, Auto Increment
//   - name       : VARCHAR(255), Nama lengkap
//   - email      : VARCHAR(255), UNIQUE, Email untuk login
//   - password   : VARCHAR(255), Bcrypt hash password
//   - role       : ENUM('admin','user'), Default 'user'
//   - phone      : VARCHAR(20), Nullable
//   - address    : TEXT, Nullable
//   - created_at : TIMESTAMP
//   - updated_at : TIMESTAMP
//
// Relations:
//   - HasOne Cart
//   - HasMany Orders
type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"                        json:"id"`
	Name      string    `gorm:"type:varchar(255);not null"                      json:"name"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null"          json:"email"`
	Password  string    `gorm:"type:varchar(255);not null"                      json:"-"`
	Role      UserRole  `gorm:"type:enum('admin','user');default:'user'"        json:"role"`
	Phone     string    `gorm:"type:varchar(20)"                                json:"phone,omitempty"`
	Address   string    `gorm:"type:text"                                       json:"address,omitempty"`
	CreatedAt time.Time `                                                       json:"created_at"`
	UpdatedAt time.Time `                                                       json:"updated_at"`

	// Relations
	Cart   *Cart   `gorm:"foreignKey:UserID"  json:"cart,omitempty"`
	Orders []Order `gorm:"foreignKey:UserID"  json:"orders,omitempty"`
}

func (User) TableName() string {
	return "users"
}

// IsAdmin cek apakah user memiliki role admin.
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}
