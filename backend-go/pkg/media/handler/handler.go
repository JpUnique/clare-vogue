package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
	"github.com/jpunique/clare-vogue/backend/pkg/media/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes mounts the media routes on a group already protected by the
// auth middleware (expects the /api/v1 group).
func RegisterRoutes(group gin.IRoutes, h *Handler) {
	group.POST("/garments/:garmentId/media/upload-url", h.RequestUpload)
	group.GET("/garments/:garmentId/media", h.ListGarmentMedia)
	group.POST("/media/:mediaId/complete", h.CompleteUpload)
	group.GET("/media/:mediaId/download-url", h.CreateDownloadURL)
	group.DELETE("/media/:mediaId", h.DeleteMedia)
	group.POST("/media/:mediaId/portfolio-consent", h.GrantPortfolioConsent)
	group.POST("/media/:mediaId/portfolio-consent/withdraw", h.WithdrawPortfolioConsent)
	group.GET("/media/:mediaId/portfolio-consent", h.ListPortfolioConsent)
}

var statusNames = map[int]string{
	400: "Bad Request", 403: "Forbidden", 404: "Not Found", 409: "Conflict",
	500: "Internal Server Error", 503: "Service Unavailable",
}

func statusFor(kind model.ErrorKind) int {
	switch kind {
	case model.KindBadRequest:
		return http.StatusBadRequest
	case model.KindNotFound:
		return http.StatusNotFound
	case model.KindConflict:
		return http.StatusConflict
	case model.KindUnavailable:
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

func respondError(c *gin.Context, err error) {
	var be *model.Error
	if errors.As(err, &be) {
		status := statusFor(be.Kind)
		c.JSON(status, gin.H{"statusCode": status, "error": statusNames[status], "message": be.Message})
		return
	}
	log.Printf("media: internal error: %v", err)
	c.JSON(500, gin.H{"statusCode": 500, "error": "Internal Server Error", "message": "Internal server error"})
}

// scope returns user and business IDs, or writes an error response.
func scope(c *gin.Context) (userID, businessID string, ok bool) {
	userID = common.GetUserID(c)
	businessID = common.GetBusinessID(c)
	if userID == "" {
		common.Unauthorized(c, "Authentication token is required.")
		return "", "", false
	}
	if businessID == "" {
		common.Forbidden(c, "Business membership is required.")
		return "", "", false
	}
	return userID, businessID, true
}

func uuidParam(c *gin.Context, name string) (string, bool) {
	v := c.Param(name)
	if _, err := uuid.Parse(v); err != nil {
		respondError(c, model.BadRequest("Validation failed (uuid is expected)"))
		return "", false
	}
	return v, true
}
