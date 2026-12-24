package store

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// v2ch03SaleRow matches one sale row, either a VALUES tuple (00030) or a
// SELECT row of the guarded insert (00082), with or without column aliases.
var v2ch03SaleRow = regexp.MustCompile(`'(5eed[0-9a-f]+)'(?: AS \w+)?,\s*(\d+)(?: AS \w+)?,\s*(\d+)(?: AS \w+)?,\s*(\d+)(?: AS \w+)?,\s*(\d+)(?: AS \w+)?,\s*(\d+)(?: AS \w+)?,\s*'(1871[^']+)'`)

// TestSeed_V2Ch03_ClosedCircuitsWhollyRealised replays the seeded partial
// sales of both closed Spinning Mill 1871 circuits through the domain: each
// row's shares are what ComputeDecomposition gives, and every closed circuit
// has realised W(C′) before its close (L-CM1, issue #556). The 00030 rows are
// read with the 00081 correction to the third tranche applied.
func TestSeed_V2Ch03_ClosedCircuitsWhollyRealised(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		t.Helper()
		raw, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		up, _, ok := strings.Cut(string(raw), "-- +goose Down")
		if !ok {
			t.Fatalf("%s has no Down section", name)
		}
		return up
	}
	sql := read("00030_v2_ch03_seed.sql") + read("00082_v2_ch03_seed_extended_realisation.sql")

	circuits := map[string]*circulation.CommodityCircuit{}
	for _, id := range []string{"5eed000000000000030a", "5eed000000000000030b"} {
		circuits[id] = &circulation.CommodityCircuit{
			ID: circulation.CommodityCircuitID(id),
			Initial: circulation.OpeningCommodityCapital{
				ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 10000,
			},
		}
	}
	atoi := func(s string) int64 {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		return n
	}
	for _, m := range v2ch03SaleRow.FindAllStringSubmatch(sql, -1) {
		cc, ok := circuits[m[1]]
		if !ok {
			t.Fatalf("sale for unknown circuit %s", m[1])
		}
		qty := atoi(m[2])
		got := circulation.ValueComposition{
			ConstantShare: circulation.Pence(atoi(m[4])),
			VariableShare: circulation.Pence(atoi(m[5])),
			SurplusShare:  circulation.Pence(atoi(m[6])),
		}
		// 00081 corrects the 00030 third tranche of 030a to the cumulative allocation.
		if m[1] == "5eed000000000000030a" && qty == 1560 {
			got.ConstantShare, got.SurplusShare = 5804, 1216
		}
		want, err := cc.ComputeDecomposition(qty)
		if err != nil {
			t.Fatalf("%s: ComputeDecomposition(%d): %v", m[1], qty, err)
		}
		if got != want {
			t.Errorf("%s %d lbs: seeded %+v, domain gives %+v", m[1], qty, got, want)
		}
		cc.PartialSales = append(cc.PartialSales, circulation.SuccessivePartialSale{
			Quantity: qty, RealisedPence: circulation.Pence(atoi(m[3])), Decomposition: want,
		})
	}
	for id, cc := range circuits {
		r := cc.Realisation()
		if !r.WhollyRealised {
			t.Errorf("%s: closed in the seed but not wholly realised: %+v", id, r)
		}
		if r.RealisedMoneyPence != r.CommodityValuePence {
			t.Errorf("%s: realised money %d != W(C′) %d (seed sells at value)", id, r.RealisedMoneyPence, r.CommodityValuePence)
		}
	}
}
