package model

import "time"

// Garment is a garment row; numeric and enum columns are exposed as text.
type Garment struct {
	ID                 string     `json:"id"`
	BusinessID         string     `json:"businessId"`
	OrderID            string     `json:"orderId"`
	CustomerID         string     `json:"customerId"`
	Description        string     `json:"description"`
	Instructions       *string    `json:"instructions"`
	MaterialSource     string     `json:"materialSource"`
	MaterialReadyAt    *time.Time `json:"materialReadyAt"`
	MaterialNotes      *string    `json:"materialNotes"`
	Stage              string     `json:"stage"`
	NextAction         *string    `json:"nextAction"`
	BlockedAt          *time.Time `json:"blockedAt"`
	BlockingReason     *string    `json:"blockingReason"`
	AgreedPrice        *string    `json:"agreedPrice"`
	DueDate            *time.Time `json:"dueDate"`
	MeasurementSetID   *string    `json:"measurementSetId"`
	CancelledAt        *time.Time `json:"cancelledAt"`
	CancellationReason *string    `json:"cancellationReason"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

// GarmentOrderRef is the minimal order data garment workflows need.
type GarmentOrderRef struct {
	ID         string
	CustomerID string
}

type NewGarment struct {
	ID               string
	OrderID          string
	CustomerID       string
	Description      string
	Instructions     *string
	MaterialSource   string
	MaterialNotes    *string
	AgreedPrice      *string
	DueDate          *time.Time
	MeasurementSetID *string
	NextAction       string
}

type GarmentProgressEvent struct {
	ID         string    `json:"id"`
	BusinessID string    `json:"businessId"`
	GarmentID  string    `json:"garmentId"`
	ActorID    string    `json:"actorId"`
	EventType  string    `json:"eventType"`
	FromStage  *string   `json:"fromStage"`
	ToStage    *string   `json:"toStage"`
	Note       *string   `json:"note"`
	NextAction *string   `json:"nextAction"`
	Reason     *string   `json:"reason"`
	CreatedAt  time.Time `json:"createdAt"`
}

type NewProgressEvent struct {
	GarmentID  string
	EventType  string
	FromStage  *string
	ToStage    *string
	Note       *string
	NextAction *string
	Reason     *string
}

type GarmentPriceEvent struct {
	ID            string    `json:"id"`
	BusinessID    string    `json:"businessId"`
	GarmentID     string    `json:"garmentId"`
	PreviousPrice *string   `json:"previousPrice"`
	NewPrice      string    `json:"newPrice"`
	Reason        string    `json:"reason"`
	ActorID       string    `json:"actorId"`
	CreatedAt     time.Time `json:"createdAt"`
}

type GarmentFitting struct {
	ID                   string    `json:"id"`
	BusinessID           string    `json:"businessId"`
	GarmentID            string    `json:"garmentId"`
	Outcome              string    `json:"outcome"`
	CompletedAt          time.Time `json:"completedAt"`
	RequestedAlterations *string   `json:"requestedAlterations"`
	Notes                *string   `json:"notes"`
	CreatedBy            string    `json:"createdBy"`
	CreatedAt            time.Time `json:"createdAt"`
}

type NewFitting struct {
	GarmentID            string
	Outcome              string
	CompletedAt          time.Time
	RequestedAlterations *string
	Notes                *string
}

type CancellationSettlement struct {
	ID                string    `json:"id"`
	BusinessID        string    `json:"businessId"`
	GarmentID         string    `json:"garmentId"`
	AmountToRefund    string    `json:"amountToRefund"`
	AmountRetained    string    `json:"amountRetained"`
	Reason            string    `json:"reason"`
	CustomerAgreement string    `json:"customerAgreement"`
	ActorID           string    `json:"actorId"`
	CreatedAt         time.Time `json:"createdAt"`
}

type CancellationRefund struct {
	ID           string    `json:"id"`
	BusinessID   string    `json:"businessId"`
	GarmentID    string    `json:"garmentId"`
	SettlementID string    `json:"settlementId"`
	Amount       string    `json:"amount"`
	Method       string    `json:"method"`
	Reference    *string   `json:"reference"`
	Note         *string   `json:"note"`
	RefundedAt   time.Time `json:"refundedAt"`
	ActorID      string    `json:"actorId"`
	CreatedAt    time.Time `json:"createdAt"`
}

type NewSettlement struct {
	GarmentID         string
	AmountToRefund    string
	AmountRetained    string
	Reason            string
	CustomerAgreement string
}

type NewCancellationRefund struct {
	GarmentID    string
	SettlementID string
	Amount       string
	Method       string
	Reference    *string
	Note         *string
	RefundedAt   time.Time
}

type GarmentDeliveryEvent struct {
	ID                 string     `json:"id"`
	BusinessID         string     `json:"businessId"`
	GarmentID          string     `json:"garmentId"`
	EventType          string     `json:"eventType"`
	Method             *string    `json:"method"`
	RecipientName      *string    `json:"recipientName"`
	Notes              *string    `json:"notes"`
	OccurredAt         time.Time  `json:"occurredAt"`
	BalanceAtDelivery  *string    `json:"balanceAtDelivery"`
	AgreementTerms     *string    `json:"agreementTerms"`
	AgreedFollowUpAt   *time.Time `json:"agreedFollowUpAt"`
	ReversesDeliveryID *string    `json:"reversesDeliveryEventId"`
	CorrectionReason   *string    `json:"correctionReason"`
	ActorID            string     `json:"actorId"`
	CreatedAt          time.Time  `json:"createdAt"`
}

type NewDelivery struct {
	GarmentID        string
	Method           string
	RecipientName    *string
	Notes            *string
	OccurredAt       time.Time
	BalanceMinor     string
	AgreementTerms   *string
	AgreedFollowUpAt *time.Time
}
