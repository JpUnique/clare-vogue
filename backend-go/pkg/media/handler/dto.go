package handler

import (
	"fmt"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

type requestUploadDTO struct {
	Filename      *string  `json:"filename"`
	ContentType   *string  `json:"contentType"`
	FileSizeBytes *float64 `json:"fileSizeBytes"`
}

type grantConsentDTO struct {
	ConsentedAt *string `json:"consentedAt"`
	Method      *string `json:"method"`
	Note        *string `json:"note"`
}

type withdrawConsentDTO struct {
	WithdrawnAt *string `json:"withdrawnAt"`
	Note        *string `json:"note"`
}

// utf16Len mirrors JavaScript string length used by class-validator MaxLength.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func (d *requestUploadDTO) validate() (model.UploadRequestInput, error) {
	var zero model.UploadRequestInput
	if d.Filename == nil || utf16Len(*d.Filename) > 255 {
		return zero, fmt.Errorf("filename must be a string no longer than 255 characters")
	}
	if d.ContentType == nil || !model.SupportedMediaTypes[*d.ContentType] {
		return zero, fmt.Errorf("contentType must be one of the following values: image/jpeg, image/png, image/webp, video/mp4, video/quicktime")
	}
	if d.FileSizeBytes == nil || *d.FileSizeBytes != float64(int64(*d.FileSizeBytes)) {
		return zero, fmt.Errorf("fileSizeBytes must be an integer number")
	}
	if *d.FileSizeBytes < 1 {
		return zero, fmt.Errorf("fileSizeBytes must not be less than 1")
	}
	if *d.FileSizeBytes > 200*1024*1024 {
		return zero, fmt.Errorf("fileSizeBytes must not be greater than %d", 200*1024*1024)
	}
	return model.UploadRequestInput{Filename: *d.Filename, ContentType: *d.ContentType, Size: int64(*d.FileSizeBytes)}, nil
}

func parseISO8601(field string, v *string) (time.Time, error) {
	if v == nil {
		return time.Time{}, fmt.Errorf("%s must be a valid ISO 8601 date string", field)
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02"} {
		if t, err := time.Parse(layout, *v); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%s must be a valid ISO 8601 date string", field)
}

func validateNote(note *string) error {
	if note != nil && utf16Len(*note) > 2000 {
		return fmt.Errorf("note must be shorter than or equal to 2000 characters")
	}
	return nil
}

func (d *grantConsentDTO) validate() (model.GrantConsentInput, error) {
	at, err := parseISO8601("consentedAt", d.ConsentedAt)
	if err != nil {
		return model.GrantConsentInput{}, err
	}
	if d.Method == nil || (*d.Method != "verbal" && *d.Method != "written" && *d.Method != "electronic") {
		return model.GrantConsentInput{}, fmt.Errorf("method must be one of the following values: verbal, written, electronic")
	}
	if err := validateNote(d.Note); err != nil {
		return model.GrantConsentInput{}, err
	}
	return model.GrantConsentInput{ConsentedAt: at, Method: *d.Method, Note: d.Note}, nil
}

func (d *withdrawConsentDTO) validate() (model.WithdrawConsentInput, error) {
	at, err := parseISO8601("withdrawnAt", d.WithdrawnAt)
	if err != nil {
		return model.WithdrawConsentInput{}, err
	}
	if err := validateNote(d.Note); err != nil {
		return model.WithdrawConsentInput{}, err
	}
	return model.WithdrawConsentInput{WithdrawnAt: at, Note: d.Note}, nil
}
