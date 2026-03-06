package routes

import (
	"net/http"

	"bookstore-api/controllers"
	"bookstore-api/middleware"

	"github.com/gin-gonic/gin"
)

type RouterDependencies struct {
	AuthController     *controllers.AuthController
	CategoryController *controllers.CategoryController
	BookController     *controllers.BookController
	CartController     *controllers.CartController
	OrderController    *controllers.OrderController
}

func SetupRouter(deps RouterDependencies, jwtSecret string) *gin.Engine {
	router := gin.Default()

	router.Use(corsMiddleware())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "bookstore-api",
		})
	})

	// API v1 prefix
	api := router.Group("/api/v1")

	// =====================================================
	// AUTH ROUTES (Public - tidak perlu token)
	// =====================================================
	auth := api.Group("/auth")
	{
		auth.POST("/register", deps.AuthController.Register)
		auth.POST("/register-admin", deps.AuthController.RegisterAdmin)
		auth.POST("/login", deps.AuthController.Login)

		authProtected := auth.Group("")
		authProtected.Use(middleware.AuthMiddleware(jwtSecret))
		{
			authProtected.GET("/me", deps.AuthController.Me)
		}
	}

	// =====================================================
	// PUBLIC ROUTES (Semua bisa akses, tanpa token)
	// =====================================================
	public := api.Group("")
	{
		public.GET("/categories", deps.CategoryController.GetAll)
		public.GET("/categories/:id", deps.CategoryController.GetByID)

		public.GET("/books", deps.BookController.GetAll)
		public.GET("/books/:id", deps.BookController.GetByID)
	}

	// =====================================================
	// USER ROUTES (Perlu login, semua role)
	// =====================================================
	userRoutes := api.Group("")
	userRoutes.Use(middleware.AuthMiddleware(jwtSecret))
	{
		// Cart routes
		cart := userRoutes.Group("/cart")
		{
			cart.GET("", deps.CartController.GetCart)
			cart.DELETE("", deps.CartController.ClearCart)

			cartItems := cart.Group("/items")
			{
				cartItems.POST("", deps.CartController.AddItem)
				cartItems.PUT("/:id", deps.CartController.UpdateItem)
				cartItems.DELETE("/:id", deps.CartController.RemoveItem)
			}
		}

		// Order routes
		orders := userRoutes.Group("/orders")
		{
			orders.GET("", deps.OrderController.GetOrders)
			orders.POST("/checkout", deps.OrderController.Checkout)
			orders.GET("/:id", deps.OrderController.GetOrderByID)
		}
	}

	// =====================================================
	// ADMIN ROUTES (Perlu login + role admin)
	// =====================================================
	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.AuthMiddleware(jwtSecret))
	adminRoutes.Use(middleware.AdminMiddleware())
	{
		// Admin: Category management
		adminCategories := adminRoutes.Group("/categories")
		{
			adminCategories.POST("", deps.CategoryController.Create)
			adminCategories.PUT("/:id", deps.CategoryController.Update)
			adminCategories.PATCH("/:id", deps.CategoryController.Update)
			adminCategories.DELETE("/:id", deps.CategoryController.Delete)
		}

		// Admin: Order management
		adminOrders := adminRoutes.Group("/orders")
		{
			adminOrders.GET("", deps.OrderController.GetAllOrders)
			adminOrders.GET("/:id", deps.OrderController.GetOrderByIDAdmin)
			adminOrders.PATCH("/:id/status", deps.OrderController.UpdateOrderStatus)
		}

		// Admin: Book management
		adminBooks := adminRoutes.Group("/books")
		{
			adminBooks.POST("", deps.BookController.Create)
			adminBooks.PUT("/:id", deps.BookController.Update)
			adminBooks.PATCH("/:id", deps.BookController.Update)
			adminBooks.DELETE("/:id", deps.BookController.Delete)
		}
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Endpoint not found",
		})
	})

	return router
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
