package common

import "github.com/gin-gonic/gin"

// GetUserID extracts user ID from context.
func GetUserID(c *gin.Context) string {
	val, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	if userID, ok := val.(string); ok {
		return userID
	}
	return ""
}

// GetBusinessID extracts business ID from context.
func GetBusinessID(c *gin.Context) string {
	val, exists := c.Get("business_id")
	if !exists {
		return ""
	}
	if businessID, ok := val.(string); ok {
		return businessID
	}
	return ""
}
