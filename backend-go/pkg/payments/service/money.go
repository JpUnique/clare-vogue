package service

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/payments/model"
)

const maxPriceMinorUnits int64 = 999_999_999_999

var (
	storedMoneyPattern = regexp.MustCompile(`^\d+(?:\.\d{1,2})?$`)
	tzSuffixPattern    = regexp.MustCompile(`(?i)(?:Z|[+-]\d{2}:\d{2})$`)
	dateOnlyPattern    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

func toMinorUnits(whole, fraction string) int64 {
	w, _ := strconv.ParseInt(whole, 10, 64)
	f, _ := strconv.ParseInt(fraction+strings.Repeat("0", 2-len(fraction)), 10, 64)
	return w*100 + f
}

func parseMoneyMinorUnits(value string) (int64, error) {
	if !model.MoneyPattern.MatchString(value) {
		return 0, model.BadRequest("Money values must have at most 2 decimals.")
	}
	whole, fraction, _ := strings.Cut(value, ".")
	return toMinorUnits(whole, fraction), nil
}

func parseStoredMoneyMinorUnits(value string) (int64, error) {
	if !storedMoneyPattern.MatchString(value) {
		return 0, fmt.Errorf("stored money values must be non-negative with 2 decimals")
	}
	whole, fraction, _ := strings.Cut(value, ".")
	return toMinorUnits(whole, fraction), nil
}

func formatMoney(minorUnits int64) string {
	return fmt.Sprintf("%d.%02d", minorUnits/100, minorUnits%100)
}

func normalizeText(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// parseDateWithTimezone mirrors the TypeScript helper: date-only values are
// midnight UTC, timestamps must carry an explicit timezone.
func parseDateWithTimezone(value, label string) (time.Time, error) {
	dateOnly := dateOnlyPattern.MatchString(value)
	if !dateOnly && !tzSuffixPattern.MatchString(value) {
		return time.Time{}, model.BadRequest(label + " timestamps must include a timezone.")
	}
	if dateOnly {
		d, err := time.Parse("2006-01-02", value)
		if err != nil {
			return time.Time{}, model.BadRequest(label + " is invalid.")
		}
		return d.UTC(), nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, model.BadRequest(label + " is invalid.")
}
