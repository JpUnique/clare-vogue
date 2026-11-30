package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *Service) RequestPasswordReset(ctx context.Context, username string) error {
	identifier := strings.TrimSpace(strings.ToLower(username))
	email := identifier
	if !strings.Contains(identifier, "@") {
		resolved, err := s.repo.ResolveEmailByUsername(ctx, identifier)
		if err != nil {
			return fmt.Errorf("failed to resolve email: %w", err)
		}
		email = resolved
	}
	if email == "" {
		return nil
	}

	account, err := s.repo.GetAccountByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("failed to get auth account: %w", err)
	}
	if account == nil {
		return nil
	}

	token := uuid.New().String()
	expiresAt := time.Now().Add(24 * time.Hour).Unix()
	if err := s.repo.CreateResetToken(ctx, account.UserID, token, expiresAt); err != nil {
		return fmt.Errorf("failed to create password reset token: %w", err)
	}

	// TODO: send the reset link by email; logged for now, as in the TypeScript backend.
	fmt.Printf("Password reset token for %s: %s\n", email, token)
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, email, token, newPassword string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	resetToken, err := s.repo.GetResetToken(ctx, token)
	if err != nil {
		return fmt.Errorf("failed to get password reset token: %w", err)
	}
	if resetToken == nil {
		return fmt.Errorf("invalid or expired reset token")
	}

	if resetToken.ExpiresAt < time.Now().UnixMilli() {
		_ = s.repo.DeleteResetToken(ctx, token)
		return fmt.Errorf("reset token has expired")
	}

	account, err := s.repo.GetAccountByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("failed to get auth account: %w", err)
	}
	if account == nil || account.UserID != resetToken.UserID {
		return fmt.Errorf("invalid reset token for this account")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), 10)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.repo.UpdatePassword(ctx, email, string(hashedPassword)); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	if err := s.repo.DeleteResetToken(ctx, token); err != nil {
		return fmt.Errorf("failed to delete password reset token: %w", err)
	}

	return nil
}
