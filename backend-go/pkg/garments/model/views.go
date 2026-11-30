package model

// Response views assembled by the service layer.

type SettlementWithAmountPaid struct {
	CancellationSettlement
	AmountPaid        string `json:"amountPaid"`
	RefundRecorded    string `json:"refundRecorded"`
	RefundOutstanding string `json:"refundOutstanding"`
}

type SettlementDetail struct {
	CancellationSettlement
	Refunds           []CancellationRefund `json:"refunds"`
	RefundRecorded    string               `json:"refundRecorded"`
	RefundOutstanding string               `json:"refundOutstanding"`
}

type RefundResult struct {
	Refund            *CancellationRefund `json:"refund"`
	RefundRecorded    string              `json:"refundRecorded"`
	RefundOutstanding string              `json:"refundOutstanding"`
}

type DeliveryResult struct {
	Delivery *GarmentDeliveryEvent `json:"delivery"`
	Garment  *Garment              `json:"garment"`
}

type DeliveryReversalResult struct {
	Correction *GarmentDeliveryEvent `json:"correction"`
	Garment    *Garment              `json:"garment"`
}

type Financials struct {
	AgreedPrice     *string `json:"agreedPrice"`
	AllocatedAmount string  `json:"allocatedAmount"`
	RefundedAmount  string  `json:"refundedAmount"`
	NetPaidAmount   string  `json:"netPaidAmount"`
	BalanceDue      *string `json:"balanceDue"`
	CreditBalance   *string `json:"creditBalance"`
}

type GarmentWithFinancials struct {
	Garment
	Financials Financials `json:"financials"`
}

type FittingResult struct {
	Fitting *GarmentFitting `json:"fitting"`
	Garment *Garment        `json:"garment"`
}
