package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

// WithTx runs fn in a transaction with the row-level-security session
// settings applied (current user, then the user's single active owner business).
// Unique-violation errors are translated to a conflict business error.
func (r *pgRepository) WithTx(ctx context.Context, userID string, fn func(tx TxRepository, businessID string) error) error {
	return translateError(r.runTx(ctx, userID, fn))
}

func translateError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return model.Conflict("This change conflicts with an existing record.")
	}
	return err
}

func (r *pgRepository) runTx(ctx context.Context, userID string, fn func(tx TxRepository, businessID string) error) error {
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_user_id', $1, true)`, userID); err != nil {
		return fmt.Errorf("failed to set current user: %w", err)
	}

	businessID, err := loadOwnerBusiness(ctx, tx, userID)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_business_id', $1, true)`, businessID); err != nil {
		return fmt.Errorf("failed to set current business: %w", err)
	}

	if err := fn(&pgTx{tx: tx}, businessID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func loadOwnerBusiness(ctx context.Context, tx pgx.Tx, userID string) (string, error) {
	rows, err := tx.Query(ctx, `
		SELECT business_id::text
		FROM business_memberships
		WHERE user_id = $1 AND role = 'owner' AND status = 'active'
		LIMIT 2
	`, userID)
	if err != nil {
		return "", fmt.Errorf("failed to load memberships: %w", err)
	}
	var businessIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return "", fmt.Errorf("failed to scan membership: %w", err)
		}
		businessIDs = append(businessIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("failed to read memberships: %w", err)
	}
	if len(businessIDs) == 0 {
		return "", model.ErrBusinessForbidden
	}
	if len(businessIDs) > 1 {
		return "", model.ErrBusinessAmbiguous
	}
	return businessIDs[0], nil
}

type pgTx struct {
	tx pgx.Tx
}
