package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"

	"github.com/jackc/pgx/v5"
)

const settlementColumns = `
	id::text, business_id::text, garment_id::text, amount_to_refund::text,
	amount_retained::text, reason, customer_agreement, actor_id::text, created_at`

const refundColumns = `
	id::text, business_id::text, garment_id::text, settlement_id::text, amount::text,
	method::text, reference, note, refunded_at, actor_id::text, created_at`

const deliveryColumns = `
	id::text, business_id::text, garment_id::text, event_type::text, method::text,
	recipient_name, notes, occurred_at, balance_at_delivery::text, agreement_terms,
	agreed_follow_up_at, reverses_delivery_event_id::text, correction_reason,
	actor_id::text, created_at`

func scanSettlement(row pgx.Row) (*model.CancellationSettlement, error) {
	var s model.CancellationSettlement
	err := row.Scan(&s.ID, &s.BusinessID, &s.GarmentID, &s.AmountToRefund, &s.AmountRetained,
		&s.Reason, &s.CustomerAgreement, &s.ActorID, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func scanRefund(row pgx.Row) (*model.CancellationRefund, error) {
	var r model.CancellationRefund
	err := row.Scan(&r.ID, &r.BusinessID, &r.GarmentID, &r.SettlementID, &r.Amount,
		&r.Method, &r.Reference, &r.Note, &r.RefundedAt, &r.ActorID, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func scanDelivery(row pgx.Row) (*model.GarmentDeliveryEvent, error) {
	var d model.GarmentDeliveryEvent
	err := row.Scan(&d.ID, &d.BusinessID, &d.GarmentID, &d.EventType, &d.Method,
		&d.RecipientName, &d.Notes, &d.OccurredAt, &d.BalanceAtDelivery, &d.AgreementTerms,
		&d.AgreedFollowUpAt, &d.ReversesDeliveryID, &d.CorrectionReason, &d.ActorID, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (t *pgTx) SettlementExists(ctx context.Context, garmentID string) (bool, error) {
	var exists bool
	err := t.tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM cancellation_settlements WHERE garment_id = $1::text::uuid)`,
		garmentID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check cancellation settlement: %w", err)
	}
	return exists, nil
}

func (t *pgTx) InsertSettlement(ctx context.Context, in model.NewSettlement) (*model.CancellationSettlement, error) {
	s, err := scanSettlement(t.tx.QueryRow(ctx, `
		INSERT INTO cancellation_settlements (
			business_id, garment_id, amount_to_refund, amount_retained, reason, customer_agreement, actor_id
		) VALUES ($1::text::uuid, $2::text::uuid, $3::text::numeric, $4::text::numeric, $5, $6, $7::text::uuid)
		RETURNING`+settlementColumns,
		t.BusinessID, in.GarmentID, in.AmountToRefund, in.AmountRetained, in.Reason, in.CustomerAgreement, t.UserID))
	if err != nil {
		return nil, fmt.Errorf("failed to create cancellation settlement: %w", err)
	}
	return s, nil
}

// GetSettlementByGarment returns nil when no settlement exists.
func (t *pgTx) GetSettlementByGarment(ctx context.Context, garmentID string) (*model.CancellationSettlement, error) {
	s, err := scanSettlement(t.tx.QueryRow(ctx,
		`SELECT`+settlementColumns+` FROM cancellation_settlements WHERE garment_id = $1::text::uuid LIMIT 1`, garmentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get cancellation settlement: %w", err)
	}
	return s, nil
}

// LockSettlement returns the settlement locked FOR UPDATE, or nil when absent.
func (t *pgTx) LockSettlement(ctx context.Context, settlementID, garmentID string) (*model.CancellationSettlement, error) {
	s, err := scanSettlement(t.tx.QueryRow(ctx,
		`SELECT`+settlementColumns+` FROM cancellation_settlements
		 WHERE id = $1::text::uuid AND garment_id = $2::text::uuid LIMIT 1 FOR UPDATE`, settlementID, garmentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to lock cancellation settlement: %w", err)
	}
	return s, nil
}

func (t *pgTx) ListRefunds(ctx context.Context, settlementID string) ([]model.CancellationRefund, error) {
	rows, err := t.tx.Query(ctx,
		`SELECT`+refundColumns+` FROM cancellation_refunds WHERE settlement_id = $1::text::uuid ORDER BY refunded_at, id`,
		settlementID)
	if err != nil {
		return nil, fmt.Errorf("failed to list cancellation refunds: %w", err)
	}
	defer rows.Close()
	refunds := []model.CancellationRefund{}
	for rows.Next() {
		r, err := scanRefund(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan cancellation refund: %w", err)
		}
		refunds = append(refunds, *r)
	}
	return refunds, rows.Err()
}

// RefundTotal returns the settlement's recorded refund total as numeric text.
func (t *pgTx) RefundTotal(ctx context.Context, settlementID string) (string, error) {
	var total string
	err := t.tx.QueryRow(ctx,
		`SELECT coalesce(sum(amount), 0)::text FROM cancellation_refunds WHERE settlement_id = $1::text::uuid`,
		settlementID).Scan(&total)
	if err != nil {
		return "", fmt.Errorf("failed to total cancellation refunds: %w", err)
	}
	return total, nil
}

func (t *pgTx) InsertRefund(ctx context.Context, in model.NewCancellationRefund) (*model.CancellationRefund, error) {
	r, err := scanRefund(t.tx.QueryRow(ctx, `
		INSERT INTO cancellation_refunds (
			business_id, garment_id, settlement_id, amount, method, reference, note, refunded_at, actor_id
		) VALUES (
			$1::text::uuid, $2::text::uuid, $3::text::uuid, $4::text::numeric,
			$5::text::refund_method, $6, $7, $8, $9::text::uuid
		) RETURNING`+refundColumns,
		t.BusinessID, in.GarmentID, in.SettlementID, in.Amount, in.Method, in.Reference, in.Note, in.RefundedAt, t.UserID))
	if err != nil {
		return nil, fmt.Errorf("failed to record cancellation refund: %w", err)
	}
	return r, nil
}

// ListDeliveryEvents returns deliveries oldest first, or newest first when desc is set.
func (t *pgTx) ListDeliveryEvents(ctx context.Context, garmentID string, desc bool) ([]model.GarmentDeliveryEvent, error) {
	order := "created_at, id"
	if desc {
		order = "created_at DESC, id DESC"
	}
	rows, err := t.tx.Query(ctx,
		`SELECT`+deliveryColumns+` FROM delivery_events WHERE garment_id = $1::text::uuid ORDER BY `+order, garmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list delivery events: %w", err)
	}
	defer rows.Close()
	events := []model.GarmentDeliveryEvent{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan delivery event: %w", err)
		}
		events = append(events, *d)
	}
	return events, rows.Err()
}

func (t *pgTx) InsertDelivered(ctx context.Context, in model.NewDelivery) (*model.GarmentDeliveryEvent, error) {
	d, err := scanDelivery(t.tx.QueryRow(ctx, `
		INSERT INTO delivery_events (
			business_id, garment_id, event_type, method, recipient_name, notes, occurred_at,
			balance_at_delivery, agreement_terms, agreed_follow_up_at, actor_id
		) VALUES (
			$1::text::uuid, $2::text::uuid, 'delivered', $3::text::delivery_method, $4, $5, $6,
			$7::text::numeric, $8, $9, $10::text::uuid
		) RETURNING`+deliveryColumns,
		t.BusinessID, in.GarmentID, in.Method, in.RecipientName, in.Notes, in.OccurredAt,
		in.BalanceMinor, in.AgreementTerms, in.AgreedFollowUpAt, t.UserID))
	if err != nil {
		return nil, fmt.Errorf("failed to record delivery: %w", err)
	}
	return d, nil
}

func (t *pgTx) InsertDeliveryReversal(ctx context.Context, garmentID, reversesID, reason string) (*model.GarmentDeliveryEvent, error) {
	d, err := scanDelivery(t.tx.QueryRow(ctx, `
		INSERT INTO delivery_events (
			business_id, garment_id, event_type, reverses_delivery_event_id, correction_reason, actor_id
		) VALUES (
			$1::text::uuid, $2::text::uuid, 'reversed', $3::text::uuid, $4, $5::text::uuid
		) RETURNING`+deliveryColumns,
		t.BusinessID, garmentID, reversesID, reason, t.UserID))
	if err != nil {
		return nil, fmt.Errorf("failed to record delivery reversal: %w", err)
	}
	return d, nil
}
