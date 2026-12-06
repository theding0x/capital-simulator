package profit

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/turnover"
)

// Marx's §main worked capitals. Capital A: 80c + 20v = 100C, n = 2, s' = 100%
// → annual p' = 40%. Capital B: 160c + 40v = 200C, n = 1, s' = 100% → annual
// p' = 20% (equal composition to A, half the rate). Capital I: fixed £10,000,
// circulating c £500, v £500, n = 10 → C = £11,000, p' = 5,000/11,000 = 45 5/11%.
func TestComputeTurnoverAnalysis_Marx(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		c          TotalCapital
		v          VariableCapitalPerTurnover
		sRate      RateOfSurplusValue
		n          TurnoverTenths
		wantAnnual int64
	}{
		{"Capital A: 100C, n=2, s'=100%", 100, 20, 10000, 20, 4000},
		{"Capital B: 200C, n=1, s'=100%", 200, 40, 10000, 10, 2000},
		{"Capital I: 11000C, n=10, s'=100%", 11000, 500, 10000, 100, 4545},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := ComputeTurnoverAnalysis(tc.c, tc.v, tc.sRate, tc.n)
			if a.AnnualProfitRate.BasisPoints != tc.wantAnnual {
				t.Errorf("annual p' = %d, want %d", a.AnnualProfitRate.BasisPoints, tc.wantAnnual)
			}
		})
	}
}

// The single-turnover rate is p' without the turnover factor, s'·(v/C); the
// annual rate multiplies it by n. Capital A turns over twice, so its annual
// rate (40%) is twice its single-turnover rate (20%) — and that single-turnover
// rate is exactly Capital B's annual rate, B turning over but once.
func TestComputeTurnoverAnalysis_SingleVersusAnnual(t *testing.T) {
	t.Parallel()
	a := ComputeTurnoverAnalysis(100, 20, 10000, 20)
	if a.SingleTurnoverProfitRate != 2000 {
		t.Errorf("single-turnover p' = %d, want 2000", a.SingleTurnoverProfitRate)
	}
	if a.AnnualProfitRate.BasisPoints != a.SingleTurnoverProfitRate*int64(a.NTenths)/TenthsPerTurnover {
		t.Errorf("annual p' %d != single %d × n %d/10",
			a.AnnualProfitRate.BasisPoints, a.SingleTurnoverProfitRate, a.NTenths)
	}
	b := ComputeTurnoverAnalysis(200, 40, 10000, 10)
	if a.SingleTurnoverProfitRate != b.AnnualProfitRate.BasisPoints {
		t.Errorf("A's single-turnover rate %d should equal B's annual rate %d",
			a.SingleTurnoverProfitRate, b.AnnualProfitRate.BasisPoints)
	}
}

// §main invariant: for capitals of equal composition and equal s', the rates of
// profit "are related inversely as their periods of turnover" — p'_A : p'_B =
// n_A : n_B. A (n=2) and B (n=1) share composition v/C = 20% and s' = 100%.
func TestComputeTurnoverAnalysis_InverseAsTurnoverPeriods(t *testing.T) {
	t.Parallel()
	a := ComputeTurnoverAnalysis(100, 20, 10000, 20)
	b := ComputeTurnoverAnalysis(200, 40, 10000, 10)
	// Equal composition: both v/C = 20%.
	if a.SingleTurnoverProfitRate != b.SingleTurnoverProfitRate {
		t.Fatalf("compositions differ: A single %d, B single %d",
			a.SingleTurnoverProfitRate, b.SingleTurnoverProfitRate)
	}
	// p'_A : p'_B = n_A : n_B — cross-multiply to avoid division.
	lhs := a.AnnualProfitRate.BasisPoints * int64(b.NTenths)
	rhs := b.AnnualProfitRate.BasisPoints * int64(a.NTenths)
	if lhs != rhs {
		t.Errorf("p'_A:p'_B (%d:%d) not as n_A:n_B (%d:%d)",
			a.AnnualProfitRate.BasisPoints, b.AnnualProfitRate.BasisPoints, a.NTenths, b.NTenths)
	}
}

// Invariant [§formula]: S' = s'·n. Capital A: 100% over two turnovers → 200%.
func TestComputeTurnoverAnalysis_AnnualSurplusValueRate(t *testing.T) {
	t.Parallel()
	a := ComputeTurnoverAnalysis(100, 20, 10000, 20)
	if a.AnnualSurplusValueRate != 20000 {
		t.Errorf("S' = %d, want 20000 (s'·n)", a.AnnualSurplusValueRate)
	}
	// The annual wage bill vn — what the capitalist's books show — is v·n.
	if a.AnnualWages != 40 {
		t.Errorf("annual wages = %d, want 40 (v·n)", a.AnnualWages)
	}
}

