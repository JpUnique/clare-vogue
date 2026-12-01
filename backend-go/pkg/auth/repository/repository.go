package repository

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
)

// Repository is the persistence contract for auth accounts and reset tokens.
type Repository interface {
	ResolveEmailByUsername(ctx context.Context, username string) (string, error)
	GetAccountByEmail(ctx context.Context, email string) (*model.Account, error)
	CreateAccount(ctx context.Context, account model.NewAccount) error
	UpdatePassword(ctx context.Context, email, passwordHash string) error
	CreateResetToken(ctx context.Context, userID, token string, expiresAt int64) error
	GetResetToken(ctx context.Context, token string) (*model.PasswordResetToken, error)
	DeleteResetToken(ctx context.Context, token string) error
	GetUserBusinessID(ctx context.Context, userID string) (string, error)
}
