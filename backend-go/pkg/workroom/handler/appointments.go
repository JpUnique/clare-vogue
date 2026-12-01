package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/service"
)

func (h *Handler) ListAppointments(c *gin.Context) {
	businessID, _, ok := businessContext(c)
	if !ok {
		return
	}
	items, err := h.service.ListAppointments(c.Request.Context(), businessID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, items)
}

func (h *Handler) CreateAppointment(c *gin.Context) {
	businessID, userID, ok := businessContext(c)
	if !ok {
		return
	}
	var req model.CreateAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	appt, err := h.service.CreateAppointment(c.Request.Context(), businessID, userID, &req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(201, appt)
}

func (h *Handler) UpdateAppointment(c *gin.Context) {
	businessID, _, ok := businessContext(c)
	if !ok {
		return
	}
	appointmentID := c.Param("appointmentId")
	if !service.IsUUID(appointmentID) {
		common.BadRequest(c, "Validation failed (uuid is expected)")
		return
	}
	var req model.UpdateAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	appt, err := h.service.UpdateAppointment(c.Request.Context(), businessID, appointmentID, &req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, appt)
}
