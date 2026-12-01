package repository

import (
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

const isoMillis = "2006-01-02T15:04:05.000Z"

func isoTime(t time.Time) string { return t.UTC().Format(isoMillis) }

const paymentColumns = `id::text, business_id::text, order_id::text, amount::text, method::text,
	reference, note, received_at, received_by::text, created_at`

const allocationColumns = `id::text, business_id::text, order_id::text, payment_id::text,
	garment_id::text, amount::text, allocated_by::text, created_at`

const voidColumns = `id::text, business_id::text, order_id::text, payment_id::text, reason, actor_id::text, created_at`

const reversalColumns = `id::text, business_id::text, order_id::text, payment_id::text, garment_id::text,
	allocation_id::text, reason, actor_id::text, created_at`

func scanPaymentRow(row pgx.Row) (*model.PaymentRecord, error) {
	var p model.PaymentRecord
	var receivedAt, createdAt time.Time
	if err := row.Scan(&p.ID, &p.BusinessID, &p.OrderID, &p.Amount, &p.Method,
		&p.Reference, &p.Note, &receivedAt, &p.ReceivedBy, &createdAt); err != nil {
		return nil, err
	}
	p.ReceivedAt = isoTime(receivedAt)
	p.CreatedAt = isoTime(createdAt)
	return &p, nil
}

func scanAllocationRow(row pgx.Row) (*model.PaymentAllocationRecord, error) {
	var a model.PaymentAllocationRecord
	var createdAt time.Time
	if err := row.Scan(&a.ID, &a.BusinessID, &a.OrderID, &a.PaymentID, &a.GarmentID,
		&a.Amount, &a.AllocatedBy, &createdAt); err != nil {
		return nil, err
	}
	a.CreatedAt = isoTime(createdAt)
	return &a, nil
}

func scanReversalRow(row pgx.Row) (*model.PaymentAllocationReversalRecord, error) {
	var r model.PaymentAllocationReversalRecord
	var createdAt time.Time
	if err := row.Scan(&r.ID, &r.BusinessID, &r.OrderID, &r.PaymentID, &r.GarmentID,
		&r.AllocationID, &r.Reason, &r.ActorID, &createdAt); err != nil {
		return nil, err
	}
	r.CreatedAt = isoTime(createdAt)
	return &r, nil
}

func scanVoidRow(row pgx.Row) (*model.PaymentVoidRecord, error) {
	var v model.PaymentVoidRecord
	var createdAt time.Time
	if err := row.Scan(&v.ID, &v.BusinessID, &v.OrderID, &v.PaymentID, &v.Reason,
		&v.ActorID, &createdAt); err != nil {
		return nil, err
	}
	v.CreatedAt = isoTime(createdAt)
	return &v, nil
}
