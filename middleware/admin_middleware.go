package middleware

import (
	"net/http"

	"bookstore-api/models"
	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// AdminMiddleware memastikan hanya user dengan role 'admin' yang dapat mengakses route.
// Middleware ini harus digunakan SETELAH AuthMiddleware karena bergantung pada
// informasi user yang sudah disimpan di Gin context oleh AuthMiddleware.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRoleFromContext(c)

		if role == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized: user not authenticated")
			c.Abort()
			return
		}

		if role != string(models.RoleAdmin) {
			utils.ErrorResponse(c, http.StatusForbidden, "Forbidden: admin access required")
			c.Abort()
			return
		}

		c.Next()
	}
}
