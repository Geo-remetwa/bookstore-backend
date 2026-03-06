package controllers

import (
	"net/http"

	"bookstore-api/services"
	"bookstore-api/utils"

	"github.com/gin-gonic/gin"
)

// CategoryController menangani semua request terkait kategori.
type CategoryController struct {
	categoryService services.CategoryService
}

// NewCategoryController membuat instance baru CategoryController.
func NewCategoryController(categoryService services.CategoryService) *CategoryController {
	return &CategoryController{categoryService: categoryService}
}

// GetAll godoc
// @Summary      Daftar semua kategori
// @Description  Mengambil semua kategori yang tersedia
// @Tags         categories
// @Produce      json
// @Success      200  {object}  utils.APIResponse
// @Router       /categories [get]
func (ctrl *CategoryController) GetAll(c *gin.Context) {
	categories, err := ctrl.categoryService.FindAll()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Categories retrieved successfully", categories)
}

// GetByID godoc
// @Summary      Detail kategori
// @Description  Mengambil detail satu kategori berdasarkan ID
// @Tags         categories
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /categories/{id} [get]
func (ctrl *CategoryController) GetByID(c *gin.Context) {
	id, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := ctrl.categoryService.FindByID(id)
	if err != nil {
		if err.Error() == "category not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category retrieved successfully", category)
}

// Create godoc
// @Summary      Buat kategori baru (Admin)
// @Description  Membuat kategori baru — hanya admin
// @Tags         categories
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      services.CreateCategoryInput  true  "Category data"
// @Success      201   {object}  utils.APIResponse
// @Failure      400   {object}  utils.APIResponse
// @Failure      409   {object}  utils.APIResponse
// @Router       /admin/categories [post]
func (ctrl *CategoryController) Create(c *gin.Context) {
	var input services.CreateCategoryInput

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	category, err := ctrl.categoryService.Create(input)
	if err != nil {
		if err.Error() == "category name already exists" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Category created successfully", category)
}

// Update godoc
// @Summary      Update kategori (Admin)
// @Description  Mengubah data kategori — hanya admin
// @Tags         categories
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                           true  "Category ID"
// @Param        body  body      services.UpdateCategoryInput  true  "Category data"
// @Success      200   {object}  utils.APIResponse
// @Failure      404   {object}  utils.APIResponse
// @Router       /admin/categories/{id} [put]
func (ctrl *CategoryController) Update(c *gin.Context) {
	id, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var input services.UpdateCategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "Validation failed", formatValidationErrors(err))
		return
	}

	category, err := ctrl.categoryService.Update(id, input)
	if err != nil {
		if err.Error() == "category not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		if err.Error() == "category name already exists" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category updated successfully", category)
}

// Delete godoc
// @Summary      Hapus kategori (Admin)
// @Description  Menghapus kategori — hanya admin, tidak bisa jika masih ada buku
// @Tags         categories
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Failure      422  {object}  utils.APIResponse
// @Router       /admin/categories/{id} [delete]
func (ctrl *CategoryController) Delete(c *gin.Context) {
	id, ok := getUintParam(c, "id")
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	if err := ctrl.categoryService.Delete(id); err != nil {
		if err.Error() == "category not found" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error())
			return
		}
		if err.Error() == "cannot delete category: it still has associated books" {
			utils.ErrorResponse(c, http.StatusUnprocessableEntity, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category deleted successfully", nil)
}
