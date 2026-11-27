package customers

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/database"
)

type Handler struct {
	service *Service
	db      *database.DB
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service, db: service.db}
}

type CreateRequest struct {
	Name             string  `json:"name" binding:"required"`
	Phone            *string `json:"phone"`
	Email            *string `json:"email"`
	PreferredContact *string `json:"preferredContact"`
	InternalNotes    *string `json:"internalNotes"`
}

type UpdateRequest struct {
	Name             *string `json:"name"`
	Phone            *string `json:"phone"`
	Email            *string `json:"email"`
	PreferredContact *string `json:"preferredContact"`
	InternalNotes    *string `json:"internalNotes"`
}

func (h *Handler) CreateCustomer(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	userID := common.GetUserID(c)
	customer, err := h.service.CreateCustomer(c.Request.Context(), businessID, req.Name, req.Phone, req.Email, req.PreferredContact, req.InternalNotes)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	if userID != "" {
		h.db.CreateCustomerEvent(c.Request.Context(), businessID, customer.ID, userID, "created", "{}")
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
	if search == "" {
		search = ""
	}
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

	customerID := c.Param("customerId")

	customer, err := h.service.GetCustomer(c.Request.Context(), customerID, businessID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, customer)
}

func (h *Handler) UpdateCustomer(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	customerID := c.Param("customerId")
	userID := common.GetUserID(c)

	customer, err := h.service.UpdateCustomer(c.Request.Context(), customerID, businessID, req.Name, req.Phone, req.Email, req.PreferredContact, req.InternalNotes)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	if userID != "" {
		h.db.CreateCustomerEvent(c.Request.Context(), businessID, customerID, userID, "updated", "{}")
	}

	c.JSON(200, customer)
}

func (h *Handler) ArchiveCustomer(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	customerID := c.Param("customerId")
	userID := common.GetUserID(c)

	if err := h.service.ArchiveCustomer(c.Request.Context(), customerID, businessID); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	if userID != "" {
		h.db.CreateCustomerEvent(c.Request.Context(), businessID, customerID, userID, "archived", "{}")
	}

	c.JSON(200, gin.H{"success": true})
}

func (h *Handler) RestoreCustomer(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	customerID := c.Param("customerId")
	userID := common.GetUserID(c)

	if err := h.service.RestoreCustomer(c.Request.Context(), customerID, businessID); err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	if userID != "" {
		h.db.CreateCustomerEvent(c.Request.Context(), businessID, customerID, userID, "restored", "{}")
	}

	c.JSON(200, gin.H{"success": true})
}
