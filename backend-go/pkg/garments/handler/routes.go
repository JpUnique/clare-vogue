package handler

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts the order-garment and garment workflow routes.
// rg must be the /api/v1 group with the authentication middleware applied.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.POST("/orders/:orderId/garments", h.AddGarment)
	rg.GET("/orders/:orderId/garments", h.ListOrderGarments)

	g := rg.Group("/garments/:garmentId")
	g.GET("", h.GetGarment)
	g.POST("/price", h.ConfirmPrice)
	g.GET("/price-history", h.ListPriceEvents)
	g.POST("/price-adjustments", h.AdjustPrice)
	g.POST("/cancellation-settlement", h.CreateSettlement)
	g.GET("/cancellation-settlement", h.GetSettlement)
	g.POST("/cancellation-settlement/:settlementId/refunds", h.RecordRefund)
	g.GET("/progress", h.ListProgress)
	g.POST("/progress", h.RecordProgress)
	g.POST("/block", h.Block)
	g.POST("/resume", h.Resume)
	g.POST("/cancel", h.Cancel)
	g.POST("/fittings", h.RecordFitting)
	g.GET("/fittings", h.ListFittings)
	g.GET("/deliveries", h.ListDeliveries)
	g.POST("/deliveries", h.RecordDelivery)
	g.POST("/deliveries/:deliveryEventId/reverse", h.ReverseDelivery)
}
