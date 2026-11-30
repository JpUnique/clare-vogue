package service

import (
	"context"
	"strings"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/repository"
)

func (s *Service) ListProgress(ctx context.Context, userID, garmentID string) ([]model.GarmentProgressEvent, error) {
	var events []model.GarmentProgressEvent
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		if _, err := requireGarment(ctx, tx, garmentID, false); err != nil {
			return err
		}
		var err error
		events, err = tx.ListProgressEvents(ctx, garmentID)
		return err
	})
	return events, err
}

// RecordProgress advances, repeats, or reworks a garment stage.
func (s *Service) RecordProgress(ctx context.Context, userID, garmentID string, in *model.ProgressRequest) (*model.Garment, error) {
	var result *model.Garment
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := requireGarment(ctx, tx, garmentID, true)
		if err != nil {
			return err
		}
		if err := assertWorkable(garment.Stage, garment.BlockedAt != nil); err != nil {
			return err
		}
		if err := validateStageMove(garment.Stage, in.Stage, in.ReworkReason); err != nil {
			return err
		}

		note := normalizeText(in.Note)
		nextAction := normalizeText(in.NextAction)
		result, err = tx.SetGarmentStage(ctx, garmentID, in.Stage, nextAction)
		if err != nil {
			return err
		}
		eventType := "stage_changed"
		if garment.Stage == in.Stage {
			eventType = "progress_logged"
		}
		return tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID:  garmentID,
			EventType:  eventType,
			FromStage:  &garment.Stage,
			ToStage:    &in.Stage,
			Note:       note,
			NextAction: nextAction,
			Reason:     normalizeText(in.ReworkReason),
		})
	})
	return result, err
}

func (s *Service) Block(ctx context.Context, userID, garmentID string, in *model.ReasonRequest) (*model.Garment, error) {
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, model.BadRequest("A blocking reason is required.")
	}
	var result *model.Garment
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := requireGarment(ctx, tx, garmentID, true)
		if err != nil {
			return err
		}
		if err := assertWorkable(garment.Stage, garment.BlockedAt != nil); err != nil {
			return err
		}
		result, err = tx.BlockGarment(ctx, garmentID, reason)
		if err != nil {
			return err
		}
		return tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID: garmentID, EventType: "blocked",
			FromStage: &garment.Stage, ToStage: &garment.Stage, Reason: &reason,
		})
	})
	return result, err
}

func (s *Service) Resume(ctx context.Context, userID, garmentID string) (*model.Garment, error) {
	var result *model.Garment
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := requireGarment(ctx, tx, garmentID, true)
		if err != nil {
			return err
		}
		if garment.Stage == "cancelled" {
			return model.Conflict("A cancelled garment cannot be resumed.")
		}
		if garment.BlockedAt == nil {
			return model.Conflict("Garment is not blocked.")
		}
		result, err = tx.UnblockGarment(ctx, garmentID)
		if err != nil {
			return err
		}
		return tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID: garmentID, EventType: "unblocked",
			FromStage: &garment.Stage, ToStage: &garment.Stage,
			Reason: garment.BlockingReason, NextAction: garment.NextAction,
		})
	})
	return result, err
}

func (s *Service) Cancel(ctx context.Context, userID, garmentID string, in *model.ReasonRequest) (*model.Garment, error) {
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, model.BadRequest("A cancellation reason is required.")
	}
	var result *model.Garment
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := requireGarment(ctx, tx, garmentID, true)
		if err != nil {
			return err
		}
		if garment.Stage == "cancelled" {
			return model.Conflict("Garment is already cancelled.")
		}
		if garment.Stage == "delivered" {
			return model.Conflict("A delivered garment cannot be cancelled.")
		}
		result, err = tx.CancelGarment(ctx, garmentID, reason)
		if err != nil {
			return err
		}
		return tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID: garmentID, EventType: "cancelled",
			FromStage: &garment.Stage, ToStage: strPtr("cancelled"), Reason: &reason,
		})
	})
	return result, err
}

func (s *Service) RecordFitting(ctx context.Context, userID, garmentID string, in *model.FittingRequest) (*model.FittingResult, error) {
	alterations := normalizeText(in.RequestedAlterations)
	if in.Outcome == "alterations_required" && alterations == nil {
		return nil, model.BadRequest("Describe the alterations requested by the customer.")
	}
	if in.Outcome == "approved" && alterations != nil {
		return nil, model.BadRequest("An approved fitting cannot include requested alterations.")
	}
	completedAt := time.Now()
	if in.CompletedAt != nil {
		parsed, err := ParseDateWithTimezone(*in.CompletedAt, "Fitting date")
		if err != nil {
			return nil, err
		}
		completedAt = parsed
	}

	var result *model.FittingResult
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := requireGarment(ctx, tx, garmentID, true)
		if err != nil {
			return err
		}
		if err := assertWorkable(garment.Stage, garment.BlockedAt != nil); err != nil {
			return err
		}
		if garment.Stage != "customer_fitting" {
			return model.Conflict("A fitting result can only be recorded while the garment is at customer fitting.")
		}

		notes := normalizeText(in.Notes)
		fitting, err := tx.InsertFitting(ctx, model.NewFitting{
			GarmentID: garmentID, Outcome: in.Outcome, CompletedAt: completedAt,
			RequestedAlterations: alterations, Notes: notes,
		})
		if err != nil {
			return err
		}

		nextStage, nextAction := garment.Stage, garment.NextAction
		switch in.Outcome {
		case "alterations_required":
			nextStage = "alterations"
			nextAction = strPtr("Complete requested alterations, then fit the customer again")
		case "approved":
			nextStage = "dry_cleaning"
			nextAction = strPtr("Send garment for dry cleaning")
		}
		updated, err := tx.SetGarmentStage(ctx, garmentID, nextStage, nextAction)
		if err != nil {
			return err
		}
		if err := tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID: garmentID, EventType: "fitting_recorded",
			FromStage: &garment.Stage, ToStage: &nextStage,
			Note: notes, NextAction: nextAction, Reason: alterations,
		}); err != nil {
			return err
		}
		result = &model.FittingResult{Fitting: fitting, Garment: updated}
		return nil
	})
	return result, err
}

func (s *Service) ListFittings(ctx context.Context, userID, garmentID string) ([]model.GarmentFitting, error) {
	var fittings []model.GarmentFitting
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		if _, err := requireGarment(ctx, tx, garmentID, false); err != nil {
			return err
		}
		var err error
		fittings, err = tx.ListFittings(ctx, garmentID)
		return err
	})
	return fittings, err
}
