package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
	"github.com/jpunique/clare-vogue/backend/pkg/auth/service"
	"github.com/jpunique/clare-vogue/backend/pkg/common"
)

// UsernameSignIn mirrors the TypeScript POST auth/username-sign-in: returns the account without setting cookies.
func (h *Handler) UsernameSignIn(c *gin.Context) {
	var req model.UsernameSignInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	if err := service.ValidateUsernameSignIn(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.SignIn(c.Request.Context(), &model.SignInRequest{EmailOrUsername: req.Username, Password: req.Password})
	if err != nil {
		common.Unauthorized(c, "Invalid username or password.")
		return
	}
	c.JSON(200, result)
}

// UsernameSignUp mirrors the TypeScript POST auth/username-sign-up.
func (h *Handler) UsernameSignUp(c *gin.Context) {
	var req model.UsernameSignUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	result, err := h.service.UsernameSignUp(c.Request.Context(), &req)
	if err != nil {
		var validation *model.ValidationError
		switch {
		case errors.As(err, &validation):
			common.BadRequest(c, err.Error())
		case errors.Is(err, model.ErrUsernameInUse), errors.Is(err, model.ErrUsernameTaken):
			common.Conflict(c, "That username is already in use.")
		default:
			common.InternalServerError(c, err.Error())
		}
		return
	}
	c.JSON(201, result)
}

// UsernamePasswordReset mirrors the TypeScript POST auth/password-reset.
func (h *Handler) UsernamePasswordReset(c *gin.Context) {
	var req model.UsernamePasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	if err := service.ValidateUsernamePasswordReset(&req); err != nil {
		common.BadRequest(c, err.Error())
		return
	}
	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Username); err != nil {
		if errors.Is(err, model.ErrResetDeliveryUnavailable) {
			common.ServiceUnavailable(c, err.Error())
			return
		}
		common.InternalServerError(c, err.Error())
		return
	}
	c.JSON(201, gin.H{"message": "If an account exists for that username or email, a reset link is on its way."})
}
