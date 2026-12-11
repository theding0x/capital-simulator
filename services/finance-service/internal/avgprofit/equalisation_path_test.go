package avgprofit

import (
	"errors"
	"math"
	"testing"
)

// cottonInflow is the spec fixture (cotton 30% against a 22% general rate)
// given a sphere capital of 100,000 and a unit cost-price of 100: demand at
// the starting price is 100000 × 1.30 = 130000, so 1000 units sell at 130.
var cottonInflow = EqualisationInput{
	SphereName:    "cotton",
	InitialRate:   3000,
	TargetRate:    2200,
	SphereCapital: 100000,
	UnitCostPrice: 100,
	FlowShareBP:   5000,
}

func mustSimulate(t *testing.T, in EqualisationInput) Equalisation {
	t.Helper()
	eq, err := SimulateEqualisation(in)
	if err != nil {
		t.Fatalf("SimulateEqualisation(%+v): %v", in, err)
	}
	return eq
}

func absRate(r SphereProfitRate) SphereProfitRate {
	if r < 0 {
		return -r
	}
	return r
}

// TestSimulateEqualisation_CottonInflow: "capital flows in → supply increases
// → market price falls → p′ returns to average" (spec §equalisation); "capital
// withdraws from a sphere with a low rate of profit and invades others, which
// yield a higher profit. Through this incessant outflow and influx … it
// creates such a ratio of supply to demand that the average profit in the
// various spheres of production becomes the same".
func TestSimulateEqualisation_CottonInflow(t *testing.T) {
	t.Parallel()
	eq := mustSimulate(t, cottonInflow)

	if eq.Direction != KindInflow {
		t.Errorf("Direction = %q, want inflow", eq.Direction)
	}
	if !eq.IsConverging || !eq.Equalised {
		t.Errorf("IsConverging/Equalised = %v/%v, want true/true", eq.IsConverging, eq.Equalised)
	}
	if eq.SocialDemand != 130000 {
		t.Errorf("SocialDemand = %d, want 130000", eq.SocialDemand)
	}
	first := eq.Path[0]
	if first.SphereCapital != 100000 || first.Supply != 1000 || first.MarketPrice != 130 || first.Rate != 3000 {
		t.Errorf("first step = %+v, want capital 100000, supply 1000, price 130, rate 3000", first)
	}
	last := eq.Path[len(eq.Path)-1]
	// Equilibrium capital: 130000 / 1.22 = 106557.4 → 106557; rate 2200 bp,
	// price 122, supply 1066.
	if last.SphereCapital != 106557 || last.Rate != 2200 || last.MarketPrice != 122 || last.Supply != 1066 {
		t.Errorf("last step = %+v, want capital 106557, rate 2200, price 122, supply 1066", last)
	}
	if eq.FinalCapital != last.SphereCapital || eq.FinalRate != last.Rate {
		t.Errorf("FinalCapital/FinalRate = %d/%d, want last step %d/%d", eq.FinalCapital, eq.FinalRate, last.SphereCapital, last.Rate)
	}
	if last.CapitalMoved != 0 {
		t.Errorf("last step moved %d, want 0 once equalised", last.CapitalMoved)
	}

	// Each step: capital flows in, supply does not fall, price does not rise,
	// and the rate never moves away from the general rate.
	for i := 1; i < len(eq.Path); i++ {
		prev, cur := eq.Path[i-1], eq.Path[i]
		if prev.CapitalMoved <= 0 {
			t.Errorf("step %d moved %d, want an inflow", i-1, prev.CapitalMoved)
		}
		if cur.SphereCapital != prev.SphereCapital+TotalCapital(prev.CapitalMoved) {
			t.Errorf("step %d capital %d != %d + %d", i, cur.SphereCapital, prev.SphereCapital, prev.CapitalMoved)
		}
		if cur.Supply < prev.Supply || cur.MarketPrice > prev.MarketPrice || cur.Rate > prev.Rate {
			t.Errorf("step %d: supply %d→%d, price %d→%d, rate %d→%d: want supply up, price and rate down",
				i, prev.Supply, cur.Supply, prev.MarketPrice, cur.MarketPrice, prev.Rate, cur.Rate)
		}
		if absRate(cur.Rate-eq.TargetRate) > absRate(prev.Rate-eq.TargetRate) {
			t.Errorf("step %d: |rate − target| grew from %d to %d", i, absRate(prev.Rate-eq.TargetRate), absRate(cur.Rate-eq.TargetRate))
		}
		if cur.Rate < eq.TargetRate {
			t.Errorf("step %d overshot: rate %d below target %d", i, cur.Rate, eq.TargetRate)
		}
	}
}

// TestSimulateEqualisation_Outflow: a sphere below the general rate loses
// capital; supply contracts, the market price rises and the rate climbs to the
// average.
func TestSimulateEqualisation_Outflow(t *testing.T) {
	t.Parallel()
	eq := mustSimulate(t, EqualisationInput{
		SphereName: "iron", InitialRate: 1500, TargetRate: 2200,
		SphereCapital: 100000, UnitCostPrice: 100, FlowShareBP: 5000,
	})
	if eq.Direction != KindOutflow || !eq.IsConverging || !eq.Equalised {
		t.Fatalf("Direction/IsConverging/Equalised = %q/%v/%v, want outflow/true/true", eq.Direction, eq.IsConverging, eq.Equalised)
	}
	// 115000 / 1.22 = 94262.3 → 94262; (115000−94262)/94262 = 2200.0 bp.
	if eq.FinalCapital != 94262 || eq.FinalRate != 2200 {
		t.Errorf("Final = %d @ %d bp, want 94262 @ 2200", eq.FinalCapital, eq.FinalRate)
	}
	for i := 1; i < len(eq.Path); i++ {
		prev, cur := eq.Path[i-1], eq.Path[i]
		if prev.CapitalMoved >= 0 {
			t.Errorf("step %d moved %d, want an outflow", i-1, prev.CapitalMoved)
		}
		if cur.Supply > prev.Supply || cur.MarketPrice < prev.MarketPrice || cur.Rate < prev.Rate {
			t.Errorf("step %d: supply %d→%d, price %d→%d, rate %d→%d: want supply down, price and rate up",
				i, prev.Supply, cur.Supply, prev.MarketPrice, cur.MarketPrice, prev.Rate, cur.Rate)
		}
	}
}

