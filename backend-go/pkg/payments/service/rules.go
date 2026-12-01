package service

import "github.com/jpunique/clare-vogue/backend/pkg/payments/model"

// validateAllocationRequest returns the requested total in minor units.
func validateAllocationRequest(allocations []model.AllocationInput, maximum int64, exceededMessage string) (int64, error) {
	seen := make(map[string]struct{}, len(allocations))
	var total int64
	for _, a := range allocations {
		if _, dup := seen[a.GarmentID]; dup {
			return 0, model.BadRequest("A garment can only appear once in an allocation request.")
		}
		seen[a.GarmentID] = struct{}{}
		amount, err := parseMoneyMinorUnits(a.Amount)
		if err != nil {
			return 0, err
		}
		if amount <= 0 {
			return 0, model.BadRequest("Payment allocations must be greater than zero.")
		}
		total += amount
	}
	if total > maximum {
		return 0, model.BadRequest(exceededMessage)
	}
	return total, nil
}

// validatePaymentCanBeVoided requires every allocation to be reversed.
func validatePaymentCanBeVoided(reversed []bool) error {
	for _, r := range reversed {
		if !r {
			return model.Conflict("Reverse every payment allocation before voiding the payment.")
		}
	}
	return nil
}
