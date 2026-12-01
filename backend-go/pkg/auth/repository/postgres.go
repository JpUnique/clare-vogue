package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

type postgres struct {
	db *database.DB
}

// New returns the pgx-backed auth repository.
func New(db *database.DB) Repository {
	return &postgres{db: db}
}

func (r *postgres) ResolveEmailByUsername(ctx context.Context, username string) (string, error) {
	const query = `
		SELECT email
		FROM auth_account_profiles
		WHERE username = $1
		LIMIT 1
	`

	var email string
	err := r.db.Pool().QueryRow(ctx, query, username).Scan(&email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to resolve auth account email: %w", err)
	}
	return email, nil
}

func (r *postgres) GetAccountByEmail(ctx context.Context, email string) (*model.Account, error) {
	const query = `
		SELECT user_id, username, email, full_name, phone, password_hash, created_at
		FROM auth_account_profiles
		WHERE email = $1
		LIMIT 1
	`

	var account model.Account
	err := r.db.Pool().QueryRow(ctx, query, email).Scan(
		&account.UserID,
		&account.Username,
		&account.Email,
		&account.FullName,
		&account.Phone,
		&account.PasswordHash,
		&account.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get auth account by email: %w", err)
	}
	return &account, nil
}

func (r *postgres) CreateAccount(ctx context.Context, a model.NewAccount) error {
	const query = `
		INSERT INTO auth_account_profiles
		(user_id, username, email, full_name, phone, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO NOTHING
	`

	if _, err := r.db.Pool().Exec(ctx, query,
		a.UserID, a.Username, a.Email, a.FullName, a.Phone, a.PasswordHash,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrUniqueViolation
		}
		return fmt.Errorf("failed to create auth account with password: %w", err)
	}
	return nil
}

func (r *postgres) UpdatePassword(ctx context.Context, email, passwordHash string) error {
	const query = `
		UPDATE auth_account_profiles
		SET password_hash = $1
		WHERE email = $2
	`

	if _, err := r.db.Pool().Exec(ctx, query, passwordHash, email); err != nil {
		return fmt.Errorf("failed to update auth account password: %w", err)
	}
	return nil
}

func (r *postgres) CreateResetToken(ctx context.Context, userID, token string, expiresAt int64) error {
	const query = `
		INSERT INTO password_reset_tokens (user_id, token, expires_at, created_at)
		VALUES ($1, $2, to_timestamp($3), NOW())
	`

	if _, err := r.db.Pool().Exec(ctx, query, userID, token, expiresAt); err != nil {
		return fmt.Errorf("failed to create password reset token: %w", err)
	}
	return nil
}

func (r *postgres) GetResetToken(ctx context.Context, token string) (*model.PasswordResetToken, error) {
	const query = `
		SELECT user_id, EXTRACT(EPOCH FROM expires_at)
		FROM password_reset_tokens
		WHERE token = $1
		LIMIT 1
	`

	var t model.PasswordResetToken
	var expiresAtEpoch float64
	err := r.db.Pool().QueryRow(ctx, query, token).Scan(&t.UserID, &expiresAtEpoch)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get password reset token: %w", err)
	}

	t.ExpiresAt = int64(expiresAtEpoch * 1000)
	return &t, nil
}

func (r *postgres) DeleteResetToken(ctx context.Context, token string) error {
	const query = `DELETE FROM password_reset_tokens WHERE token = $1`

	if _, err := r.db.Pool().Exec(ctx, query, token); err != nil {
		return fmt.Errorf("failed to delete password reset token: %w", err)
	}
	return nil
}

func (r *postgres) GetUserBusinessID(ctx context.Context, userID string) (string, error) {
	const query = `
		SELECT business_id
		FROM business_memberships
		WHERE user_id = $1 AND role = 'owner' AND status = 'active'
		LIMIT 2
	`

	var businessID string
	err := r.db.WithRLSContext(ctx, userID, "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, userID)
		if err != nil {
			return err
		}
		defer rows.Close()
		var businessIDs []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			businessIDs = append(businessIDs, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(businessIDs) > 1 {
			return fmt.Errorf("user has multiple active owner memberships")
		}
		if len(businessIDs) == 1 {
			businessID = businessIDs[0]
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to get user business id: %w", err)
	}
	return businessID, nil
}
