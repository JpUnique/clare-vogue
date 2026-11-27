package auth

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all auth routes.
func RegisterRoutes(engine *gin.Engine, handler *Handler) {
	auth := engine.Group("/api/v1/auth")
	{
		auth.POST("/sign-up", handler.SignUp)
		auth.POST("/sign-in", handler.SignIn)
		auth.POST("/refresh", handler.Refresh)
		auth.POST("/session", handler.Session)
		auth.POST("/logout", handler.Logout)
		auth.POST("/username-availability", handler.UsernameAvailability)
		auth.POST("/forgot-password", handler.ForgotPassword)
		auth.POST("/reset-password", handler.ResetPassword)
	}
}
