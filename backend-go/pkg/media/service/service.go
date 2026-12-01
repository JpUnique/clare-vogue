package service

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
	"github.com/jpunique/clare-vogue/backend/pkg/media/repository"
	"github.com/jpunique/clare-vogue/backend/pkg/media/storage"
)

type Service struct {
	repo    repository.Repository
	storage storage.Storage
}

func New(repo repository.Repository, store storage.Storage) *Service {
	return &Service{repo: repo, storage: store}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func logStorageFailure(event string, err error) {
	log.Printf(`{"event":%q,"errorName":"storage_error"}`, event)
	_ = err
}

func storageUnconfigured(err error) bool { return errors.Is(err, model.ErrStorageNotConfigured) }

func normalizeNote(note *string) *string {
	if note == nil {
		return nil
	}
	n := strings.TrimSpace(*note)
	if n == "" {
		return nil
	}
	return &n
}

func (s *Service) RequestUpload(ctx context.Context, userID, businessID, garmentID string, in model.UploadRequestInput) (*model.UploadResponse, error) {
	filename, err := validateMediaUpload(in.Filename, in.ContentType, in.Size)
	if err != nil {
		return nil, model.BadRequest(err.Error())
	}

	var resp *model.UploadResponse
	err = s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		ok, err := tx.GarmentExists(ctx, garmentID)
		if err != nil {
			return err
		}
		if !ok {
			return model.NotFound("Garment was not found.")
		}

		mediaID := uuid.NewString()
		objectKey := businessID + "/" + garmentID + "/" + mediaID
		expiresAt := time.Now().Add(model.SignedURLLifetime)
		uploadURL, err := s.storage.CreateUploadURL(ctx, objectKey, in.ContentType, in.Size)
		if err != nil {
			if storageUnconfigured(err) {
				return model.Unavailable("Private media storage is not configured.")
			}
			return err
		}
		media, err := tx.InsertMedia(ctx, &model.MediaObject{
			ID: mediaID, BusinessID: businessID, GarmentID: garmentID, ObjectKey: objectKey,
			OriginalFilename: filename, ContentType: in.ContentType,
			FileSizeBytes: itoa(in.Size), UploadedBy: userID, UploadExpiresAt: expiresAt,
		})
		if err != nil {
			return err
		}
		resp = &model.UploadResponse{
			Media: media, UploadURL: uploadURL, UploadExpiresAt: expiresAt,
			RequiredHeaders: map[string]string{"Content-Type": in.ContentType},
		}
		return nil
	})
	return resp, err
}

func (s *Service) ListGarmentMedia(ctx context.Context, businessID, garmentID string) ([]model.MediaObject, error) {
	var out []model.MediaObject
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		ok, err := tx.GarmentExists(ctx, garmentID)
		if err != nil {
			return err
		}
		if !ok {
			return model.NotFound("Garment was not found.")
		}
		out, err = tx.ListAvailableMedia(ctx, garmentID)
		return err
	})
	return out, err
}

func (s *Service) CompleteUpload(ctx context.Context, businessID, mediaID string) (*model.MediaObject, error) {
	var out *model.MediaObject
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		media, err := tx.GetMedia(ctx, mediaID, true)
		if err != nil {
			return err
		}
		if media == nil || media.Status == "deleted" {
			return model.NotFound("Media was not found.")
		}
		if media.Status == "available" {
			out = media
			return nil
		}
		if media.UploadExpiresAt.Before(time.Now()) {
			return model.Conflict("The media upload URL has expired.")
		}

		length, err := s.storage.InspectObject(ctx, media.ObjectKey)
		var prefix []byte
		if err == nil {
			prefix, err = s.storage.ReadObjectPrefix(ctx, media.ObjectKey)
		}
		if err != nil {
			switch {
			case errors.Is(err, model.ErrStorageNotFound):
				return model.Conflict("The uploaded media object could not be found.")
			case storageUnconfigured(err):
				return model.Unavailable("Private media storage is not configured.")
			}
			logStorageFailure("media_upload_verification_failed", err)
			return model.Unavailable("Uploaded media could not be verified.")
		}

		if itoa(length) != media.FileSizeBytes {
			return model.BadRequest("The uploaded file size does not match the requested size.")
		}
		if err := verifyMediaSignature(prefix, media.ContentType); err != nil {
			return model.BadRequest(err.Error())
		}

		completed, err := tx.MarkMediaAvailable(ctx, mediaID)
		if err != nil {
			return err
		}
		if completed == nil {
			return model.Conflict("The media upload state has changed.")
		}
		out = completed
		return nil
	})
	return out, err
}

func (s *Service) CreateDownloadURL(ctx context.Context, businessID, mediaID string) (map[string]any, error) {
	var out map[string]any
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		media, err := tx.GetMedia(ctx, mediaID, false)
		if err != nil {
			return err
		}
		if media == nil {
			return model.NotFound("Media was not found.")
		}
		if media.Status != "available" {
			return model.NotFound("Available media was not found.")
		}
		url, err := s.storage.CreateDownloadURL(ctx, media.ObjectKey)
		if err != nil {
			if storageUnconfigured(err) {
				return model.Unavailable("Private media storage is not configured.")
			}
			return err
		}
		out = map[string]any{"downloadUrl": url, "expiresInSeconds": int(model.SignedURLLifetime.Seconds())}
		return nil
	})
	return out, err
}

func (s *Service) DeleteMedia(ctx context.Context, businessID, mediaID string) (map[string]bool, error) {
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		media, err := tx.GetMedia(ctx, mediaID, true)
		if err != nil {
			return err
		}
		if media == nil || media.Status == "deleted" {
			return model.NotFound("Media was not found.")
		}
		if err := s.storage.DeleteObject(ctx, media.ObjectKey); err != nil {
			logStorageFailure("media_object_deletion_failed", err)
			return model.Unavailable("Media could not be deleted from private storage.")
		}
		return tx.MarkMediaDeleted(ctx, mediaID)
	})
	if err != nil {
		return nil, err
	}
	return map[string]bool{"deleted": true}, nil
}
