package main

import (
	"fmt"
	"log"

	"bookstore-api/config"
	"bookstore-api/controllers"
	"bookstore-api/repositories"
	"bookstore-api/routes"
	"bookstore-api/services"
)

func main() {
	// =====================================================
	// 1. Load Configuration
	// =====================================================
	cfg := config.LoadConfig()

	// =====================================================
	// 2. Connect to Database & Run Auto-Migration
	// =====================================================
	db := config.ConnectDatabase(cfg)

	// =====================================================
	// 3. Initialize Repositories (Data Layer)
	//    Repository bertanggung jawab langsung ke database.
	// =====================================================
	userRepo     := repositories.NewUserRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	bookRepo     := repositories.NewBookRepository(db)
	cartRepo     := repositories.NewCartRepository(db)
	orderRepo    := repositories.NewOrderRepository(db)

	// =====================================================
	// 4. Initialize Services (Business Logic Layer)
	//    Service menggunakan repository melalui interface.
	// =====================================================
	authService     := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiredHours)
	categoryService := services.NewCategoryService(categoryRepo)
	bookService     := services.NewBookService(bookRepo, categoryRepo)
	cartService     := services.NewCartService(cartRepo, bookRepo)
	orderService    := services.NewOrderService(orderRepo, cartRepo, bookRepo)

	// =====================================================
	// 5. Initialize Controllers (Presentation Layer)
	//    Controller menerima HTTP request dan memanggil service.
	// =====================================================
	authController     := controllers.NewAuthController(authService)
	categoryController := controllers.NewCategoryController(categoryService)
	bookController     := controllers.NewBookController(bookService)
	cartController     := controllers.NewCartController(cartService)
	orderController    := controllers.NewOrderController(orderService)

	// =====================================================
	// 6. Setup Router with all routes and middleware
	// =====================================================
	routerDeps := routes.RouterDependencies{
		AuthController:     authController,
		CategoryController: categoryController,
		BookController:     bookController,
		CartController:     cartController,
		OrderController:    orderController,
	}

	router := routes.SetupRouter(routerDeps, cfg.JWTSecret)

	// =====================================================
	// 7. Start HTTP Server
	// =====================================================
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("🚀 Bookstore API server starting on %s (env: %s)", addr, cfg.AppEnv)
	log.Printf("📚 API Base URL: http://localhost%s/api/v1", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
