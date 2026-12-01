package service

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jpunique/clare-vogue/backend/pkg/customers/model"
)

var (
	measurementValue = regexp.MustCompile(`^\d{1,6}(?:\.\d{1,2})?$`)
	nonZeroDigit     = regexp.MustCompile(`[1-9]`)
	dateOnly         = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	isoDateTime      = regexp.MustCompile(`(?i)^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?(Z|[+-]\d{2}:\d{2})?$`)
	nameSeparators   = regexp.MustCompile(`[\s_-]+`)

	standardMeasurementNames = map[string]bool{
		"bust": true, "waist": true, "hips": true, "shoulderwidth": true, "shouldertowaist": true,
		"sleevelength": true, "armhole": true, "desireddresslength": true,
	}
)

func badRequest(msg string) error { return &model.ValidationError{Message: msg} }

func normalizeMeasurementName(v string) string {
	return nameSeparators.ReplaceAllString(strings.ToLower(strings.TrimSpace(v)), "")
}

func validMeasurementValue(v string) bool {
	return measurementValue.MatchString(v) && nonZeroDigit.MatchString(v)
}

func parseMeasuredAt(value string) (time.Time, error) {
	if dateOnly.MatchString(value) {
		t, err := time.Parse("2006-01-02", value)
		if err != nil || t.Format("2006-01-02") != value {
			return time.Time{}, badRequest("Measurement date is invalid.")
		}
		return t.UTC(), nil
	}
	m := isoDateTime.FindStringSubmatch(value)
	if m == nil {
		return time.Time{}, badRequest("measuredAt must be a valid ISO 8601 date string")
	}
	if m[1] == "" {
		return time.Time{}, badRequest("Measurement timestamps must include a timezone.")
	}
	v := strings.ToUpper(value)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, badRequest("Measurement date is invalid.")
}

// validatedMeasurement is a request that passed validation, ready to persist.
type validatedMeasurement struct {
	measuredAt time.Time
	custom     []model.CustomMeasurement
}

func validateMeasurementRequest(in *model.CreateMeasurementSetRequest) (*validatedMeasurement, error) {
	if in.Unit != "cm" && in.Unit != "in" {
		return nil, badRequest("unit must be one of the following values: cm, in")
	}
	if in.TemplateVersion != nil && len(*in.TemplateVersion) > 20 {
		return nil, badRequest("templateVersion must be shorter than or equal to 20 characters")
	}
	fields := map[string]*string{
		"bust": in.Bust, "waist": in.Waist, "hips": in.Hips, "shoulderWidth": in.ShoulderWidth,
		"shoulderToWaist": in.ShoulderToWaist, "sleeveLength": in.SleeveLength, "armhole": in.Armhole,
		"desiredDressLength": in.DesiredDressLength,
	}
	hasStandard := false
	for name, v := range fields {
		if v == nil {
			continue
		}
		hasStandard = true
		if !validMeasurementValue(*v) {
			return nil, badRequest(fmt.Sprintf("%s must match /^(?=.*[1-9])\\d{1,6}(?:\\.\\d{1,2})?$/ regular expression", name))
		}
	}
	if len(in.CustomMeasurements) > 30 {
		return nil, badRequest("customMeasurements must contain no more than 30 elements")
	}
	for _, cm := range in.CustomMeasurements {
		if len(cm.Name) > 60 {
			return nil, badRequest("customMeasurements.name must be shorter than or equal to 60 characters")
		}
		if len(cm.Value) > 10 || !validMeasurementValue(cm.Value) {
			return nil, badRequest("customMeasurements.value must be a valid measurement value of at most 10 characters")
		}
	}
	if in.Notes != nil && len(*in.Notes) > 5000 {
		return nil, badRequest("notes must be shorter than or equal to 5000 characters")
	}

	measuredAt, err := parseMeasuredAt(in.MeasuredAt)
	if err != nil {
		return nil, err
	}
	if !hasStandard && len(in.CustomMeasurements) == 0 {
		return nil, badRequest("At least one measurement value is required.")
	}

	seen := map[string]bool{}
	custom := make([]model.CustomMeasurement, 0, len(in.CustomMeasurements))
	for _, cm := range in.CustomMeasurements {
		name := normalizeMeasurementName(cm.Name)
		if name == "" || standardMeasurementNames[name] {
			return nil, badRequest("Custom measurement names must be non-empty and distinct from standard fields.")
		}
		if seen[name] {
			return nil, badRequest("Custom measurement names must be unique.")
		}
		seen[name] = true
		custom = append(custom, model.CustomMeasurement{Name: strings.TrimSpace(cm.Name), Value: cm.Value})
	}
	return &validatedMeasurement{measuredAt: measuredAt, custom: custom}, nil
}
