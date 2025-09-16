package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Response 统一响应结构
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// Success 成功响应
func Success(c echo.Context, message string, data interface{}) error {
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error 错误响应
func Error(c echo.Context, statusCode int, message string, err interface{}) error {
	return c.JSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   err,
	})
}

// BadRequest 400错误响应
func BadRequest(c echo.Context, message string, err interface{}) error {
	return Error(c, http.StatusBadRequest, message, err)
}

// Unauthorized 401错误响应
func Unauthorized(c echo.Context, message string, err interface{}) error {
	return Error(c, http.StatusUnauthorized, message, err)
}

// Forbidden 403错误响应
func Forbidden(c echo.Context, message string, err interface{}) error {
	return Error(c, http.StatusForbidden, message, err)
}

// NotFound 404错误响应
func NotFound(c echo.Context, message string, err interface{}) error {
	return Error(c, http.StatusNotFound, message, err)
}

// InternalServerError 500错误响应
func InternalServerError(c echo.Context, message string, err interface{}) error {
	return Error(c, http.StatusInternalServerError, message, err)
}

