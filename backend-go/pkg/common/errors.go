package common

import (
	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func BadRequest(c *gin.Context, message string) {
	c.JSON(400, ErrorResponse{
		Error:   "BAD_REQUEST",
		Message: message,
	})
}

func Unauthorized(c *gin.Context, message string) {
	c.JSON(401, ErrorResponse{
		Error:   "UNAUTHORIZED",
		Message: message,
	})
}

func Forbidden(c *gin.Context, message string) {
	c.JSON(403, ErrorResponse{
		Error:   "FORBIDDEN",
		Message: message,
	})
}

func Conflict(c *gin.Context, message string) {
	c.JSON(409, ErrorResponse{
		Error:   "CONFLICT",
		Message: message,
	})
}

func InternalServerError(c *gin.Context, message string) {
	c.JSON(500, ErrorResponse{
		Error:   "INTERNAL_SERVER_ERROR",
		Message: message,
	})
}

func ServiceUnavailable(c *gin.Context, message string) {
	c.JSON(503, ErrorResponse{
		Error:   "SERVICE_UNAVAILABLE",
		Message: message,
	})
}

type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(200, SuccessResponse{
		Success: true,
		Data:    data,
	})
}
