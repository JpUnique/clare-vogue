package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

// TxRepository is the set of SQL operations available inside a business-scoped transaction.
type TxRepository interface {
	GarmentExists(ctx context.Context, garmentID string) (bool, error)
	InsertMedia(ctx context.Context, m *model.MediaObject) (*model.MediaObject, error)
	ListAvailableMedia(ctx context.Context, garmentID string) ([]model.MediaObject, error)
	GetMedia(ctx context.Context, mediaID string, lock bool) (*model.MediaObject, error)
	MarkMediaAvailable(ctx context.Context, mediaID string) (*model.MediaObject, error)
	MarkMediaDeleted(ctx context.Context, mediaID string) error
	LatestConsentAction(ctx context.Context, mediaID string) (string, error)
	InsertConsentEvent(ctx context.Context, e *model.PortfolioConsentEvent) (*model.PortfolioConsentEvent, error)
	ListConsentEvents(ctx context.Context, mediaID string) ([]model.PortfolioConsentEvent, error)
}

// Repository runs media work inside a transaction scoped to one business via RLS.
type Repository interface {
	WithBusinessTx(ctx context.Context, businessID string, fn func(tx TxRepository) error) error
}

type pgRepository struct {
	db *database.DB
}

func New(db *database.DB) Repository { return &pgRepository{db: db} }

type pgTx struct {
	tx pgx.Tx
}

// WithBusinessTx runs fn in a transaction with app.current_business_id set.
func (r *pgRepository) WithBusinessTx(ctx context.Context, businessID string, fn func(tx TxRepository) error) error {
	tx, err := r.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_business_id', $1, true)`, businessID); err != nil {
		return fmt.Errorf("failed to set business context: %w", err)
	}
	if err := fn(&pgTx{tx: tx}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
