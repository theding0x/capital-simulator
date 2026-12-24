package store

import (
	"regexp"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// TestSeed_V2Ch03_MPSourcesTraceToCircuits replays the 00084 seed through the
// domain (#559, R-39f5a6): every seeded producer source names the seeded
// colliery, the colliery's surplus-product covers the additional means it
// furnishes, and the closed extended circuit's £78 of capitalised surplus is
// materially adequate. Down touches only seeded rows.
func TestSeed_V2Ch03_MPSourcesTraceToCircuits(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00084_v2_ch03_seed_colliery.sql")
	if err != nil {
		t.Fatalf("read seed: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("seed has no Down section")
	}

	const colliery = "5eed000000000000030c"
	if !strings.Contains(up, "SELECT '"+colliery+"', '', 10000, 5000, 7800, 1000") {
		t.Fatalf("colliery row (c 10000, v 5000, s 7800, 1000) not found in Up")
	}
	supplier := &circulation.CommodityCircuit{
		ID:      colliery,
		Initial: circulation.OpeningCommodityCapital{ConstantPence: 10000, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 1000},
		Mode:    circulation.ReproductionSimple,
	}
	if err := supplier.Validate(); err != nil {
		t.Fatalf("colliery is not a valid C′: %v", err)
	}

	mill := func(id circulation.CommodityCircuitID, mode circulation.ReproductionMode) circulation.CommodityCircuit {
		cc := circulation.CommodityCircuit{
			ID:      id,
			Initial: circulation.OpeningCommodityCapital{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 10000},
			Mode:    mode,
		}
		for _, q := range []int64{7440, 1000, 1560} {
			d, err := cc.ComputeDecomposition(q)
			if err != nil {
				t.Fatalf("%s: decompose %d: %v", id, q, err)
			}
			cc.PartialSales = append(cc.PartialSales, circulation.SuccessivePartialSale{Quantity: q, RealisedPence: d.Total(), Decomposition: d})
		}
		return cc
	}

	// 030a: the 00030 producer row now names the colliery and draws nothing.
	simple := mill("5eed000000000000030a", circulation.ReproductionSimple)
	if !regexp.MustCompile(`SET source_commodity_circuit_id = '` + colliery + `'\s+WHERE commodity_circuit_id = '5eed000000000000030a'`).MatchString(up) {
		t.Error("Up does not point 030a's producer source at the colliery")
	}
	if err := simple.CheckMPSource(circulation.MeansOfProductionSource{
		SourceKind: circulation.SourceProducerCircuit, SourceCommodityCircuitID: colliery,
	}, supplier); err != nil {
		t.Errorf("030a coal source: %v", err)
	}

	// 030b: £78 of additional means from the colliery covers the seeded C″.
	extended := mill("5eed000000000000030b", circulation.ReproductionExtended)
	if !strings.Contains(up, "SELECT '5eed000000000000030b', '"+colliery+"', 'producer_circuit', 7800") {
		t.Fatal("Up does not link 030b to the colliery with 7800 of additional means")
	}
	src := circulation.MeansOfProductionSource{
		SourceKind: circulation.SourceProducerCircuit, SourceCommodityCircuitID: colliery, AdditionalMeansPence: 7800,
	}
	if err := extended.CheckMPSource(src, supplier); err != nil {
		t.Errorf("030b coal source: %v", err)
	}
	extended.MPSources = []circulation.MeansOfProductionSource{src}
	cDoublePrime := circulation.CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960, CapitalisedPence: 7800, PoundsTotal: 11848}
	if _, err := extended.Close(cDoublePrime); err != nil {
		t.Errorf("seeded C″ of 030b does not close: %v", err)
	}
	// 00086 rewrites the seeded C″ to these constant-composition magnitudes
	// (#580, R-a7d79d); Down restores 00030's and touches only 030b.
	fix, err := migrationsFS.ReadFile("migrations/00086_v2_ch03_seed_cdoubleprime_composition.sql")
	if err != nil {
		t.Fatalf("read 00086: %v", err)
	}
	fixUp, fixDown, ok := strings.Cut(string(fix), "-- +goose Down")
	if !ok {
		t.Fatal("00086 has no Down section")
	}
	if !regexp.MustCompile(`terminal_constant = 44076,\s+terminal_variable = 5924,\s+terminal_surplus\s+= 9241,\s+terminal_pounds\s+= 11848\s+WHERE id = '5eed000000000000030b'`).MatchString(fixUp) {
		t.Error("00086 Up does not set 030b's C″ to c 44076, v 5924, s 9241, 11848 lbs")
	}
	if !strings.Contains(fixDown, "WHERE id = '5eed000000000000030b'") || strings.Count(fixDown, "UPDATE") != 1 {
		t.Error("00086 Down must restore only 030b")
	}

	// Down deletes only by seed ids.
	for _, stmt := range strings.Split(down, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if !strings.Contains(stmt, "5eed00000000000003") {
			t.Errorf("Down statement not bounded by a seed id: %q", stmt)
		}
	}
}
