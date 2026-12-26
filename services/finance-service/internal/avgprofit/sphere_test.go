package avgprofit

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// --- ComputeProductionSphere fixture tests ---

// Marx's Sphere A: 600c + 100v, s' = 100%, total capital = 700.
// surplusValue = 10000*100/10000 = 100.
// individualProfitRate = round_half_up(100*10000/700) = round(1428.57) = 1429.
func TestComputeProductionSphere_SphereA(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("Sphere A (600c+100v)", 700, 100, 10000)
	if sp.SurplusValue != 100 {
		t.Errorf("SurplusValue = %d, want 100", sp.SurplusValue)
	}
	// Critical round-half-up assertion: truncation would give 1428.
	if sp.IndividualProfitRate != 1429 {
		t.Errorf("IndividualProfitRate = %d, want 1429 (round-half-up, not 1428)", sp.IndividualProfitRate)
	}
	if sp.ConstantCapital != 600 {
		t.Errorf("ConstantCapital = %d, want 600", sp.ConstantCapital)
	}
}

// Marx's Sphere B: 100c + 600v, s' = 100%, total capital = 700.
// surplusValue = 10000*600/10000 = 600.
// individualProfitRate = round_half_up(600*10000/700) = round(8571.43) = 8571.
func TestComputeProductionSphere_SphereB(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("Sphere B (100c+600v)", 700, 600, 10000)
	if sp.SurplusValue != 600 {
		t.Errorf("SurplusValue = %d, want 600", sp.SurplusValue)
	}
	if sp.IndividualProfitRate != 8571 {
		t.Errorf("IndividualProfitRate = %d, want 8571", sp.IndividualProfitRate)
	}
	if sp.ConstantCapital != 100 {
		t.Errorf("ConstantCapital = %d, want 100", sp.ConstantCapital)
	}
}

// European capital: 84c + 16v, s' = 100%, total capital = 100.
// surplusValue = 10000*16/10000 = 16.
// individualProfitRate = round_half_up(16*10000/100) = 1600.
func TestComputeProductionSphere_European(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("European capital (84c+16v)", 100, 16, 10000)
	if sp.SurplusValue != 16 {
		t.Errorf("SurplusValue = %d, want 16", sp.SurplusValue)
	}
	if sp.IndividualProfitRate != 1600 {
		t.Errorf("IndividualProfitRate = %d, want 1600", sp.IndividualProfitRate)
	}
}

// Asian capital: 16c + 84v, s' = 25% (2500 bp), total capital = 100.
// surplusValue = 2500*84/10000 = 21.
// individualProfitRate = round_half_up(21*10000/100) = 2100.
// Key point: lower s' than European (2500 vs 10000) but HIGHER p' (2100 vs 1600).
func TestComputeProductionSphere_Asian(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("Asian capital (16c+84v)", 100, 84, 2500)
	if sp.SurplusValue != 21 {
		t.Errorf("SurplusValue = %d, want 21", sp.SurplusValue)
	}
	if sp.IndividualProfitRate != 2100 {
		t.Errorf("IndividualProfitRate = %d, want 2100", sp.IndividualProfitRate)
	}
}

// Low organic composition: 90c + 10v, s' = 100%, total capital = 100.
// surplusValue = 10000*10/10000 = 10.
// individualProfitRate = round_half_up(10*10000/100) = 1000 (exactly 10%).
func TestComputeProductionSphere_LowComposition(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("Low composition (90c+10v)", 100, 10, 10000)
	if sp.SurplusValue != 10 {
		t.Errorf("SurplusValue = %d, want 10", sp.SurplusValue)
	}
	if sp.IndividualProfitRate != 1000 {
		t.Errorf("IndividualProfitRate = %d, want 1000", sp.IndividualProfitRate)
	}
}

// High organic composition: 10c + 90v, s' = 100%, total capital = 100.
// surplusValue = 10000*90/10000 = 90.
// individualProfitRate = round_half_up(90*10000/100) = 9000 (exactly 90%).
func TestComputeProductionSphere_HighComposition(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("High composition (10c+90v)", 100, 90, 10000)
	if sp.SurplusValue != 90 {
		t.Errorf("SurplusValue = %d, want 90", sp.SurplusValue)
	}
	if sp.IndividualProfitRate != 9000 {
		t.Errorf("IndividualProfitRate = %d, want 9000", sp.IndividualProfitRate)
	}
}

// --- LabourPowerIndex exact value tests ---

// The index is of the living labour set in motion, which "is always greater
// than the labour which it incorporates" (Ch. 8): v + s at the money scale.
// A: (100+100)·2400·100/700 = 68571.4; B: (600+600)·2400·100/700 = 411428.6.
func TestLabourPowerIndex_SphereAAndB(t *testing.T) {
	t.Parallel()
	a := ComputeProductionSphere("Sphere A", 700, 100, 10000)
	b := ComputeProductionSphere("Sphere B", 700, 600, 10000)
	if a.LabourPowerIndex != 68571 || b.LabourPowerIndex != 411429 {
		t.Errorf("A, B = %d, %d; want 68571, 411429", a.LabourPowerIndex, b.LabourPowerIndex)
	}
}

