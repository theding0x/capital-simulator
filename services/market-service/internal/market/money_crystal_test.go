package market_test

import (
	"errors"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
)

// "Money is a crystal formed of necessity in the course of the exchanges"
// (Ch. 2): the money-commodity is the universal equivalent crystallised, so it
// carries the equivalent's CommodityID and a non-zero CreatedAt.
func TestCrystalliseMoney_FromUniversalEquivalent(t *testing.T) {
	t.Parallel()
	setAt := time.Date(1867, 9, 14, 0, 0, 0, 0, time.UTC)
	now := setAt.Add(time.Hour)
	ue := market.UniversalEquivalent{CommodityID: "gold", SetAt: setAt}
	mc, err := market.CrystalliseMoney(&ue, "gold", now)
	if err != nil {
		t.Fatal(err)
	}
	if mc.CommodityID != "gold" {
		t.Errorf("CommodityID = %q, want gold", mc.CommodityID)
	}
	if !mc.CreatedAt.Equal(now) {
		t.Errorf("CreatedAt = %v, want %v", mc.CreatedAt, now)
	}
}

// Without the social act that sets an equivalent apart there is nothing to
// crystallise.
func TestCrystalliseMoney_NoUniversalEquivalent(t *testing.T) {
	t.Parallel()
	_, err := market.CrystalliseMoney(nil, "gold", time.Now())
	if !errors.Is(err, market.ErrNoUniversalEquivalent) {
		t.Fatalf("want ErrNoUniversalEquivalent, got %v", err)
	}
}

// Money cannot be declared in a commodity other than the one all others have
// set apart: silver is not money when gold is the universal equivalent.
func TestCrystalliseMoney_NotTheUniversalEquivalent(t *testing.T) {
	t.Parallel()
	ue := market.UniversalEquivalent{CommodityID: "gold", SetAt: time.Now()}
	_, err := market.CrystalliseMoney(&ue, "silver", time.Now())
	if !errors.Is(err, market.ErrNotUniversalEquivalent) {
		t.Fatalf("want ErrNotUniversalEquivalent, got %v", err)
	}
}

func TestCrystalliseMoney_ZeroTimeRejected(t *testing.T) {
	t.Parallel()
	ue := market.UniversalEquivalent{CommodityID: "gold", SetAt: time.Now()}
	if _, err := market.CrystalliseMoney(&ue, "gold", time.Time{}); err == nil {
		t.Fatal("expected an error for a zero CreatedAt")
	}
}
