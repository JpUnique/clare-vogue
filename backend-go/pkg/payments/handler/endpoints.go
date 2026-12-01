package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

func (h *Handler) RecordPayment(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	ids, ok := uuidParams(c, "orderId")
	if !ok {
		return
	}
	var req recordPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	if msg := validateRecordPayment(&req); msg != "" {
		common.BadRequest(c, msg)
		return
	}

	result, err := h.service.RecordPayment(c.Request.Context(), uid, ids[0], model.RecordPaymentInput{
		Amount:      *req.Amount,
		Method:      *req.Method,
		ReceivedAt:  req.ReceivedAt,
		Reference:   req.Reference,
		Note:        req.Note,
		Allocations: req.Allocations,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, result)
}

func (h *Handler) ListPayments(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	ids, ok := uuidParams(c, "orderId")
	if !ok {
		return
	}
	result, err := h.service.ListPayments(c.Request.Context(), uid, ids[0])
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, result)
}

func (h *Handler) AllocatePayment(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	ids, ok := uuidParams(c, "orderId", "paymentId")
	if !ok {
		return
	}
	var req allocatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	if len(req.Allocations) < 1 || len(req.Allocations) > 50 {
		common.BadRequest(c, "allocations must contain between 1 and 50 elements.")
		return
	}
	if msg := validateAllocationItems(req.Allocations); msg != "" {
		common.BadRequest(c, msg)
		return
	}
	result, err := h.service.AllocatePayment(c.Request.Context(), uid, ids[0], ids[1], req.Allocations)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, result)
}

func (h *Handler) ReversePaymentAllocation(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	ids, ok := uuidParams(c, "orderId", "paymentId", "allocationId")
	if !ok {
		return
	}
	var req correctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	reason, msg := validateReason(req)
	if msg != "" {
		common.BadRequest(c, msg)
		return
	}
	result, err := h.service.ReversePaymentAllocation(c.Request.Context(), uid, ids[0], ids[1], ids[2], reason)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, result)
}

func (h *Handler) VoidPayment(c *gin.Context) {
	uid, ok := userID(c)
	if !ok {
		return
	}
	ids, ok := uuidParams(c, "orderId", "paymentId")
	if !ok {
		return
	}
	var req correctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	reason, msg := validateReason(req)
	if msg != "" {
		common.BadRequest(c, msg)
		return
	}
	result, err := h.service.VoidPayment(c.Request.Context(), uid, ids[0], ids[1], reason)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(201, result)
}
