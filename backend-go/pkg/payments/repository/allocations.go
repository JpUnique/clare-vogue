package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

func (t *pgTx) LockGarments(ctx context.Context, orderID string, garmentIDs []string) ([]model.PaymentGarment, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT id::text, stage::text, agreed_price::text
		FROM garments
		WHERE order_id = $1 AND id = ANY($2::uuid[])
		ORDER BY id
		FOR UPDATE
	`, orderID, garmentIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.PaymentGarment
	for rows.Next() {
		var g model.PaymentGarment
		if err := rows.Scan(&g.ID, &g.Stage, &g.AgreedPrice); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (t *pgTx) LockGarmentByID(ctx context.Context, garmentID string) (*model.PaymentGarment, error) {
	var g model.PaymentGarment
	err := t.tx.QueryRow(ctx, `
		SELECT id::text, stage::text, agreed_price::text
		FROM garments WHERE id = $1 LIMIT 1 FOR UPDATE
	`, garmentID).Scan(&g.ID, &g.Stage, &g.AgreedPrice)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &g, nil
}

func (t *pgTx) GarmentAllocatedAmount(ctx context.Context, garmentID string) (string, error) {
	var total string
	err := t.tx.QueryRow(ctx, `
		SELECT coalesce(sum(CASE WHEN r.id IS NULL THEN a.amount ELSE 0 END), 0)::text
		FROM payment_allocations a
		LEFT JOIN payment_allocation_reversals r ON r.allocation_id = a.id
		WHERE a.garment_id = $1
	`, garmentID).Scan(&total)
	return total, err
}

func (t *pgTx) PaymentAllocatedAmount(ctx context.Context, paymentID string) (string, error) {
	var total string
	err := t.tx.QueryRow(ctx, `
		SELECT coalesce(sum(CASE WHEN r.id IS NULL THEN a.amount ELSE 0 END), 0)::text
		FROM payment_allocations a
		LEFT JOIN payment_allocation_reversals r ON r.allocation_id = a.id
		WHERE a.payment_id = $1
	`, paymentID).Scan(&total)
	return total, err
}

func (t *pgTx) InsertAllocation(ctx context.Context, businessID, orderID, paymentID, garmentID, amount, allocatedBy string) (*model.PaymentAllocationRecord, error) {
	return scanAllocationRow(t.tx.QueryRow(ctx, `
		INSERT INTO payment_allocations (business_id, order_id, payment_id, garment_id, amount, allocated_by)
		VALUES ($1, $2, $3, $4, $5::numeric, $6)
		RETURNING `+allocationColumns,
		businessID, orderID, paymentID, garmentID, amount, allocatedBy))
}

func (t *pgTx) ListOrderAllocationHistory(ctx context.Context, orderID string) ([]model.PaymentAllocationHistory, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT a.id::text, a.business_id::text, a.order_id::text, a.payment_id::text,
		       a.garment_id::text, a.amount::text, a.allocated_by::text, a.created_at,
		       r.id::text, r.business_id::text, r.order_id::text, r.payment_id::text,
		       r.garment_id::text, r.allocation_id::text, r.reason, r.actor_id::text, r.created_at
		FROM payment_allocations a
		LEFT JOIN payment_allocation_reversals r ON r.allocation_id = a.id
		WHERE a.order_id = $1
		ORDER BY a.created_at, a.id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.PaymentAllocationHistory{}
	for rows.Next() {
		var a model.PaymentAllocationRecord
		var aCreated time.Time
		var rID, rBusiness, rOrder, rPayment, rGarment, rAllocation, rReason, rActor *string
		var rCreated *time.Time
		if err := rows.Scan(&a.ID, &a.BusinessID, &a.OrderID, &a.PaymentID, &a.GarmentID,
			&a.Amount, &a.AllocatedBy, &aCreated,
			&rID, &rBusiness, &rOrder, &rPayment, &rGarment, &rAllocation, &rReason, &rActor, &rCreated); err != nil {
			return nil, err
		}
		a.CreatedAt = isoTime(aCreated)
		h := model.PaymentAllocationHistory{Allocation: a}
		if rID != nil {
			h.Reversal = &model.PaymentAllocationReversalRecord{
				ID: *rID, BusinessID: *rBusiness, OrderID: *rOrder, PaymentID: *rPayment,
				GarmentID: *rGarment, AllocationID: *rAllocation, Reason: *rReason,
				ActorID: *rActor, CreatedAt: isoTime(*rCreated),
			}
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (t *pgTx) LockAllocation(ctx context.Context, orderID, paymentID, allocationID string) (*model.PaymentAllocationRecord, error) {
	a, err := scanAllocationRow(t.tx.QueryRow(ctx, `SELECT `+allocationColumns+`
		FROM payment_allocations WHERE id = $1 AND payment_id = $2 AND order_id = $3
		LIMIT 1 FOR UPDATE`, allocationID, paymentID, orderID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return a, nil
}

func (t *pgTx) AllocationReversed(ctx context.Context, allocationID string) (bool, error) {
	return exists(ctx, t.tx, `SELECT id::text FROM payment_allocation_reversals WHERE allocation_id = $1 LIMIT 1`, allocationID)
}

func (t *pgTx) GarmentHasCancellationSettlement(ctx context.Context, garmentID string) (bool, error) {
	return exists(ctx, t.tx, `SELECT id::text FROM cancellation_settlements WHERE garment_id = $1 LIMIT 1`, garmentID)
}

func (t *pgTx) InsertAllocationReversal(ctx context.Context, businessID, orderID, paymentID, garmentID, allocationID, reason, actorID string) (*model.PaymentAllocationReversalRecord, error) {
	return scanReversalRow(t.tx.QueryRow(ctx, `
		INSERT INTO payment_allocation_reversals
			(business_id, order_id, payment_id, garment_id, allocation_id, reason, actor_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+reversalColumns,
		businessID, orderID, paymentID, garmentID, allocationID, reason, actorID))
}

func (t *pgTx) AllocationReversalFlags(ctx context.Context, paymentID string) ([]bool, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT r.id IS NOT NULL
		FROM payment_allocations a
		LEFT JOIN payment_allocation_reversals r ON r.allocation_id = a.id
		WHERE a.payment_id = $1
	`, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []bool
	for rows.Next() {
		var reversed bool
		if err := rows.Scan(&reversed); err != nil {
			return nil, err
		}
		out = append(out, reversed)
	}
	return out, rows.Err()
}

func exists(ctx context.Context, tx pgx.Tx, query string, arg string) (bool, error) {
	var id string
	if err := tx.QueryRow(ctx, query, arg).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
