package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/payments/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler { return &Handler{service: service} }

// RegisterRoutes registers payment routes on a group that already applies the
// auth middleware (sets "user_id" in the gin context). Group base: /api/v1.
func RegisterRoutes(group *gin.RouterGroup, h *Handler) {
	group.POST("/orders/:orderId/payments", h.RecordPayment)
	group.GET("/orders/:orderId/payments", h.ListPayments)
	group.POST("/orders/:orderId/payments/:paymentId/allocations", h.AllocatePayment)
	group.POST("/orders/:orderId/payments/:paymentId/allocations/:allocationId/reverse", h.ReversePaymentAllocation)
	group.POST("/orders/:orderId/payments/:paymentId/void", h.VoidPayment)
}

// mapError converts service/repository errors to an HTTP status and message.
func mapError(err error) (int, string) {
	var be *model.Error
	if errors.As(err, &be) {
		switch be.Kind {
		case model.KindBadRequest:
			return 400, be.Message
		case model.KindNotFound:
			return 404, be.Message
		case model.KindConflict:
			return 409, be.Message
		}
	}
	if errors.Is(err, model.ErrBusinessForbidden) {
		return 403, model.ErrBusinessForbidden.Error()
	}
	if errors.Is(err, model.ErrBusinessAmbiguous) {
		return 409, model.ErrBusinessAmbiguous.Error()
	}
	return 500, "Internal server error."
}

func fail(c *gin.Context, err error) {
	status, message := mapError(err)
	switch status {
	case 400:
		common.BadRequest(c, message)
	case 403:
		common.Forbidden(c, message)
	case 404:
		c.JSON(404, common.ErrorResponse{Error: "NOT_FOUND", Message: message})
	case 409:
		common.Conflict(c, message)
	default:
		common.InternalServerError(c, message)
	}
}

func userID(c *gin.Context) (string, bool) {
	id := common.GetUserID(c)
	if id == "" {
		common.Unauthorized(c, "Authentication token is required.")
		return "", false
	}
	return id, true
}

func uuidParams(c *gin.Context, names ...string) ([]string, bool) {
	out := make([]string, len(names))
	for i, n := range names {
		v := c.Param(n)
		if !model.UUIDPattern.MatchString(v) {
			common.BadRequest(c, fmt.Sprintf("Validation failed (uuid is expected) for %s.", n))
			return nil, false
		}
		out[i] = v
	}
	return out, true
}
