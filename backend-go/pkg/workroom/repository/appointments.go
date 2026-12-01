package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

const appointmentColumns = `id, business_id, customer_id, order_id, garment_id, type::text, scheduled_at,
	status::text, notes, created_by, created_at, updated_at`

func scanAppointment(row pgx.Row) (*model.Appointment, error) {
	var a model.Appointment
	err := row.Scan(&a.ID, &a.BusinessID, &a.CustomerID, &a.OrderID, &a.GarmentID, &a.Type, &a.ScheduledAt,
		&a.Status, &a.Notes, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *postgresRepository) ListAppointments(ctx context.Context, businessID string) ([]*model.AppointmentListItem, error) {
	const query = `
		SELECT a.id, a.customer_id, c.name, a.order_id, o.reference, a.garment_id, a.type::text,
		       a.scheduled_at, a.status::text, a.notes, a.created_at, a.updated_at
		FROM atelier_appointments a
		INNER JOIN customers c ON c.id = a.customer_id AND c.business_id = a.business_id
		LEFT JOIN orders o ON o.id = a.order_id AND o.business_id = a.business_id
		WHERE a.business_id = $1
		ORDER BY a.scheduled_at ASC`

	items := make([]*model.AppointmentListItem, 0)
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, businessID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a model.AppointmentListItem
			if err := rows.Scan(&a.ID, &a.CustomerID, &a.CustomerName, &a.OrderID, &a.OrderReference, &a.GarmentID,
				&a.Type, &a.ScheduledAt, &a.Status, &a.Notes, &a.CreatedAt, &a.UpdatedAt); err != nil {
				return fmt.Errorf("failed to scan appointment: %w", err)
			}
			items = append(items, &a)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list appointments: %w", err)
	}
	return items, nil
}

func (r *postgresRepository) CustomerExists(ctx context.Context, businessID, customerID string) (bool, error) {
	var one int
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT 1 FROM customers WHERE id = $1 AND business_id = $2`, customerID, businessID).Scan(&one)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to look up customer: %w", err)
	}
	return true, nil
}

func (r *postgresRepository) GetOrderCustomerID(ctx context.Context, businessID, orderID string) (string, error) {
	var customerID string
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT customer_id FROM orders WHERE id = $1 AND business_id = $2`, orderID, businessID).Scan(&customerID)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to look up order: %w", err)
	}
	return customerID, nil
}

func (r *postgresRepository) GarmentBelongsToOrder(ctx context.Context, businessID, garmentID, orderID, customerID string) (bool, error) {
	var one int
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT 1 FROM garments WHERE id = $1 AND business_id = $2 AND order_id = $3 AND customer_id = $4`,
			garmentID, businessID, orderID, customerID).Scan(&one)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to look up garment: %w", err)
	}
	return true, nil
}

func (r *postgresRepository) CreateAppointment(ctx context.Context, in model.NewAppointment) (*model.Appointment, error) {
	query := `
		INSERT INTO atelier_appointments
		(business_id, customer_id, order_id, garment_id, type, scheduled_at, status, notes, created_by)
		VALUES ($1, $2, $3, $4, $5::atelier_appointment_type, $6, $7::atelier_appointment_status, $8, $9)
		RETURNING ` + appointmentColumns

	var a *model.Appointment
	err := r.db.WithRLSContext(ctx, in.CreatedBy, in.BusinessID, func(tx pgx.Tx) error {
		var err error
		a, err = scanAppointment(tx.QueryRow(ctx, query,
			in.BusinessID, in.CustomerID, in.OrderID, in.GarmentID, in.Type, in.ScheduledAt, in.Status, in.Notes, in.CreatedBy))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create appointment: %w", err)
	}
	return a, nil
}

func (r *postgresRepository) UpdateAppointment(ctx context.Context, businessID, appointmentID string, in model.AppointmentUpdate) (*model.Appointment, error) {
	query := `
		UPDATE atelier_appointments SET
			status = COALESCE($3::atelier_appointment_status, status),
			scheduled_at = COALESCE($4, scheduled_at),
			notes = CASE WHEN $5 THEN $6 ELSE notes END,
			updated_at = NOW()
		WHERE id = $1 AND business_id = $2
		RETURNING ` + appointmentColumns

	var a *model.Appointment
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		var err error
		a, err = scanAppointment(tx.QueryRow(ctx, query,
			appointmentID, businessID, in.Status, in.ScheduledAt, in.NotesSet, in.Notes))
		return err
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to update appointment: %w", err)
	}
	return a, nil
}
