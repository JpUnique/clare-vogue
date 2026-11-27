package auth

import (
	"fmt"
	"net/mail"
	"strings"
)

type SignUpRequest struct {
	Username           string `json:"username" binding:"required"`
	Email              string `json:"email" binding:"required"`
	Password           string `json:"password" binding:"required"`
	PasswordConfirm    string `json:"passwordConfirm" binding:"required"`
	FullName           string `json:"fullName" binding:"required"`
	Phone              *string `json:"phone"`
}

type SignInRequest struct {
	EmailOrUsername string `json:"emailOrUsername" binding:"required"`
	Password        string `json:"password" binding:"required"`
}

type UsernameAvailabilityRequest struct {
	Username string `json:"username" binding:"required"`
}

type PasswordResetRequest struct {
	Username string `json:"username" binding:"required"`
}

type ResetPasswordRequest struct {
	Email           string `json:"email" binding:"required"`
	Token           string `json:"token" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
	ConfirmPassword string `json:"confirmPassword" binding:"required"`
}

func ValidateSignUp(req *SignUpRequest) error {
	if req.Password != req.PasswordConfirm {
		return fmt.Errorf("passwords do not match")
	}

	username := strings.TrimSpace(strings.ToLower(req.Username))
	if len(username) < 3 || len(username) > 32 {
		return fmt.Errorf("username must be 3-32 characters")
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("invalid email address")
	}
	if len(email) > 320 {
		return fmt.Errorf("email too long")
	}

	if len(req.Password) < 8 || len(req.Password) > 256 {
		return fmt.Errorf("password must be 8-256 characters")
	}

	fullName := strings.TrimSpace(req.FullName)
	if len(fullName) < 1 || len(fullName) > 200 {
		return fmt.Errorf("full name must be 1-200 characters")
	}

	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if len(phone) > 0 && (len(phone) < 10 || len(phone) > 15) {
			return fmt.Errorf("phone must be 10-15 characters")
		}
	}

	return nil
}

func ValidateSignIn(req *SignInRequest) error {
	emailOrUsername := strings.TrimSpace(req.EmailOrUsername)
	if len(emailOrUsername) < 3 || len(emailOrUsername) > 320 {
		return fmt.Errorf("invalid username or password")
	}

	if len(req.Password) < 1 || len(req.Password) > 256 {
		return fmt.Errorf("invalid username or password")
	}

	return nil
}

func ValidateResetPassword(req *ResetPasswordRequest) error {
	if req.NewPassword != req.ConfirmPassword {
		return fmt.Errorf("passwords do not match")
	}

	if len(req.NewPassword) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	return nil
}