// The international pair: s' of 100% against 25% changes the living labour a
// given wage sets in motion, so the index must follow s'.
func TestLabourPowerIndex_InternationalPair(t *testing.T) {
	t.Parallel()
	eu := ComputeProductionSphere("European", 100, 16, 10000)
	as := ComputeProductionSphere("Asian", 100, 84, 2500)
	if eu.LabourPowerIndex != 76800 || as.LabourPowerIndex != 252000 {
		t.Errorf("European, Asian = %d, %d; want 76800, 252000", eu.LabourPowerIndex, as.LabourPowerIndex)
	}
}

// A measured s counts as it stands, not as s'·v rounded.
func TestLabourPowerIndex_FromSurplus(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphereFromSurplus("measured", 100, 3, 1)
	if sp.LabourPowerIndex != 9600 {
		t.Errorf("LabourPowerIndex = %d, want 9600", sp.LabourPowerIndex)
	}
}

func TestLabourPowerIndex_SaturatesInsteadOfWrapping(t *testing.T) {
	t.Parallel()
	got := LabourPowerIndexOf(math.MaxInt64/2, math.MaxInt64/2, 1)
	if got != math.MaxInt64 {
		t.Errorf("index = %d, want MaxInt64", got)
	}
}

// Engels's note to Ch. 8: A = 90c+10v turned over twice, B = 80c+20v once,
// both at s' = 100%: "the annual rate of profit is the same for both, namely
// 20%". The persisted sphere carries no turnover; Ch. 4's computation does.
func TestEngelsNote_TurnoverEqualisesAnnualRate(t *testing.T) {
	t.Parallel()
	a := ComputeProductionSphere("A", 100, 10, 10000)
	b := ComputeProductionSphere("B", 100, 20, 10000)
	if a.IndividualProfitRate != 1000 || b.IndividualProfitRate != 2000 {
		t.Fatalf("one-turnover rates = %d, %d; want 1000, 2000", a.IndividualProfitRate, b.IndividualProfitRate)
	}
	annualA := profit.ComputeAnnualProfitRate(10000, profit.WholeTurnovers(2), 10, 100)
	annualB := profit.ComputeAnnualProfitRate(10000, profit.WholeTurnovers(1), 20, 100)
	if annualA.BasisPoints != 2000 || annualB.BasisPoints != 2000 {
		t.Errorf("annual rates = %d, %d; want 2000 both", annualA.BasisPoints, annualB.BasisPoints)
	}
}

// --- Invariant tests ---

// Invariant: SurplusValue == SRate*V / 10000.
func TestInvariant_SurplusValue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		c     TotalCapital
		v     VariableCapital
		sRate RateOfSurplusValue
	}{
		{"Sphere A", 700, 100, 10000},
		{"Sphere B", 700, 600, 10000},
		{"European", 100, 16, 10000},
		{"Asian", 100, 84, 2500},
		{"Low composition", 100, 10, 10000},
		{"High composition", 100, 90, 10000},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sp := ComputeProductionSphere(tc.name, tc.c, tc.v, tc.sRate)
			want := SurplusValue(int64(tc.sRate) * int64(tc.v) / basisPoints)
			if sp.SurplusValue != want {
				t.Errorf("SurplusValue = %d, want %d", sp.SurplusValue, want)
			}
		})
	}
}

// Invariant: IndividualProfitRate == round_half_up(SurplusValue*10000 / C).
func TestInvariant_IndividualProfitRate_RoundHalfUp(t *testing.T) {
	t.Parallel()
	// The round-half-up formula: (s*10000 + C/2) / C
	roundHalfUp := func(s SurplusValue, c TotalCapital) SphereProfitRate {
		if c <= 0 {
			return 0
		}
		return SphereProfitRate((int64(s)*basisPoints + int64(c)/2) / int64(c))
	}
	cases := []struct {
		name  string
		c     TotalCapital
		v     VariableCapital
		sRate RateOfSurplusValue
	}{
		{"Sphere A", 700, 100, 10000},
		{"Sphere B", 700, 600, 10000},
		{"European", 100, 16, 10000},
		{"Asian", 100, 84, 2500},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sp := ComputeProductionSphere(tc.name, tc.c, tc.v, tc.sRate)
			want := roundHalfUp(sp.SurplusValue, tc.c)
			if sp.IndividualProfitRate != want {
				t.Errorf("IndividualProfitRate = %d, want %d", sp.IndividualProfitRate, want)
			}
		})
	}
}

// Invariant: higher v/C implies higher IndividualProfitRate.
// Sphere B (v=600, C=700) > Sphere A (v=100, C=700) — same s' and same C.
func TestInvariant_Monotonicity_SphereB_GT_SphereA(t *testing.T) {
	t.Parallel()
	spA := ComputeProductionSphere("Sphere A", 700, 100, 10000)
	spB := ComputeProductionSphere("Sphere B", 700, 600, 10000)
	if spB.IndividualProfitRate <= spA.IndividualProfitRate {
		t.Errorf("Sphere B p'=%d must be > Sphere A p'=%d (higher v/C gives higher p')",
			spB.IndividualProfitRate, spA.IndividualProfitRate)
	}
	if spB.SurplusValue <= spA.SurplusValue {
		t.Errorf("Sphere B s=%d must be > Sphere A s=%d", spB.SurplusValue, spA.SurplusValue)
	}
}

