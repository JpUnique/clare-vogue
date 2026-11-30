package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/repository"
)

type Service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) createGarmentRecord(ctx context.Context, tx repository.Tx, order *model.GarmentOrderRef, in *model.CreateGarmentRequest, priceReason string) (*model.Garment, error) {
	description := strings.TrimSpace(in.Description)
	nextAction := "Confirm design and measurements"
	if v := normalizeText(in.NextAction); v != nil {
		nextAction = *v
	}
	materialSource := "unknown"
	if in.MaterialSource != nil {
		materialSource = *in.MaterialSource
	}

	garment, err := tx.InsertGarment(ctx, model.NewGarment{
		ID:               uuid.New().String(),
		OrderID:          order.ID,
		CustomerID:       order.CustomerID,
		Description:      description,
		Instructions:     normalizeText(in.Instructions),
		MaterialSource:   materialSource,
		MaterialNotes:    normalizeText(in.MaterialNotes),
		AgreedPrice:      in.AgreedPrice,
		DueDate:          in.ParsedDueDate,
		MeasurementSetID: in.MeasurementSetID,
		NextAction:       nextAction,
	})
	if err != nil {
		return nil, err
	}
	if garment.AgreedPrice != nil {
		if err := tx.InsertPriceEvent(ctx, garment.ID, nil, *garment.AgreedPrice, priceReason); err != nil {
			return nil, err
		}
	}
	if err := tx.InsertProgressEvent(ctx, model.NewProgressEvent{
		GarmentID:  garment.ID,
		EventType:  "created",
		ToStage:    strPtr("request_confirmed"),
		NextAction: garment.NextAction,
	}); err != nil {
		return nil, err
	}
	return garment, nil
}

// AddGarment adds a garment to an existing order.
func (s *Service) AddGarment(ctx context.Context, userID, orderID string, in *model.CreateGarmentRequest) (*model.GarmentWithFinancials, error) {
	if strings.TrimSpace(in.Description) == "" {
		return nil, model.BadRequest("Garment description cannot be empty.")
	}
	if in.AgreedPrice != nil {
		if _, err := validateMoney(*in.AgreedPrice); err != nil {
			return nil, err
		}
	}
	if err := resolveDueDate(in); err != nil {
		return nil, err
	}

	var result *model.GarmentWithFinancials
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		order, err := requireOrder(ctx, tx, orderID, true)
		if err != nil {
			return err
		}
		found, archived, err := tx.CustomerArchiveState(ctx, order.CustomerID)
		if err != nil {
			return err
		}
		if !found {
			return model.NotFound("Customer not found.")
		}
		if archived {
			return model.Conflict("Restore the archived customer before adding a garment.")
		}
		if in.MeasurementSetID != nil {
			ok, err := tx.MeasurementSetBelongsToCustomer(ctx, *in.MeasurementSetID, order.CustomerID)
			if err != nil {
				return err
			}
			if !ok {
				return model.BadRequest("The selected measurement set must belong to this order customer.")
			}
		}
		garment, err := s.createGarmentRecord(ctx, tx, order, in, "Agreed price recorded during garment creation.")
		if err != nil {
			return err
		}
		result, err = withFinancials(ctx, tx, garment)
		return err
	})
	return result, err
}

// ListOrderGarments lists the garments of an order with financial summaries.
func (s *Service) ListOrderGarments(ctx context.Context, userID, orderID string) ([]model.GarmentWithFinancials, error) {
	result := []model.GarmentWithFinancials{}
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		if _, err := requireOrder(ctx, tx, orderID, false); err != nil {
			return err
		}
		garments, err := tx.ListGarmentsByOrder(ctx, orderID)
		if err != nil {
			return err
		}
		financials, err := financialsForMany(ctx, tx, garments)
		if err != nil {
			return err
		}
		for _, g := range garments {
			result = append(result, model.GarmentWithFinancials{Garment: g, Financials: financials[g.ID]})
		}
		return nil
	})
	return result, err
}

func (s *Service) GetGarment(ctx context.Context, userID, garmentID string) (*model.GarmentWithFinancials, error) {
	var result *model.GarmentWithFinancials
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := requireGarment(ctx, tx, garmentID, false)
		if err != nil {
			return err
		}
		result, err = withFinancials(ctx, tx, garment)
		return err
	})
	return result, err
}

// ConfirmPrice sets the agreed price of an unpriced garment and audits it.
func (s *Service) ConfirmPrice(ctx context.Context, userID, garmentID string, in *model.PriceRequest) (*model.GarmentWithFinancials, error) {
	if _, err := validateMoney(in.AgreedPrice); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, model.BadRequest("A price confirmation reason is required.")
	}

	var result *model.GarmentWithFinancials
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := lockGarmentViaOrder(ctx, tx, garmentID)
		if err != nil {
			return err
		}
		if garment.Stage == "cancelled" {
			return model.Conflict("A cancelled garment cannot have its price confirmed.")
		}
		if garment.AgreedPrice != nil {
			return model.Conflict("The agreed price is already set; use an audited price adjustment workflow.")
		}
		newPrice, err := parseMoneyMinorUnits(in.AgreedPrice)
		if err != nil {
			return err
		}
		allocated, err := allocatedMinorUnits(ctx, tx, garment.ID)
		if err != nil {
			return err
		}
		if allocated > newPrice {
			return model.Conflict("The agreed price cannot be lower than payments already allocated to this garment.")
		}
		updated, err := tx.SetGarmentPrice(ctx, garment.ID, in.AgreedPrice)
		if err != nil {
			return err
		}
		if err := tx.InsertPriceEvent(ctx, garment.ID, nil, in.AgreedPrice, reason); err != nil {
			return err
		}
		result, err = withFinancials(ctx, tx, updated)
		return err
	})
	return result, err
}

// AdjustPrice changes a confirmed price with an audited reason.
func (s *Service) AdjustPrice(ctx context.Context, userID, garmentID string, in *model.PriceRequest) (*model.GarmentWithFinancials, error) {
	if _, err := validateMoney(in.AgreedPrice); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, model.BadRequest("A price adjustment reason is required.")
	}

	var result *model.GarmentWithFinancials
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := lockGarmentViaOrder(ctx, tx, garmentID)
		if err != nil {
			return err
		}
		if garment.Stage == "cancelled" {
			return model.Conflict("A cancelled garment price cannot be adjusted.")
		}
		if garment.AgreedPrice == nil {
			return model.Conflict("Confirm the garment price before adjusting it.")
		}
		updated, err := tx.SetGarmentPrice(ctx, garment.ID, in.AgreedPrice)
		if err != nil {
			return err
		}
		if err := tx.InsertPriceEvent(ctx, garment.ID, garment.AgreedPrice, in.AgreedPrice, reason); err != nil {
			return err
		}
		result, err = withFinancials(ctx, tx, updated)
		return err
	})
	return result, err
}

func (s *Service) ListPriceEvents(ctx context.Context, userID, garmentID string) ([]model.GarmentPriceEvent, error) {
	var events []model.GarmentPriceEvent
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		if _, err := requireGarment(ctx, tx, garmentID, false); err != nil {
			return err
		}
		var err error
		events, err = tx.ListPriceEvents(ctx, garmentID)
		return err
	})
	return events, err
}

func resolveDueDate(r *model.CreateGarmentRequest) error {
	if r.DueDate == nil {
		return nil
	}
	due, err := ParseDateWithTimezone(*r.DueDate, "Garment due date")
	if err != nil {
		return err
	}
	r.ParsedDueDate = &due
	return nil
}
