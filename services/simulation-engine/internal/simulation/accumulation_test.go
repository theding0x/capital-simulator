package simulation_test

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// SplitSurplus — § spinner example §1: £10,000 capital, 4/5 constant + 1/5 variable,
// surplus-value 100%; accumulate all: reinvest £1,600 in cotton/machinery, £400 in wages.
func TestSplitSurplus_SpinnerFullAccumulation(t *testing.T) {
	t.Parallel()
	got := simulation.SplitSurplus(2000, 1.0, 0.8)
	if got.Constant != 1600 {
		t.Errorf("constant = %d, want 1600", got.Constant)
	}
	if got.Variable != 400 {
		t.Errorf("variable = %d, want 400", got.Variable)
	}
}

// Under full accumulation Revenue must be zero — entire surplus converted to capital.
func TestSplitSurplus_FullAccumulationRevenue(t *testing.T) {
	t.Parallel()
	additional := simulation.SplitSurplus(2000, 1.0, 0.8)
	revenue := simulation.Pence(2000) - additional.Constant - additional.Variable
	if revenue != 0 {
		t.Errorf("revenue = %d, want 0 under full accumulation", revenue)
	}
}

// Illustrative partial accumulation: half consumed (AccumulationRate=0.5).
// Marx gives no 50% split; his own numbers are in the 80/20 test below.
func TestSplitSurplus_PartialAccumulation(t *testing.T) {
	t.Parallel()
	got := simulation.SplitSurplus(2000, 0.5, 0.8)
	if got.Constant != 800 {
		t.Errorf("constant = %d, want 800", got.Constant)
	}
	if got.Variable != 200 {
		t.Errorf("variable = %d, want 200", got.Variable)
	}
	revenue := simulation.Pence(2000) - got.Constant - got.Variable
	if revenue != 1000 {
		t.Errorf("revenue = %d, want 1000", revenue)
	}
}

// Ch. 24 §4: "Suppose that 80 per cent. were capitalised and 20 per cent.
// eaten up, the accumulated capital will be £2,400 or £1,200, according as the
// total surplus-value has amounted to £3,000 or £1,500." The 4:1 composition is
// §1's spinner; §4 does not divide the accumulated sum.
func TestSplitSurplus_MarxEightyPercent(t *testing.T) {
	t.Parallel()
	for surplus, want := range map[simulation.Pence]simulation.Pence{3000: 2400, 1500: 1200} {
		got := simulation.SplitSurplus(surplus, 0.8, 0.8)
		if accumulated := got.Constant + got.Variable; accumulated != want {
			t.Errorf("surplus %d: accumulated = %d, want %d", surplus, accumulated, want)
		}
		if revenue := surplus - got.Constant - got.Variable; revenue != surplus-want {
			t.Errorf("surplus %d: revenue = %d, want %d", surplus, revenue, surplus-want)
		}
	}
}

// Invariant: Constant == int64(float64(surplus) * rate * ratio).
func TestSplitSurplus_ConstantInvariant(t *testing.T) {
	t.Parallel()
	surplus := simulation.Pence(2000)
	rate := 1.0
	ratio := 0.8
	got := simulation.SplitSurplus(surplus, rate, ratio)
	want := simulation.Pence(int64(float64(surplus) * rate * ratio))
	if got.Constant != want {
		t.Errorf("constant = %d, want %d", got.Constant, want)
	}
}

// Invariant: Variable is the exact complement of Constant within the accumulated amount.
// Using math.Round on the accumulated total avoids float64 truncation (e.g. 2000*0.2=399.999...).
func TestSplitSurplus_VariableInvariant(t *testing.T) {
	t.Parallel()
	surplus := simulation.Pence(2000)
	rate := 0.5
	ratio := 0.8
	got := simulation.SplitSurplus(surplus, rate, ratio)
	accumulated := int64(math.Round(float64(surplus) * rate))
	wantConstant := int64(math.Round(float64(accumulated) * ratio))
	want := simulation.Pence(accumulated - wantConstant)
	if got.Variable != want {
		t.Errorf("variable = %d, want %d", got.Variable, want)
	}
}

// Zero accumulation rate: all surplus is revenue, no new capital formed.
func TestSplitSurplus_ZeroAccumulationRate(t *testing.T) {
	t.Parallel()
	got := simulation.SplitSurplus(2000, 0.0, 0.8)
	if got.Constant != 0 {
		t.Errorf("constant = %d, want 0", got.Constant)
	}
	if got.Variable != 0 {
		t.Errorf("variable = %d, want 0", got.Variable)
	}
}

// § compound §1: second cycle on new capital {1600c+400v} generates £400 surplus;
// SplitSurplus(400, 1.0, 0.8) == AdditionalCapital{320, 80}.
func TestSplitSurplus_CompoundSecondCycle(t *testing.T) {
	t.Parallel()
	got := simulation.SplitSurplus(400, 1.0, 0.8)
	if got.Constant != 320 {
		t.Errorf("constant = %d, want 320", got.Constant)
	}
	if got.Variable != 80 {
		t.Errorf("variable = %d, want 80", got.Variable)
	}
}

