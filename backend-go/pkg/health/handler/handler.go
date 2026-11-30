package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/health/service"
)

type Handler struct {
	service *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) Ready(c *gin.Context) {
	checks := h.service.CheckDependencies(c.Request.Context())
	all := true
	for _, ck := range checks {
		all = all && ck.Ready
	}
	c.JSON(200, gin.H{"ready": all, "timestamp": time.Now().UTC().Format(time.RFC3339Nano), "dependencies": checks})
}

func (h *Handler) Startup(c *gin.Context) {
	checks := h.service.CheckDependencies(c.Request.Context())
	if !checks["database"].Ready {
		c.JSON(500, gin.H{"error": "INTERNAL_SERVER_ERROR", "message": "Startup checks failed: database: " + checks["database"].Error})
		return
	}
	c.JSON(200, gin.H{"ready": true, "timestamp": time.Now().UTC().Format(time.RFC3339Nano), "dependencies": checks})
}

// RegisterRoutes adds /health/ready and /health/startup, at the root and under /api/v1.
func RegisterRoutes(engine *gin.Engine, h *Handler) {
	for _, prefix := range []string{"/health", "/api/v1/health"} {
		g := engine.Group(prefix)
		g.GET("/ready", h.Ready)
		g.GET("/startup", h.Startup)
	}
}
