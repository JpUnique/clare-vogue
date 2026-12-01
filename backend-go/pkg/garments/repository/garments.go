package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"time"

	"github.com/jackc/pgx/v5"
)

const garmentColumns = `
	id::text, business_id::text, order_id::text, customer_id::text, description,
	instructions, material_source::text, material_ready_at, material_notes,
	stage::text, next_action, blocked_at, blocking_reason, agreed_price::text,
	due_date, measurement_set_id::text, cancelled_at, cancellation_reason,
	created_at, updated_at`

func scanGarment(row pgx.Row) (*model.Garment, error) {
	var g model.Garment
	err := row.Scan(
		&g.ID, &g.BusinessID, &g.OrderID, &g.CustomerID, &g.Description,
		&g.Instructions, &g.MaterialSource, &g.MaterialReadyAt, &g.MaterialNotes,
		&g.Stage, &g.NextAction, &g.BlockedAt, &g.BlockingReason, &g.AgreedPrice,
		&g.DueDate, &g.MeasurementSetID, &g.CancelledAt, &g.CancellationReason,
		&g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func lockClause(lock bool) string {
	if lock {
		return " FOR UPDATE"
	}
	return ""
}

// GetOrderRef returns the order, or nil when it does not exist in this tenant.
func (t *pgTx) GetOrderRef(ctx context.Context, orderID string, lock bool) (*model.GarmentOrderRef, error) {
	var ref model.GarmentOrderRef
	err := t.tx.QueryRow(ctx,
		`SELECT id::text, customer_id::text FROM orders WHERE id = $1::text::uuid LIMIT 1`+lockClause(lock),
		orderID).Scan(&ref.ID, &ref.CustomerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &ref, nil
}

// CustomerArchiveState reports whether the customer exists and is archived.
func (t *pgTx) CustomerArchiveState(ctx context.Context, customerID string) (found, archived bool, err error) {
	var archivedAt *time.Time
	err = t.tx.QueryRow(ctx,
		`SELECT archived_at FROM customers WHERE id = $1::text::uuid LIMIT 1`, customerID).Scan(&archivedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("failed to get customer: %w", err)
	}
	return true, archivedAt != nil, nil
}

func (t *pgTx) MeasurementSetBelongsToCustomer(ctx context.Context, setID, customerID string) (bool, error) {
	var found bool
	err := t.tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM measurement_sets WHERE id = $1::text::uuid AND customer_id = $2::text::uuid)`,
		setID, customerID).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("failed to check measurement set: %w", err)
	}
	return found, nil
}

// GetGarment returns the garment, or nil when it does not exist in this tenant.
func (t *pgTx) GetGarment(ctx context.Context, garmentID string, lock bool) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx,
		`SELECT`+garmentColumns+` FROM garments WHERE id = $1::text::uuid LIMIT 1`+lockClause(lock), garmentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get garment: %w", err)
	}
	return g, nil
}

func (t *pgTx) ListGarmentsByOrder(ctx context.Context, orderID string) ([]model.Garment, error) {
	rows, err := t.tx.Query(ctx,
		`SELECT`+garmentColumns+` FROM garments WHERE order_id = $1::text::uuid ORDER BY created_at, id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to list garments: %w", err)
	}
	defer rows.Close()
	garments := []model.Garment{}
	for rows.Next() {
		g, err := scanGarment(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan garment: %w", err)
		}
		garments = append(garments, *g)
	}
	return garments, rows.Err()
}

func (t *pgTx) InsertGarment(ctx context.Context, in model.NewGarment) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx, `
		INSERT INTO garments (
			id, business_id, order_id, customer_id, description, instructions,
			material_source, material_notes, agreed_price, due_date,
			measurement_set_id, stage, next_action
		) VALUES (
			$1::text::uuid, $2::text::uuid, $3::text::uuid, $4::text::uuid, $5, $6,
			$7::text::material_source, $8, $9::text::numeric, $10,
			$11::text::uuid, 'request_confirmed', $12
		) RETURNING`+garmentColumns,
		in.ID, t.BusinessID, in.OrderID, in.CustomerID, in.Description, in.Instructions,
		in.MaterialSource, in.MaterialNotes, in.AgreedPrice, in.DueDate,
		in.MeasurementSetID, in.NextAction))
	if err != nil {
		return nil, fmt.Errorf("failed to create garment: %w", err)
	}
	return g, nil
}

