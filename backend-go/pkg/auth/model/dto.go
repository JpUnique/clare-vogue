package model

import "github.com/golang-jwt/jwt/v5"

type SignUpRequest struct {
	Username        string  `json:"username" binding:"required"`
	Email           string  `json:"email" binding:"required"`
	Password        string  `json:"password" binding:"required"`
	PasswordConfirm string  `json:"passwordConfirm" binding:"required"`
	FullName        string  `json:"fullName" binding:"required"`
	Phone           *string `json:"phone"`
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

type UsernameSignInRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UsernameSignUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"fullName"`
	Phone    string `json:"phone"`
}

type UsernamePasswordResetRequest struct {
	Username string `json:"username"`
}

type SignUpResult struct {
	UserID               string `json:"userId"`
	ConfirmationRequired bool   `json:"confirmationRequired"`
}

type SignInResult struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type SignUpResponse struct {
	Success              bool  `json:"success"`
	ConfirmationRequired bool  `json:"confirmationRequired"`
	User                 *User `json:"user,omitempty"`
}

type SignInResponse struct {
	Success bool  `json:"success"`
	User    *User `json:"user"`
}

type SessionResponse struct {
	Authenticated bool  `json:"authenticated"`
	User          *User `json:"user,omitempty"`
}

type AvailabilityResponse struct {
	Available bool `json:"available"`
}

type TokenPayload struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

type SessionTokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}
