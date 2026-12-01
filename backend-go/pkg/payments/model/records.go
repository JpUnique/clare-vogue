package model

// PaymentRecord mirrors a row of the payments table.
type PaymentRecord struct {
	ID         string  `json:"id"`
	BusinessID string  `json:"businessId"`
	OrderID    string  `json:"orderId"`
	Amount     string  `json:"amount"`
	Method     string  `json:"method"`
	Reference  *string `json:"reference"`
	Note       *string `json:"note"`
	ReceivedAt string  `json:"receivedAt"`
	ReceivedBy string  `json:"receivedBy"`
	CreatedAt  string  `json:"createdAt"`
}

// PaymentAllocationRecord mirrors a row of payment_allocations.
type PaymentAllocationRecord struct {
	ID          string `json:"id"`
	BusinessID  string `json:"businessId"`
	OrderID     string `json:"orderId"`
	PaymentID   string `json:"paymentId"`
	GarmentID   string `json:"garmentId"`
	Amount      string `json:"amount"`
	AllocatedBy string `json:"allocatedBy"`
	CreatedAt   string `json:"createdAt"`
}

// PaymentAllocationReversalRecord mirrors a row of payment_allocation_reversals.
type PaymentAllocationReversalRecord struct {
	ID           string `json:"id"`
	BusinessID   string `json:"businessId"`
	OrderID      string `json:"orderId"`
	PaymentID    string `json:"paymentId"`
	GarmentID    string `json:"garmentId"`
	AllocationID string `json:"allocationId"`
	Reason       string `json:"reason"`
	ActorID      string `json:"actorId"`
	CreatedAt    string `json:"createdAt"`
}

// PaymentVoidRecord mirrors a row of payment_voids.
type PaymentVoidRecord struct {
	ID         string `json:"id"`
	BusinessID string `json:"businessId"`
	OrderID    string `json:"orderId"`
	PaymentID  string `json:"paymentId"`
	Reason     string `json:"reason"`
	ActorID    string `json:"actorId"`
	CreatedAt  string `json:"createdAt"`
}

// PaymentGarment is the subset of a garment needed for allocation checks.
type PaymentGarment struct {
	ID          string
	Stage       string
	AgreedPrice *string
}

// PaymentAllocationHistory is an allocation with its optional reversal.
type PaymentAllocationHistory struct {
	Allocation PaymentAllocationRecord
	Reversal   *PaymentAllocationReversalRecord
}
