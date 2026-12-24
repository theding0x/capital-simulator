package store

import (
	"fmt"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
)

// 00119 (#559, R-3c4789) replaces the Ch. 16 seed's invented 400c+100v+100s
// handoff, stored ten times too large, with Ch. 17's £100 of merchant's
// capital. The stored advance must be the one whose average profit (18%) is the
// merchant's margin in the 1,062 → 1,080 circuit.
func TestMigration00119_Ch16HandoffFromText(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00119_v3_ch16_seed_fidelity.sql")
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
		t.Error("Down must restore row 1602, guarded on the 00119 value")
	}
}

// 00120 (#559, R-3d5999) restarts the Ch. 17 seeds from Marx's 900 of
// industrial capital, s = 180, with 100 and then 150 of merchant's capital.
// Each stored rate is the one the domain computes from the stored inputs.
func TestMigration00120_Ch17MarxFigures(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00120_v3_ch17_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, row := range []struct {
		id         string
		commercial merchant.Pence
		wantAdj    int64
		guard      string
	}{
		{"5eed000000000000001701", 10000, 1800, "surplus_value = 144000"},
		{"5eed000000000000001702", 15000, 1714, "surplus_value = 72000"},
	} {
		cp, err := merchant.NewCommercialProfit(90000, row.commercial, 18000)
		if err != nil {
			t.Fatalf("%s: %v", row.id, err)
		}
		if cp.UnadjustedRateBP != 2000 || cp.AdjustedRateBP != row.wantAdj {
			t.Fatalf("%s: domain gives %d → %d, want 2000 → %d", row.id, cp.UnadjustedRateBP, cp.AdjustedRateBP, row.wantAdj)
		}
		set := fmt.Sprintf("SET productive_capital = 90000, commercial_capital = %d, surplus_value = 18000,\n        unadjusted_rate_bp = 2000, adjusted_rate_bp = %d", row.commercial, row.wantAdj)
		if !strings.Contains(up, set) || !strings.Contains(up, "WHERE id = '"+row.id+"'\n      AND productive_capital = 720000 AND commercial_capital = 180000 AND "+row.guard) {
			t.Errorf("%s: Up must set %q guarded on the 00034 values", row.id, set)
		}
		if !strings.Contains(down, "WHERE id = '"+row.id+"'") {
			t.Errorf("%s: Down must restore the row", row.id)
		}
	}
	if !strings.Contains(up, "DELETE FROM commercial_profits\n    WHERE id = '5eed000000000000001703'") ||
		!strings.Contains(down, "'5eed000000000000001703', 800000, 100000, 160000, 2000, 1778") {
		t.Error("1703 must be deleted by id in Up and restored in Down")
	}
}

// 00121 (#559, R-0a27f6) puts the Ch. 18 seeds on Marx's £100 at 15%: sugar at
// £1 turned once and five times, and sugar at 1s. Each stored derived column
// is the one the domain computes from the stored inputs.
func TestMigration00121_Ch18MarxFigures(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00121_v3_ch18_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, row := range []struct {
		id                  string
		count, units        int64
		oldCount            int64
		wantExact           merchant.Fraction
		wantSalePerTurnover merchant.Pence
	}{
		{"5eed000000000000001801", 1, 100, 1, merchant.Fraction{Num: 15, Den: 1}, 11500},
		{"5eed000000000000001802", 5, 100, 5, merchant.Fraction{Num: 3, Den: 1}, 10300},
		{"5eed000000000000001803", 1, 2000, 3, merchant.Fraction{Num: 3, Den: 4}, 11500},
	} {
		mt, err := merchant.NewMerchantTurnover(10000, 1500, row.count, row.units)
		if err != nil {
			t.Fatalf("%s: %v", row.id, err)
		}
		if mt.MarkupPerUnitExact != row.wantExact || mt.SalePerTurnover() != row.wantSalePerTurnover {
			t.Fatalf("%s: domain gives %+v / %d, want %+v / %d", row.id, mt.MarkupPerUnitExact, mt.SalePerTurnover(), row.wantExact, row.wantSalePerTurnover)
		}
		set := fmt.Sprintf("SET money_advanced = 10000, general_rate_bp = 1500, turnover_count = %d, units_per_turnover = %d,\n        annual_merchant_profit = %d, markup_per_unit = %d",
			row.count, row.units, mt.AnnualMerchantProfit, mt.MarkupPerUnit)
		guard := fmt.Sprintf("WHERE id = '%s'\n      AND money_advanced = 100000 AND turnover_count = %d AND units_per_turnover = 300", row.id, row.oldCount)
		if !strings.Contains(up, set) || !strings.Contains(up, guard) {
			t.Errorf("%s: Up must set %q guarded on the 00036 values", row.id, set)
		}
		if !strings.Contains(down, "WHERE id = '"+row.id+"'") {
			t.Errorf("%s: Down must restore the row", row.id)
		}
	}
}
