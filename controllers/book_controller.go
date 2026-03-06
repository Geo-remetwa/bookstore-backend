package controllers

import (
	"net/http"
	"strconv"

	"bookstore-api/services"
	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// BookController menangani semua request terkait buku.
type BookController struct {
	bookService services.BookService
}

// NewBookController membuat instance baru BookController.
func NewBookController(bookService services.BookService) *BookController {
	return &BookController{bookService: bookService}
}

// GetAll godoc
// @Summary      Daftar buku
// @Description  Mengambil daftar buku dengan search, filter, sorting, dan pagination
// @Tags         books
// @Produce      json
// @Param        search      query  string  false  "Cari judul/penulis/isbn"
// @Param        category_id query  int     false  "Filter by category ID"
// @Param        in_stock    query  bool    false  "Hanya tampilkan buku yang ada stok"
// @Param        sort_by     query  string  false  "Kolom sorting: title|price|created_at|stock"
// @Param        sort_order  query  string  false  "Arah sorting: asc|desc"
// @Param        page        query  int     false  "Nomor halaman (default: 1)"
// @Param        per_page    query  int     false  "Jumlah per halaman (default: 12, max: 100)"
// @Success      200         {object}  utils.APIResponse
// @Router       /books [get]
func (ctrl *BookController) GetAll(c *gin.Context) {
	pagination := utils.GetPaginationParams(c)

	// Parse category_id dari query string
	var categoryID uint
	if catIDStr := c.Query("category_id"); catIDStr != "" {
		if id, err := strconv.ParseUint(catIDStr, 10, 64); err == nil {
			categoryID = uint(id)
		}
	}

	input := services.BookListInput{
		Search:     c.Query("search"),
		CategoryID: categoryID,
		InStock:    c.Query("in_stock") == "true",
		SortBy:     c.DefaultQuery("sort_by", "created_at"),
		SortOrder:  c.DefaultQuery("sort_order", "desc"),
		Page:       pagination.Page,
		PerPage:    pagination.PerPage,
	}

	result, err := ctrl.bookService.FindAll(input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	meta := utils.CalculatePaginationMeta(pagination.Page, pagination.PerPage, result.Total)
	utils.PaginatedSuccessResponse(c, "Books retrieved successfully", result.Books, meta)
}

// GetByID godoc
// @Summary      Detail buku
// @Description  Mengambil detail satu buku berdasarkan ID
// @Tags         books
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /books/{id} [get]
func (ctrl *BookController) GetByID(c *gin.Context) {
	id, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid book ID")
		return
	}

	book, err := ctrl.bookService.FindByID(id)
	if err != nil {
		if err.Error() == "book not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Book retrieved successfully", book)
}

// Create godoc
// @Summary      Tambah buku baru (Admin)
// @Description  Menambahkan buku baru ke toko — hanya admin
// @Tags         books
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      services.CreateBookInput  true  "Book data"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Router       /admin/books [post]
func (ctrl *BookController) Create(c *gin.Context) {
	var input services.CreateBookInput

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	book, err := ctrl.bookService.Create(input)
	if err != nil {
		switch err.Error() {
		case "category not found":
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		case "ISBN already used by another book":
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
		case "invalid published_at format, use YYYY-MM-DD":
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Book created successfully", book)
}

// Update godoc
// @Summary      Update buku (Admin)
// @Description  Mengubah data buku — hanya admin
// @Tags         books
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                       true  "Book ID"
// @Param        body  body      services.UpdateBookInput  true  "Book data"
// @Success      200   {object}  utils.APIResponse
// @Failure      404   {object}  utils.APIResponse
// @Router       /admin/books/{id} [put]
func (ctrl *BookController) Update(c *gin.Context) {
	id, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid book ID")
		return
	}

	var input services.UpdateBookInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	book, err := ctrl.bookService.Update(id, input)
	if err != nil {
		switch err.Error() {
		case "book not found":
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		case "category not found":
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		case "ISBN already used by another book":
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Book updated successfully", book)
}

// Delete godoc
// @Summary      Hapus buku (Admin)
// @Description  Menghapus buku dari toko — hanya admin
// @Tags         books
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /admin/books/{id} [delete]
func (ctrl *BookController) Delete(c *gin.Context) {
	id, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid book ID")
		return
	}

	if err := ctrl.bookService.Delete(id); err != nil {
		if err.Error() == "book not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Book deleted successfully", nil)
}
