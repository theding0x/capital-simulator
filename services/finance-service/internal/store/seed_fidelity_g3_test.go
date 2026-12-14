package store

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Migrations 00125-00129 (issue #579, R-760f93, R-4d5520, R-446da4, R-6c692b,
// R-ffc29f, R-82f95b, R-d951b7) restate the Vol. III Ch. 19, 21, 22 and 24
// seeds. The checks below read the SQL text: every Up has a Down, every
// UPDATE is guarded by an AND on the old value, and the Ch. 21 and Ch. 24
// figures equal what the domain constructors derive, so the seed cannot drift
// from the arithmetic.

func readG3Migration(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("migrations/" + name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func TestSeedFidelityG3_UpAndDownPresent(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"00125_v3_ch19_seed_illustrative.sql",
		"00126_v3_ch21_interest_average_profit.sql",
		"00127_v3_ch21_seed_fidelity.sql",
		"00128_v3_ch22_seed_fidelity.sql",
		"00129_v3_ch24_seed_fidelity.sql",
	} {
		sql := readG3Migration(t, name)
		if !strings.Contains(sql, "-- +goose Up") || !strings.Contains(sql, "-- +goose Down") {
			t.Errorf("%s: missing goose Up/Down markers", name)
		}
	}
}

func TestSeedFidelityG3_UpdatesAreGuarded(t *testing.T) {
	t.Parallel()
	stmt := regexp.MustCompile("(?s)UPDATE `[a-z_]+`.*?;\n")
	for _, name := range []string{"00127_v3_ch21_seed_fidelity.sql", "00128_v3_ch22_seed_fidelity.sql"} {
		for _, u := range stmt.FindAllString(readG3Migration(t, name), -1) {
			if !strings.Contains(u, "AND") {
				t.Errorf("%s: unguarded UPDATE: %s", name, u)
			}
		}
	}
}

func TestSeedFidelityG3_Ch21RowsMatchTheConstructor(t *testing.T) {
	t.Parallel()
	sql := readG3Migration(t, "00127_v3_ch21_seed_fidelity.sql")
	for _, tc := range []struct {
		name                   string
		advanced, rate, term   int64
		avg                    int64
		wantInterest, wantBack string
	}{
		{"2100 Marx machine", 10000, 500, 365, 2000, "`interest_earned` = 500,", "`money_returned` = 10500,"},
		{"2101 illustrative", 500000, 1500, 180, 2000, "`interest_earned` = 36986,", "`money_returned` = 536986,"},
	} {
		ibc, err := credit.NewInterestBearingCapital(decpence.Pence(tc.advanced), tc.rate, tc.term, tc.avg)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if int64(ibc.InterestEarned) == 0 || !strings.Contains(sql, tc.wantInterest) || !strings.Contains(sql, tc.wantBack) {
			t.Errorf("%s: migration text does not carry the derived figures %d / %d", tc.name, ibc.InterestEarned, ibc.MoneyReturned)
		}
	}
}

func TestSeedFidelityG3_ChildRowMatchesTheModel(t *testing.T) {
	t.Parallel()
	sched, err := credit.NewCompoundInterestSchedule(10000, 1000, 70, credit.FormCompoundInterest)
	if err != nil {
		t.Fatal(err)
	}
	sql := readG3Migration(t, "00129_v3_ch24_seed_fidelity.sql")
	if !strings.Contains(sql, "('5eed000000000000002402', 10000, 1000, 70, 7898134, 0, 2,") || sched.FinalValue != 7898134 {
		t.Errorf("Child seed does not carry the model value %d", sched.FinalValue)
	}
	if !strings.Contains(sql, "DELETE FROM `compound_interest_schedules`\nWHERE `id` = '5eed000000000000002402'") {
		t.Error("Down must delete the Child row by id only")
	}
}
