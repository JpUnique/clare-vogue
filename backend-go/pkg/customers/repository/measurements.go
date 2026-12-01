package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
)

const measurementColumns = `id, business_id, customer_id, measured_at, unit::text, template_version,
	bust::text, waist::text, hips::text, shoulder_width::text, shoulder_to_waist::text,
	sleeve_length::text, armhole::text, desired_dress_length::text,
	custom_measurements, notes, created_by, created_at`

func scanMeasurementSet(row pgx.Row) (*model.MeasurementSet, error) {
	var m model.MeasurementSet
	err := row.Scan(&m.ID, &m.BusinessID, &m.CustomerID, &m.MeasuredAt, &m.Unit, &m.TemplateVersion,
		&m.Bust, &m.Waist, &m.Hips, &m.ShoulderWidth, &m.ShoulderToWaist,
		&m.SleeveLength, &m.Armhole, &m.DesiredDressLength,
		&m.CustomMeasurements, &m.Notes, &m.CreatedBy, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// GetCustomerArchiveState reports whether a customer exists in the business and whether it is archived.
func (r *postgres) GetCustomerArchiveState(ctx context.Context, businessID, customerID string) (exists bool, archived bool, err error) {
	const query = `SELECT archived_at IS NOT NULL FROM customers WHERE id = $1 AND business_id = $2`
	err = r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, query, customerID, businessID).Scan(&archived)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, false, nil
		}
		return false, false, fmt.Errorf("failed to look up customer: %w", err)
	}
	return true, archived, nil
}

func (r *postgres) CreateMeasurementSet(ctx context.Context, in model.NewMeasurementSet) (*model.MeasurementSet, error) {
	query := `
		INSERT INTO measurement_sets
		(business_id, customer_id, measured_at, unit, template_version, bust, waist, hips,
		 shoulder_width, shoulder_to_waist, sleeve_length, armhole, desired_dress_length,
		 custom_measurements, notes, created_by)
		VALUES ($1, $2, $3, $4::measurement_unit, $5, $6::numeric, $7::numeric, $8::numeric,
		 $9::numeric, $10::numeric, $11::numeric, $12::numeric, $13::numeric, $14::jsonb, $15, $16)
		RETURNING ` + measurementColumns

	var m *model.MeasurementSet
	err := r.db.WithRLSContext(ctx, in.CreatedBy, in.BusinessID, func(tx pgx.Tx) error {
		var err error
		row := tx.QueryRow(ctx, query,
			in.BusinessID, in.CustomerID, in.MeasuredAt, in.Unit, in.TemplateVersion,
			in.Bust, in.Waist, in.Hips, in.ShoulderWidth, in.ShoulderToWaist,
			in.SleeveLength, in.Armhole, in.DesiredDressLength,
			string(in.CustomMeasurements), in.Notes, in.CreatedBy)
		m, err = scanMeasurementSet(row)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create measurement set: %w", err)
	}
	return m, nil
}

func (r *postgres) ListMeasurementSets(ctx context.Context, businessID, customerID string) ([]*model.MeasurementSet, error) {
	query := `SELECT ` + measurementColumns + `
		FROM measurement_sets
		WHERE business_id = $1 AND customer_id = $2
		ORDER BY measured_at DESC, id DESC`

	sets := make([]*model.MeasurementSet, 0)
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, businessID, customerID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			m, err := scanMeasurementSet(rows)
			if err != nil {
				return fmt.Errorf("failed to scan measurement set: %w", err)
			}
			sets = append(sets, m)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list measurement sets: %w", err)
	}
	return sets, nil
}
