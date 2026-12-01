package service

import (
	"context"
	"strings"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/repository"
)

func (s *Service) ListDeliveries(ctx context.Context, userID, garmentID string) ([]model.GarmentDeliveryEvent, error) {
	var events []model.GarmentDeliveryEvent
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		if _, err := requireGarment(ctx, tx, garmentID, false); err != nil {
			return err
		}
		var err error
		events, err = tx.ListDeliveryEvents(ctx, garmentID, false)
		return err
	})
	return events, err
}

func (s *Service) RecordDelivery(ctx context.Context, userID, garmentID string, in *model.DeliveryRequest) (*model.DeliveryResult, error) {
	occurredAt := time.Now()
	var err error
	if in.OccurredAt != nil {
		if occurredAt, err = ParseDateWithTimezone(*in.OccurredAt, "Delivery date"); err != nil {
			return nil, err
		}
	}
	var followUp *time.Time
	if in.AgreedFollowUpAt != nil {
		parsed, err := ParseDateWithTimezone(*in.AgreedFollowUpAt, "Agreed follow-up date")
		if err != nil {
			return nil, err
		}
		followUp = &parsed
	}
	terms := normalizeText(in.AgreementTerms)

	var result *model.DeliveryResult
	err = s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := lockGarmentViaOrder(ctx, tx, garmentID)
		if err != nil {
			return err
		}
		if err := assertWorkable(garment.Stage, garment.BlockedAt != nil); err != nil {
			return err
		}
		if garment.Stage != "delivery_arranged" {
			return model.Conflict("A garment must have delivery arranged before it can be handed over.")
		}
		allocated, err := allocatedMinorUnits(ctx, tx, garment.ID)
		if err != nil {
			return err
		}
		balance, err := calculateBalanceDue(garment.AgreedPrice, allocated)
		if err != nil {
			return err
		}
		if balance == nil {
			return model.Conflict("Set an agreed garment price before recording delivery.")
		}
		if err := validateDeliveryAgreement(*balance, terms); err != nil {
			return err
		}
		if followUp != nil && terms == nil {
			return model.BadRequest("An agreed follow-up date requires recorded agreement terms.")
		}

		notes := normalizeText(in.Notes)
		delivery, err := tx.InsertDelivered(ctx, model.NewDelivery{
			GarmentID: garment.ID, Method: in.Method, RecipientName: normalizeText(in.RecipientName),
			Notes: notes, OccurredAt: occurredAt, BalanceMinor: formatMoney(*balance),
			AgreementTerms: terms, AgreedFollowUpAt: followUp,
		})
		if err != nil {
			return err
		}
		updated, err := tx.SetGarmentStage(ctx, garment.ID, "delivered", nil)
		if err != nil {
			return err
		}
		if err := tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID: garment.ID, EventType: "delivery_recorded",
			FromStage: &garment.Stage, ToStage: strPtr("delivered"), Note: notes, Reason: terms,
		}); err != nil {
			return err
		}
		result = &model.DeliveryResult{Delivery: delivery, Garment: updated}
		return nil
	})
	return result, err
}

func (s *Service) ReverseDelivery(ctx context.Context, userID, garmentID, deliveryEventID string, in *model.ReasonRequest) (*model.DeliveryReversalResult, error) {
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, model.BadRequest("A delivery correction reason is required.")
	}

	var result *model.DeliveryReversalResult
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := lockGarmentViaOrder(ctx, tx, garmentID)
		if err != nil {
			return err
		}
		if garment.Stage != "delivered" {
			return model.Conflict("Only a currently delivered garment can have its delivery reversed.")
		}
		events, err := tx.ListDeliveryEvents(ctx, garmentID, true)
		if err != nil {
			return err
		}
		active := activeDelivery(events)
		if active == nil || !strings.EqualFold(active.ID, deliveryEventID) {
			return model.Conflict("The specified delivery is not the active delivery for this garment.")
		}

		correction, err := tx.InsertDeliveryReversal(ctx, garmentID, active.ID, reason)
		if err != nil {
			return err
		}
		updated, err := tx.SetGarmentStage(ctx, garmentID, "delivery_arranged",
			strPtr("Confirm collection or delivery arrangements"))
		if err != nil {
			return err
		}
		if err := tx.InsertProgressEvent(ctx, model.NewProgressEvent{
			GarmentID: garmentID, EventType: "delivery_reversed",
			FromStage: strPtr("delivered"), ToStage: strPtr("delivery_arranged"),
			Reason: &reason, NextAction: updated.NextAction,
		}); err != nil {
			return err
		}
		result = &model.DeliveryReversalResult{Correction: correction, Garment: updated}
		return nil
	})
	return result, err
}

// activeDelivery returns the newest delivered event that has not been reversed.
// events must be ordered newest first.
func activeDelivery(events []model.GarmentDeliveryEvent) *model.GarmentDeliveryEvent {
	reversed := map[string]bool{}
	for _, e := range events {
		if e.EventType == "reversed" && e.ReversesDeliveryID != nil {
			reversed[*e.ReversesDeliveryID] = true
		}
	}
	for i := range events {
		if events[i].EventType == "delivered" && !reversed[events[i].ID] {
			return &events[i]
		}
	}
	return nil
}
