package handler

import "github.com/gin-gonic/gin"

// RegisterRoutes registers customer and measurement routes under an authenticated /api/v1/customers group.
func RegisterRoutes(g *gin.RouterGroup, h *Handler) {
	g.POST("", h.CreateCustomer)
	g.GET("", h.ListCustomers)
	g.GET("/:customerId", h.GetCustomer)
	g.PATCH("/:customerId", h.UpdateCustomer)
	g.POST("/:customerId/archive", h.ArchiveCustomer)
	g.POST("/:customerId/restore", h.RestoreCustomer)
	g.POST("/:customerId/measurements", h.AddMeasurementSet)
	g.GET("/:customerId/measurements", h.ListMeasurementSets)
}
