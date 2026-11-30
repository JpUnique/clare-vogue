package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
)

var (
	pricePattern   = regexp.MustCompile(`^\d{1,10}(?:\.\d{1,2})?$`)
	iso8601Pattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(?:[Tt ]\d{2}:\d{2}(?::\d{2}(?:[.,]\d+)?)?(?:[Zz]|[+-]\d{2}(?::?\d{2})?)?)?$`)
	uuidPattern    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

	allStages       = []string{"request_confirmed", "measurements_recorded", "material_pending", "ready_to_cut", "cutting", "sewing", "customer_fitting", "alterations", "dry_cleaning", "packaging", "ready_for_delivery", "payment_check", "customer_notified", "delivery_arranged"}
	paymentMethods  = []string{"cash", "bank_transfer", "card", "mobile_money", "other"}
	materialSources = []string{"customer", "business", "unknown"}
	fittingOutcomes = []string{"pending", "approved", "alterations_required"}
	deliveryMethods = []string{"customer_collection", "physical_delivery"}
)

// decodeBody strictly decodes a JSON object, rejecting unknown properties like
// the NestJS whitelist/forbidNonWhitelisted validation pipe.
func decodeBody(raw io.Reader, into any) error {
	data, err := io.ReadAll(raw)
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return model.Invalid([]string{"request body must be a JSON object"})
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &typeErr):
			return model.Invalid([]string{fmt.Sprintf("%s must be a %s", typeErr.Field, typeErr.Type.String())})
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return model.Invalid([]string{fmt.Sprintf("property %s should not exist", field)})
		default:
			return model.Invalid([]string{"request body must be valid JSON"})
		}
	}
	return nil
}

type validator struct{ errs []string }

func (v *validator) fail(format string, args ...any) {
	v.errs = append(v.errs, fmt.Sprintf(format, args...))
}

func (v *validator) err() error {
	if len(v.errs) == 0 {
		return nil
	}
	return model.Invalid(v.errs)
}

// text validates a string field; absent and null are only allowed when optional.
func (v *validator) text(name string, p *string, required bool, maxLen int) *string {
	if p == nil {
		if required {
			v.fail("%s must be a string", name)
		}
		return nil
	}
	if utf8.RuneCountInString(*p) > maxLen {
		v.fail("%s must be shorter than or equal to %d characters", name, maxLen)
	}
	return p
}

func (v *validator) oneOf(name string, p *string, required bool, allowed []string) *string {
	if p == nil {
		if required {
			v.fail("%s must be one of the following values: %s", name, strings.Join(allowed, ", "))
		}
		return nil
	}
	for _, a := range allowed {
		if a == *p {
			return p
		}
	}
	v.fail("%s must be one of the following values: %s", name, strings.Join(allowed, ", "))
	return nil
}

func (v *validator) price(name string, p *string, required bool) *string {
	if p == nil {
		if required {
			v.fail("%s must match %s regular expression", name, pricePattern.String())
		}
		return nil
	}
	if !pricePattern.MatchString(*p) {
		v.fail("%s must match %s regular expression", name, pricePattern.String())
	}
	return p
}

func (v *validator) isoDate(name string, p *string) *string {
	if p != nil && !iso8601Pattern.MatchString(*p) {
		v.fail("%s must be a valid ISO 8601 date string", name)
	}
	return p
}

func (v *validator) uuid(name string, p *string) *string {
	if p != nil && !uuidPattern.MatchString(*p) {
		v.fail("%s must be a UUID", name)
	}
	return p
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
