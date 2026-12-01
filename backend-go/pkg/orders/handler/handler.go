package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/orders/model"
	"github.com/jpunique/clare-vogue/backend/pkg/orders/service"
)

type Handler struct {
	service *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// RegisterRoutes registers order routes on an authenticated /api/v1 group.
func RegisterRoutes(g gin.IRoutes, h *Handler) {
	g.POST("/orders", h.CreateOrder)
	g.GET("/orders", h.ListOrders)
	g.GET("/orders/:orderId", h.GetOrder)
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	order, err := h.service.CreateOrder(c.Request.Context(), businessID, req.CustomerID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(201, order)
}

func (h *Handler) ListOrders(c *gin.Context) {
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

	orders, err := h.service.ListOrders(c.Request.Context(), businessID, limit, offset)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to list orders: %v", err))
		return
	}

	c.JSON(200, gin.H{"orders": orders})
}

func (h *Handler) GetOrder(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	order, err := h.service.GetOrder(c.Request.Context(), c.Param("orderId"), businessID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, order)
}
