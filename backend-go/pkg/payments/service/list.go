package service

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/repository"
)

func (s *Service) ListPayments(ctx context.Context, userID, orderID string) ([]model.PaymentView, error) {
	var views []model.PaymentView
	err := s.repo.WithTx(ctx, userID, func(tx repository.TxRepository, _ string) error {
		if err := requireOrder(ctx, tx, orderID, false); err != nil {
			return err
		}
		payments, err := tx.ListOrderPayments(ctx, orderID)
		if err != nil {
			return err
		}
		history, err := tx.ListOrderAllocationHistory(ctx, orderID)
		if err != nil {
			return err
		}
		voids, err := tx.ListOrderPaymentVoids(ctx, orderID)
		if err != nil {
			return err
		}
		byPayment := map[string][]model.PaymentAllocationHistory{}
		for _, h := range history {
			byPayment[h.Allocation.PaymentID] = append(byPayment[h.Allocation.PaymentID], h)
		}

		views = make([]model.PaymentView, 0, len(payments))
		for _, p := range payments {
			view, err := buildPaymentView(p, byPayment[p.ID], voids)
			if err != nil {
				return err
			}
			views = append(views, *view)
		}
		return nil
	})
	return views, err
}

func buildPaymentView(p model.PaymentRecord, entries []model.PaymentAllocationHistory, voids map[string]model.PaymentVoidRecord) (*model.PaymentView, error) {
	var allocated int64
	allocViews := make([]model.AllocationView, 0, len(entries))
	for _, e := range entries {
		if e.Reversal == nil {
			amount, err := parseStoredMoneyMinorUnits(e.Allocation.Amount)
			if err != nil {
				return nil, err
			}
			allocated += amount
		}
		allocViews = append(allocViews, model.AllocationView{
			PaymentAllocationRecord: e.Allocation,
			Active:                  e.Reversal == nil,
			Reversal:                e.Reversal,
		})
	}
	total, err := parseStoredMoneyMinorUnits(p.Amount)
	if err != nil {
		return nil, err
	}
	view := model.PaymentView{
		PaymentRecord:   p,
		Status:          "active",
		Allocations:     allocViews,
		AllocatedAmount: formatMoney(allocated),
	}
	unallocated := total - allocated
	if v, ok := voids[p.ID]; ok {
		vv := v
		view.Void = &vv
		view.Status = "voided"
		unallocated = 0
	}
	view.UnallocatedAmount = formatMoney(unallocated)
	return &view, nil
}
