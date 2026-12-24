package store

import (
	"strings"
	"testing"

	pkgturnover "github.com/theding0x/capital-simulator/pkg/turnover"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/turnover"
)

// Migration 00079 (#526, R-0ff316): the Ch. 7 seeded turnover numbers agree
// with the one shared, half-up derivation of n.
func TestMigration00079_TurnoverNumberHalfUp(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		minutes, bp int64
	}{{10_080, 521_429}, {777_600, 6_759}, {2_102_400, 2_500}} {
		if tn, err := turnover.ComputeTurnoverNumber("seed", pkgturnover.CalendarYear, tc.minutes); err != nil || tn.BasisPoints != tc.bp {
			t.Errorf("t=%d: ComputeTurnoverNumber = %d (%v), seeded %d", tc.minutes, tn.BasisPoints, err, tc.bp)
		}
		if got, _ := pkgturnover.NumberBP(pkgturnover.CalendarYear, tc.minutes); got != tc.bp {
			t.Errorf("t=%d: NumberBP = %d, seeded %d", tc.minutes, got, tc.bp)
		}
	}
	raw, err := migrationsFS.ReadFile("migrations/00079_v2_ch07_turnover_number_half_up.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("00079 has no Down")
	}
	guard := "WHERE id = '5eed000000000000070401'\n      AND turnover_time_minutes = 10080 AND basis_points = "
	if !strings.Contains(up, "SET basis_points = 521429") || !strings.Contains(up, guard+"521428;") {
		t.Error("00079 Up must set 521429, guarded on the 00036 value")
	}
	if !strings.Contains(down, "SET basis_points = 521428") || !strings.Contains(down, guard+"521429;") {
		t.Error("00079 Down must restore 521428, guarded on the new value")
	}
}

// The Ch. 16 seeds (00051, restated by 00074) carry n on Marx's 50-week
// year: each equals the shared derivation from its turnover period.
func TestCh16SeedsMatchMarxYear(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		periodMinutes int64
		nBP           int64
	}{
		{"A, 5 weeks", 50_400, 100_000},
		{"B, 50 weeks", 504_000, 10_000},
		{"spinning mill, 1 week", 10_080, 500_000},
		{"locomotive works, 12 weeks", 120_960, 41_667},
	} {
		got, err := pkgturnover.NumberBP(pkgturnover.MarxYear, tc.periodMinutes)
		if err != nil || got != tc.nBP {
			t.Errorf("%s: NumberBP = %d, %v; seeded %d", tc.name, got, err, tc.nBP)
		}
	}
}
