package service

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

const (
	maxImageSize = 20 * 1024 * 1024
	maxVideoSize = 200 * 1024 * 1024
)

func validateMediaUpload(filename, contentType string, size int64) (string, error) {
	var b strings.Builder
	for _, r := range filename {
		if r == '/' || r == '\\' || r < 32 || r == 127 {
			b.WriteRune('_')
		} else {
			b.WriteRune(r)
		}
	}
	safe := strings.TrimFunc(b.String(), unicode.IsSpace)
	if safe == "" || safe == "." || safe == ".." {
		return "", fmt.Errorf("A valid media filename is required.")
	}

	max := int64(maxVideoSize)
	if model.IsImageType(contentType) {
		max = maxImageSize
	}
	if size > max {
		return "", fmt.Errorf("The selected media type exceeds its %d byte size limit.", max)
	}
	return safe, nil
}

// detectMediaType sniffs the supported types from leading bytes.
func detectMediaType(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(b, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png"
	case len(b) >= 12 && bytes.Equal(b[0:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	case len(b) >= 12 && bytes.Equal(b[4:8], []byte("ftyp")):
		if bytes.Equal(b[8:12], []byte("qt  ")) {
			return "video/quicktime"
		}
		return "video/mp4"
	case len(b) >= 8:
		switch string(b[4:8]) {
		case "moov", "mdat", "wide", "free", "skip":
			return "video/quicktime"
		}
	}
	return ""
}

func verifyMediaSignature(prefix []byte, expected string) error {
	if detectMediaType(prefix) != expected {
		return fmt.Errorf("The uploaded file content does not match the permitted media type.")
	}
	return nil
}
