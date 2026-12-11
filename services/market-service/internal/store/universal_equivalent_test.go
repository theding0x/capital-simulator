package store_test

import (
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
)

// Spec invariant: "SetUniversalEquivalent is idempotent: calling it twice
// with the same commodity returns the same UniversalEquivalent without error."
func TestMemory_SetUniversalEquivalent_Idempotent(t *testing.T) {
	t.Parallel()
	clock := time.Date(1867, 9, 14, 0, 0, 0, 0, time.UTC)
	m := store.NewMemoryWithClock(func() time.Time { clock = clock.Add(time.Minute); return clock })
	first, err := m.SetUniversalEquivalent(t.Context(), market.UniversalEquivalent{CommodityID: "gold"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.SetUniversalEquivalent(t.Context(), market.UniversalEquivalent{CommodityID: "gold"})
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("second call returned %+v, want %+v", second, first)
	}
}

// Setting the same money-commodity twice keeps the moment it first
// crystallised.
func TestMemory_SetMoneyCommodity_Idempotent(t *testing.T) {
	t.Parallel()
	clock := time.Date(1867, 9, 14, 0, 0, 0, 0, time.UTC)
	m := store.NewMemoryWithClock(func() time.Time { clock = clock.Add(time.Minute); return clock })
	first, err := m.SetMoneyCommodity(t.Context(), market.MoneyCommodity{CommodityID: "gold"})
	if err != nil {
		t.Fatal(err)
	}
	if first.CreatedAt.IsZero() {
		t.Fatal("CreatedAt is zero")
	}
	second, err := m.SetMoneyCommodity(t.Context(), market.MoneyCommodity{CommodityID: "gold"})
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("second call returned %+v, want %+v", second, first)
	}
}
