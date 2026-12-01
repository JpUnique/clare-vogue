package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

func (h *Handler) RequestUpload(c *gin.Context) {
	userID, businessID, ok := scope(c)
	if !ok {
		return
	}
	garmentID, ok := uuidParam(c, "garmentId")
	if !ok {
		return
	}
	var dto requestUploadDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		respondError(c, model.BadRequest("Invalid request body."))
		return
	}
	in, err := dto.validate()
	if err != nil {
		respondError(c, model.BadRequest(err.Error()))
		return
	}
	res, err := h.service.RequestUpload(c.Request.Context(), userID, businessID, garmentID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(201, res)
}

func (h *Handler) ListGarmentMedia(c *gin.Context) {
	_, businessID, ok := scope(c)
	if !ok {
		return
	}
	garmentID, ok := uuidParam(c, "garmentId")
	if !ok {
		return
	}
	res, err := h.service.ListGarmentMedia(c.Request.Context(), businessID, garmentID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, res)
}

func (h *Handler) CompleteUpload(c *gin.Context) {
	_, businessID, ok := scope(c)
	if !ok {
		return
	}
	mediaID, ok := uuidParam(c, "mediaId")
	if !ok {
		return
	}
	res, err := h.service.CompleteUpload(c.Request.Context(), businessID, mediaID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(201, res)
}

func (h *Handler) CreateDownloadURL(c *gin.Context) {
	_, businessID, ok := scope(c)
	if !ok {
		return
	}
	mediaID, ok := uuidParam(c, "mediaId")
	if !ok {
		return
	}
	res, err := h.service.CreateDownloadURL(c.Request.Context(), businessID, mediaID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, res)
}

func (h *Handler) DeleteMedia(c *gin.Context) {
	_, businessID, ok := scope(c)
	if !ok {
		return
	}
	mediaID, ok := uuidParam(c, "mediaId")
	if !ok {
		return
	}
	res, err := h.service.DeleteMedia(c.Request.Context(), businessID, mediaID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, res)
}

func (h *Handler) GrantPortfolioConsent(c *gin.Context) {
	userID, businessID, ok := scope(c)
	if !ok {
		return
	}
	mediaID, ok := uuidParam(c, "mediaId")
	if !ok {
		return
	}
	var dto grantConsentDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		respondError(c, model.BadRequest("Invalid request body."))
		return
	}
	in, err := dto.validate()
	if err != nil {
		respondError(c, model.BadRequest(err.Error()))
		return
	}
	res, err := h.service.GrantPortfolioConsent(c.Request.Context(), userID, businessID, mediaID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(201, res)
}

func (h *Handler) WithdrawPortfolioConsent(c *gin.Context) {
	userID, businessID, ok := scope(c)
	if !ok {
		return
	}
	mediaID, ok := uuidParam(c, "mediaId")
	if !ok {
		return
	}
	var dto withdrawConsentDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		respondError(c, model.BadRequest("Invalid request body."))
		return
	}
	in, err := dto.validate()
	if err != nil {
		respondError(c, model.BadRequest(err.Error()))
		return
	}
	res, err := h.service.WithdrawPortfolioConsent(c.Request.Context(), userID, businessID, mediaID, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(201, res)
}

func (h *Handler) ListPortfolioConsent(c *gin.Context) {
	_, businessID, ok := scope(c)
	if !ok {
		return
	}
	mediaID, ok := uuidParam(c, "mediaId")
	if !ok {
		return
	}
	res, err := h.service.ListPortfolioConsent(c.Request.Context(), businessID, mediaID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, res)
}
