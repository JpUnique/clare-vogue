package model

import "time"

// CreateGarmentRequest is a validated garment creation payload.
type CreateGarmentRequest struct {
	Description      string
	Instructions     *string
	MaterialSource   *string
	MaterialNotes    *string
	AgreedPrice      *string
	DueDate          *string
	MeasurementSetID *string
	NextAction       *string
	ParsedDueDate    *time.Time
}

type PriceRequest struct{ AgreedPrice, Reason string }

type ReasonRequest struct{ Reason string }

type ProgressRequest struct {
	Stage                          string
	Note, NextAction, ReworkReason *string
}

type FittingRequest struct {
	Outcome                     string
	RequestedAlterations, Notes *string
	CompletedAt                 *string
}

type DeliveryRequest struct {
	Method                               string
	RecipientName, Notes, AgreementTerms *string
	OccurredAt, AgreedFollowUpAt         *string
}

type SettlementRequest struct{ AmountToRefund, AmountRetained, Reason, CustomerAgreement string }

type RefundRequest struct {
	Amount, Method  string
	RefundedAt      *string
	Reference, Note *string
}