// Invariant [§formula]: annual p' = S'·(v/C) ≤ S', since v ≤ C. The annual rate
// of profit can never exceed the annual rate of surplus-value.
func TestComputeTurnoverAnalysis_ProfitRateNeverExceedsSurplusRate(t *testing.T) {
	t.Parallel()
	for _, a := range []TurnoverAnalysis{
		ComputeTurnoverAnalysis(100, 20, 10000, 20),
		ComputeTurnoverAnalysis(11000, 500, 10000, 100),
		ComputeTurnoverAnalysis(100, 100, 15000, 30), // limiting case v = C
	} {
		if a.AnnualProfitRate.BasisPoints > int64(a.AnnualSurplusValueRate) {
			t.Errorf("annual p' %d exceeds S' %d (v=%d, C=%d)",
				a.AnnualProfitRate.BasisPoints, a.AnnualSurplusValueRate, a.V, a.C)
		}
	}
	// At v = C the two rates coincide: p' = s'·n·1 = S'.
	limiting := ComputeTurnoverAnalysis(100, 100, 15000, 30)
	if limiting.AnnualProfitRate.BasisPoints != int64(limiting.AnnualSurplusValueRate) {
		t.Errorf("v=C: annual p' %d should equal S' %d",
			limiting.AnnualProfitRate.BasisPoints, limiting.AnnualSurplusValueRate)
	}
}

// §main: "should capital I have only 5 instead of 10 turnovers ... the rate of
// profit has fallen one-half, because the period of turnover has doubled."
// Halving n halves annual p' when composition and s' are held constant — exact
// for Capital A (no integer-truncation drift).
func TestComputeTurnoverAnalysis_HalvingTurnoverHalvesRate(t *testing.T) {
	t.Parallel()
	full := ComputeTurnoverAnalysis(100, 20, 10000, 20)
	half := ComputeTurnoverAnalysis(100, 20, 10000, 10)
	if full.AnnualProfitRate.BasisPoints != 2*half.AnnualProfitRate.BasisPoints {
		t.Errorf("n=2 rate %d should be twice n=1 rate %d",
			full.AnnualProfitRate.BasisPoints, half.AnnualProfitRate.BasisPoints)
	}
}

// Boundaries: no capital advanced and no turnover both yield a zero annual rate.
func TestComputeTurnoverAnalysis_ZeroBoundaries(t *testing.T) {
	t.Parallel()
	if got := ComputeTurnoverAnalysis(0, 0, 10000, 20); got.AnnualProfitRate.BasisPoints != 0 {
		t.Errorf("C=0: annual p' = %d, want 0", got.AnnualProfitRate.BasisPoints)
	}
	noTurnover := ComputeTurnoverAnalysis(100, 20, 10000, 0)
	if noTurnover.AnnualProfitRate.BasisPoints != 0 || noTurnover.AnnualSurplusValueRate != 0 {
		t.Errorf("n=0: annual p' = %d, S' = %d, want 0/0",
			noTurnover.AnnualProfitRate.BasisPoints, noTurnover.AnnualSurplusValueRate)
	}
	if noTurnover.SingleTurnoverProfitRate != 2000 {
		t.Errorf("n=0: single-turnover p' = %d, want 2000 (independent of n)",
			noTurnover.SingleTurnoverProfitRate)
	}
}

func TestComputeAnnualProfitRate_CarriesFactors(t *testing.T) {
	t.Parallel()
	r := ComputeAnnualProfitRate(10000, 20, 20, 100)
	if r.SurplusValueRate != 10000 || r.TurnoversTenths != 20 || r.VariableCapital != 20 || r.TotalCapital != 100 {
		t.Errorf("factors not carried: %+v", r)
	}
	if r.BasisPoints != 4000 {
		t.Errorf("bp = %d, want 4000", r.BasisPoints)
	}
}

