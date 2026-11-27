package auth

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
)

type Handler struct {
	service        *AuthService
	sessionService *SessionService
}

func NewHandler(service *AuthService, sessionService *SessionService) *Handler {
	return &Handler{
		service:        service,
		sessionService: sessionService,
	}
}

type SignUpResponse struct {
	Success              bool   `json:"success"`
	ConfirmationRequired bool   `json:"confirmationRequired"`
	User                 *User  `json:"user,omitempty"`
}

type SignInResponse struct {
	Success bool `json:"success"`
	User    *User `json:"user"`
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type SessionResponse struct {
	Authenticated bool  `json:"authenticated"`
	User          *User `json:"user,omitempty"`
}

type AvailabilityResponse struct {
	Available bool `json:"available"`
}

func (h *Handler) SignUp(c *gin.Context) {
	var req SignUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := ValidateSignUp(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.SignUp(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "username already in use" {
			common.Conflict(c, err.Error())
		} else {
			common.BadRequest(c, err.Error())
		}
		return
	}

	tokens, err := h.sessionService.CreateTokens(result.UserID, req.Username, req.Email)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to create tokens: %v", err))
		return
	}

	h.sessionService.SetTokenCookies(c, tokens)

	c.JSON(200, SignUpResponse{
		Success:              true,
		ConfirmationRequired: false,
		User: &User{
			ID:       result.UserID,
			Username: req.Username,
			Email:    req.Email,
		},
	})
}

func (h *Handler) SignIn(c *gin.Context) {
	var req SignInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := ValidateSignIn(&req); err != nil {
		common.Unauthorized(c, err.Error())
		return
	}

	result, err := h.service.SignIn(c.Request.Context(), &req)
	if err != nil {
		common.Unauthorized(c, "Invalid username or password")
		return
	}

	tokens, err := h.sessionService.CreateTokens(result.UserID, result.Username, result.Email)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to create tokens: %v", err))
		return
	}

	h.sessionService.SetTokenCookies(c, tokens)

	c.JSON(200, SignInResponse{
		Success: true,
		User: &User{
			ID:       result.UserID,
			Username: result.Username,
			Email:    result.Email,
		},
	})
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refreshToken")
	if err != nil {
		common.Unauthorized(c, "Refresh token not found. Please sign in again.")
		return
	}

	payload, err := h.sessionService.VerifyRefreshToken(refreshToken)
	if err != nil || payload == nil {
		common.Unauthorized(c, "Refresh token expired. Please sign in again.")
		return
	}

	tokens, err := h.sessionService.CreateTokens(payload.UserID, payload.Username, payload.Email)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to create tokens: %v", err))
		return
	}

	h.sessionService.SetTokenCookies(c, tokens)

	c.JSON(200, gin.H{"success": true})
}

func (h *Handler) Session(c *gin.Context) {
	accessToken, err := c.Cookie("accessToken")
	if err != nil || accessToken == "" {
		c.JSON(200, SessionResponse{Authenticated: false})
		return
	}

	payload, err := h.sessionService.VerifyAccessToken(accessToken)
	if err != nil || payload == nil {
		c.JSON(200, SessionResponse{Authenticated: false})
		return
	}

	c.JSON(200, SessionResponse{
		Authenticated: true,
		User: &User{
			ID:       payload.UserID,
			Username: payload.Username,
			Email:    payload.Email,
		},
	})
}

func (h *Handler) Logout(c *gin.Context) {
	h.sessionService.ClearTokenCookies(c)
	c.JSON(200, gin.H{
		"success": true,
		"message": "You have been logged out.",
	})
}

func (h *Handler) UsernameAvailability(c *gin.Context) {
	var req UsernameAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	available, err := h.service.IsUsernameAvailable(c.Request.Context(), req.Username)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to check username availability: %v", err))
		return
	}

	c.JSON(200, AvailabilityResponse{Available: available})
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req PasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Username); err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to request password reset: %v", err))
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "If an account exists with that username or email, a reset link has been sent.",
	})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := ValidateResetPassword(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	if err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Token, req.NewPassword); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Password has been reset. Please sign in with your new password.",
	})
}
