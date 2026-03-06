package repositories

import (
	"bookstore-api/models"

	"gorm.io/gorm"
)

// UserRepository mendefinisikan kontrak (interface) untuk operasi database User.
// Penggunaan interface memudahkan testing dengan mock.
type UserRepository interface {
	Create(user *models.User) error
	FindByID(id uint) (*models.User, error)
	FindByEmail(email string) (*models.User, error)
	Update(user *models.User) error
}

// userRepository adalah implementasi konkret dari UserRepository.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository membuat instance baru userRepository.
// Menggunakan dependency injection dengan menerima *gorm.DB.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create menyimpan user baru ke database.
func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

// FindByID mencari user berdasarkan ID.
// Mengembalikan gorm.ErrRecordNotFound jika tidak ada.
func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail mencari user berdasarkan email (case-insensitive via MySQL).
// Digunakan saat proses login dan validasi register.
func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Update menyimpan perubahan data user ke database.
func (r *userRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}
