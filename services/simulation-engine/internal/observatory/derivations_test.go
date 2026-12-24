package observatory

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func abs(x int64) int64 { return max(x, -x) }

// atAlpha is the seeded economy after ten periods, with accumulation rate alphaBP.
func atAlpha(alphaBP int64) assessment {
	e := seedEconomy()
	for i := 0; i < 10; i++ {
		e = e.advance(e.assess())
	}
	return e.applyLevers(simulation.LeverUpdate{AccumulationRateBP: &alphaBP}).assess()
}

// The departments are the social product, divided so that reproduction can
// proceed: I(v + Δv + consumed s) = II(c + Δc), at every rate of accumulation.
func TestDeriveCirculation_ConditionOfReproduction(t *testing.T) {
	t.Parallel()
	for _, alpha := range []int64{0, 5000, 10000} {
		a := atAlpha(alpha)
		snap := DeriveCirculation(a, alpha)
		dI, dII := snap.Departments.I, snap.Departments.II
		if dI.C+dII.C != a.C || dI.V+dII.V != a.V || dI.S+dII.S != a.S {
			t.Errorf("α=%d: departments %+v %+v do not sum to %d/%d/%d", alpha, dI, dII, a.C, a.V, a.S)
		}
		if abs(snap.KeystoneExchangePence-snap.DeptIIConstantPence) > 3 {
			t.Errorf("α=%d: exchange %d ⇄ %d", alpha, snap.KeystoneExchangePence, snap.DeptIIConstantPence)
		}
		if snap.Extended != (alpha > 0) {
			t.Errorf("α=%d: extended = %v", alpha, snap.Extended)
		}
		if alpha == 0 && (snap.KeystoneExchangePence != dI.V+dI.S || snap.DeptIIConstantPence != dII.C) {
			t.Errorf("simple reproduction must exchange I(v+s) for II(c)")
		}
		if alpha > 0 && dI.V+dI.S <= dII.C {
			t.Errorf("α=%d: extended reproduction needs I(v+s) > II(c) (Ch. 21), got %d and %d", alpha, dI.V+dI.S, dII.C)
		}
	}
}

// Vol. III Ch. 48: the three revenues are the new value, v + s, and rent is a
// deduction from the surplus-value.
func TestDeriveDistribution_RevenuesSumToNewValue(t *testing.T) {
	t.Parallel()
	for _, alpha := range []int64{0, 5000, 10000} {
		a := atAlpha(alpha)
		d := DeriveDistribution(nil, a, []CreditYear{{}})
		if got := d.Trinity.WagesPence + d.Trinity.ProfitPence + d.Trinity.RentPence; got != a.V+a.S {
			t.Errorf("revenues = %d, want v + s = %d", got, a.V+a.S)
		}
		if d.Trinity.RentPence != d.Rent.TotalPence() || d.Trinity.RentPence <= 0 {
			t.Errorf("trinity rent %d ≠ terrain %d", d.Trinity.RentPence, d.Rent.TotalPence())
		}
	}
}

// TestRateBP verifies round-half-up semantics and zero-denominator guard.
func TestRateBP(t *testing.T) {
	t.Parallel()
	cases := []struct {
		num, den int64
		want     int64
	}{
		{0, 0, 0},
		{0, 1, 0},
		{1, 0, 0},
		{10000, 10000, 10000},
		{5000, 10000, 5000},
		{1, 2, 5000},           // 0.5 rounds to 5000
		{3, 4, 7500},           // 0.75
		{300000, 900000, 3333}, // Marx 2:1 c:v → p′≈33.33%
	}
	for _, tc := range cases {
		got := RateBP(tc.num, tc.den)
		if got != tc.want {
			t.Errorf("RateBP(%d,%d)=%d, want %d", tc.num, tc.den, got, tc.want)
		}
	}
}
