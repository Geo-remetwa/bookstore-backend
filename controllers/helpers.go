package controllers

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// formatValidationErrors mengubah error validasi dari gin binding
// menjadi format map yang lebih mudah dibaca oleh client.
func formatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrs {
			field := strings.ToLower(fieldErr.Field())
			errors[field] = formatFieldError(fieldErr)
		}
	} else {
		errors["general"] = err.Error()
	}

	return errors
}

// formatFieldError membuat pesan error yang user-friendly untuk setiap field.
func formatFieldError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", strings.ToLower(fe.Field()))
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("minimum length is %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("maximum length is %s characters", fe.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", fe.Param())
	case "lt":
		return fmt.Sprintf("must be less than %s", fe.Param())
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", fe.Param())
	default:
		return fmt.Sprintf("failed validation: %s", fe.Tag())
	}
}

// getUintParam mengambil parameter uint dari URL path.
// Mengembalikan 0 dan false jika gagal parse.
func getUintParam(c *gin.Context, paramName string) (uint, bool) {
	paramStr := c.Param(paramName)
	paramUint, err := strconv.ParseUint(paramStr, 10, 64)
	if err != nil {
		return 0, false
	}
	return uint(paramUint), true
}
