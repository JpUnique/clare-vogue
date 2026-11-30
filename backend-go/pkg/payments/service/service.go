package service

import (
	"context"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service { return &Service{repo: repo} }

func requireOrder(ctx context.Context, tx repository.TxRepository, orderID string, lock bool) error {
	ok, err := tx.OrderExists(ctx, orderID, lock)
	if err != nil {
		return err
	}
	if !ok {
		return model.NotFound("Order not found.")
	}
	return nil
}

func requirePayment(ctx context.Context, tx repository.TxRepository, orderID, paymentID string) (*model.PaymentRecord, error) {
	payment, err := tx.LockOrderPayment(ctx, orderID, paymentID)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, model.NotFound("Payment not found.")
	}
	return payment, nil
}

// createAllocations validates and inserts allocations against locked order garments.
func createAllocations(ctx context.Context, tx repository.TxRepository, businessID, userID, orderID, paymentID string, requested []model.AllocationInput) ([]model.PaymentAllocationRecord, error) {
	ids := make([]string, len(requested))
	for i, a := range requested {
		ids[i] = a.GarmentID
	}
	garments, err := tx.LockGarments(ctx, orderID, ids)
	if err != nil {
		return nil, err
	}
	if len(garments) != len(requested) {
		return nil, model.BadRequest("Every allocated garment must belong to this order.")
	}
	byID := make(map[string]model.PaymentGarment, len(garments))
	for _, g := range garments {
		byID[g.ID] = g
	}

	created := make([]model.PaymentAllocationRecord, 0, len(requested))
	for _, a := range requested {
		garment, ok := byID[a.GarmentID]
		if !ok {
			return nil, model.BadRequest("Every allocated garment must belong to this order.")
		}
		if garment.Stage == "cancelled" {
			return nil, model.Conflict("Payments cannot be allocated to a cancelled garment.")
		}
		amount, err := parseMoneyMinorUnits(a.Amount)
		if err != nil {
			return nil, err
		}
		allocatedText, err := tx.GarmentAllocatedAmount(ctx, garment.ID)
		if err != nil {
			return nil, err
		}
		already, err := parseStoredMoneyMinorUnits(allocatedText)
		if err != nil {
			return nil, err
		}
		if garment.AgreedPrice != nil {
			price, err := parseMoneyMinorUnits(*garment.AgreedPrice)
			if err != nil {
				return nil, err
			}
			if already+amount > price {
				return nil, model.BadRequest("Payment allocation exceeds the agreed price for garment " + garment.ID + ".")
			}
		}
		row, err := tx.InsertAllocation(ctx, businessID, orderID, paymentID, garment.ID, a.Amount, userID)
		if err != nil {
			return nil, err
		}
		created = append(created, *row)
	}
	return created, nil
}

func (s *Service) RecordPayment(ctx context.Context, userID, orderID string, in model.RecordPaymentInput) (*model.RecordPaymentResult, error) {
	paymentMinor, err := parseMoneyMinorUnits(in.Amount)
	if err != nil {
		return nil, err
	}
	if paymentMinor <= 0 {
		return nil, model.BadRequest("Payment amount must be greater than zero.")
	}
	receivedAt := time.Now().UTC()
	if in.ReceivedAt != nil {
		receivedAt, err = parseDateWithTimezone(*in.ReceivedAt, "Payment date")
		if err != nil {
			return nil, err
		}
	}
	requestedTotal, err := validateAllocationRequest(in.Allocations, paymentMinor,
		"Payment allocations cannot exceed the payment received.")
	if err != nil {
		return nil, err
	}

	var result *model.RecordPaymentResult
	err = s.repo.WithTx(ctx, userID, func(tx repository.TxRepository, businessID string) error {
		if err := requireOrder(ctx, tx, orderID, true); err != nil {
			return err
		}
		payment, err := tx.InsertPayment(ctx, businessID, orderID, in.Amount, in.Method,
			normalizeText(in.Reference), normalizeText(in.Note), receivedAt, userID)
		if err != nil {
			return err
		}
		allocations := []model.PaymentAllocationRecord{}
		if len(in.Allocations) > 0 {
			allocations, err = createAllocations(ctx, tx, businessID, userID, orderID, payment.ID, in.Allocations)
			if err != nil {
				return err
			}
		}
		result = &model.RecordPaymentResult{
			PaymentRecord:     *payment,
			Allocations:       allocations,
			AllocatedAmount:   formatMoney(requestedTotal),
			UnallocatedAmount: formatMoney(paymentMinor - requestedTotal),
		}
		return nil
	})
	return result, err
}
