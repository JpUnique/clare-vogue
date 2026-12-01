package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/service"
)

type Handler struct {
	service *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

// RegisterRoutes registers purchase-item, appointment and client-story routes on an authenticated /api/v1 group.
func RegisterRoutes(g gin.IRoutes, h *Handler) {
	g.POST("/purchase-items", h.CreatePurchaseItem)
	g.GET("/purchase-items", h.ListPurchaseItems)
	g.GET("/purchase-items/:itemId", h.GetPurchaseItem)
	g.PATCH("/purchase-items/:itemId", h.UpdatePurchaseItem)
	g.DELETE("/purchase-items/:itemId", h.DeletePurchaseItem)
	g.GET("/appointments", h.ListAppointments)
	g.POST("/appointments", h.CreateAppointment)
	g.PATCH("/appointments/:appointmentId", h.UpdateAppointment)
	g.GET("/client-stories", h.ListClientStories)
	g.POST("/client-stories", h.CreateClientStory)
}

func respondError(c *gin.Context, err error) {
	if ae, ok := err.(*model.Error); ok {
		c.JSON(ae.Status, common.ErrorResponse{Error: ae.Code, Message: ae.Message})
		return
	}
	common.InternalServerError(c, err.Error())
}

func businessContext(c *gin.Context) (string, string, bool) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return "", "", false
	}
	return businessID, common.GetUserID(c), true
}

func (h *Handler) CreatePurchaseItem(c *gin.Context) {
	var req model.CreatePurchaseItemRequest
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

	item, err := h.service.GetPurchaseItem(c.Request.Context(), c.Param("itemId"), businessID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, item)
}

func (h *Handler) UpdatePurchaseItem(c *gin.Context) {
	var req model.UpdatePurchaseItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	item, err := h.service.UpdatePurchaseItem(c.Request.Context(), c.Param("itemId"), businessID, req.Name, req.Quantity, req.UnitPrice)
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

	if err := h.service.DeletePurchaseItem(c.Request.Context(), c.Param("itemId"), businessID); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, gin.H{"success": true})
}
