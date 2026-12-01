package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

func (t *pgTx) OrderExists(ctx context.Context, orderID string, lock bool) (bool, error) {
	query := `SELECT id::text FROM orders WHERE id = $1 LIMIT 1`
	if lock {
		query += ` FOR UPDATE`
	}
	var id string
	if err := t.tx.QueryRow(ctx, query, orderID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (t *pgTx) InsertPayment(ctx context.Context, businessID, orderID, amount, method string,
	reference, note *string, receivedAt time.Time, receivedBy string) (*model.PaymentRecord, error) {
	return scanPaymentRow(t.tx.QueryRow(ctx, `
		INSERT INTO payments (business_id, order_id, amount, method, reference, note, received_at, received_by)
		VALUES ($1, $2, $3::numeric, $4::payment_method, $5, $6, $7, $8)
		RETURNING `+paymentColumns,
		businessID, orderID, amount, method, reference, note, receivedAt, receivedBy))
}

func (t *pgTx) ListOrderPayments(ctx context.Context, orderID string) ([]model.PaymentRecord, error) {
	rows, err := t.tx.Query(ctx, `SELECT `+paymentColumns+`
		FROM payments WHERE order_id = $1 ORDER BY received_at DESC, id DESC`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.PaymentRecord{}
	for rows.Next() {
		p, err := scanPaymentRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (t *pgTx) LockOrderPayment(ctx context.Context, orderID, paymentID string) (*model.PaymentRecord, error) {
	p, err := scanPaymentRow(t.tx.QueryRow(ctx, `SELECT `+paymentColumns+`
		FROM payments WHERE id = $1 AND order_id = $2 LIMIT 1 FOR UPDATE`, paymentID, orderID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (t *pgTx) GetPaymentVoid(ctx context.Context, paymentID string) (*model.PaymentVoidRecord, error) {
	v, err := scanVoidRow(t.tx.QueryRow(ctx, `SELECT `+voidColumns+`
		FROM payment_voids WHERE payment_id = $1 LIMIT 1`, paymentID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return v, nil
}

func (t *pgTx) ListOrderPaymentVoids(ctx context.Context, orderID string) (map[string]model.PaymentVoidRecord, error) {
	rows, err := t.tx.Query(ctx, `SELECT `+voidColumns+` FROM payment_voids WHERE order_id = $1`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]model.PaymentVoidRecord{}
	for rows.Next() {
		v, err := scanVoidRow(rows)
		if err != nil {
			return nil, err
		}
		out[v.PaymentID] = *v
	}
	return out, rows.Err()
}

func (t *pgTx) InsertVoid(ctx context.Context, businessID, orderID, paymentID, actorID, reason string) (*model.PaymentVoidRecord, error) {
	return scanVoidRow(t.tx.QueryRow(ctx, `
		INSERT INTO payment_voids (business_id, order_id, payment_id, actor_id, reason)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+voidColumns,
		businessID, orderID, paymentID, actorID, reason))
}
