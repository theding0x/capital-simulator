package simulation_test

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// §2: ComputeOrganicComposition(ValueComposition{8000,2000}).Ratio == 0.8
func TestComputeOrganicComposition_InitialComposition(t *testing.T) {
	t.Parallel()
	vc := simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000}
	got := simulation.ComputeOrganicComposition(vc)
	if got.Ratio != 0.8 {
		t.Errorf("ratio = %v, want 0.8", got.Ratio)
	}
}

// §2 rising OC: ComputeOrganicComposition(ValueComposition{9000,1000}).Ratio == 0.9 > 0.8
func TestComputeOrganicComposition_RisingComposition(t *testing.T) {
	t.Parallel()
	low := simulation.ComputeOrganicComposition(simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000})
	high := simulation.ComputeOrganicComposition(simulation.CapitalStock{ConstantCapital: 9000, VariableCapital: 1000})
	if high.Ratio != 0.9 {
		t.Errorf("ratio = %v, want 0.9", high.Ratio)
	}
	if high.Ratio <= low.Ratio {
		t.Errorf("rising OC invariant violated: high %v <= low %v", high.Ratio, low.Ratio)
	}
}

// Zero total capital returns Ratio=0, no division by zero.
func TestComputeOrganicComposition_ZeroTotal(t *testing.T) {
	t.Parallel()
	got := simulation.ComputeOrganicComposition(simulation.CapitalStock{})
	if got.Ratio != 0 {
		t.Errorf("ratio = %v, want 0", got.Ratio)
	}
}

// §1 unchanged composition: doubling total capital doubles labour demand.
func TestComputeLabourDemand_DoublingCapitalDoublesWorkers(t *testing.T) {
	t.Parallel()
	vc := simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000}
	oc := simulation.ComputeOrganicComposition(vc)
	wagePence := int64(200)

	demandBefore := simulation.ComputeLabourDemand(10000, oc, wagePence)
	demandAfter := simulation.ComputeLabourDemand(20000, oc, wagePence)

	if demandAfter.Workers != 2*demandBefore.Workers {
		t.Errorf("doubling capital: workers = %d, want %d", demandAfter.Workers, 2*demandBefore.Workers)
	}
}

// §2: with the same total capital, higher OC means fewer workers demanded.
func TestComputeLabourDemand_RisingOCReducesDemand(t *testing.T) {
	t.Parallel()
	total := simulation.Pence(10000)
	wagePence := int64(200)

	lowOC := simulation.ComputeOrganicComposition(simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000})
	highOC := simulation.ComputeOrganicComposition(simulation.CapitalStock{ConstantCapital: 9000, VariableCapital: 1000})

	demandLow := simulation.ComputeLabourDemand(total, lowOC, wagePence)
	demandHigh := simulation.ComputeLabourDemand(total, highOC, wagePence)

	if demandHigh.Workers >= demandLow.Workers {
		t.Errorf("rising OC should reduce demand: high=%d low=%d", demandHigh.Workers, demandLow.Workers)
	}
}

// Zero wage or zero capital returns zero workers demanded.
func TestComputeLabourDemand_ZeroInputsReturnZero(t *testing.T) {
	t.Parallel()
	oc := simulation.OrganicComposition{Ratio: 0.8}
	if simulation.ComputeLabourDemand(0, oc, 200).Workers != 0 {
		t.Error("zero capital should return zero workers")
	}
	if simulation.ComputeLabourDemand(10000, oc, 0).Workers != 0 {
		t.Error("zero wage should return zero workers")
	}
}

// §3: reserve army grows as capital accumulates with rising OC.
func TestComputeReserveArmy_GrowsWithRisingOC(t *testing.T) {
	t.Parallel()
	supply := int64(50)
	wagePence := int64(200)

	oc1 := simulation.ComputeOrganicComposition(simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000})
	demand1 := simulation.ComputeLabourDemand(10000, oc1, wagePence)
	army1 := simulation.ComputeReserveArmy(supply, demand1)

	oc2 := simulation.ComputeOrganicComposition(simulation.CapitalStock{ConstantCapital: 9000, VariableCapital: 1000})
	demand2 := simulation.ComputeLabourDemand(12000, oc2, wagePence)
	army2 := simulation.ComputeReserveArmy(supply, demand2)

	if army2.Size <= army1.Size {
		t.Errorf("reserve army should grow with rising OC: period1=%d period2=%d", army1.Size, army2.Size)
	}
}

// Demand exceeding supply clamps reserve army to zero.
func TestComputeReserveArmy_ZeroFloor(t *testing.T) {
	t.Parallel()
	supply := int64(5)
	demand := simulation.LabourDemand{Workers: 100}
	army := simulation.ComputeReserveArmy(supply, demand)
	if army.Size != 0 {
		t.Errorf("size = %d, want 0 when demand exceeds supply", army.Size)
	}
}

