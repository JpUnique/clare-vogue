package model

// PurchaseItem is the persisted purchase item record.
type PurchaseItem struct {
	ID         string
	BusinessID string
	Name       string
	Quantity   int
	UnitPrice  float64
	Status     string
	CreatedAt  string
}

type PurchaseItemResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"createdAt"`
}

type CreatePurchaseItemRequest struct {
	Name      string  `json:"name" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required"`
	UnitPrice float64 `json:"unitPrice" binding:"required"`
}

type UpdatePurchaseItemRequest struct {
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
}
