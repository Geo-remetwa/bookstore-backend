package config

import (
	"log"

	"bookstore-api/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectDatabase membuat koneksi ke MySQL menggunakan GORM.
// Mengembalikan *gorm.DB instance yang siap digunakan.
func ConnectDatabase(cfg *Config) *gorm.DB {
	// Konfigurasi GORM logger
	gormLogger := logger.Default.LogMode(logger.Silent)
	if cfg.AppEnv == "development" {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Konfigurasi connection pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	// Auto-migrate semua tabel berdasarkan urutan dependency
	// Urutan penting: tabel yang di-reference harus dibuat lebih dulu
	err = db.AutoMigrate(
		&models.User{},        // 1. Users (independent)
		&models.Category{},    // 2. Categories (independent)
		&models.Book{},        // 3. Books (depends: categories)
		&models.Cart{},        // 4. Carts (depends: users)
		&models.CartItem{},    // 5. CartItems (depends: carts, books)
		&models.Order{},       // 6. Orders (depends: users)
		&models.OrderItem{},   // 7. OrderItems (depends: orders, books)
	)
	if err != nil {
		log.Fatalf("Failed to run auto-migration: %v", err)
	}

	log.Println("✅ Database connected and migration completed.")
	return db
}
