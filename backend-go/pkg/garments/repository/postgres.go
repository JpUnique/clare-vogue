package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
)

// Postgres is the pgx-backed Repository.
type Postgres struct {
	db *database.DB
}

func New(db *database.DB) *Postgres {
	return &Postgres{db: db}
}

// pgTx is a business-scoped transaction: row-level-security settings are
// applied and the caller's owner business is resolved before fn runs.
type pgTx struct {
	tx         pgx.Tx
	UserID     string
	BusinessID string
}

// InTx mirrors the NestJS withAuthorizedBusinessTransaction helper.
func (r *Postgres) InTx(ctx context.Context, userID string, fn func(Tx) error) error {
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_user_id', $1, true)`, userID); err != nil {
		return fmt.Errorf("failed to set current user: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT business_id::text
		FROM business_memberships
		WHERE user_id = $1::uuid AND role = 'owner' AND status = 'active'
		LIMIT 2
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to resolve business membership: %w", err)
	}
	var businessIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("failed to scan business membership: %w", err)
		}
		businessIDs = append(businessIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read business memberships: %w", err)
	}
	switch len(businessIDs) {
	case 0:
		return model.ErrBusinessForbidden
	case 1:
	default:
		return model.ErrBusinessAmbiguous
	}

	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_business_id', $1, true)`, businessIDs[0]); err != nil {
		return fmt.Errorf("failed to set current business: %w", err)
	}

	if err := fn(&pgTx{tx: tx, UserID: userID, BusinessID: businessIDs[0]}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
