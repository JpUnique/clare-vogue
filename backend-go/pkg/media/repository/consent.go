package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

// LatestConsentAction returns "" when no consent event exists.
func (t *pgTx) LatestConsentAction(ctx context.Context, mediaID string) (string, error) {
	var action string
	err := t.tx.QueryRow(ctx, `
		SELECT action::text FROM portfolio_consent_events
		WHERE media_id = $1 ORDER BY created_at DESC, id DESC LIMIT 1`, mediaID).Scan(&action)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return action, err
}

func (t *pgTx) InsertConsentEvent(ctx context.Context, e *model.PortfolioConsentEvent) (*model.PortfolioConsentEvent, error) {
	var out model.PortfolioConsentEvent
	err := t.tx.QueryRow(ctx, `
		INSERT INTO portfolio_consent_events
		(business_id, media_id, action, method, occurred_at, note, actor_id)
		VALUES ($1, $2, $3::portfolio_consent_action, $4::portfolio_consent_method, $5, $6, $7)
		RETURNING id, business_id, media_id, action::text, method::text, occurred_at, note, actor_id, created_at`,
		e.BusinessID, e.MediaID, e.Action, e.Method, e.OccurredAt, e.Note, e.ActorID,
	).Scan(&out.ID, &out.BusinessID, &out.MediaID, &out.Action, &out.Method,
		&out.OccurredAt, &out.Note, &out.ActorID, &out.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (t *pgTx) ListConsentEvents(ctx context.Context, mediaID string) ([]model.PortfolioConsentEvent, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT id, action::text, method::text, occurred_at, note, actor_id, created_at
		FROM portfolio_consent_events WHERE media_id = $1 ORDER BY created_at DESC`, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []model.PortfolioConsentEvent{}
	for rows.Next() {
		var e model.PortfolioConsentEvent
		if err := rows.Scan(&e.ID, &e.Action, &e.Method, &e.OccurredAt, &e.Note, &e.ActorID, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
