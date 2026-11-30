package handler

import (
	"strings"
	"unicode/utf8"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

var paymentMethods = map[string]bool{"cash": true, "bank_transfer": true, "card": true, "mobile_money": true, "other": true}

type recordPaymentRequest struct {
	Amount      *string                 `json:"amount"`
	Method      *string                 `json:"method"`
	ReceivedAt  *string                 `json:"receivedAt"`
	Reference   *string                 `json:"reference"`
	Note        *string                 `json:"note"`
	Allocations []model.AllocationInput `json:"allocations"`
}

type allocatePaymentRequest struct {
	Allocations []model.AllocationInput `json:"allocations"`
}

type correctionRequest struct {
	Reason *string `json:"reason"`
}

func validateAllocationItems(items []model.AllocationInput) string {
	for i := range items {
		if !model.UUIDPattern.MatchString(items[i].GarmentID) {
			return "garmentId must be a UUID."
		}
		items[i].GarmentID = strings.ToLower(items[i].GarmentID)
		if !model.MoneyPattern.MatchString(items[i].Amount) {
			return "allocation amount must be a number string with at most 2 decimals."
		}
	}
	return ""
}

func validateReason(req correctionRequest) (string, string) {
	if req.Reason == nil {
		return "", "reason must be a string."
	}
	r := *req.Reason
	if strings.TrimSpace(r) == "" {
		return "", "reason must match /\\S/ regular expression."
	}
	if utf8.RuneCountInString(r) > 1000 {
		return "", "reason must be shorter than or equal to 1000 characters."
	}
	return r, ""
}

// validateRecordPayment returns an error message for an invalid request, or "".
func validateRecordPayment(req *recordPaymentRequest) string {
	if req.Amount == nil || !model.MoneyPattern.MatchString(*req.Amount) {
		return "amount must be a number string with at most 2 decimals."
	}
	if req.Method == nil || !paymentMethods[*req.Method] {
		return "method must be one of: cash, bank_transfer, card, mobile_money, other."
	}
	if req.Reference != nil && utf8.RuneCountInString(*req.Reference) > 200 {
		return "reference must be shorter than or equal to 200 characters."
	}
	if req.Note != nil && utf8.RuneCountInString(*req.Note) > 5000 {
		return "note must be shorter than or equal to 5000 characters."
	}
	if len(req.Allocations) > 50 {
		return "allocations must contain no more than 50 elements."
	}
	return validateAllocationItems(req.Allocations)
}
