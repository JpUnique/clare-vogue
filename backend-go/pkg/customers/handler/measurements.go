package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
)

func respondMeasurementError(c *gin.Context, err error) {
	var validation *model.ValidationError
	switch {
	case errors.As(err, &validation):
		c.JSON(http.StatusBadRequest, common.ErrorResponse{Error: "BAD_REQUEST", Message: err.Error()})
	case errors.Is(err, model.ErrMeasurementNotFound):
		c.JSON(http.StatusNotFound, common.ErrorResponse{Error: "NOT_FOUND", Message: err.Error()})
	case errors.Is(err, model.ErrMeasurementArchived):
		c.JSON(http.StatusConflict, common.ErrorResponse{Error: "CONFLICT", Message: err.Error()})
	default:
		common.InternalServerError(c, err.Error())
	}
}

func (h *Handler) AddMeasurementSet(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}
	customerID := c.Param("customerId")
	if _, err := uuid.Parse(customerID); err != nil {
		common.BadRequest(c, "Validation failed (uuid is expected)")
		return
	}
	var req model.CreateMeasurementSetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	set, err := h.service.AddMeasurementSet(c.Request.Context(), businessID, common.GetUserID(c), customerID, &req)
	if err != nil {
		respondMeasurementError(c, err)
		return
	}
	c.JSON(201, set)
}

func (h *Handler) ListMeasurementSets(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}
	customerID := c.Param("customerId")
	if _, err := uuid.Parse(customerID); err != nil {
		common.BadRequest(c, "Validation failed (uuid is expected)")
		return
	}
	sets, err := h.service.ListMeasurementSets(c.Request.Context(), businessID, customerID)
	if err != nil {
		respondMeasurementError(c, err)
		return
	}
	c.JSON(200, sets)
}
