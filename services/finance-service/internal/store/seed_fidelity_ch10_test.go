package store

import (
	"fmt"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// 00123 seeds Ch. 10's three determinations of market-value and an inflow and
// outflow equalisation (#559, R-2b7110 / R-e4aacb). The stored derived
// columns must be the ones the domain computes from the stored inputs.
func TestMigration00123_Ch10SeedsMatchDomain(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00123_v3_ch10_seed_three_cases.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}

	for _, tc := range []struct {
		id, name, row     string
		bulk, best, worst avgprofit.MarketLot
		wantCase          avgprofit.MarketValueCase
	}{
		{"5eed000000000000001001", "cotton", "", avgprofit.MarketLot{UnitValue: 100, Qty: 1000}, avgprofit.MarketLot{UnitValue: 80, Qty: 300}, avgprofit.MarketLot{UnitValue: 130, Qty: 200}, avgprofit.CaseAverageRegulates},
		{"5eed000000000000001004", "cotton (worse lot weighty)", "row", avgprofit.MarketLot{UnitValue: 100, Qty: 1000}, avgprofit.MarketLot{UnitValue: 80, Qty: 100}, avgprofit.MarketLot{UnitValue: 130, Qty: 600}, avgprofit.CaseWorseRegulates},
		{"5eed000000000000001005", "cotton (better lot dominant)", "row", avgprofit.MarketLot{UnitValue: 100, Qty: 1000}, avgprofit.MarketLot{UnitValue: 80, Qty: 1200}, avgprofit.MarketLot{UnitValue: 130, Qty: 100}, avgprofit.CaseBetterRegulates},
	} {
		mv, err := avgprofit.ComputeMarketValue(tc.name, tc.bulk, tc.best, tc.worst)
		if err != nil {
			t.Fatalf("%s: %v", tc.id, err)
		}
		if mv.Case != tc.wantCase {
			t.Errorf("%s: domain case %q, want %q", tc.id, mv.Case, tc.wantCase)
		}
		var want string
		if tc.row == "" {
			want = fmt.Sprintf("SET bulk_qty = %d, best_qty = %d, worst_qty = %d,\n        total_qty = %d, total_value = %d, value = %d, market_case = '%s'\n    WHERE id = '%s'",
				tc.bulk.Qty, tc.best.Qty, tc.worst.Qty, mv.TotalQty, mv.TotalValue, mv.Value, mv.Case, tc.id)
		} else {
			want = fmt.Sprintf("('%s', '%s', %d, %d, %d, %d, %d, %d, %d, %d, %d, '%s',",
				tc.id, tc.name, tc.bulk.UnitValue, tc.bulk.Qty, tc.best.UnitValue, tc.best.Qty,
				tc.worst.UnitValue, tc.worst.Qty, mv.TotalQty, mv.TotalValue, mv.Value, mv.Case)
		}
		if !strings.Contains(up, want) {
			t.Errorf("%s: Up missing %q", tc.id, want)
		}
	}

	iron, err := avgprofit.SimulateEqualisation(avgprofit.EqualisationInput{
		SphereName: "iron", InitialRate: 1500, TargetRate: 2200,
		SphereCapital: 100000, UnitCostPrice: 100, FlowShareBP: 5000,
	})
	if err != nil {
		t.Fatalf("iron: %v", err)
	}
	if !iron.Equalised || iron.FinalCapital != 94262 || iron.Direction != avgprofit.KindOutflow {
		t.Errorf("iron simulates to %+v, want equalised outflow to 94262", iron)
	}
	if want := fmt.Sprintf("('5eed000000000000001006', 'iron', 1500, 2200, 100000, 100, 5000, '%s', 1,", iron.Direction); !strings.Contains(up, want) {
		t.Errorf("Up missing %q", want)
	}

	// Down deletes only seeded ids.
	for _, id := range []string{"5eed000000000000001004", "5eed000000000000001005", "5eed000000000000001006"} {
		if !strings.Contains(down, "'"+id+"'") {
			t.Errorf("Down does not delete %s", id)
		}
	}
	for _, stmt := range strings.Split(down, ";") {
		if s := strings.TrimSpace(stmt); strings.HasPrefix(s, "DELETE") && !strings.Contains(s, "WHERE id IN") {
			t.Errorf("Down has an unguarded delete: %q", s)
		}
	}
}
