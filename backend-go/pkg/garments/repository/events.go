package repository

import (
	"context"
	"fmt"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"

	"github.com/jackc/pgx/v5"
)

const progressColumns = `
	id::text, business_id::text, garment_id::text, actor_id::text, event_type::text,
	from_stage::text, to_stage::text, note, next_action, reason, created_at`

func scanProgressEvent(row pgx.Row) (*model.GarmentProgressEvent, error) {
	var e model.GarmentProgressEvent
	err := row.Scan(&e.ID, &e.BusinessID, &e.GarmentID, &e.ActorID, &e.EventType,
		&e.FromStage, &e.ToStage, &e.Note, &e.NextAction, &e.Reason, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (t *pgTx) InsertProgressEvent(ctx context.Context, in model.NewProgressEvent) error {
	_, err := t.tx.Exec(ctx, `
		INSERT INTO garment_progress_events (
			business_id, garment_id, actor_id, event_type, from_stage, to_stage,
			note, next_action, reason
		) VALUES (
			$1::text::uuid, $2::text::uuid, $3::text::uuid, $4::text::garment_progress_event_type,
			$5::text::garment_stage, $6::text::garment_stage, $7, $8, $9
		)`,
		t.BusinessID, in.GarmentID, t.UserID, in.EventType, in.FromStage, in.ToStage,
		in.Note, in.NextAction, in.Reason)
	if err != nil {
		return fmt.Errorf("failed to record garment progress event: %w", err)
	}
	return nil
}

func (t *pgTx) ListProgressEvents(ctx context.Context, garmentID string) ([]model.GarmentProgressEvent, error) {
	rows, err := t.tx.Query(ctx,
		`SELECT`+progressColumns+` FROM garment_progress_events WHERE garment_id = $1::text::uuid ORDER BY created_at, id`,
		garmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list progress events: %w", err)
	}
	defer rows.Close()
	events := []model.GarmentProgressEvent{}
	for rows.Next() {
		e, err := scanProgressEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan progress event: %w", err)
		}
		events = append(events, *e)
	}
	return events, rows.Err()
}

func (t *pgTx) InsertPriceEvent(ctx context.Context, garmentID string, previous *string, newPrice, reason string) error {
	_, err := t.tx.Exec(ctx, `
		INSERT INTO garment_price_events (business_id, garment_id, previous_price, new_price, reason, actor_id)
		VALUES ($1::text::uuid, $2::text::uuid, $3::text::numeric, $4::text::numeric, $5, $6::text::uuid)`,
		t.BusinessID, garmentID, previous, newPrice, reason, t.UserID)
	if err != nil {
		return fmt.Errorf("failed to record garment price event: %w", err)
	}
	return nil
}

func (t *pgTx) ListPriceEvents(ctx context.Context, garmentID string) ([]model.GarmentPriceEvent, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT id::text, business_id::text, garment_id::text, previous_price::text,
		       new_price::text, reason, actor_id::text, created_at
		FROM garment_price_events
		WHERE garment_id = $1::text::uuid
		ORDER BY created_at, id`, garmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list price events: %w", err)
	}
	defer rows.Close()
	events := []model.GarmentPriceEvent{}
	for rows.Next() {
		var e model.GarmentPriceEvent
		if err := rows.Scan(&e.ID, &e.BusinessID, &e.GarmentID, &e.PreviousPrice,
			&e.NewPrice, &e.Reason, &e.ActorID, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan price event: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (t *pgTx) InsertFitting(ctx context.Context, in model.NewFitting) (*model.GarmentFitting, error) {
	var f model.GarmentFitting
	err := t.tx.QueryRow(ctx, `
		INSERT INTO fittings (business_id, garment_id, outcome, completed_at, requested_alterations, notes, created_by)
		VALUES ($1::text::uuid, $2::text::uuid, $3::text::fitting_outcome, $4, $5, $6, $7::text::uuid)
		RETURNING id::text, business_id::text, garment_id::text, outcome::text, completed_at,
		          requested_alterations, notes, created_by::text, created_at`,
		t.BusinessID, in.GarmentID, in.Outcome, in.CompletedAt, in.RequestedAlterations, in.Notes, t.UserID).Scan(
		&f.ID, &f.BusinessID, &f.GarmentID, &f.Outcome, &f.CompletedAt,
		&f.RequestedAlterations, &f.Notes, &f.CreatedBy, &f.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to record fitting: %w", err)
	}
	return &f, nil
}

func (t *pgTx) ListFittings(ctx context.Context, garmentID string) ([]model.GarmentFitting, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT id::text, business_id::text, garment_id::text, outcome::text, completed_at,
		       requested_alterations, notes, created_by::text, created_at
		FROM fittings
		WHERE garment_id = $1::text::uuid
		ORDER BY completed_at, id`, garmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list fittings: %w", err)
	}
	defer rows.Close()
	fittings := []model.GarmentFitting{}
	for rows.Next() {
		var f model.GarmentFitting
		if err := rows.Scan(&f.ID, &f.BusinessID, &f.GarmentID, &f.Outcome, &f.CompletedAt,
			&f.RequestedAlterations, &f.Notes, &f.CreatedBy, &f.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan fitting: %w", err)
		}
		fittings = append(fittings, f)
	}
	return fittings, rows.Err()
}
