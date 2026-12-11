package store

import (
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
)

// 00117 (#559, R-3c4789) replaces the Ch. 16 seed's invented 400c+100v+100s
// handoff, stored ten times too large, with Ch. 17's £100 of merchant's
// capital. The stored advance must be the one whose average profit (18%) is the
// merchant's margin in the 1,062 → 1,080 circuit.
func TestMigration00117_Ch16HandoffFromText(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00117_v3_ch16_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}

	const merchantCapital = 10000 // £100 at 100 decimal pence per £
	form, err := merchant.NewCommodityCapitalForm(72000, 18000, 18000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	mc, err := merchant.NewMerchantCircuit(form, 106200, 108000)
	if err != nil {
		t.Fatalf("NewMerchantCircuit: %v", err)
	}
	if got := int64(mc.Profit()) * 10000 / merchantCapital; got != 1800 {
		t.Fatalf("merchant's profit on £100 = %d bp, want 1800 (18%%)", got)
	}

	if !strings.Contains(up, "SET money_advanced = 10000") ||
		!strings.Contains(up, "WHERE id = '5eed000000000000001602'\n      AND money_advanced = 600000") {
		t.Error("Up must set row 1602 to 10000, guarded on the 00032 value 600000")
	}
	if !strings.Contains(up, "buys 720c+180v+180s at 1,062, sells at its value 1,080'") {
		t.Error("Up must describe the row with Ch. 17's figures")
	}
	if !strings.Contains(down, "SET money_advanced = 600000") ||
		!strings.Contains(down, "WHERE id = '5eed000000000000001602'\n      AND money_advanced = 10000") {
		t.Error("Down must restore row 1602, guarded on the 00117 value")
	}
}
