package handler

import "github.com/gin-gonic/gin"

// RegisterRoutes registers all auth routes.
func RegisterRoutes(engine *gin.Engine, h *Handler) {
	auth := engine.Group("/api/v1/auth")
	{
		auth.POST("/sign-up", h.SignUp)
		auth.POST("/sign-in", h.SignIn)
		auth.POST("/refresh", h.Refresh)
		auth.POST("/session", h.Session)
		auth.POST("/logout", h.Logout)
		auth.POST("/username-availability", h.UsernameAvailability)
		auth.POST("/forgot-password", h.ForgotPassword)
		auth.POST("/reset-password", h.ResetPassword)
		auth.POST("/username-sign-in", h.UsernameSignIn)
		auth.POST("/username-sign-up", h.UsernameSignUp)
		auth.POST("/password-reset", h.UsernamePasswordReset)
	}
}
