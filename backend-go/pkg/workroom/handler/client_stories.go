package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom/model"
)

func (h *Handler) ListClientStories(c *gin.Context) {
	businessID, _, ok := businessContext(c)
	if !ok {
		return
	}
	items, err := h.service.ListClientStories(c.Request.Context(), businessID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, items)
}

func (h *Handler) CreateClientStory(c *gin.Context) {
	businessID, userID, ok := businessContext(c)
	if !ok {
		return
	}
	var req model.CreateClientStoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.BadRequest(c, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	story, err := h.service.CreateClientStory(c.Request.Context(), businessID, userID, &req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(201, story)
}
