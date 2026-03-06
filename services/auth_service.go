package services

import (
	"errors"

	"bookstore-api/models"
	"bookstore-api/repositories"
	"bookstore-api/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// RegisterInput adalah DTO (Data Transfer Object) untuk input register.
type RegisterInput struct {
	Name     string `json:"name"     binding:"required,min=2,max=100"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
	Role     string `json:"role"` // ← tambahan
}

// LoginInput adalah DTO untuk input login.
type LoginInput struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse adalah DTO untuk response autentikasi.
type AuthResponse struct {
	User        *models.User `json:"user"`
	AccessToken string       `json:"access_token"`
	TokenType   string       `json:"token_type"`
}

// AuthService mendefinisikan kontrak untuk logika bisnis autentikasi.
type AuthService interface {
	Register(input RegisterInput) (*AuthResponse, error)
	Login(input LoginInput) (*AuthResponse, error)
}

// authService adalah implementasi konkret dari AuthService.
type authService struct {
	userRepo    repositories.UserRepository
	jwtSecret   string
	jwtExpHours int
}

// NewAuthService membuat instance baru authService.
func NewAuthService(userRepo repositories.UserRepository, jwtSecret string, jwtExpHours int) AuthService {
	return &authService{
		userRepo:    userRepo,
		jwtSecret:   jwtSecret,
		jwtExpHours: jwtExpHours,
	}
}

// Register memproses pendaftaran user baru.
func (s *authService) Register(input RegisterInput) (*AuthResponse, error) {
	// Cek apakah email sudah terdaftar
	_, err := s.userRepo.FindByEmail(input.Email)
	if err == nil {
		return nil, errors.New("email already registered")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("failed to check email availability")
	}

	// Hash password menggunakan bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Tentukan role, default user
	userRole := models.RoleUser
	if input.Role == "admin" {
		userRole = models.RoleAdmin
	}

	// Buat user baru
	user := &models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     userRole,
		Phone:    input.Phone,
		Address:  input.Address,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user, s.jwtSecret, s.jwtExpHours)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &AuthResponse{
		User:        user,
		AccessToken: token,
		TokenType:   "Bearer",
	}, nil
}

// Login memproses login user.
func (s *authService) Login(input LoginInput) (*AuthResponse, error) {
	// Cari user berdasarkan email
	user, err := s.userRepo.FindByEmail(input.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("failed to find user")
	}

	// Verifikasi password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user, s.jwtSecret, s.jwtExpHours)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &AuthResponse{
		User:        user,
		AccessToken: token,
		TokenType:   "Bearer",
	}, nil
}
