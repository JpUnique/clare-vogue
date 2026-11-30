package service

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
	"github.com/jpunique/clare-vogue/backend/pkg/media/repository"
)

func (s *Service) GrantPortfolioConsent(ctx context.Context, userID, businessID, mediaID string, in model.GrantConsentInput) (*model.PortfolioConsentEvent, error) {
	var out *model.PortfolioConsentEvent
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		media, err := tx.GetMedia(ctx, mediaID, true)
		if err != nil {
			return err
		}
		if media == nil || media.Status != "available" {
			return model.NotFound("Available media was not found.")
		}
		latest, err := tx.LatestConsentAction(ctx, mediaID)
		if err != nil {
			return err
		}
		if latest == "granted" {
			return model.Conflict("Portfolio consent is already active for this media.")
		}
		method := in.Method
		out, err = tx.InsertConsentEvent(ctx, &model.PortfolioConsentEvent{
			BusinessID: businessID, MediaID: mediaID, Action: "granted", Method: &method,
			OccurredAt: in.ConsentedAt, Note: normalizeNote(in.Note), ActorID: userID,
		})
		return err
	})
	return out, err
}

func (s *Service) WithdrawPortfolioConsent(ctx context.Context, userID, businessID, mediaID string, in model.WithdrawConsentInput) (*model.PortfolioConsentEvent, error) {
	var out *model.PortfolioConsentEvent
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		media, err := tx.GetMedia(ctx, mediaID, true)
		if err != nil {
			return err
		}
		if media == nil {
			return model.NotFound("Media was not found.")
		}
		latest, err := tx.LatestConsentAction(ctx, mediaID)
		if err != nil {
			return err
		}
		if latest != "granted" {
			return model.Conflict("There is no active portfolio consent to withdraw.")
		}
		out, err = tx.InsertConsentEvent(ctx, &model.PortfolioConsentEvent{
			BusinessID: businessID, MediaID: mediaID, Action: "withdrawn", Method: nil,
			OccurredAt: in.WithdrawnAt, Note: normalizeNote(in.Note), ActorID: userID,
		})
		return err
	})
	return out, err
}

func (s *Service) ListPortfolioConsent(ctx context.Context, businessID, mediaID string) ([]model.PortfolioConsentEvent, error) {
	var out []model.PortfolioConsentEvent
	err := s.repo.WithBusinessTx(ctx, businessID, func(tx repository.TxRepository) error {
		media, err := tx.GetMedia(ctx, mediaID, false)
		if err != nil {
			return err
		}
		if media == nil {
			return model.NotFound("Media was not found.")
		}
		out, err = tx.ListConsentEvents(ctx, mediaID)
		return err
	})
	return out, err
}
