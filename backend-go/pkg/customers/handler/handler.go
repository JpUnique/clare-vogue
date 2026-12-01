package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
	"github.com/jpunique/clare-vogue/backend/pkg/customers/service"
)

type Handler struct {
	service *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) CreateCustomer(c *gin.Context) {
	var req model.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	customer, err := h.service.CreateCustomer(c.Request.Context(), businessID, common.GetUserID(c), &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(201, customer)
}

func (h *Handler) ListCustomers(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	search := c.Query("query")
	includeArchived := c.Query("includeArchived") == "true"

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

	var searchPtr *string
	if search != "" {
		searchPtr = &search
	}

	customers, err := h.service.ListCustomers(c.Request.Context(), businessID, searchPtr, includeArchived, limit, offset)
	if err != nil {
		common.InternalServerError(c, fmt.Sprintf("Failed to list customers: %v", err))
		return
	}

	c.JSON(200, gin.H{"customers": customers})
}

func (h *Handler) GetCustomer(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	customer, err := h.service.GetCustomer(c.Request.Context(), c.Param("customerId"), businessID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, customer)
}

func (h *Handler) UpdateCustomer(c *gin.Context) {
	var req model.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	customer, err := h.service.UpdateCustomer(c.Request.Context(), c.Param("customerId"), businessID, common.GetUserID(c), &req)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, customer)
}

func (h *Handler) ArchiveCustomer(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	if err := h.service.ArchiveCustomer(c.Request.Context(), c.Param("customerId"), businessID, common.GetUserID(c)); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, gin.H{"success": true})
}

func (h *Handler) RestoreCustomer(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	if err := h.service.RestoreCustomer(c.Request.Context(), c.Param("customerId"), businessID, common.GetUserID(c)); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, gin.H{"success": true})
}
