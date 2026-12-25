package store

import (
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
)

func readMigration(t *testing.T, name string) (up, down string) {
	t.Helper()
	raw, err := migrationsFS.ReadFile("migrations/" + name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatalf("%s has no Down section", name)
	}
	return up, down
}

// 00131 (#579, R-8a5d85) relabels the 1857 crisis row as 1847, the year whose
// month-by-month bank rate Ch. 26 gives ("November 7-10%"), keeping the 1000 bp
// upper bound; the rates the chapter does not give are labelled illustrative.
func TestMigration00131_Ch26CrisisIs1847(t *testing.T) {
	t.Parallel()
	up, down := readMigration(t, "00131_v3_ch26_seed_fidelity.sql")
	for _, want := range []string{
		"name = 'Crisis Peak 1847 (Bank rate November 7-10%)'",
		"period = '1847 crisis'",
		"AND name = 'Crisis Peak 1857'",
		"period = 'post-1847 crisis (rate illustrative)'",
		"period = '1850s revival (rate illustrative)'",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up must contain %q", want)
		}
	}
	if strings.Contains(up, "interest_rate_bp") {
		t.Error("Up must leave the 1000 bp rate (the top of Marx's 7-10%) untouched")
	}
	if !strings.Contains(down, "name = 'Crisis Peak 1857'") {
		t.Error("Down must restore the 00052 name")
	}
}

// 00131 (#579, R-c17046) backfills growth rates so the derived gap equals the
// gap each row stored in 00052 (500, 100, -800); the sign pattern is the
// chapter's point: opposite in inactivity and crisis, coinciding in revival.
func TestMigration00131_GrowthBackfillDerivesTheStoredGap(t *testing.T) {
	t.Parallel()
	up, _ := readMigration(t, "00131_v3_ch26_seed_fidelity.sql")
	rows := []struct {
		id              string
		money, real     int64
		storedGap       int64
		wantDivergent   bool
		moneyLit, realL string
	}{
		{"5eed000000000000002600", 300, -200, 500, true, "money_growth_bp = 300", "real_growth_bp = -200"},
		{"5eed000000000000002601", 400, 300, 100, false, "money_growth_bp = 400", "real_growth_bp = 300"},
		{"5eed000000000000002602", -500, 300, -800, true, "money_growth_bp = -500", "real_growth_bp = 300"},
	}
	for _, r := range rows {
		g := credit.NewAccumulationGap(r.money, r.real, "")
		if g.GapBP != r.storedGap {
			t.Errorf("%s: derived gap %d, stored gap_bp %d", r.id, g.GapBP, r.storedGap)
		}
		if g.Divergent() != r.wantDivergent {
			t.Errorf("%s: divergent=%v, want %v", r.id, g.Divergent(), r.wantDivergent)
		}
		if !strings.Contains(up, r.id) || !strings.Contains(up, r.moneyLit) || !strings.Contains(up, r.realL) {
			t.Errorf("%s: Up must set %s and %s", r.id, r.moneyLit, r.realL)
		}
	}
}

// 00132 (#579, R-776baa) drops the invented attributions from the Ch. 28 seeds:
// the coin/capital split and the Scottish "£100 = £420" are not in the chapter.
func TestMigration00132_Ch28SeedsAreIllustrative(t *testing.T) {
	t.Parallel()
	up, down := readMigration(t, "00132_v3_ch28_seed_fidelity.sql")
	for _, want := range []string{
		"AND name = 'Bank of England 1844'",
		"ILLUSTRATIVE magnitudes, not Ch. 28",
		"1847 evidence",
		"not Marx''s",
		"Marx rejects the split itself",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up must contain %q", want)
		}
	}
	if strings.Contains(up, "reserve_amount") {
		t.Error("Up must leave the £8m reserve (800000000) untouched: it is the 1847 evidence figure")
	}
	if !strings.Contains(down, "£100 Scottish ≈ £420 English") || !strings.Contains(down, "name = 'Bank of England 1844'") {
		t.Error("Down must restore the 00056 name and description")
	}
}

// 00168 (#601, R-8bdd76): real capital is depreciated, not expanding, at the
// 1847 crisis peak.
func TestMigration00168_Ch26CrisisRealCapitalContracts(t *testing.T) {
	t.Parallel()
	up, down := readMigration(t, "00168_v3_ch26_seed_crisis_real_capital.sql")
	g := credit.NewAccumulationGap(-500, -300, "")
	if g.RealCapitalExpanding() || g.GapBP != -200 {
		t.Errorf("gap = %+v, want contracting real capital and gap -200", g)
	}
	for _, want := range []string{"real_growth_bp = -300", "gap_bp = -200", "5eed000000000000002602", "real_growth_bp = 300"} {
		if !strings.Contains(up, want) {
			t.Errorf("Up must contain %q", want)
		}
	}
	if !strings.Contains(down, "gap_bp = -800") {
		t.Error("Down must restore the 00131 values")
	}
}