func TestTurnoverAnalysis_Validate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		a    TurnoverAnalysis
		want error
	}{
		{"valid", TurnoverAnalysis{C: 100, V: 20, SRate: 10000, NTenths: 20}, nil},
		{"negative s'", TurnoverAnalysis{C: 100, V: 20, SRate: -1, NTenths: 20}, ErrNegativeMagnitude},
		{"negative n", TurnoverAnalysis{C: 100, V: 20, SRate: 10000, NTenths: -10}, ErrNegativeMagnitude},
		{"v exceeds C", TurnoverAnalysis{C: 100, V: 120, SRate: 10000, NTenths: 20}, ErrVariableExceedsTotal},
		{"v equals C", TurnoverAnalysis{C: 100, V: 100, SRate: 10000, NTenths: 20}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.a.Validate(); !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestNewTurnoverAnalysisID_Unique(t *testing.T) {
	t.Parallel()
	a, b := NewTurnoverAnalysisID(), NewTurnoverAnalysisID()
	if a == b {
		t.Error("two IDs collided")
	}
	if a.IsZero() || len(string(a)) != 24 {
		t.Errorf("id = %q, want 24 hex chars", a)
	}
}

// §Manchester — the 1871 Manchester cotton-spinnery Marx works through (Vol.
// III Ch. 4, Engels's interpolation): total capital C = £12,500, variable
// capital advanced v = £318, s' = 80/52 = 153 11/13% (≈ 15385 bp), and the
// variable capital turned over "almost exactly 8½" times a year (2,704/318).
// With n carried in tenths (85) the model reproduces Marx's annual rate of
// profit, 33.27% (#526, R-889995). S' = 15385 × 8½ = 130773 bp against Marx's
// 1,307 9/13% (130769 bp): the 4 bp gap comes from rounding s' to whole basis
// points, not from n.
func TestComputeTurnoverAnalysis_Manchester1871(t *testing.T) {
	t.Parallel()
	const (
		c     TotalCapital               = 12500
		v     VariableCapitalPerTurnover = 318
		sRate RateOfSurplusValue         = 15385 // 153 11/13% in basis points
		n     TurnoverTenths             = 85    // Marx's 8½
	)
	a := ComputeTurnoverAnalysis(c, v, sRate, n)

	if got := a.AnnualProfitRate.BasisPoints; got != 3327 {
		t.Errorf("annual p' = %d bp, want 3327 (Marx's 33.27%%; 15385·8½·318/12500)", got)
	}
	if got := int64(a.AnnualSurplusValueRate); got != 130773 {
		t.Errorf("annual S' = %d bp, want 130773 (15385·8½)", got)
	}
	if got := a.SingleTurnoverProfitRate; got != 391 {
		t.Errorf("single-turnover p' = %d bp, want 391 (s'·v/C)", got)
	}
	if got := int64(a.AnnualWages); got != 2703 {
		t.Errorf("annual wage bill vn = %d, want 2703 (318·8½; Marx's £2,704 is 52 weeks × £52)", got)
	}
	if a.AnnualProfitRate.BasisPoints > int64(a.AnnualSurplusValueRate) {
		t.Errorf("annual p' %d must not exceed annual S' %d", a.AnnualProfitRate.BasisPoints, a.AnnualSurplusValueRate)
	}
}

// The old whole-number model floored 8½ to 8 and gave 3131 bp, about 6%
// below Marx; the half-turnover is now carried (#526, R-889995).
func TestComputeTurnoverAnalysis_HalfTurnoverCounts(t *testing.T) {
	t.Parallel()
	eight := ComputeTurnoverAnalysis(12500, 318, 15385, WholeTurnovers(8))
	eightHalf := ComputeTurnoverAnalysis(12500, 318, 15385, 85)
	if eight.AnnualProfitRate.BasisPoints != 3131 {
		t.Errorf("n = 8: annual p' = %d, want 3131", eight.AnnualProfitRate.BasisPoints)
	}
	if eightHalf.AnnualProfitRate.BasisPoints <= eight.AnnualProfitRate.BasisPoints {
		t.Errorf("n = 8½ (%d) should exceed n = 8 (%d)", eightHalf.AnnualProfitRate.BasisPoints, eight.AnnualProfitRate.BasisPoints)
	}
}

func TestCheckTurnoverInputs(t *testing.T) {
	t.Parallel()
	if err := CheckTurnoverInputs(12500, 318, 15385, 85); err != nil {
		t.Errorf("Manchester: %v", err)
	}
	if err := CheckTurnoverInputs(1e17, 1e17, 92, 1); !errors.Is(err, ErrTurnoverOverflow) {
		t.Errorf("rounding headroom: err = %v, want ErrTurnoverOverflow", err)
	}
}

func TestTurnoverTenthsFromVolumeTwo(t *testing.T) {
	t.Parallel()
	if n, err := TurnoverTenthsFromBP(85_000); err != nil || n != 85 {
		t.Errorf("Manchester 8½: %d, %v", n, err)
	}
	// Ch. 16's locomotive works, 4⅙ turnovers, rounds half-up to 42 tenths.
	if n, err := TurnoverTenthsFromBP(41_667); err != nil || n != 42 {
		t.Errorf("4⅙: %d, %v", n, err)
	}
	if _, err := TurnoverTenthsFromBP(-1); err == nil {
		t.Error("negative bp accepted")
	}
	// Capital A: five weeks in Marx's 50-week year, n = 10.
	if n, err := TurnoverTenthsFromTime(turnover.MarxYear, 5*turnover.MinutesPerWeek); err != nil || n != WholeTurnovers(10) {
		t.Errorf("Capital A: %d, %v", n, err)
	}
	if _, err := TurnoverTenthsFromTime(turnover.Year(1), 10); err == nil {
		t.Error("unnamed year accepted")
	}
}