func (t *pgTx) SetGarmentPrice(ctx context.Context, garmentID, price string) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx,
		`UPDATE garments SET agreed_price = $2::text::numeric, updated_at = now() WHERE id = $1::text::uuid RETURNING`+garmentColumns,
		garmentID, price))
	if err != nil {
		return nil, fmt.Errorf("failed to update garment price: %w", err)
	}
	return g, nil
}

func (t *pgTx) SetGarmentStage(ctx context.Context, garmentID, stage string, nextAction *string) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx,
		`UPDATE garments SET stage = $2::text::garment_stage, next_action = $3, updated_at = now() WHERE id = $1::text::uuid RETURNING`+garmentColumns,
		garmentID, stage, nextAction))
	if err != nil {
		return nil, fmt.Errorf("failed to update garment stage: %w", err)
	}
	return g, nil
}

func (t *pgTx) BlockGarment(ctx context.Context, garmentID, reason string) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx,
		`UPDATE garments SET blocked_at = now(), blocking_reason = $2, updated_at = now() WHERE id = $1::text::uuid RETURNING`+garmentColumns,
		garmentID, reason))
	if err != nil {
		return nil, fmt.Errorf("failed to block garment: %w", err)
	}
	return g, nil
}

func (t *pgTx) UnblockGarment(ctx context.Context, garmentID string) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx,
		`UPDATE garments SET blocked_at = NULL, blocking_reason = NULL, updated_at = now() WHERE id = $1::text::uuid RETURNING`+garmentColumns,
		garmentID))
	if err != nil {
		return nil, fmt.Errorf("failed to unblock garment: %w", err)
	}
	return g, nil
}

func (t *pgTx) CancelGarment(ctx context.Context, garmentID, reason string) (*model.Garment, error) {
	g, err := scanGarment(t.tx.QueryRow(ctx, `
		UPDATE garments
		SET stage = 'cancelled', cancelled_at = now(), cancellation_reason = $2,
		    blocked_at = NULL, blocking_reason = NULL, updated_at = now()
		WHERE id = $1::text::uuid RETURNING`+garmentColumns, garmentID, reason))
	if err != nil {
		return nil, fmt.Errorf("failed to cancel garment: %w", err)
	}
	return g, nil
}

// AllocatedAmounts returns the active (non-reversed) allocated total per garment as numeric text.
func (t *pgTx) AllocatedAmounts(ctx context.Context, garmentIDs []string) (map[string]string, error) {
	return t.sumByGarment(ctx, `
		SELECT pa.garment_id::text,
		       coalesce(sum(CASE WHEN par.id IS NULL THEN pa.amount ELSE 0 END), 0)::text
		FROM payment_allocations pa
		LEFT JOIN payment_allocation_reversals par ON par.allocation_id = pa.id
		WHERE pa.garment_id = ANY($1::text[]::uuid[])
		GROUP BY pa.garment_id`, garmentIDs)
}

// RefundedAmounts returns the recorded cancellation refund total per garment as numeric text.
func (t *pgTx) RefundedAmounts(ctx context.Context, garmentIDs []string) (map[string]string, error) {
	return t.sumByGarment(ctx, `
		SELECT garment_id::text, coalesce(sum(amount), 0)::text
		FROM cancellation_refunds
		WHERE garment_id = ANY($1::text[]::uuid[])
		GROUP BY garment_id`, garmentIDs)
}

func (t *pgTx) sumByGarment(ctx context.Context, query string, garmentIDs []string) (map[string]string, error) {
	totals := map[string]string{}
	if len(garmentIDs) == 0 {
		return totals, nil
	}
	rows, err := t.tx.Query(ctx, query, garmentIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to sum garment amounts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, total string
		if err := rows.Scan(&id, &total); err != nil {
			return nil, fmt.Errorf("failed to scan garment amounts: %w", err)
		}
		totals[id] = total
	}
	return totals, rows.Err()
}