// Invariant: RelativeProportion == Size / demand.Workers.
func TestComputeReserveArmy_RelativeProportion(t *testing.T) {
	t.Parallel()
	supply := int64(50)
	demand := simulation.LabourDemand{Workers: 40}
	army := simulation.ComputeReserveArmy(supply, demand)
	if army.Size != 10 {
		t.Errorf("size = %d, want 10", army.Size)
	}
	want := float64(10) / float64(40)
	if army.RelativeProportion != want {
		t.Errorf("proportion = %v, want %v", army.RelativeProportion, want)
	}
}

// §1 fixture: unchanged composition — OC stays flat across all periods.
func TestRunGeneralLaw_UnchangedComposition(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.0,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            3,
	}
	snaps := simulation.RunGeneralLaw(s)
	if len(snaps) != 3 {
		t.Fatalf("len = %d, want 3", len(snaps))
	}
	firstOC := snaps[0].OrganicComposition
	for i, sn := range snaps {
		if sn.OrganicComposition != firstOC {
			t.Errorf("period %d: OC = %v, want %v (unchanged composition)", i+1, sn.OrganicComposition, firstOC)
		}
	}
}

// §2 fixture: rising composition — OC strictly increases each period.
func TestRunGeneralLaw_RisingComposition(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.05,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            5,
	}
	snaps := simulation.RunGeneralLaw(s)
	if len(snaps) != 5 {
		t.Fatalf("len = %d, want 5", len(snaps))
	}
	for i := 1; i < len(snaps); i++ {
		if snaps[i].OrganicComposition <= snaps[i-1].OrganicComposition {
			t.Errorf("period %d: OC %v should exceed period %d OC %v",
				i+1, snaps[i].OrganicComposition, i, snaps[i-1].OrganicComposition)
		}
	}
}

// §3: with rising OC, the worker-to-capital ratio falls — labour demand grows
// slower than total capital.
func TestRunGeneralLaw_LabourShareFalls(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.05,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            5,
	}
	snaps := simulation.RunGeneralLaw(s)
	first := snaps[0]
	last := snaps[len(snaps)-1]
	firstTotal := int64(first.ConstantCapital) + int64(first.VariableCapital)
	lastTotal := int64(last.ConstantCapital) + int64(last.VariableCapital)
	firstRatio := float64(first.Workers) / float64(firstTotal)
	lastRatio := float64(last.Workers) / float64(lastTotal)
	if lastRatio >= firstRatio {
		t.Errorf("labour share should fall as OC rises: first=%.6f last=%.6f", firstRatio, lastRatio)
	}
}

// §4 general law, seed 5eed000000000000002502 (§2 rising OC, 10 periods):
// "The greater the social wealth, the functioning capital ... the greater is
// the industrial reserve army." The proletariat grows with the functioning
// capital while demand grows only with v, so the reserve army swells every
// period, and over the run it grows in proportion to the active army too
// (period-to-period the proportion wobbles with whole-worker rounding).
func TestRunGeneralLaw_ReserveArmySwells(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.05,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            10,
	}
	snaps := simulation.RunGeneralLaw(s)
	for i := 1; i < len(snaps); i++ {
		prev, cur := snaps[i-1], snaps[i]
		if cur.ReserveArmySize <= prev.ReserveArmySize {
			t.Errorf("period %d: reserve army %d should exceed period %d's %d",
				cur.Period, cur.ReserveArmySize, prev.Period, prev.ReserveArmySize)
		}
		if cur.RelativeProportion < snaps[0].RelativeProportion {
			t.Errorf("period %d: relative proportion %v fell below period 1's %v",
				cur.Period, cur.RelativeProportion, snaps[0].RelativeProportion)
		}
		if cur.Workers <= prev.Workers {
			t.Errorf("period %d: active army %d should still grow absolutely (v never destroyed), prev %d",
				cur.Period, cur.Workers, prev.Workers)
		}
	}
	first, last := snaps[0], snaps[len(snaps)-1]
	if last.RelativeProportion <= first.RelativeProportion {
		t.Errorf("relative proportion should rise over the run: first=%v last=%v",
			first.RelativeProportion, last.RelativeProportion)
	}
	if first.ReserveArmySize != 40 || last.ReserveArmySize != 194 {
		t.Errorf("reserve army = %d → %d, want 40 → 194", first.ReserveArmySize, last.ReserveArmySize)
	}
	if snaps[0].WorkerSupply != 50 {
		t.Errorf("period 1 supply = %d, want the scenario's 50", snaps[0].WorkerSupply)
	}
}

