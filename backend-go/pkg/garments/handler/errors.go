package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
)

func errorLabel(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "Bad Request"
	case http.StatusForbidden:
		return "Forbidden"
	case http.StatusNotFound:
		return "Not Found"
	case http.StatusConflict:
		return "Conflict"
	default:
		return "Internal Server Error"
	}
}

// writeError renders the NestJS-style error body the frontend already consumes.
func writeError(c *gin.Context, err error) {
	var app *model.AppError
	switch {
	case errors.As(err, &app):
	case errors.Is(err, model.ErrBusinessForbidden):
		app = model.Forbidden("Business access is not authorized.").(*model.AppError)
	case errors.Is(err, model.ErrBusinessAmbiguous):
		app = model.Conflict("More than one active owner business is configured for this account.").(*model.AppError)
	default:
		app = &model.AppError{Status: http.StatusInternalServerError, Messages: []string{"Internal server error"}}
	}

	var message any = app.Messages[0]
	if len(app.Messages) > 1 {
		message = app.Messages
	}
	c.JSON(app.Status, gin.H{
		"statusCode": app.Status,
		"error":      errorLabel(app.Status),
		"message":    message,
		"path":       c.Request.URL.RequestURI(),
		"timestamp":  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	})
}
