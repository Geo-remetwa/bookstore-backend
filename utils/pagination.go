package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// PaginationParams menyimpan parameter pagination dari query string.
type PaginationParams struct {
	Page    int
	PerPage int
	Offset  int
}

// GetPaginationParams membaca dan memvalidasi parameter pagination dari query string.
// Default: page=1, per_page=12, max per_page=100
func GetPaginationParams(c *gin.Context) PaginationParams {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "12"))
	if err != nil || perPage < 1 {
		perPage = 12
	}
	// Batasi maksimal 100 per halaman untuk mencegah load berlebih
	if perPage > 100 {
		perPage = 100
	}

	offset := (page - 1) * perPage

	return PaginationParams{
		Page:    page,
		PerPage: perPage,
		Offset:  offset,
	}
}
