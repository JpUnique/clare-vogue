package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
	"github.com/jpunique/clare-vogue/backend/pkg/auth/service"
	"github.com/jpunique/clare-vogue/backend/pkg/common"
)

type Handler struct {
	service        *service.Service
	sessionService *service.SessionService
}

func New(svc *service.Service, sessionService *service.SessionService) *Handler {
	return &Handler{service: svc, sessionService: sessionService}
}

func (h *Handler) SignUp(c *gin.Context) {
	var req model.SignUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := service.ValidateSignUp(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.SignUp(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, model.ErrUsernameInUse) {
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

	setTokenCookies(c, tokens, h.sessionService.IsProduction())

	c.JSON(200, model.SignUpResponse{
		Success:              true,
		ConfirmationRequired: false,
		User: &model.User{
			ID:       result.UserID,
			Username: req.Username,
			Email:    req.Email,
		},
	})
}

func (h *Handler) SignIn(c *gin.Context) {
	var req model.SignInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := service.ValidateSignIn(&req); err != nil {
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

	setTokenCookies(c, tokens, h.sessionService.IsProduction())

	c.JSON(200, model.SignInResponse{
		Success: true,
		User: &model.User{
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

	setTokenCookies(c, tokens, h.sessionService.IsProduction())

	c.JSON(200, gin.H{"success": true})
}

func (h *Handler) Session(c *gin.Context) {
	accessToken, err := c.Cookie("accessToken")
	if err != nil || accessToken == "" {
		c.JSON(200, model.SessionResponse{Authenticated: false})
		return
	}

	payload, err := h.sessionService.VerifyAccessToken(accessToken)
	if err != nil || payload == nil {
		c.JSON(200, model.SessionResponse{Authenticated: false})
		return
	}

	c.JSON(200, model.SessionResponse{
		Authenticated: true,
		User: &model.User{
			ID:       payload.UserID,
			Username: payload.Username,
			Email:    payload.Email,
		},
	})
}

func (h *Handler) Logout(c *gin.Context) {
	clearTokenCookies(c, h.sessionService.IsProduction())
	c.JSON(200, gin.H{
		"success": true,
		"message": "You have been logged out.",
	})
}

func (h *Handler) UsernameAvailability(c *gin.Context) {
	var req model.UsernameAvailabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	available, err := h.service.IsUsernameAvailable(c.Request.Context(), req.Username)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to check username availability: %v", err))
		return
	}

	c.JSON(200, model.AvailabilityResponse{Available: available})
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req model.PasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Username); err != nil {
		if errors.Is(err, model.ErrResetDeliveryUnavailable) {
			common.ServiceUnavailable(c, err.Error())
			return
		}
		common.InternalServerError(c, fmt.Sprintf("Failed to request password reset: %v", err))
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "If an account exists with that username or email, a reset link has been sent.",
	})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req model.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	if err := service.ValidateResetPassword(&req); err != nil {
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