// Invariant: Asian p' > European p' despite Asian s' < European s'.
// (Higher v/C wins over lower s'.)
func TestInvariant_Monotonicity_Asian_GT_European(t *testing.T) {
	t.Parallel()
	european := ComputeProductionSphere("European capital (84c+16v)", 100, 16, 10000)
	asian := ComputeProductionSphere("Asian capital (16c+84v)", 100, 84, 2500)
	// Asian s' (2500 bp = 25%) < European s' (10000 bp = 100%).
	if asian.SRate >= european.SRate {
		t.Errorf("Asian s'=%d must be < European s'=%d", asian.SRate, european.SRate)
	}
	// Yet Asian p' (2100 bp) > European p' (1600 bp).
	if asian.IndividualProfitRate <= european.IndividualProfitRate {
		t.Errorf("Asian p'=%d must be > European p'=%d despite lower s'",
			asian.IndividualProfitRate, european.IndividualProfitRate)
	}
}

// Invariant: V == 0 implies IndividualProfitRate == 0 (no living labour, no surplus).
func TestInvariant_ZeroVariable_ZeroProfitRate(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("No variable capital", 700, 0, 10000)
	if sp.IndividualProfitRate != 0 {
		t.Errorf("IndividualProfitRate = %d, want 0 when V=0", sp.IndividualProfitRate)
	}
	if sp.SurplusValue != 0 {
		t.Errorf("SurplusValue = %d, want 0 when V=0", sp.SurplusValue)
	}
}

// Boundary: V == C (all-variable capital; constant capital is zero).
func TestBoundary_VariableEqualsTotal(t *testing.T) {
	t.Parallel()
	// 0c + 100v, s' = 100% → s = 100, p' = 10000 bp (= 100%).
	sp := ComputeProductionSphere("All-variable capital", 100, 100, 10000)
	if sp.ConstantCapital != 0 {
		t.Errorf("ConstantCapital = %d, want 0", sp.ConstantCapital)
	}
	if sp.SurplusValue != 100 {
		t.Errorf("SurplusValue = %d, want 100", sp.SurplusValue)
	}
	if sp.IndividualProfitRate != 10000 {
		t.Errorf("IndividualProfitRate = %d, want 10000", sp.IndividualProfitRate)
	}
}

// Boundary: C == 0 (degenerate case; guard against divide-by-zero).
func TestBoundary_ZeroTotalCapital(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("Zero total capital", 0, 0, 10000)
	if sp.IndividualProfitRate != 0 {
		t.Errorf("IndividualProfitRate = %d, want 0 when C=0", sp.IndividualProfitRate)
	}
	if sp.LabourPowerIndex != 0 {
		t.Errorf("LabourPowerIndex = %d, want 0 when C=0", sp.LabourPowerIndex)
	}
}

// --- Validate tests ---

func TestValidate_Valid(t *testing.T) {
	t.Parallel()
	sp := ComputeProductionSphere("Sphere A", 700, 100, 10000)
	sp.C = 700
	sp.V = 100
	sp.SRate = 10000
	if err := sp.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestValidate_NegativeC(t *testing.T) {
	t.Parallel()
	sp := ProductionSphere{C: -1, V: 0, SRate: 10000}
	if err := sp.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("Validate() = %v, want ErrNegativeMagnitude", err)
	}
}

func TestValidate_NegativeV(t *testing.T) {
	t.Parallel()
	sp := ProductionSphere{C: 100, V: -1, SRate: 10000}
	if err := sp.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("Validate() = %v, want ErrNegativeMagnitude", err)
	}
}

func TestValidate_NegativeSRate(t *testing.T) {
	t.Parallel()
	sp := ProductionSphere{C: 100, V: 50, SRate: -1}
	if err := sp.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("Validate() = %v, want ErrNegativeMagnitude", err)
	}
}

func TestValidate_VariableExceedsTotal(t *testing.T) {
	t.Parallel()
	sp := ProductionSphere{C: 100, V: 200, SRate: 10000}
	if err := sp.Validate(); !errors.Is(err, ErrVariableExceedsTotal) {
		t.Errorf("Validate() = %v, want ErrVariableExceedsTotal", err)
	}
}

// Ch. 50: on 400c the wage rises from 100v to 150v and s falls from 150 to 100;
// the rate of profit "falls from 150/500 to 100/550, or from 30% to 18 2/11%".
func TestCh50_WageRiseLowersRateOfProfit(t *testing.T) {
	t.Parallel()
	before := ComputeProductionSphereFromSurplus("before", 500, 100, 150)
	after := ComputeProductionSphereFromSurplus("after", 550, 150, 100)
	if before.IndividualProfitRate != 3000 || after.IndividualProfitRate != 1818 {
		t.Errorf("p' = %d, %d; want 3000, 1818", before.IndividualProfitRate, after.IndividualProfitRate)
	}
}
