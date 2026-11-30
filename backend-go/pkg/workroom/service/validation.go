package service

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

var tzSuffix = regexp.MustCompile(`(?i)(Z|[+-]\d{2}:\d{2})$`)

// IsUUID reports whether s parses as a UUID.
func IsUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

func parseISOWithZone(value string) (time.Time, bool) {
	if !tzSuffix.MatchString(value) {
		return time.Time{}, false
	}
	value = strings.ToUpper(value)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func normalizeOptionalText(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
