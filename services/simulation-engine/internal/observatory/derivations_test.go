package observatory

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

const testRentPence = 1_000_000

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

func TestDeriveDistribution_InterestIsAShareOfProfit(t *testing.T) {
	t.Parallel()
	for _, rate := range []int64{0, 1, 100, 1000, 5000, 10000, 50000, 100000} {
		a := seedEconomy().assess()
		a.GeneralRateBP = rate
		if got, want := DeriveDistribution(nil, a).InterestRateBP, min(rate*42/100, 1600); got != want {
			t.Errorf("interest = %d at p′ = %d, want %d", got, rate, want)
		}
	}
}

// Vol. III Ch. 48: the three revenues are the new value, v + s, and rent is a
// deduction from the surplus-value.
func TestDeriveDistribution_RevenuesSumToNewValue(t *testing.T) {
	t.Parallel()
	for _, alpha := range []int64{0, 5000, 10000} {
		a := atAlpha(alpha)
		d := DeriveDistribution(nil, a)
		if got := d.Trinity.WagesPence + d.Trinity.ProfitPence + d.Trinity.RentPence; got != a.V+a.S {
			t.Errorf("revenues = %d, want v + s = %d", got, a.V+a.S)
		}
		if d.Trinity.RentPence != d.Rent.TotalRentPence {
			t.Errorf("trinity rent %d ≠ terrain %d", d.Trinity.RentPence, d.Rent.TotalRentPence)
		}
		if want := mulDiv(a.S, 1500, 10000); abs(d.Trinity.RentPence-want) > 20 {
			t.Errorf("rent = %d, want 15%% of s = %d", d.Trinity.RentPence, want)
		}
	}
}

func TestDeriveRent_NothingToPay(t *testing.T) {
	t.Parallel()
	rent := DeriveRent(0, simulation.AbodeReadout{}, 0, 120)
	if len(rent.Grades) != 4 || rent.TotalRentPence != 0 || rent.LandPricePence != 0 {
		t.Errorf("rent without surplus-value = %+v, want four soils paying nothing", rent)
	}
}

// TestDeriveRent_DifferentialOverWaterline verifies Marx's Differential Rent I
// (Ch.39): the worst soil regulates the price (the waterline) and yields no
// differential rent; each more fertile soil yields strictly more differential
// rent than the last. With yields 1:2:3:4 the differentials run 0 : w : 2w : 3w.
func TestDeriveRent_DifferentialOverWaterline(t *testing.T) {
	t.Parallel()
	r := seedEconomy().assess().Readout

	rent := DeriveRent(testRentPence, r, 1000, 500)

	if len(rent.Grades) != 4 {
		t.Fatalf("expected 4 soil grades, got %d", len(rent.Grades))
	}
	worst := rent.Grades[0]
	if !worst.Regulating {
		t.Error("the worst soil (grade A) must be the regulating soil")
	}
	if worst.DifferentialRentPence != 0 {
		t.Errorf("worst soil differential rent=%d, want 0", worst.DifferentialRentPence)
	}
	// Differential rent strictly increases with fertility.
	for i := 1; i < len(rent.Grades); i++ {
		if rent.Grades[i].DifferentialRentPence <= rent.Grades[i-1].DifferentialRentPence {
			t.Errorf("differential rent not strictly rising at grade %d: %d <= %d",
				i, rent.Grades[i].DifferentialRentPence, rent.Grades[i-1].DifferentialRentPence)
		}
	}
	// The differentials are multiples of the waterline (0, w, 2w, 3w).
	for i, g := range rent.Grades {
		want := int64(i) * rent.WaterlinePence
		if g.DifferentialRentPence != want {
			t.Errorf("grade %s differential=%d, want %d (=%d×waterline)",
				g.ID, g.DifferentialRentPence, want, i)
		}
	}
}

