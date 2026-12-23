package store

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/tendency"
)

// readUpDown returns the Up and Down sections of a migration.
func readUpDown(t *testing.T, name string) (up, down string) {
	t.Helper()
	raw, err := migrationsFS.ReadFile("migrations/" + name)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatalf("%s has no Down section", name)
	}
	return up, down
}

// 00149 (#610) gives the Vol. III Ch. 15 seeds a c, v and s that yield their
// stored pre-crisis rates, and the post-crisis rate the domain derives from them.
func TestMigration00149_Ch15CrisisRates(t *testing.T) {
	t.Parallel()
	up, down := readUpDown(t, "00149_v3_ch15_crisis_composition_values.sql")

	for _, tc := range []struct {
		id               string
		w, c, v, s       int64
		pre, retiredPost int64
	}{
		{"5eed000000000000001501", 30, 80, 20, 10, 1000, 1429},
		{"5eed000000000000001502", 20, 84, 16, 8, 800, 1000},
		{"5eed000000000000001503", 50, 88, 12, 6, 600, 1200},
	} {
		crisis, err := tendency.NewCrisis(tc.w, tc.c, tc.v, tc.s)
		if err != nil {
			t.Fatalf("%s: %v", tc.id, err)
		}
		if crisis.PreCrisisProfitRate != tc.pre {
			t.Errorf("%s: derived pre-crisis rate = %d, want the stored %d", tc.id, crisis.PreCrisisProfitRate, tc.pre)
		}
		want := fmt.Sprintf("SET constant_capital = %d, variable_capital = %d, surplus_value = %d, post_crisis_profit_rate = %d\n    WHERE id = '%s'",
			tc.c, tc.v, tc.s, crisis.PostCrisisProfitRate, tc.id)
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
		want = fmt.Sprintf("SET post_crisis_profit_rate = %d WHERE id = '%s'", tc.retiredPost, tc.id)
		if !strings.Contains(down, want) {
			t.Errorf("Down missing %q", want)
		}
	}

	// Older user rows are read as 8000c + 2000v with s = the stored rate, which
	// must give that rate back exactly.
	if !strings.Contains(up, "constant_capital = 8000, variable_capital = 2000, surplus_value = pre_crisis_profit_rate") {
		t.Error("Up must backfill user-created rows at 80c : 20v")
	}
	for _, pre := range []int64{0, 1, 777, 1000, 25000} {
		crisis, err := tendency.NewCrisis(30, 8000, 2000, pre)
		if err != nil {
			t.Fatalf("pre %d: %v", pre, err)
		}
		if crisis.PreCrisisProfitRate != pre {
			t.Errorf("backfilled pre-crisis rate = %d, want %d", crisis.PreCrisisProfitRate, pre)
		}
	}
}

// 00150 (#621) restates the seeded Vol. III Ch. 14 scenario with the rates the
// domain computes from the very rows 00028 stored.
func TestMigration00150_Ch14ModifiedRates(t *testing.T) {
	t.Parallel()
	seed, _ := readUpDown(t, "00028_v3_ch14_seed.sql")
	up, down := readUpDown(t, "00150_v3_ch14_retarded_rates.sql")

	m := regexp.MustCompile(`(?s)'5eed000000000000001407',\s*'([^']+)',\s*'(\[.*?\])',\s*'(\{.*?\})',\s*(\d+),\s*(\d+),\s*'(\[[\d,]+\])'`).FindStringSubmatch(seed)
	if m == nil {
		t.Fatal("scenario 1407 not found in 00028")
	}
	var forces []tendency.CounteractingForce
	if err := json.Unmarshal([]byte(m[2]), &forces); err != nil {
		t.Fatalf("forces: %v", err)
	}
	var trajectory tendency.CompositionTrajectory
	if err := json.Unmarshal([]byte(m[3]), &trajectory); err != nil {
		t.Fatalf("trajectory: %v", err)
	}
	s, err := tendency.BuildCounteractingScenario(m[1], trajectory, forces)
	if err != nil {
		t.Fatalf("the seeded scenario must keep the law: %v", err)
	}
	rates, err := json.Marshal(s.ModifiedRates)
	if err != nil {
		t.Fatal(err)
	}
	const set = "SET initial_profit_rate = %d, final_profit_rate = %d, modified_rates_json = '%s'\n    WHERE id = '5eed000000000000001407'"
	if want := fmt.Sprintf(set, s.InitialProfitRate, s.FinalProfitRate, rates); !strings.Contains(up, want) {
		t.Errorf("Up missing %q", want)
	}
	if want := fmt.Sprintf("SET initial_profit_rate = %s, final_profit_rate = %s, modified_rates_json = '%s'\n    WHERE id = '5eed000000000000001407'", m[4], m[5], m[6]); !strings.Contains(down, want) {
		t.Errorf("Down missing %q", want)
	}
}
