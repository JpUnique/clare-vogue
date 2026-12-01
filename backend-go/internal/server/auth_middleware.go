package server

import (
	"github.com/gin-gonic/gin"
	authservice "github.com/jpunique/clare-vogue/backend/pkg/auth/service"
)

// AuthMiddleware verifies JWT token and extracts user/business context.
func newAuthMiddleware(sessionService *authservice.SessionService, accounts *authservice.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("accessToken")
		if err != nil || accessToken == "" {
			c.JSON(401, gin.H{
				"statusCode": 401,
				"error":      "Unauthorized",
				"message":    "Authentication token is required.",
			})
			c.Abort()
			return
		}

		payload, err := sessionService.VerifyAccessToken(accessToken)
		if err != nil || payload == nil {
			c.JSON(401, gin.H{
				"statusCode": 401,
				"error":      "Unauthorized",
				"message":    "Invalid or expired token.",
			})
			c.Abort()
			return
		}

		// Store in context for handlers
		c.Set("user_id", payload.UserID)
		c.Set("username", payload.Username)
		c.Set("email", payload.Email)

		// Set business_id from user's business membership
		businessID, err := accounts.UserBusinessID(c.Request.Context(), payload.UserID)
		if err != nil {
			c.JSON(500, gin.H{"statusCode": 500, "error": "Internal Server Error", "message": "Could not load business membership."})
			c.Abort()
			return
		}
		if businessID == "" {
			c.JSON(403, gin.H{"statusCode": 403, "error": "Forbidden", "message": "An active business membership is required."})
			c.Abort()
			return
		}
		c.Set("business_id", businessID)

		c.Next()
	}
}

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