// TestDeriveRent_AbsoluteOnEverySoil verifies that absolute rent (from
// agriculture's lower organic composition, Ch.45) is positive and exacted
// equally on every soil — including the worst, which pays no differential rent.
func TestDeriveRent_AbsoluteOnEverySoil(t *testing.T) {
	t.Parallel()
	r := seedEconomy().assess().Readout

	rent := DeriveRent(testRentPence, r, 1000, 500)

	ar := rent.Grades[0].AbsoluteRentPence
	if ar <= 0 {
		t.Fatalf("absolute rent=%d, want > 0 (agriculture's lower composition)", ar)
	}
	for _, g := range rent.Grades {
		if g.AbsoluteRentPence != ar {
			t.Errorf("grade %s absolute rent=%d, want %d (uniform across soils)",
				g.ID, g.AbsoluteRentPence, ar)
		}
		if g.TotalRentPence != g.DifferentialRentPence+g.AbsoluteRentPence {
			t.Errorf("grade %s total=%d != differential+absolute=%d",
				g.ID, g.TotalRentPence, g.DifferentialRentPence+g.AbsoluteRentPence)
		}
	}
	// The worst soil's whole rent is absolute rent.
	if rent.Grades[0].TotalRentPence != ar {
		t.Errorf("worst soil total rent=%d, want %d (absolute only)",
			rent.Grades[0].TotalRentPence, ar)
	}
}

// TestDeriveRent_WaterlineIncludesAbsolute pins the contract RentTerrain.tsx
// relies on: the waterline (the regulating market price) = the price of
// production + absolute rent. The client recovers the price-of-production band
// as waterline − absolute, which must therefore always be ≥ 0 — even at an
// extreme rate of exploitation that makes absolute rent large.
func TestDeriveRent_WaterlineIncludesAbsolute(t *testing.T) {
	t.Parallel()
	r := seedEconomy().assess().Readout

	const generalRateBP = 1000
	for _, sRate := range []int64{8000, 10000, 58100, 100000} { // incl. the 581% lever case
		r.RateOfExploitationBP = sRate
		rent := DeriveRent(testRentPence, r, generalRateBP, 500)

		avgProfit := mulDiv(rent.CapitalPerGradePence, generalRateBP, 10000)
		priceProd := rent.CapitalPerGradePence + avgProfit
		abs := rent.Grades[0].AbsoluteRentPence
		if rent.WaterlinePence != priceProd+abs {
			t.Errorf("s'=%d: waterline=%d, want priceProd(%d)+absolute(%d)=%d",
				sRate, rent.WaterlinePence, priceProd, abs, priceProd+abs)
		}
		// The client's reconstructed price-of-production band must never go negative.
		if rent.WaterlinePence-abs < 0 {
			t.Errorf("s'=%d: waterline−absolute=%d is negative (broken band)",
				sRate, rent.WaterlinePence-abs)
		}
	}
}

// TestDeriveRent_Conservation verifies the terrain totals sum their grades and
// that land price is each grade's rent capitalised at the interest rate.
func TestDeriveRent_Conservation(t *testing.T) {
	t.Parallel()
	r := seedEconomy().assess().Readout

	const interestBP = 500
	rent := DeriveRent(testRentPence, r, 1000, interestBP)

	var sumDR, sumTotal, sumLand int64
	for _, g := range rent.Grades {
		sumDR += g.DifferentialRentPence
		sumTotal += g.TotalRentPence
		sumLand += g.LandPricePence
		wantLand := (g.TotalRentPence*10000 + interestBP/2) / interestBP
		if g.LandPricePence != wantLand {
			t.Errorf("grade %s land price=%d, want %d (rent ÷ interest)",
				g.ID, g.LandPricePence, wantLand)
		}
	}
	if rent.DifferentialPence != sumDR {
		t.Errorf("DifferentialPence=%d, want %d", rent.DifferentialPence, sumDR)
	}
	if rent.TotalRentPence != sumTotal {
		t.Errorf("TotalRentPence=%d, want %d", rent.TotalRentPence, sumTotal)
	}
	if rent.LandPricePence != sumLand {
		t.Errorf("LandPricePence=%d, want %d", rent.LandPricePence, sumLand)
	}
	if rent.AbsolutePence != rent.Grades[0].AbsoluteRentPence*int64(len(rent.Grades)) {
		t.Errorf("AbsolutePence=%d, want %d (per-soil × grades)",
			rent.AbsolutePence, rent.Grades[0].AbsoluteRentPence*int64(len(rent.Grades)))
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