// §1 "Accumulation of capital is, therefore, increase of the proletariat":
// with the composition unchanged, the proletariat and the demand for labour
// grow together with capital, so the reserve's proportion to the active army
// holds steady (to within whole-worker rounding) rather than swelling.
func TestRunGeneralLaw_UnchangedCompositionProportionSteady(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.0,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            5,
	}
	snaps := simulation.RunGeneralLaw(s)
	for _, sn := range snaps {
		total := int64(sn.ConstantCapital) + int64(sn.VariableCapital)
		if d := sn.WorkerSupply*10000 - 50*total; d > 5000 || d < -5000 {
			t.Errorf("period %d: supply %d should be round(50 × %d / 10000)",
				sn.Period, sn.WorkerSupply, total)
		}
		if math.Abs(sn.RelativeProportion-snaps[0].RelativeProportion) > 0.2 {
			t.Errorf("period %d: relative proportion %v, want steady near %v",
				sn.Period, sn.RelativeProportion, snaps[0].RelativeProportion)
		}
	}
}

// Invariant: ReserveArmySize == max(0, WorkerSupply - Workers) every period.
func TestRunGeneralLaw_ReservePartition(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.05,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            10,
	}
	for _, sn := range simulation.RunGeneralLaw(s) {
		want := sn.WorkerSupply - sn.Workers
		if want < 0 {
			want = 0
		}
		if sn.ReserveArmySize != want {
			t.Errorf("period %d: reserve %d, want supply %d - workers %d = %d",
				sn.Period, sn.ReserveArmySize, sn.WorkerSupply, sn.Workers, want)
		}
	}
}

// Zero periods returns an empty slice, never nil.
func TestRunGeneralLaw_ZeroPeriods(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.05,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            0,
	}
	snaps := simulation.RunGeneralLaw(s)
	if snaps == nil {
		t.Error("want empty slice, got nil")
	}
	if len(snaps) != 0 {
		t.Errorf("len = %d, want 0", len(snaps))
	}
}

// Invariant: OrganicComposition == c/(c+v) for each period snapshot.
func TestRunGeneralLaw_OCInvariant(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        0.5,
		AccumulationRate:   0.5,
		ProductivityGrowth: 0.02,
		WagePence:          200,
		WorkerSupply:       100,
		Periods:            4,
	}
	snaps := simulation.RunGeneralLaw(s)
	for i, sn := range snaps {
		total := float64(sn.ConstantCapital) + float64(sn.VariableCapital)
		want := float64(sn.ConstantCapital) / total
		if sn.OrganicComposition != want {
			t.Errorf("period %d: OC = %v, want %v", i+1, sn.OrganicComposition, want)
		}
	}
}

// Ch. 25: the relative surplus-population is partitioned into three strata —
// floating, latent, stagnant — whose sum is the whole reserve army. Pin Total().
func TestRelativeSurplusPopulation_Total(t *testing.T) {
	t.Parallel()
	r := simulation.RelativeSurplusPopulation{Floating: 1200, Latent: 800, Stagnant: 300}
	if got, want := r.Total(), int64(2300); got != want {
		t.Errorf("Total() = %d, want %d (floating+latent+stagnant)", got, want)
	}
	var empty simulation.RelativeSurplusPopulation
	if got := empty.Total(); got != 0 {
		t.Errorf("empty Total() = %d, want 0", got)
	}
}

// Ch.25 / issue #89: the additive OC bump + fictional 0.99 clamp is replaced by
// the stock-vs-flow mechanism, so the organic composition asymptotes toward full
// automation (1.0) by mechanism instead of freezing at 0.99. Over a long,
// high-productivity run the aggregate OC rises monotonically and climbs *past*
// the legacy 0.99 ceiling, yet never reaches 1.0 — and variable capital never
// collapses to zero, so labour is never fully displaced (the reserve army keeps
// its place in the circuit rather than the model halting at a fake ceiling).
func TestRunGeneralLaw_CompositionAsymptotesPastLegacyCeiling(t *testing.T) {
	t.Parallel()
	s := simulation.GeneralLawScenario{
		ConstantCapital:    8000,
		VariableCapital:    2000,
		SurplusRate:        1.0,
		AccumulationRate:   1.0,
		ProductivityGrowth: 0.5,
		WagePence:          200,
		WorkerSupply:       50,
		Periods:            400,
	}
	snaps := simulation.RunGeneralLaw(s)
	if len(snaps) != 400 {
		t.Fatalf("len = %d, want 400", len(snaps))
	}
	for i, sn := range snaps {
		if sn.OrganicComposition >= 1.0 {
			t.Errorf("period %d: OC = %v, must stay below full automation (1.0)", i+1, sn.OrganicComposition)
		}
		if sn.VariableCapital <= 0 {
			t.Errorf("period %d: variable capital = %d, labour must never be fully displaced", i+1, sn.VariableCapital)
		}
		if i > 0 && sn.OrganicComposition <= snaps[i-1].OrganicComposition {
			t.Errorf("period %d: OC %v should strictly exceed prior %v (monotonic rise by mechanism)",
				i+1, sn.OrganicComposition, snaps[i-1].OrganicComposition)
		}
	}
	final := snaps[len(snaps)-1].OrganicComposition
	if final <= 0.99 {
		t.Errorf("final OC = %v; with the clamp removed it must climb past the legacy 0.99 ceiling toward full automation", final)
	}
}