// § Abraham begat Isaac §1: "The original capital of £10,000 brings in a
// surplus-value of £2,000 ... The new capital of £2,000 brings in a
// surplus-value of £400 ... a further surplus-value of £80." Each layer is the
// genealogy; "by the side of the newly-formed capital, the original capital
// continues to reproduce itself", so the total capital and its surplus grow.
func TestRunExtendedReproduction_AbrahamBegatsIsaac(t *testing.T) {
	t.Parallel()
	initial := simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000}
	cycles := simulation.RunExtendedReproduction(initial, 1.0, 1.0, 0.8, 3)

	if len(cycles) != 3 {
		t.Fatalf("len = %d, want 3", len(cycles))
	}

	want := []struct{ layerCapital, layerSurplus, total, surplus simulation.Pence }{
		{10000, 2000, 10000, 2000},
		{2000, 400, 12000, 2400},
		{400, 80, 14400, 2880},
	}
	for i, c := range cycles {
		if c.Period != int64(i+1) {
			t.Errorf("period[%d] = %d, want %d", i, c.Period, i+1)
		}
		layer := c.LayerCapital.ConstantCapital + c.LayerCapital.VariableCapital
		total := c.CapitalStock.ConstantCapital + c.CapitalStock.VariableCapital
		if layer != want[i].layerCapital || c.LayerSurplus != want[i].layerSurplus {
			t.Errorf("layer %d: capital %d surplus %d, want %d and %d", i+1, layer, c.LayerSurplus, want[i].layerCapital, want[i].layerSurplus)
		}
		if total != want[i].total || c.SurplusProduced != want[i].surplus {
			t.Errorf("period %d: capital %d surplus %d, want %d and %d", i+1, total, c.SurplusProduced, want[i].total, want[i].surplus)
		}
	}
}

// A run that compounds past the representable bound ends early rather than
// overflowing.
func TestRunExtendedReproduction_StopsBeforeOverflow(t *testing.T) {
	t.Parallel()
	initial := simulation.CapitalStock{ConstantCapital: 0, VariableCapital: simulation.MaxCapitalStock}
	cycles := simulation.RunExtendedReproduction(initial, simulation.MaxSurplusRate, 1.0, 0, 200)
	if len(cycles) != 1 {
		t.Fatalf("len = %d, want 1", len(cycles))
	}
	if cycles[0].SurplusProduced <= 0 {
		t.Errorf("surplus = %d, want positive", cycles[0].SurplusProduced)
	}
}

// § reinvestment §1: period 1 additional capital must match SplitSurplus(2000, 1.0, 0.8).
func TestRunExtendedReproduction_PeriodOneAdditional(t *testing.T) {
	t.Parallel()
	initial := simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000}
	cycles := simulation.RunExtendedReproduction(initial, 1.0, 1.0, 0.8, 1)

	c := cycles[0]
	if c.NewConstant != 1600 {
		t.Errorf("new_constant = %d, want 1600", c.NewConstant)
	}
	if c.NewVariable != 400 {
		t.Errorf("new_variable = %d, want 400", c.NewVariable)
	}
	if c.Revenue != 0 {
		t.Errorf("revenue = %d, want 0 (full accumulation)", c.Revenue)
	}
}

// § spinner §1: 2000v at 100% surplus rate → 2000 pence surplus.
func TestProduceSurplus_SpinnerFullRate(t *testing.T) {
	t.Parallel()
	got := simulation.ProduceSurplus(2000, 1.0)
	if got != 2000 {
		t.Errorf("ProduceSurplus(2000, 1.0) = %d, want 2000", got)
	}
}

// § spinner §3: 2000v at 50% surplus rate → 1000 pence.
func TestProduceSurplus_SpinnerHalfRate(t *testing.T) {
	t.Parallel()
	got := simulation.ProduceSurplus(2000, 0.5)
	if got != 1000 {
		t.Errorf("ProduceSurplus(2000, 0.5) = %d, want 1000", got)
	}
}

// Zero rate produces zero surplus (simple reproduction with no exploitation).
func TestProduceSurplus_ZeroRate(t *testing.T) {
	t.Parallel()
	got := simulation.ProduceSurplus(2000, 0.0)
	if got != 0 {
		t.Errorf("ProduceSurplus(2000, 0.0) = %d, want 0", got)
	}
}

// Zero periods returns an empty slice, never nil.
func TestRunExtendedReproduction_ZeroPeriods(t *testing.T) {
	t.Parallel()
	initial := simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000}
	cycles := simulation.RunExtendedReproduction(initial, 1.0, 1.0, 0.8, 0)
	if cycles == nil {
		t.Error("want empty slice, got nil")
	}
	if len(cycles) != 0 {
		t.Errorf("len = %d, want 0", len(cycles))
	}
}

// Ch. 24 (L-W3): capital grows by the accumulated part, so each period's
// capital is the one before plus what was accumulated.
func TestRunExtendedReproduction_CumulativeCapitalGrows(t *testing.T) {
	t.Parallel()
	initial := simulation.CapitalStock{ConstantCapital: 8000, VariableCapital: 2000}
	cycles := simulation.RunExtendedReproduction(initial, 1.0, 0.5, 0.8, 4)
	if len(cycles) != 4 {
		t.Fatalf("len = %d, want 4", len(cycles))
	}
	for i := 1; i < len(cycles); i++ {
		prev, cur := cycles[i-1], cycles[i]
		if cur.CapitalStock.ConstantCapital != prev.CapitalStock.ConstantCapital+prev.NewConstant ||
			cur.CapitalStock.VariableCapital != prev.CapitalStock.VariableCapital+prev.NewVariable ||
			prev.NewConstant+prev.NewVariable <= 0 {
			t.Errorf("period %d: stock %+v does not follow %+v", cur.Period, cur.CapitalStock, prev.CapitalStock)
		}
	}
}
