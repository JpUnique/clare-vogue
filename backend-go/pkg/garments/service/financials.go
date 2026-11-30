package service

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/repository"
)

func requireOrder(ctx context.Context, tx repository.Tx, orderID string, lock bool) (*model.GarmentOrderRef, error) {
	order, err := tx.GetOrderRef(ctx, orderID, lock)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, model.NotFound("Order not found.")
	}
	return order, nil
}

func requireGarment(ctx context.Context, tx repository.Tx, garmentID string, lock bool) (*model.Garment, error) {
	garment, err := tx.GetGarment(ctx, garmentID, lock)
	if err != nil {
		return nil, err
	}
	if garment == nil {
		return nil, model.NotFound("Garment not found.")
	}
	return garment, nil
}

// lockGarmentViaOrder locks the parent order before the garment, matching the
// NestJS lock order so concurrent order-level and garment-level writes cannot deadlock.
func lockGarmentViaOrder(ctx context.Context, tx repository.Tx, garmentID string) (*model.Garment, error) {
	current, err := requireGarment(ctx, tx, garmentID, false)
	if err != nil {
		return nil, err
	}
	if _, err := requireOrder(ctx, tx, current.OrderID, true); err != nil {
		return nil, err
	}
	return requireGarment(ctx, tx, garmentID, true)
}

func financialsForMany(ctx context.Context, tx repository.Tx, garments []model.Garment) (map[string]model.Financials, error) {
	ids := make([]string, len(garments))
	for i, g := range garments {
		ids[i] = g.ID
	}
	allocatedByGarment, err := tx.AllocatedAmounts(ctx, ids)
	if err != nil {
		return nil, err
	}
	refundedByGarment, err := tx.RefundedAmounts(ctx, ids)
	if err != nil {
		return nil, err
	}

	result := make(map[string]model.Financials, len(garments))
	for _, g := range garments {
		allocated, refunded := int64(0), int64(0)
		if v, ok := allocatedByGarment[g.ID]; ok {
			if allocated, err = parseStoredMoney(v); err != nil {
				return nil, err
			}
		}
		if v, ok := refundedByGarment[g.ID]; ok {
			if refunded, err = parseStoredMoney(v); err != nil {
				return nil, err
			}
		}
		netPaid := int64(0)
		if allocated > refunded {
			netPaid = allocated - refunded
		}
		f := model.Financials{
			AgreedPrice:     g.AgreedPrice,
			AllocatedAmount: formatMoney(allocated),
			RefundedAmount:  formatMoney(refunded),
			NetPaidAmount:   formatMoney(netPaid),
		}
		if g.AgreedPrice != nil {
			price, err := parseStoredMoney(*g.AgreedPrice)
			if err != nil {
				return nil, err
			}
			balance, credit := int64(0), int64(0)
			if price > netPaid {
				balance = price - netPaid
			} else {
				credit = netPaid - price
			}
			f.BalanceDue = strPtr(formatMoney(balance))
			f.CreditBalance = strPtr(formatMoney(credit))
		}
		result[g.ID] = f
	}
	return result, nil
}

func withFinancials(ctx context.Context, tx repository.Tx, garment *model.Garment) (*model.GarmentWithFinancials, error) {
	financials, err := financialsForMany(ctx, tx, []model.Garment{*garment})
	if err != nil {
		return nil, err
	}
	return &model.GarmentWithFinancials{Garment: *garment, Financials: financials[garment.ID]}, nil
}

func allocatedMinorUnits(ctx context.Context, tx repository.Tx, garmentID string) (int64, error) {
	totals, err := tx.AllocatedAmounts(ctx, []string{garmentID})
	if err != nil {
		return 0, err
	}
	value, ok := totals[garmentID]
	if !ok {
		return 0, nil
	}
	return parseStoredMoney(value)
}
