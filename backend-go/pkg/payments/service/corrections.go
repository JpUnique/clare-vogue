package service

import (
	"context"
	"strings"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/repository"
)

func (s *Service) AllocatePayment(ctx context.Context, userID, orderID, paymentID string, allocations []model.AllocationInput) (*model.AllocatePaymentResult, error) {
	requestedTotal, err := validateAllocationRequest(allocations, maxPriceMinorUnits,
		"Payment allocation request exceeds the supported maximum.")
	if err != nil {
		return nil, err
	}

	var result *model.AllocatePaymentResult
	err = s.repo.WithTx(ctx, userID, func(tx repository.TxRepository, businessID string) error {
		if err := requireOrder(ctx, tx, orderID, true); err != nil {
			return err
		}
		payment, err := requirePayment(ctx, tx, orderID, paymentID)
		if err != nil {
			return err
		}
		paymentVoid, err := tx.GetPaymentVoid(ctx, payment.ID)
		if err != nil {
			return err
		}
		if paymentVoid != nil {
			return model.Conflict("A voided payment cannot receive new allocations.")
		}

		existingText, err := tx.PaymentAllocatedAmount(ctx, payment.ID)
		if err != nil {
			return err
		}
		existing, err := parseStoredMoneyMinorUnits(existingText)
		if err != nil {
			return err
		}
		paymentTotal, err := parseStoredMoneyMinorUnits(payment.Amount)
		if err != nil {
			return err
		}
		if existing+requestedTotal > paymentTotal {
			return model.BadRequest("Total allocations cannot exceed the payment received.")
		}

		created, err := createAllocations(ctx, tx, businessID, userID, orderID, payment.ID, allocations)
		if err != nil {
			return err
		}
		result = &model.AllocatePaymentResult{
			Payment:           *payment,
			Allocations:       created,
			AllocatedAmount:   formatMoney(existing + requestedTotal),
			UnallocatedAmount: formatMoney(paymentTotal - existing - requestedTotal),
		}
		return nil
	})
	return result, err
}

func (s *Service) ReversePaymentAllocation(ctx context.Context, userID, orderID, paymentID, allocationID, reason string) (*model.ReverseAllocationResult, error) {
	var result *model.ReverseAllocationResult
	err := s.repo.WithTx(ctx, userID, func(tx repository.TxRepository, businessID string) error {
		reason := strings.TrimSpace(reason)
		if reason == "" {
			return model.BadRequest("A payment allocation reversal reason is required.")
		}
		if err := requireOrder(ctx, tx, orderID, true); err != nil {
			return err
		}
		payment, err := requirePayment(ctx, tx, orderID, paymentID)
		if err != nil {
			return err
		}
		allocation, err := tx.LockAllocation(ctx, orderID, payment.ID, allocationID)
		if err != nil {
			return err
		}
		if allocation == nil {
			return model.NotFound("Payment allocation not found.")
		}
		reversed, err := tx.AllocationReversed(ctx, allocation.ID)
		if err != nil {
			return err
		}
		if reversed {
			return model.Conflict("This payment allocation has already been reversed.")
		}
		paymentVoid, err := tx.GetPaymentVoid(ctx, payment.ID)
		if err != nil {
			return err
		}
		if paymentVoid != nil {
			return model.Conflict("Allocations on a voided payment cannot be reversed.")
		}
		garment, err := tx.LockGarmentByID(ctx, allocation.GarmentID)
		if err != nil {
			return err
		}
		if garment == nil {
			return model.NotFound("Allocated garment not found.")
		}
		if garment.Stage == "delivered" || garment.Stage == "cancelled" {
			return model.Conflict("Allocations for delivered or cancelled garments cannot be reversed.")
		}
		settled, err := tx.GarmentHasCancellationSettlement(ctx, garment.ID)
		if err != nil {
			return err
		}
		if settled {
			return model.Conflict("Allocations for a settled cancellation cannot be reversed.")
		}
		reversal, err := tx.InsertAllocationReversal(ctx, businessID, orderID,
			payment.ID, garment.ID, allocation.ID, reason, userID)
		if err != nil {
			return err
		}
		result = &model.ReverseAllocationResult{Allocation: *allocation, Reversal: *reversal}
		return nil
	})
	return result, err
}

func (s *Service) VoidPayment(ctx context.Context, userID, orderID, paymentID, reason string) (*model.VoidPaymentResult, error) {
	var result *model.VoidPaymentResult
	err := s.repo.WithTx(ctx, userID, func(tx repository.TxRepository, businessID string) error {
		reason := strings.TrimSpace(reason)
		if reason == "" {
			return model.BadRequest("A payment void reason is required.")
		}
		if err := requireOrder(ctx, tx, orderID, true); err != nil {
			return err
		}
		payment, err := requirePayment(ctx, tx, orderID, paymentID)
		if err != nil {
			return err
		}
		existing, err := tx.GetPaymentVoid(ctx, payment.ID)
		if err != nil {
			return err
		}
		if existing != nil {
			return model.Conflict("This payment has already been voided.")
		}
		flags, err := tx.AllocationReversalFlags(ctx, payment.ID)
		if err != nil {
			return err
		}
		if err := validatePaymentCanBeVoided(flags); err != nil {
			return err
		}
		paymentVoid, err := tx.InsertVoid(ctx, businessID, orderID, payment.ID, userID, reason)
		if err != nil {
			return err
		}
		result = &model.VoidPaymentResult{Payment: *payment, Void: *paymentVoid}
		return nil
	})
	return result, err
}