// TestSimulateEqualisation_Stable: a sphere already at the general rate draws
// no capital; the path is the single starting state.
func TestSimulateEqualisation_Stable(t *testing.T) {
	t.Parallel()
	eq := mustSimulate(t, EqualisationInput{
		SphereName: "linen", InitialRate: 2200, TargetRate: 2200,
		SphereCapital: 100000, UnitCostPrice: 100, FlowShareBP: 5000,
	})
	if eq.Direction != KindStable || eq.IsConverging || !eq.Equalised {
		t.Errorf("Direction/IsConverging/Equalised = %q/%v/%v, want stable/false/true", eq.Direction, eq.IsConverging, eq.Equalised)
	}
	if len(eq.Path) != 1 || eq.Path[0].CapitalMoved != 0 {
		t.Errorf("Path = %+v, want one unmoved step", eq.Path)
	}
}

// TestSimulateEqualisation_SlowFlowStopsAtStepCap: a 1 bp flow share moves
// capital too slowly to reach equilibrium within MaxEqualisationSteps; the
// sphere still converges but is not yet equalised.
func TestSimulateEqualisation_SlowFlowStopsAtStepCap(t *testing.T) {
	t.Parallel()
	in := cottonInflow
	in.FlowShareBP = 1
	eq := mustSimulate(t, in)
	if !eq.IsConverging || eq.Equalised {
		t.Errorf("IsConverging/Equalised = %v/%v, want true/false", eq.IsConverging, eq.Equalised)
	}
	if len(eq.Path) != MaxEqualisationSteps+1 {
		t.Errorf("len(Path) = %d, want %d", len(eq.Path), MaxEqualisationSteps+1)
	}
	if eq.FinalRate >= eq.InitialRate || eq.FinalRate <= eq.TargetRate {
		t.Errorf("FinalRate %d not strictly between target %d and initial %d", eq.FinalRate, eq.TargetRate, eq.InitialRate)
	}
}

// TestSimulateEqualisation_WholeGapInOneStep: a 100% flow share closes the gap
// in a single movement.
func TestSimulateEqualisation_WholeGapInOneStep(t *testing.T) {
	t.Parallel()
	in := cottonInflow
	in.FlowShareBP = 10000
	eq := mustSimulate(t, in)
	if len(eq.Path) != 2 || !eq.Equalised || eq.Path[0].CapitalMoved != 6557 {
		t.Errorf("Path = %+v, want one move of 6557 then equalised", eq.Path)
	}
}

// TestSimulateEqualisation_Deterministic: the path is a pure function of the
// inputs, so a store can persist only the inputs and rebuild the path on read.
func TestSimulateEqualisation_Deterministic(t *testing.T) {
	t.Parallel()
	a, b := mustSimulate(t, cottonInflow), mustSimulate(t, cottonInflow)
	if len(a.Path) != len(b.Path) {
		t.Fatalf("path lengths differ: %d vs %d", len(a.Path), len(b.Path))
	}
	for i := range a.Path {
		if a.Path[i] != b.Path[i] {
			t.Errorf("step %d differs: %+v vs %+v", i, a.Path[i], b.Path[i])
		}
	}
}

// TestSimulateEqualisation_Refusals covers inputs that cannot describe a sphere.
func TestSimulateEqualisation_Refusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(*EqualisationInput)
		want   error
	}{
		{"negative initial rate", func(in *EqualisationInput) { in.InitialRate = -1 }, ErrNegativeMagnitude},
		{"negative target rate", func(in *EqualisationInput) { in.TargetRate = -1 }, ErrNegativeMagnitude},
		{"zero capital", func(in *EqualisationInput) { in.SphereCapital = 0 }, ErrNonPositiveSphereCapital},
		{"zero unit cost", func(in *EqualisationInput) { in.UnitCostPrice = 0 }, ErrNonPositiveSphereCapital},
		{"zero flow share", func(in *EqualisationInput) { in.FlowShareBP = 0 }, ErrFlowShareOutOfRange},
		{"flow share above 100%", func(in *EqualisationInput) { in.FlowShareBP = 10001 }, ErrFlowShareOutOfRange},
		{"overflowing capital", func(in *EqualisationInput) { in.SphereCapital = math.MaxInt64 }, ErrEqualisationOverflow},
		{"rate beyond bound", func(in *EqualisationInput) { in.InitialRate = math.MaxInt64 }, ErrRateOutOfRange},
		{"target beyond bound", func(in *EqualisationInput) { in.TargetRate = MaxEqualisationRateBP + 1 }, ErrRateOutOfRange},
	}
	for _, tc := range cases {
		in := cottonInflow
		tc.mutate(&in)
		if _, err := SimulateEqualisation(in); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
}
