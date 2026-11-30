package model

import "regexp"

var (
	MoneyPattern = regexp.MustCompile(`^\d{1,10}(?:\.\d{1,2})?$`)
	UUIDPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// AllocationInput is one requested garment allocation.
type AllocationInput struct {
	GarmentID string `json:"garmentId"`
	Amount    string `json:"amount"`
}

type RecordPaymentInput struct {
	Amount      string
	Method      string
	ReceivedAt  *string
	Reference   *string
	Note        *string
	Allocations []AllocationInput
}

type RecordPaymentResult struct {
	PaymentRecord
	Allocations       []PaymentAllocationRecord `json:"allocations"`
	AllocatedAmount   string                    `json:"allocatedAmount"`
	UnallocatedAmount string                    `json:"unallocatedAmount"`
}

type AllocationView struct {
	PaymentAllocationRecord
	Active   bool                             `json:"active"`
	Reversal *PaymentAllocationReversalRecord `json:"reversal"`
}

type PaymentView struct {
	PaymentRecord
	Status            string             `json:"status"`
	Void              *PaymentVoidRecord `json:"void"`
	Allocations       []AllocationView   `json:"allocations"`
	AllocatedAmount   string             `json:"allocatedAmount"`
	UnallocatedAmount string             `json:"unallocatedAmount"`
}

type AllocatePaymentResult struct {
	Payment           PaymentRecord             `json:"payment"`
	Allocations       []PaymentAllocationRecord `json:"allocations"`
	AllocatedAmount   string                    `json:"allocatedAmount"`
	UnallocatedAmount string                    `json:"unallocatedAmount"`
}

type ReverseAllocationResult struct {
	Allocation PaymentAllocationRecord         `json:"allocation"`
	Reversal   PaymentAllocationReversalRecord `json:"reversal"`
}

type VoidPaymentResult struct {
	Payment PaymentRecord     `json:"payment"`
	Void    PaymentVoidRecord `json:"void"`
}
