package store

import (
	"fmt"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// 00111 corrects the Vol. III Ch. 7 seed to Marx's text (issue #450). He states
// the proportional case of the Rodbertus refutation as "C, or nC, or C/n, e.g.,
// 1,000, or 2,000, or 500, and the rate of profit being 20%": profit 200, 400
// and 100. 00014 had an invented £3,000 / £600 growing 2.5x instead, and a
// composition comparison (row 0702) that appears nowhere in the chapter.
func TestMigration00111_Ch7SeedFidelity(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00111_v3_ch07_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}

	// Marx's base capital of 1,000 at 20%, doubled (nC = 2,000, profit 400) and
	// halved (C/n = 500, profit 100). The rates the migration stores are the ones
	// the domain derives, not independently typed numbers.
	const capital, profitMass = 1000, 200
	for _, tc := range []struct {
		id      string
		factor  int64
		wantC   int64
		wantPro int64
	}{
		{"5eed000000000000000704", 200, 2000, 400},
		{"5eed000000000000000706", 50, 500, 100},
	} {
		change := profit.CapitalMagnitudeChange{
			Kind:            profit.KindProportionalChange,
			OriginalCapital: capital,
			OriginalProfit:  profitMass,
			Factor:          tc.factor,
		}
		a := profit.ComputeMagnitudeChangeAnalysis(change)
		if a.OldRate != 2000 || a.NewRate != 2000 || !a.RateUnchanged {
			t.Fatalf("%s: domain gives old=%d new=%d unchanged=%v, want 2000/2000/true",
				tc.id, a.OldRate, a.NewRate, a.RateUnchanged)
		}
		if got := int64(change.OriginalCapital) * tc.factor / 100; got != tc.wantC {
			t.Errorf("%s: re-valued capital = %d, want Marx's %d", tc.id, got, tc.wantC)
		}
		if got := int64(change.OriginalProfit) * tc.factor / 100; got != tc.wantPro {
			t.Errorf("%s: re-valued profit = %d, want Marx's %d", tc.id, got, tc.wantPro)
		}
	}

	// Row 0704 keeps its derived columns and only has its inputs corrected; row 0706
	// is inserted with the rate columns the domain just produced.
	for _, want := range []string{
		"DELETE FROM composition_effects WHERE id = '5eed000000000000000702'",
		"UPDATE magnitude_changes SET original_capital = 1000, original_profit = 200, factor = 200 WHERE id = '5eed000000000000000704'",
		fmt.Sprintf("('5eed000000000000000706', 'proportional_change', 1000, 200, 50, %d, %d, 1,", 2000, 2000),
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
	}
	if strings.Contains(up, "3000") || strings.Contains(up, "4000") {
		t.Error("Up must not reintroduce the invented £3,000 / £4,000 magnitudes")
	}

	// Down restores 00014's rows exactly.
	for _, want := range []string{
		"DELETE FROM magnitude_changes WHERE id = '5eed000000000000000706'",
		"UPDATE magnitude_changes SET original_capital = 3000, original_profit = 600, factor = 250 WHERE id = '5eed000000000000000704'",
		"('5eed000000000000000702', 1000, 1000, 4000, 1000, 1000, 9000, 2000, 1000, 1000,",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("Down missing %q", want)
		}
	}
	if strings.Count(up, "UPDATE") != strings.Count(down, "UPDATE") {
		t.Errorf("Up has %d UPDATEs but Down has %d", strings.Count(up, "UPDATE"), strings.Count(down, "UPDATE"))
	}
}

// 00115 restores Marx's 8½ to the §Manchester seed (#526, R-889995). The
// stored magnitudes must be the ones the domain derives from n = 85 tenths,
// and Down must restore the floored n = 8 values 00107 wrote.
func TestMigration00115_ManchesterEightAndAHalf(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00115_v3_ch04_manchester_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, tc := range []struct {
		section, name string
		n             profit.TurnoverTenths
		guard         int64
	}{
		{up, "Up", 85, 80},
		{down, "Down", 80, 85},
	} {
		a := profit.ComputeTurnoverAnalysis(12500, 318, 15385, tc.n)
		want := fmt.Sprintf("SET turnovers_tenths = %d, annual_profit_rate_bp = %d, annual_surplus_value_rate_bp = %d, annual_wages = %d WHERE id = '5eed000000000000000404' AND turnovers_tenths = %d;",
			tc.n, a.AnnualProfitRate.BasisPoints, a.AnnualSurplusValueRate, a.AnnualWages, tc.guard)
		if !strings.Contains(strings.Join(strings.Fields(tc.section), " "), want) {
			t.Errorf("%s missing derived values:\n%s", tc.name, want)
		}
	}
}

// 00116 (#526, R-b8d68d) restarts the Ch. 6 §I seeds from the chapter's own
// capital, 2,000c + 400v + 600s (p' = 25%), and checks that each stored rate
// is what the domain computes from the stored inputs.
func TestMigration00116_Ch6MarxCapital(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00116_v3_ch06_seed_marx_capital.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, row := range []struct {
		id         string
		factor     int64
		newRateBP  int64
		guardFixed string
	}{
		{"5eed000000000000000601", 150, 2143, "fixed_capital = 320"},
		{"5eed000000000000000602", 50, 3000, "fixed_capital = 20"},
	} {
		e := profit.ConstantCapitalPriceEffect{FixedCapital: 1200, OriginalMaterialCapital: 800, PriceFactor: row.factor, VariableCapital: 400, SurplusValue: 600}
		if e.OldProfitRate() != 2500 || e.NewProfitRate() != row.newRateBP {
			t.Errorf("%s: domain gives %d → %d, seed says 2500 → %d", row.id, e.OldProfitRate(), e.NewProfitRate(), row.newRateBP)
		}
		set := fmt.Sprintf("price_factor = %d,\n        variable_capital = 400, surplus_value = 600, old_profit_rate_bp = 2500, new_profit_rate_bp = %d", row.factor, row.newRateBP)
		if !strings.Contains(up, set) || !strings.Contains(up, "WHERE id = '"+row.id+"'\n      AND "+row.guardFixed) {
			t.Errorf("%s: Up must set %q guarded on %q", row.id, set, row.guardFixed)
		}
		if !strings.Contains(down, "WHERE id = '"+row.id+"'") {
			t.Errorf("%s: Down must restore the row", row.id)
		}
	}
	// Down restores the state just before 00116: 00108 had already rounded
	// 0602's rate half-up to 3226.
	for _, want := range []string{
		"variable_capital = 100, surplus_value = 100, old_profit_rate_bp = 2000, new_profit_rate_bp = 1724",
		"variable_capital = 100, surplus_value = 100, old_profit_rate_bp = 2000, new_profit_rate_bp = 3226",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("Down must restore %q", want)
		}
	}
	if !strings.Contains(up, "DELETE FROM price_fluctuation_analyses\n    WHERE id = '5eed000000000000000603'") ||
		!strings.Contains(down, "'5eed000000000000000603', 'fall', 40, 360, 75") {
		t.Error("0603 must be deleted by id in Up and restored in Down")
	}
}
