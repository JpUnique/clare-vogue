package service

import (
	"fmt"
	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const maxPriceMinorUnits int64 = 999_999_999_999

var (
	pricePattern  = regexp.MustCompile(`^\d{1,10}(?:\.\d{1,2})?$`)
	storedPattern = regexp.MustCompile(`^\d+(?:\.\d{1,2})?$`)
	tzPattern     = regexp.MustCompile(`(?i)(?:Z|[+-]\d{2}:\d{2})$`)
	datePattern   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// stageOrder is the forward path a garment follows; alterations and the
// terminal stages sit outside it.
var stageOrder = []string{
	"request_confirmed", "measurements_recorded", "material_pending", "ready_to_cut",
	"cutting", "sewing", "customer_fitting", "dry_cleaning", "packaging",
	"ready_for_delivery", "payment_check", "customer_notified", "delivery_arranged",
}

func stageIndex(stage string) int {
	for i, s := range stageOrder {
		if s == stage {
			return i
		}
	}
	return -1
}

func splitMoney(value string) (int64, error) {
	whole, fraction, _ := strings.Cut(value, ".")
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, err
	}
	f, err := strconv.ParseInt((fraction + "00")[:2], 10, 64)
	if err != nil {
		return 0, err
	}
	return w*100 + f, nil
}

func parseMoneyMinorUnits(value string) (int64, error) {
	if !pricePattern.MatchString(value) {
		return 0, model.BadRequest("Money values must have at most 2 decimals.")
	}
	return splitMoney(value)
}

func parseStoredMoney(value string) (int64, error) {
	if !storedPattern.MatchString(value) {
		return 0, fmt.Errorf("stored money values must be non-negative with 2 decimals: %q", value)
	}
	return splitMoney(value)
}

func formatMoney(minor int64) string {
	return fmt.Sprintf("%d.%02d", minor/100, minor%100)
}

func validateMoney(value string) (int64, error) {
	minor, err := parseMoneyMinorUnits(value)
	if err != nil {
		return 0, err
	}
	if minor > maxPriceMinorUnits {
		return 0, model.BadRequest("Agreed price exceeds the supported maximum.")
	}
	return minor, nil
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

func strPtr(s string) *string { return &s }

func ParseDateWithTimezone(value, label string) (time.Time, error) {
	dateOnly := datePattern.MatchString(value)
	if !dateOnly && !tzPattern.MatchString(value) {
		return time.Time{}, model.BadRequest(label + " timestamps must include a timezone.")
	}
	if dateOnly {
		d, err := time.Parse("2006-01-02", value)
		if err != nil {
			return time.Time{}, model.BadRequest(label + " is invalid.")
		}
		return d.UTC(), nil
	}
	normalized := value
	if strings.HasSuffix(normalized, "z") {
		normalized = normalized[:len(normalized)-1] + "Z"
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00"} {
		if d, err := time.Parse(layout, normalized); err == nil {
			return d.UTC(), nil
		}
	}
	return time.Time{}, model.BadRequest(label + " is invalid.")
}

func validateStageMove(current, target string, reworkReason *string) error {
	if current == "cancelled" || current == "delivered" {
		return model.BadRequest("A terminal garment stage must be reversed before progress can change.")
	}
	if current == target {
		return nil
	}
	if current == "alterations" {
		if target == "customer_fitting" {
			return nil
		}
		return model.BadRequest("Alterations must return to customer fitting before work proceeds.")
	}
	if current == "customer_fitting" && target == "alterations" {
		return nil
	}
	if current == "customer_fitting" && target == "dry_cleaning" {
		return model.BadRequest("Record the fitting result to approve the fit before dry cleaning.")
	}

	currentIndex, targetIndex := stageIndex(current), stageIndex(target)
	if currentIndex < 0 || targetIndex < 0 {
		return model.BadRequest("The requested garment stage is invalid.")
	}
	if targetIndex == currentIndex+1 {
		return nil
	}
	if targetIndex < currentIndex {
		if reworkReason == nil || strings.TrimSpace(*reworkReason) == "" {
			return model.BadRequest("Moving a garment backward requires a rework reason.")
		}
		return nil
	}
	return model.BadRequest("Complete the required garment stage before moving forward.")
}

func assertWorkable(stage string, blocked bool) error {
	if stage == "cancelled" {
		return model.Conflict("A cancelled garment cannot be changed.")
	}
	if stage == "delivered" {
		return model.Conflict("A delivered garment must be reversed before rework.")
	}
	if blocked {
		return model.Conflict("Resume the blocked garment before changing its progress.")
	}
	return nil
}

func calculateBalanceDue(agreedPrice *string, allocated int64) (*int64, error) {
	if agreedPrice == nil {
		return nil, nil
	}
	price, err := parseStoredMoney(*agreedPrice)
	if err != nil {
		return nil, err
	}
	balance := int64(0)
	if price > allocated {
		balance = price - allocated
	}
	return &balance, nil
}

func validateDeliveryAgreement(balance int64, terms *string) error {
	if balance > 0 && (terms == nil || strings.TrimSpace(*terms) == "") {
		return model.Conflict("Record the customer agreement before delivering with a balance due.")
	}
	return nil
}

func validateCancellationSettlement(refund, retained, paid int64) error {
	if refund < 0 || retained < 0 {
		return model.BadRequest("Refund and retained amounts cannot be negative.")
	}
	if refund+retained > paid {
		return model.BadRequest("Refund and retained amounts cannot exceed payments allocated to this garment.")
	}
	return nil
}

func validateRefundAgainstSettlement(alreadyRefunded, refund, agreed int64) error {
	if refund <= 0 {
		return model.BadRequest("Refund amount must be greater than zero.")
	}
	if alreadyRefunded+refund > agreed {
		return model.BadRequest("Actual refunds cannot exceed the amount agreed in the cancellation settlement.")
	}
	return nil
}
