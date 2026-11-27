package media

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) UploadMedia(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		common.BadRequest(c, "File is required")
		return
	}

	mimeType := file.Header.Get("Content-Type")
	filename := file.Filename
	size := file.Size

	media, err := h.service.UploadMedia(c.Request.Context(), businessID, filename, mimeType, size)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(201, media)
}

func (h *Handler) GetMediaURL(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	mediaID := c.Param("mediaId")

	url, err := h.service.GetMediaURL(c.Request.Context(), mediaID, businessID)
	if err != nil {
		common.BadRequest(c, err.Error())
		return
	}

	c.JSON(200, gin.H{"url": url})
}

func (h *Handler) DeleteMedia(c *gin.Context) {
	businessID := common.GetBusinessID(c)
	if businessID == "" {
		common.Unauthorized(c, "Business context required")
		return
	}

	mediaID := c.Param("mediaId")

	if err := h.service.DeleteMedia(c.Request.Context(), mediaID, businessID); err != nil {
		common.BadRequest(c, fmt.Sprintf("Failed to delete media: %v", err))
		return
	}

	c.JSON(200, gin.H{"success": true})
}
