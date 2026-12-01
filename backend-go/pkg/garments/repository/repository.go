package repository

import (
	"context"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
)

// Repository runs garment persistence work inside business-scoped transactions.
type Repository interface {
	// InTx runs fn in a transaction scoped to the user's single active owner business.
	InTx(ctx context.Context, userID string, fn func(Tx) error) error
}

// Tx is the set of SQL operations available inside a business-scoped transaction.
type Tx interface {
	GetOrderRef(ctx context.Context, orderID string, lock bool) (*model.GarmentOrderRef, error)
	CustomerArchiveState(ctx context.Context, customerID string) (found, archived bool, err error)
	MeasurementSetBelongsToCustomer(ctx context.Context, setID, customerID string) (bool, error)
	GetGarment(ctx context.Context, garmentID string, lock bool) (*model.Garment, error)
	ListGarmentsByOrder(ctx context.Context, orderID string) ([]model.Garment, error)
	InsertGarment(ctx context.Context, in model.NewGarment) (*model.Garment, error)
	SetGarmentPrice(ctx context.Context, garmentID, price string) (*model.Garment, error)
	SetGarmentStage(ctx context.Context, garmentID, stage string, nextAction *string) (*model.Garment, error)
	BlockGarment(ctx context.Context, garmentID, reason string) (*model.Garment, error)
	UnblockGarment(ctx context.Context, garmentID string) (*model.Garment, error)
	CancelGarment(ctx context.Context, garmentID, reason string) (*model.Garment, error)
	AllocatedAmounts(ctx context.Context, garmentIDs []string) (map[string]string, error)
	RefundedAmounts(ctx context.Context, garmentIDs []string) (map[string]string, error)
	InsertProgressEvent(ctx context.Context, in model.NewProgressEvent) error
	ListProgressEvents(ctx context.Context, garmentID string) ([]model.GarmentProgressEvent, error)
	InsertPriceEvent(ctx context.Context, garmentID string, previous *string, newPrice, reason string) error
	ListPriceEvents(ctx context.Context, garmentID string) ([]model.GarmentPriceEvent, error)
	InsertFitting(ctx context.Context, in model.NewFitting) (*model.GarmentFitting, error)
	ListFittings(ctx context.Context, garmentID string) ([]model.GarmentFitting, error)
	SettlementExists(ctx context.Context, garmentID string) (bool, error)
	InsertSettlement(ctx context.Context, in model.NewSettlement) (*model.CancellationSettlement, error)
	GetSettlementByGarment(ctx context.Context, garmentID string) (*model.CancellationSettlement, error)
	LockSettlement(ctx context.Context, settlementID, garmentID string) (*model.CancellationSettlement, error)
	ListRefunds(ctx context.Context, settlementID string) ([]model.CancellationRefund, error)
	RefundTotal(ctx context.Context, settlementID string) (string, error)
	InsertRefund(ctx context.Context, in model.NewCancellationRefund) (*model.CancellationRefund, error)
	ListDeliveryEvents(ctx context.Context, garmentID string, desc bool) ([]model.GarmentDeliveryEvent, error)
	InsertDelivered(ctx context.Context, in model.NewDelivery) (*model.GarmentDeliveryEvent, error)
	InsertDeliveryReversal(ctx context.Context, garmentID, reversesID, reason string) (*model.GarmentDeliveryEvent, error)
}
