package workroom

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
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

func (h *Handler) CreatePurchaseItem(c *gin.Context) {
	var req CreatePurchaseItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	item, err := h.service.CreatePurchaseItem(c.Request.Context(), businessID, req.Name, req.Quantity, req.UnitPrice)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(201, item)
}

func (h *Handler) ListPurchaseItems(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := 0
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	items, err := h.service.ListPurchaseItems(c.Request.Context(), businessID, limit, offset)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to list items: %v", err))
		return
	}

	c.JSON(200, gin.H{"items": items})
}

func (h *Handler) GetPurchaseItem(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	itemID := c.Param("itemId")

	item, err := h.service.GetPurchaseItem(c.Request.Context(), itemID, businessID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, item)
}

func (h *Handler) UpdatePurchaseItem(c *gin.Context) {
	var req UpdatePurchaseItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	itemID := c.Param("itemId")

	item, err := h.service.UpdatePurchaseItem(c.Request.Context(), itemID, businessID, req.Name, req.Quantity, req.UnitPrice)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, item)
}

func (h *Handler) DeletePurchaseItem(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	itemID := c.Param("itemId")

	if err := h.service.DeletePurchaseItem(c.Request.Context(), itemID, businessID); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, gin.H{"success": true})
}
