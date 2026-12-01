package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

// pathUUID validates a UUID path parameter, answering 400 like Nest's ParseUUIDPipe.
func pathUUID(c *gin.Context, name string) (string, bool) {
	value := c.Param(name)
	if !uuidPattern.MatchString(value) {
		writeError(c, model.BadRequest("Validation failed (uuid is expected)"))
		return "", false
	}
	return value, true
}

// respond writes the result as JSON with the given status, or the mapped error.
func respond(c *gin.Context, status int, result any, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(status, result)
}

// bind parses and validates the request body through parse, writing a 400 on failure.
func bind[T any](c *gin.Context, parse func(io.Reader) (*T, error)) (*T, bool) {
	in, err := parse(c.Request.Body)
	if err != nil {
		writeError(c, err)
		return nil, false
	}
	return in, true
}

func (h *Handler) AddGarment(c *gin.Context) {
	orderID, ok := pathUUID(c, "orderId")
	if !ok {
		return
	}
	in, ok := bind(c, parseCreateGarment)
	if !ok {
		return
	}
	result, err := h.service.AddGarment(c.Request.Context(), common.GetUserID(c), orderID, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) ListOrderGarments(c *gin.Context) {
	orderID, ok := pathUUID(c, "orderId")
	if !ok {
		return
	}
	result, err := h.service.ListOrderGarments(c.Request.Context(), common.GetUserID(c), orderID)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) GetGarment(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.GetGarment(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) ConfirmPrice(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parsePrice)
	if !ok {
		return
	}
	result, err := h.service.ConfirmPrice(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) ListPriceEvents(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.ListPriceEvents(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) AdjustPrice(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parsePrice)
	if !ok {
		return
	}
	result, err := h.service.AdjustPrice(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) CreateSettlement(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parseSettlement)
	if !ok {
		return
	}
	result, err := h.service.CreateSettlement(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) GetSettlement(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.GetSettlement(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) RecordRefund(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	settlementID, ok := pathUUID(c, "settlementId")
	if !ok {
		return
	}
	in, ok := bind(c, parseRefund)
	if !ok {
		return
	}
	result, err := h.service.RecordRefund(c.Request.Context(), common.GetUserID(c), id, settlementID, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) ListProgress(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.ListProgress(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) RecordProgress(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parseProgress)
	if !ok {
		return
	}
	result, err := h.service.RecordProgress(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) Block(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parseReason)
	if !ok {
		return
	}
	result, err := h.service.Block(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) Resume(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.Resume(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) Cancel(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parseReason)
	if !ok {
		return
	}
	result, err := h.service.Cancel(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) RecordFitting(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parseFitting)
	if !ok {
		return
	}
	result, err := h.service.RecordFitting(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) ListFittings(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.ListFittings(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) ListDeliveries(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	result, err := h.service.ListDeliveries(c.Request.Context(), common.GetUserID(c), id)
	respond(c, http.StatusOK, result, err)
}

func (h *Handler) RecordDelivery(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	in, ok := bind(c, parseDelivery)
	if !ok {
		return
	}
	result, err := h.service.RecordDelivery(c.Request.Context(), common.GetUserID(c), id, in)
	respond(c, http.StatusCreated, result, err)
}

func (h *Handler) ReverseDelivery(c *gin.Context) {
	id, ok := pathUUID(c, "garmentId")
	if !ok {
		return
	}
	deliveryID, ok := pathUUID(c, "deliveryEventId")
	if !ok {
		return
	}
	in, ok := bind(c, parseReason)
	if !ok {
		return
	}
	result, err := h.service.ReverseDelivery(c.Request.Context(), common.GetUserID(c), id, deliveryID, in)
	respond(c, http.StatusCreated, result, err)
}
