package repository

import (
	"context"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/database"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

// TxRepository is the set of SQL operations available inside a payment transaction.
type TxRepository interface {
	OrderExists(ctx context.Context, orderID string, lock bool) (bool, error)
	InsertPayment(ctx context.Context, businessID, orderID, amount, method string, reference, note *string, receivedAt time.Time, receivedBy string) (*model.PaymentRecord, error)
	LockGarments(ctx context.Context, orderID string, garmentIDs []string) ([]model.PaymentGarment, error)
	LockGarmentByID(ctx context.Context, garmentID string) (*model.PaymentGarment, error)
	GarmentAllocatedAmount(ctx context.Context, garmentID string) (string, error)
	PaymentAllocatedAmount(ctx context.Context, paymentID string) (string, error)
	InsertAllocation(ctx context.Context, businessID, orderID, paymentID, garmentID, amount, allocatedBy string) (*model.PaymentAllocationRecord, error)
	ListOrderPayments(ctx context.Context, orderID string) ([]model.PaymentRecord, error)
	ListOrderAllocationHistory(ctx context.Context, orderID string) ([]model.PaymentAllocationHistory, error)
	ListOrderPaymentVoids(ctx context.Context, orderID string) (map[string]model.PaymentVoidRecord, error)
	LockOrderPayment(ctx context.Context, orderID, paymentID string) (*model.PaymentRecord, error)
	GetPaymentVoid(ctx context.Context, paymentID string) (*model.PaymentVoidRecord, error)
	LockAllocation(ctx context.Context, orderID, paymentID, allocationID string) (*model.PaymentAllocationRecord, error)
	AllocationReversed(ctx context.Context, allocationID string) (bool, error)
	GarmentHasCancellationSettlement(ctx context.Context, garmentID string) (bool, error)
	InsertAllocationReversal(ctx context.Context, businessID, orderID, paymentID, garmentID, allocationID, reason, actorID string) (*model.PaymentAllocationReversalRecord, error)
	AllocationReversalFlags(ctx context.Context, paymentID string) ([]bool, error)
	InsertVoid(ctx context.Context, businessID, orderID, paymentID, actorID, reason string) (*model.PaymentVoidRecord, error)
}

// Repository runs payment work inside a transaction scoped to the user's owner business.
type Repository interface {
	WithTx(ctx context.Context, userID string, fn func(tx TxRepository, businessID string) error) error
}

type pgRepository struct {
	db *database.DB
}

func New(db *database.DB) Repository { return &pgRepository{db: db} }
