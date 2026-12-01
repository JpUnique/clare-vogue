package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
)

func (s *Service) RequestPasswordReset(_ context.Context, _ string) error {
	// Do not create unusable reset tokens or report success until delivery is configured.
	return model.ErrResetDeliveryUnavailable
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
