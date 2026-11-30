package service

import (
	"testing"

	"github.com/jpunique/clare-vogue/backend/pkg/garments/model"
)

func TestMoney(t *testing.T) {
	for in, want := range map[string]int64{"0": 0, "12": 1200, "12.5": 1250, "12.34": 1234} {
		got, err := parseMoneyMinorUnits(in)
		if err != nil || got != want {
			t.Fatalf("%s: got %d, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "-1", "1.234", "12345678901", "abc"} {
		if _, err := parseMoneyMinorUnits(bad); err == nil {
			t.Fatalf("%q should be rejected", bad)
		}
	}
	if formatMoney(1205) != "12.05" {
		t.Fatal("formatMoney")
	}
}

func TestStageMoves(t *testing.T) {
	rework := strPtr("fix")
	cases := []struct {
		from, to string
		reason   *string
		ok       bool
	}{
		{"request_confirmed", "measurements_recorded", nil, true},
		{"request_confirmed", "cutting", nil, false},
		{"cutting", "ready_to_cut", nil, false},
		{"cutting", "ready_to_cut", rework, true},
		{"cutting", "cutting", nil, true},
		{"customer_fitting", "alterations", nil, true},
		{"customer_fitting", "dry_cleaning", nil, false},
		{"alterations", "customer_fitting", nil, true},
		{"alterations", "dry_cleaning", nil, false},
		{"delivered", "sewing", rework, false},
	}
	for _, c := range cases {
		if err := validateStageMove(c.from, c.to, c.reason); (err == nil) != c.ok {
			t.Fatalf("%s -> %s: ok=%v err=%v", c.from, c.to, c.ok, err)
		}
	}
}

func TestDates(t *testing.T) {
	if _, err := ParseDateWithTimezone("2026-02-30", "d"); err == nil {
		t.Fatal("invalid date accepted")
	}
	if _, err := ParseDateWithTimezone("2026-02-10T10:00:00", "d"); err == nil {
		t.Fatal("missing timezone accepted")
	}
	if d, err := ParseDateWithTimezone("2026-02-10T10:00:00+01:00", "d"); err != nil || d.Hour() != 9 {
		t.Fatalf("offset date: %v %v", d, err)
	}
}

func TestActiveDelivery(t *testing.T) {
	first := "11111111-1111-1111-1111-111111111111"
	events := []model.GarmentDeliveryEvent{
		{ID: "rev", EventType: "reversed", ReversesDeliveryID: &first},
		{ID: first, EventType: "delivered"},
	}
	if activeDelivery(events) != nil {
		t.Fatal("reversed delivery must not be active")
	}
	if got := activeDelivery(events[1:]); got == nil || got.ID != first {
		t.Fatal("delivered event should be active")
	}
}

func TestBalanceAndSettlement(t *testing.T) {
	price := "100.00"
	if b, _ := calculateBalanceDue(&price, 30000); b == nil || *b != 0 {
		t.Fatal("overpaid balance must clamp to 0")
	}
	if validateCancellationSettlement(6000, 5000, 10000) == nil {
		t.Fatal("refund+retained over paid accepted")
	}
	if validateRefundAgainstSettlement(500, 600, 1000) == nil {
		t.Fatal("refund over agreed accepted")
	}
}
