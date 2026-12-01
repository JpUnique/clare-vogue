package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

func (r *postgresRepository) ListClientStories(ctx context.Context, businessID string) ([]*model.ClientStoryListItem, error) {
	const query = `
		SELECT s.id, s.customer_id, c.name, s.order_id, o.reference, s.garment_id, g.description,
		       s.media_id, s.rating, s.feedback, s.created_at, m.status::text = 'available'
		FROM client_stories s
		INNER JOIN customers c ON c.id = s.customer_id AND c.business_id = s.business_id
		INNER JOIN orders o ON o.id = s.order_id AND o.business_id = s.business_id
		INNER JOIN garments g ON g.id = s.garment_id AND g.business_id = s.business_id
		INNER JOIN media_objects m ON m.id = s.media_id AND m.business_id = s.business_id
		WHERE s.business_id = $1
		ORDER BY s.created_at DESC, s.id DESC`

	items := make([]*model.ClientStoryListItem, 0)
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, businessID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s model.ClientStoryListItem
			if err := rows.Scan(&s.ID, &s.CustomerID, &s.CustomerName, &s.OrderID, &s.OrderReference, &s.GarmentID,
				&s.GarmentName, &s.MediaID, &s.Rating, &s.Feedback, &s.CreatedAt, &s.VideoAvailable); err != nil {
				return fmt.Errorf("failed to scan client story: %w", err)
			}
			items = append(items, &s)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list client stories: %w", err)
	}
	return items, nil
}

func (r *postgresRepository) GetStoryGarment(ctx context.Context, businessID, garmentID string) (*model.StoryGarment, error) {
	var g model.StoryGarment
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id, order_id, customer_id FROM garments WHERE id = $1 AND business_id = $2`, garmentID, businessID).Scan(&g.ID, &g.OrderID, &g.CustomerID)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to look up garment: %w", err)
	}
	return &g, nil
}

func (r *postgresRepository) GetStoryMedia(ctx context.Context, businessID, mediaID string) (*model.StoryMedia, error) {
	var m model.StoryMedia
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id, garment_id, status::text FROM media_objects WHERE id = $1 AND business_id = $2`, mediaID, businessID).Scan(&m.ID, &m.GarmentID, &m.Status)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to look up media: %w", err)
	}
	return &m, nil
}

func (r *postgresRepository) ClientStoryExistsForMedia(ctx context.Context, businessID, mediaID string) (bool, error) {
	var one int
	err := r.db.WithRLSContext(ctx, "", businessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT 1 FROM client_stories WHERE media_id = $1 AND business_id = $2`, mediaID, businessID).Scan(&one)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to look up client story: %w", err)
	}
	return true, nil
}

func (r *postgresRepository) CreateClientStory(ctx context.Context, in model.NewClientStory) (*model.ClientStory, error) {
	const query = `
		INSERT INTO client_stories (business_id, customer_id, order_id, garment_id, media_id, rating, feedback, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (business_id, media_id) DO NOTHING
		RETURNING id, business_id, customer_id, order_id, garment_id, media_id, rating, feedback, created_by, created_at`

	var s model.ClientStory
	err := r.db.WithRLSContext(ctx, in.CreatedBy, in.BusinessID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, query, in.BusinessID, in.CustomerID, in.OrderID, in.GarmentID, in.MediaID, in.Rating, in.Feedback, in.CreatedBy).Scan(
			&s.ID, &s.BusinessID, &s.CustomerID, &s.OrderID, &s.GarmentID, &s.MediaID, &s.Rating, &s.Feedback, &s.CreatedBy, &s.CreatedAt)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to create client story: %w", err)
	}
	return &s, nil
}
