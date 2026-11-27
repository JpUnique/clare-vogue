package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

type AuthService struct {
	db *database.DB
}

func NewAuthService(db *database.DB) *AuthService {
	return &AuthService{db: db}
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

func (s *AuthService) SignUp(ctx context.Context, req *SignUpRequest) (*SignUpResult, error) {
	username := strings.TrimSpace(strings.ToLower(req.Username))
	email := strings.TrimSpace(strings.ToLower(req.Email))
	fullName := strings.TrimSpace(req.FullName)
	phone := ""
	if req.Phone != nil {
		phone = strings.TrimSpace(*req.Phone)
	}

	// Check if username is available
	existingEmail, err := s.db.ResolveAuthAccountEmail(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username availability: %w", err)
	}
	if existingEmail != "" {
		return nil, fmt.Errorf("username already in use")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	userID := uuid.New().String()
	profile := struct {
		UserID       string
		Username     string
		Email        string
		FullName     string
		Phone        string
		PasswordHash string
	}{
		UserID:       userID,
		Username:     username,
		Email:        email,
		FullName:     fullName,
		Phone:        phone,
		PasswordHash: string(hashedPassword),
	}

	if err := s.db.CreateAuthAccountWithPassword(ctx, profile); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return nil, fmt.Errorf("that username is already in use")
		}
		return nil, fmt.Errorf("failed to create auth account: %w", err)
	}

	return &SignUpResult{
		UserID:               userID,
		ConfirmationRequired: false,
	}, nil
}

func (s *AuthService) SignIn(ctx context.Context, req *SignInRequest) (*SignInResult, error) {
	emailOrUsername := strings.TrimSpace(strings.ToLower(req.EmailOrUsername))
	username := emailOrUsername

	// Resolve email from username or email
	email := username
	if !strings.Contains(username, "@") {
		resolvedEmail, err := s.db.ResolveAuthAccountEmail(ctx, username)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve email: %w", err)
		}
		if resolvedEmail == "" {
			return nil, fmt.Errorf("invalid username or password")
		}
		email = resolvedEmail
	}

	// Get account by email
	account, err := s.db.GetAuthAccountByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth account: %w", err)
	}
	if account == nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	return &SignInResult{
		UserID:   account.UserID,
		Username: account.Username,
		Email:    account.Email,
	}, nil
}

func (s *AuthService) IsUsernameAvailable(ctx context.Context, username string) (bool, error) {
	email, err := s.db.ResolveAuthAccountEmail(ctx, strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		return false, fmt.Errorf("failed to check username availability: %w", err)
	}
	return email == "", nil
}

func (s *AuthService) RequestPasswordReset(ctx context.Context, username string) error {
	normalizedUsername := strings.TrimSpace(strings.ToLower(username))

	// For now, just check if the username exists
	// In a real app, you'd send an email with a reset token
	email, err := s.db.ResolveAuthAccountEmail(ctx, normalizedUsername)
	if err != nil {
		return fmt.Errorf("failed to resolve email: %w", err)
	}

	// Don't reveal whether account exists
	if email == "" {
		return nil
	}

	// TODO: Send password reset email with token
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, email, token, newPassword string) error {
	// Get password reset token
	resetToken, err := s.db.GetPasswordResetToken(ctx, token)
	if err != nil {
		return fmt.Errorf("failed to get password reset token: %w", err)
	}
	if resetToken == nil {
		return fmt.Errorf("invalid or expired token")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), 10)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	if err := s.db.UpdateAuthAccountPassword(ctx, email, string(hashedPassword)); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Delete used token
	if err := s.db.DeletePasswordResetToken(ctx, token); err != nil {
		return fmt.Errorf("failed to delete password reset token: %w", err)
	}

	return nil
}
