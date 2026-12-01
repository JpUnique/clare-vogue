package model

type PurchaseItem struct {
	ID             string
	BusinessID     string
	Name           string
	Category       string
	Quantity       string
	Unit           string
	UnitPrice      string
	Supplier       *string
	Status         string
	OrderID        *string
	OrderReference *string
	CreatedAt      string
}

type PurchaseItemResponse struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	Quantity       string  `json:"quantity"`
	Unit           string  `json:"unit"`
	UnitPrice      string  `json:"unitPrice"`
	Supplier       *string `json:"supplier"`
	Status         string  `json:"status"`
	OrderID        *string `json:"orderId"`
	OrderReference *string `json:"orderReference"`
	CreatedAt      string  `json:"createdAt"`
}

type CreatePurchaseItemRequest struct {
	Name      string  `json:"name" binding:"required"`
	Category  string  `json:"category" binding:"required"`
	Quantity  string  `json:"quantity" binding:"required"`
	Unit      string  `json:"unit" binding:"required"`
	UnitPrice string  `json:"unitPrice" binding:"required"`
	Supplier  *string `json:"supplier"`
	OrderID   *string `json:"orderId"`
}

type UpdatePurchaseItemRequest struct {
	Name      *string `json:"name"`
	Category  *string `json:"category"`
	Quantity  *string `json:"quantity"`
	Unit      *string `json:"unit"`
	UnitPrice *string `json:"unitPrice"`
	Supplier  *string `json:"supplier"`
	OrderID   *string `json:"orderId"`
	Status    *string `json:"status"`
}
