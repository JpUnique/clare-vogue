package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

const mediaColumns = `id, business_id, garment_id, object_key, original_filename, content_type,
	file_size_bytes::text, status::text, uploaded_by, created_at, upload_expires_at, completed_at`

func scanMedia(row pgx.Row) (*model.MediaObject, error) {
	var m model.MediaObject
	err := row.Scan(&m.ID, &m.BusinessID, &m.GarmentID, &m.ObjectKey, &m.OriginalFilename,
		&m.ContentType, &m.FileSizeBytes, &m.Status, &m.UploadedBy, &m.CreatedAt,
		&m.UploadExpiresAt, &m.CompletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (t *pgTx) GarmentExists(ctx context.Context, garmentID string) (bool, error) {
	var id string
	err := t.tx.QueryRow(ctx, `SELECT id FROM garments WHERE id = $1 LIMIT 1`, garmentID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (t *pgTx) InsertMedia(ctx context.Context, m *model.MediaObject) (*model.MediaObject, error) {
	return scanMedia(t.tx.QueryRow(ctx, `
		INSERT INTO media_objects
		(id, business_id, garment_id, object_key, original_filename, content_type,
		 file_size_bytes, uploaded_by, upload_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::numeric, $8, $9)
		RETURNING `+mediaColumns,
		m.ID, m.BusinessID, m.GarmentID, m.ObjectKey, m.OriginalFilename, m.ContentType,
		m.FileSizeBytes, m.UploadedBy, m.UploadExpiresAt))
}

func (t *pgTx) ListAvailableMedia(ctx context.Context, garmentID string) ([]model.MediaObject, error) {
	rows, err := t.tx.Query(ctx, `
		SELECT `+mediaColumns+` FROM media_objects
		WHERE garment_id = $1 AND status = 'available'
		ORDER BY created_at DESC, id DESC`, garmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []model.MediaObject{}
	for rows.Next() {
		m, err := scanMedia(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// GetMedia returns nil when the row does not exist. lock adds FOR UPDATE.
func (t *pgTx) GetMedia(ctx context.Context, mediaID string, lock bool) (*model.MediaObject, error) {
	q := `SELECT ` + mediaColumns + ` FROM media_objects WHERE id = $1 LIMIT 1`
	if lock {
		q += ` FOR UPDATE`
	}
	return scanMedia(t.tx.QueryRow(ctx, q, mediaID))
}

// MarkMediaAvailable moves pending -> available; nil means the state changed.
func (t *pgTx) MarkMediaAvailable(ctx context.Context, mediaID string) (*model.MediaObject, error) {
	return scanMedia(t.tx.QueryRow(ctx, `
		UPDATE media_objects SET status = 'available', completed_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING `+mediaColumns, mediaID))
}

func (t *pgTx) MarkMediaDeleted(ctx context.Context, mediaID string) error {
	_, err := t.tx.Exec(ctx,
		`UPDATE media_objects SET status = 'deleted', completed_at = NULL WHERE id = $1`, mediaID)
	return err
}
