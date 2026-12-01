package service

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
)

func invalid(format string, args ...any) error {
	return &model.ValidationError{Message: fmt.Sprintf(format, args...)}
}

func ValidateSignUp(req *model.SignUpRequest) error {
	if req.Password != req.PasswordConfirm {
		return invalid("passwords do not match")
	}

	username := strings.TrimSpace(strings.ToLower(req.Username))
	if len(username) < 3 || len(username) > 32 {
		return invalid("username must be 3-32 characters")
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		return invalid("invalid email address")
	}
	if len(email) > 320 {
		return invalid("email too long")
	}

	if len(req.Password) < 8 || len(req.Password) > 256 {
		return invalid("password must be 8-256 characters")
	}

	fullName := strings.TrimSpace(req.FullName)
	if len(fullName) < 1 || len(fullName) > 200 {
		return invalid("full name must be 1-200 characters")
	}

	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if len(phone) > 0 && (len(phone) < 10 || len(phone) > 15) {
			return invalid("phone must be 10-15 characters")
		}
	}

	return nil
}

func ValidateSignIn(req *model.SignInRequest) error {
	emailOrUsername := strings.TrimSpace(req.EmailOrUsername)
	if len(emailOrUsername) < 3 || len(emailOrUsername) > 320 {
		return invalid("invalid username or password")
	}

	if len(req.Password) < 1 || len(req.Password) > 256 {
		return invalid("invalid username or password")
	}

	return nil
}

func ValidateResetPassword(req *model.ResetPasswordRequest) error {
	if req.NewPassword != req.ConfirmPassword {
		return invalid("passwords do not match")
	}

	if len(req.NewPassword) < 8 {
		return invalid("password must be at least 8 characters long")
	}

	return nil
}

func ValidateUsernameSignIn(req *model.UsernameSignInRequest) error {
	if n := len(req.Username); n < 3 || n > 320 {
		return invalid("username must be longer than or equal to 3 and shorter than or equal to 320 characters")
	}
	if n := len(req.Password); n < 1 || n > 256 {
		return invalid("password must be longer than or equal to 1 and shorter than or equal to 256 characters")
	}
	return nil
}

func ValidateUsernamePasswordReset(req *model.UsernamePasswordResetRequest) error {
	if n := len(req.Username); n < 3 || n > 320 {
		return invalid("username must be longer than or equal to 3 and shorter than or equal to 320 characters")
	}
	return nil
}

func ValidateUsernameSignUp(in *model.UsernameSignUpRequest) error {
	if n := len(in.Username); n < 3 || n > 32 {
		return invalid("username must be longer than or equal to 3 and shorter than or equal to 32 characters")
	}
	if _, err := mail.ParseAddress(in.Email); err != nil || len(in.Email) > 320 {
		return invalid("email must be an email")
	}
	if n := len(in.Password); n < 8 || n > 256 {
		return invalid("password must be longer than or equal to 8 and shorter than or equal to 256 characters")
	}
	if n := len(in.FullName); n < 1 || n > 200 {
		return invalid("fullName must be longer than or equal to 1 and shorter than or equal to 200 characters")
	}
	if n := len(in.Phone); n < 10 || n > 15 {
		return invalid("phone must be longer than or equal to 10 and shorter than or equal to 15 characters")
	}
	if n := len(strings.TrimSpace(in.Username)); n < 3 || n > 32 {
		return invalid("Username must be 3-32 characters.")
	}
	if n := len(strings.TrimSpace(in.FullName)); n < 1 || n > 200 {
		return invalid("Full name must be between 1 and 200 characters.")
	}
	if len(strings.TrimSpace(in.Phone)) < 10 {
		return invalid("Phone number is required.")
	}
	return nil
}
