package middleware

import (
	"net/http"
	"strings"

	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// ContextKeyUserID adalah key untuk menyimpan user ID di Gin context.
const ContextKeyUserID = "user_id"

// ContextKeyUserRole adalah key untuk menyimpan role user di Gin context.
const ContextKeyUserRole = "user_role"

// ContextKeyUserEmail adalah key untuk menyimpan email user di Gin context.
const ContextKeyUserEmail = "user_email"

// AuthMiddleware membuat middleware autentikasi JWT.
// Middleware ini memvalidasi Bearer Token dari header Authorization.
// Jika valid, informasi user (ID, Role, Email) disimpan ke dalam Gin context
// untuk digunakan oleh handler selanjutnya.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header is required")
			c.Abort()
			return
		}

		// Validasi format: harus "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization format must be: Bearer <token>")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validasi dan parse JWT token
		claims, err := utils.ValidateToken(tokenString, jwtSecret)
		if err != nil {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token")
			c.Abort()
			return
		}

		// Simpan informasi user ke Gin context agar bisa diakses di handler
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUserRole, string(claims.Role))
		c.Set(ContextKeyUserEmail, claims.Email)

		c.Next()
	}
}

// GetUserIDFromContext mengambil user ID dari Gin context.
// Mengembalikan 0 jika tidak ditemukan.
func GetUserIDFromContext(c *gin.Context) uint {
	userID, exists := c.Get(ContextKeyUserID)
	if !exists {
		return 0
	}
	id, ok := userID.(uint)
	if !ok {
		return 0
	}
	return id
}

// GetUserRoleFromContext mengambil role user dari Gin context.
func GetUserRoleFromContext(c *gin.Context) string {
	role, exists := c.Get(ContextKeyUserRole)
	if !exists {
		return ""
	}
	r, ok := role.(string)
	if !ok {
		return ""
	}
	return r
}
