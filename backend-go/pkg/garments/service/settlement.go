package service

import (
	"context"
	"strings"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/repository"
)

func (s *Service) CreateSettlement(ctx context.Context, userID, garmentID string, in *model.SettlementRequest) (*model.SettlementWithAmountPaid, error) {
	toRefund, err := parseMoneyMinorUnits(in.AmountToRefund)
	if err != nil {
		return nil, err
	}
	retained, err := parseMoneyMinorUnits(in.AmountRetained)
	if err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(in.Reason)
	agreement := strings.TrimSpace(in.CustomerAgreement)
	if reason == "" || agreement == "" {
		return nil, model.BadRequest("A settlement reason and customer agreement are required.")
	}

	var result *model.SettlementWithAmountPaid
	err = s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := lockGarmentViaOrder(ctx, tx, garmentID)
		if err != nil {
			return err
		}
		if garment.Stage != "cancelled" {
			return model.Conflict("A cancellation settlement can only be recorded for a cancelled garment.")
		}
		exists, err := tx.SettlementExists(ctx, garment.ID)
		if err != nil {
			return err
		}
		if exists {
			return model.Conflict("A cancellation settlement has already been recorded for this garment.")
		}
		paid, err := allocatedMinorUnits(ctx, tx, garment.ID)
		if err != nil {
			return err
		}
		if err := validateCancellationSettlement(toRefund, retained, paid); err != nil {
			return err
		}
		settlement, err := tx.InsertSettlement(ctx, model.NewSettlement{
			GarmentID: garment.ID, AmountToRefund: in.AmountToRefund, AmountRetained: in.AmountRetained,
			Reason: reason, CustomerAgreement: agreement,
		})
		if err != nil {
			return err
		}
		result = &model.SettlementWithAmountPaid{
			CancellationSettlement: *settlement,
			AmountPaid:             formatMoney(paid),
			RefundRecorded:         "0.00",
			RefundOutstanding:      settlement.AmountToRefund,
		}
		return nil
	})
	return result, err
}

func (s *Service) GetSettlement(ctx context.Context, userID, garmentID string) (*model.SettlementDetail, error) {
	var result *model.SettlementDetail
	err := s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		if _, err := requireGarment(ctx, tx, garmentID, false); err != nil {
			return err
		}
		settlement, err := tx.GetSettlementByGarment(ctx, garmentID)
		if err != nil {
			return err
		}
		if settlement == nil {
			return model.NotFound("Cancellation settlement not found for this garment.")
		}
		refunds, err := tx.ListRefunds(ctx, settlement.ID)
		if err != nil {
			return err
		}
		var refunded int64
		for _, r := range refunds {
			amount, err := parseMoneyMinorUnits(r.Amount)
			if err != nil {
				return err
			}
			refunded += amount
		}
		agreed, err := parseMoneyMinorUnits(settlement.AmountToRefund)
		if err != nil {
			return err
		}
		outstanding := int64(0)
		if agreed > refunded {
			outstanding = agreed - refunded
		}
		result = &model.SettlementDetail{
			CancellationSettlement: *settlement,
			Refunds:                refunds,
			RefundRecorded:         formatMoney(refunded),
			RefundOutstanding:      formatMoney(outstanding),
		}
		return nil
	})
	return result, err
}

func (s *Service) RecordRefund(ctx context.Context, userID, garmentID, settlementID string, in *model.RefundRequest) (*model.RefundResult, error) {
	amount, err := parseMoneyMinorUnits(in.Amount)
	if err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, model.BadRequest("Refund amount must be greater than zero.")
	}
	refundedAt := time.Now()
	if in.RefundedAt != nil {
		if refundedAt, err = ParseDateWithTimezone(*in.RefundedAt, "Refund date"); err != nil {
			return nil, err
		}
	}

	var result *model.RefundResult
	err = s.repo.InTx(ctx, userID, func(tx repository.Tx) error {
		garment, err := lockGarmentViaOrder(ctx, tx, garmentID)
		if err != nil {
			return err
		}
		if garment.Stage != "cancelled" {
			return model.Conflict("A refund can only be recorded for a cancelled garment.")
		}
		settlement, err := tx.LockSettlement(ctx, settlementID, garment.ID)
		if err != nil {
			return err
		}
		if settlement == nil {
			return model.NotFound("Cancellation settlement not found.")
		}
		totalText, err := tx.RefundTotal(ctx, settlement.ID)
		if err != nil {
			return err
		}
		refundTotal, err := parseStoredMoney(totalText)
		if err != nil {
			return err
		}
		agreed, err := parseMoneyMinorUnits(settlement.AmountToRefund)
		if err != nil {
			return err
		}
		if err := validateRefundAgainstSettlement(refundTotal, amount, agreed); err != nil {
			return err
		}
		refund, err := tx.InsertRefund(ctx, model.NewCancellationRefund{
			GarmentID: garment.ID, SettlementID: settlement.ID, Amount: in.Amount, Method: in.Method,
			Reference: normalizeText(in.Reference), Note: normalizeText(in.Note), RefundedAt: refundedAt,
		})
		if err != nil {
			return err
		}
		result = &model.RefundResult{
			Refund:            refund,
			RefundRecorded:    formatMoney(refundTotal + amount),
			RefundOutstanding: formatMoney(agreed - refundTotal - amount),
		}
		return nil
	})
	return result, err
}
