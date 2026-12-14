package store_test

import (
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
)

// Spec invariant (R-09255e): an obligation is closed once; a repeated settle is
// a no-op that returns it unchanged, with the first paid_at.
func TestMemorySettlePaymentObligation_TwiceKeepsFirstPaidAt(t *testing.T) {
	t.Parallel()
	clock := time.Date(1867, 9, 14, 0, 0, 0, 0, time.UTC)
	m := store.NewMemoryWithClock(func() time.Time { clock = clock.Add(time.Hour); return clock })
	ob, err := m.CreatePaymentObligation(t.Context(), market.PaymentObligation{
		CreditorID: "creditor", DebtorID: "debtor",
		Amount: money.FromLSD(2, 0, 0), DueAt: clock.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := m.SettlePaymentObligation(t.Context(), ob.ID)
	if err != nil || first.PaidAt == nil {
		t.Fatalf("first settle: %v, paid_at=%v", err, first.PaidAt)
	}
	second, err := m.SettlePaymentObligation(t.Context(), ob.ID)
	if err != nil {
		t.Fatalf("second settle must be a no-op, got %v", err)
	}
	if second.PaidAt == nil || !second.PaidAt.Equal(*first.PaidAt) {
		t.Fatalf("paid_at changed: %v -> %v", first.PaidAt, second.PaidAt)
	}
}
