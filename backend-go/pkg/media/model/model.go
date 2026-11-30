package model

import "time"

// SignedURLLifetime is how long presigned upload and download URLs stay valid.
const SignedURLLifetime = 5 * time.Minute

// SupportedMediaTypes lists the content types accepted for garment media.
var SupportedMediaTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
	"video/mp4":       true,
	"video/quicktime": true,
}

func IsImageType(t string) bool {
	return t == "image/jpeg" || t == "image/png" || t == "image/webp"
}

// MediaObject is a media_objects row. ObjectKey is never serialised.
type MediaObject struct {
	ID               string     `json:"id"`
	BusinessID       string     `json:"businessId"`
	GarmentID        string     `json:"garmentId"`
	ObjectKey        string     `json:"-"`
	OriginalFilename string     `json:"originalFilename"`
	ContentType      string     `json:"contentType"`
	FileSizeBytes    string     `json:"fileSizeBytes"`
	Status           string     `json:"status"`
	UploadedBy       string     `json:"uploadedBy"`
	CreatedAt        time.Time  `json:"createdAt"`
	UploadExpiresAt  time.Time  `json:"uploadExpiresAt"`
	CompletedAt      *time.Time `json:"completedAt"`
}

// PortfolioConsentEvent is a portfolio_consent_events row.
type PortfolioConsentEvent struct {
	ID         string    `json:"id"`
	BusinessID string    `json:"businessId,omitempty"`
	MediaID    string    `json:"mediaId,omitempty"`
	Action     string    `json:"action"`
	Method     *string   `json:"method"`
	OccurredAt time.Time `json:"occurredAt"`
	Note       *string   `json:"note"`
	ActorID    string    `json:"actorId"`
	CreatedAt  time.Time `json:"createdAt"`
}

type UploadResponse struct {
	Media           *MediaObject      `json:"media"`
	UploadURL       string            `json:"uploadUrl"`
	UploadExpiresAt time.Time         `json:"uploadExpiresAt"`
	RequiredHeaders map[string]string `json:"requiredHeaders"`
}

// UploadRequestInput is a validated upload request.
type UploadRequestInput struct {
	Filename    string
	ContentType string
	Size        int64
}

type GrantConsentInput struct {
	ConsentedAt time.Time
	Method      string
	Note        *string
}

type WithdrawConsentInput struct {
	WithdrawnAt time.Time
	Note        *string
}
