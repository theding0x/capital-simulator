package surplus_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/surplus"
)

var (
	rate100 = surplus.SurplusValueRate{SurplusLabour: 6, NecessaryLabour: 6}
	rate200 = surplus.SurplusValueRate{SurplusLabour: 12, NecessaryLabour: 6}
)

func outlay(label string, c surplus.ConstantCapital, v surplus.VariableCapital) surplus.CapitalOutlay {
	return surplus.CapitalOutlay{Label: label, Constant: c, Variable: v}
}

// Ch.11 §3: employing 1,000 spinners needs more raw material and spindles than
// 100, but "The value of these additional means of production ... may rise,
// fall, remain unaltered". At 3s. a spinner and 100%, ten times the variable
// capital gives ten times the surplus-value. (Marx gives no constant capital;
// the figures here are illustrative and deliberately out of proportion.)
func TestProduceByCapitals_Ch11SpinnersTenTimesTheVariableTenTimesTheSurplus(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate100, []surplus.CapitalOutlay{
		outlay("100 spinners", 150, 300),
		outlay("1,000 spinners", 9000, 3000),
	})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	if got.Capitals[0].Surplus != 300 || got.Capitals[1].Surplus != 3000 {
		t.Errorf("surplus = %d and %d, want 300 and 3000", got.Capitals[0].Surplus, got.Capitals[1].Surplus)
	}
	if got.TotalVariable != 3300 || got.TotalSurplus != 3300 || got.TotalNewValue != 6600 {
		t.Errorf("totals = v %d, s %d, new value %d; want 3300, 3300, 6600",
			got.TotalVariable, got.TotalSurplus, got.TotalNewValue)
	}
}

// Ch.11 §3: "whether the latter is to the former as 1:2 or 1:10 or 1:x, the law
// just laid down is not affected". Two capitals with the same variable part but
// constant parts in the ratios 2:1 and 10:1 produce the same value and surplus
// though their outlays differ (300 against 1,100).
func TestProduceByCapitals_Ch11AnyCompositionSameVariableSameSurplus(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate100, []surplus.CapitalOutlay{
		outlay("c:v = 2:1", 200, 100),
		outlay("c:v = 10:1", 1000, 100),
	})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	for _, p := range got.Capitals {
		if p.Surplus != 100 || p.NewValue != 200 {
			t.Errorf("%s: surplus %d, new value %d; want 100 and 200", p.Label, p.Surplus, p.NewValue)
		}
	}
	if o0, o1 := got.Capitals[0].Constant+surplus.ConstantCapital(got.Capitals[0].Variable),
		got.Capitals[1].Constant+surplus.ConstantCapital(got.Capitals[1].Variable); o0 != 300 || o1 != 1100 {
		t.Errorf("outlays = %d and %d, want 300 and 1100", o0, o1)
	}
}

// Ch.11 §3: the law "clearly contradicts all experience based on appearance":
// a cotton spinner, with "much constant and little variable capital", would
// seem to pocket no less than a baker, with the reverse. Marx gives no figures,
// so these are illustrative equal outlays of 1,100: the law says the baker
// produces nine times the surplus-value.
func TestProduceByCapitals_Ch11SpinnerAndBakerEqualOutlayUnequalSurplus(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate100, []surplus.CapitalOutlay{
		outlay("cotton spinner", 1000, 100),
		outlay("baker", 200, 900),
	})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	spinner, baker := got.Capitals[0], got.Capitals[1]
	if spinner.Surplus != 100 || baker.Surplus != 900 {
		t.Errorf("surplus = %d and %d, want 100 and 900", spinner.Surplus, baker.Surplus)
	}
	if spinner.Label != "cotton spinner" || baker.Label != "baker" {
		t.Errorf("labels = %q and %q, want them kept in order", spinner.Label, baker.Label)
	}
}

// At a rate of 200% every capital's surplus doubles and the proportions between
// the capitals are unchanged.
func TestProduceByCapitals_RateDoublesEverySurplusDoubles(t *testing.T) {
	t.Parallel()
	outlays := []surplus.CapitalOutlay{outlay("a", 1000, 100), outlay("b", 200, 900), outlay("c", 0, 450)}
	one, err := surplus.ProduceByCapitals(rate100, outlays)
	if err != nil {
		t.Fatalf("100%%: %v", err)
	}
	two, err := surplus.ProduceByCapitals(rate200, outlays)
	if err != nil {
		t.Fatalf("200%%: %v", err)
	}
	for i := range outlays {
		if two.Capitals[i].Surplus != 2*one.Capitals[i].Surplus {
			t.Errorf("%s: surplus %d at 200%%, want twice %d", outlays[i].Label, two.Capitals[i].Surplus, one.Capitals[i].Surplus)
		}
	}
}

// Direct proportion: a.Surplus x V_b == b.Surplus x V_a for every pair, when
// the divisions are exact.
func TestProduceByCapitals_SurplusVariesDirectlyAsVariableCapital(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{
		outlay("a", 17, 3), outlay("b", 9000, 30), outlay("c", 1, 999), outlay("d", 0, 12),
	})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	for i, a := range got.Capitals {
		for j, b := range got.Capitals {
			if int64(a.Surplus)*int64(b.Variable) != int64(b.Surplus)*int64(a.Variable) {
				t.Errorf("capitals %d and %d: %d x %d != %d x %d", i, j, a.Surplus, b.Variable, b.Surplus, a.Variable)
			}
		}
	}
}

// The means of production re-appear in the product but create no value: moving
// any capital's constant part changes nothing that is produced.
func TestProduceByCapitals_ConstantCapitalNeverEntersTheProduct(t *testing.T) {
	t.Parallel()
	base, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("a", 10, 100), outlay("b", 10, 250)})
	if err != nil {
		t.Fatalf("base: %v", err)
	}
	moved, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("a", 9_999_999, 100), outlay("b", 0, 250)})
	if err != nil {
		t.Fatalf("moved: %v", err)
	}
	for i := range base.Capitals {
		if base.Capitals[i].Surplus != moved.Capitals[i].Surplus || base.Capitals[i].NewValue != moved.Capitals[i].NewValue {
			t.Errorf("capital %d: produce changed with the constant part: %+v vs %+v", i, base.Capitals[i], moved.Capitals[i])
		}
	}
	if base.TotalSurplus != moved.TotalSurplus || base.TotalNewValue != moved.TotalNewValue || base.TotalVariable != moved.TotalVariable {
		t.Errorf("totals changed with the constant part: %+v vs %+v", base, moved)
	}
}

// Ch.11 §3: a capital with no variable part has nothing to set living labour in
// motion, so by the law it creates no new value at all.
func TestProduceByCapitals_NoVariableCapitalNoSurplus(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("all machinery", 5000, 0)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	if p := got.Capitals[0]; p.Surplus != 0 || p.NewValue != 0 {
		t.Errorf("surplus %d, new value %d; want both 0", p.Surplus, p.NewValue)
	}
}

// New value is v + s: c re-appears but is not part of what labour newly creates.
func TestProduceByCapitals_NewValueIsVariablePlusSurplus(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("a", 40, 3), outlay("b", 7, 111)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	var sum int64
	for _, p := range got.Capitals {
		if p.NewValue != int64(p.Variable)+int64(p.Surplus) {
			t.Errorf("%s: new value %d != v %d + s %d", p.Label, p.NewValue, p.Variable, p.Surplus)
		}
		sum += p.NewValue
	}
	if got.TotalNewValue != sum {
		t.Errorf("TotalNewValue = %d, want %d", got.TotalNewValue, sum)
	}
}

// The total is the sum of the parts, and equals MassByRate over the total
// variable capital when every part divides exactly.
func TestProduceByCapitals_TotalAgreesWithMassByRate(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("a", 1, 100), outlay("b", 2, 250), outlay("c", 3, 5)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	if want := surplus.MassByRate(rate200, got.TotalVariable); got.TotalSurplus != want {
		t.Errorf("TotalSurplus = %d, want MassByRate(rate, %d) = %d", got.TotalSurplus, got.TotalVariable, want)
	}
}

// Each part is rounded half-up (not truncated), so at a rate of 1/2 a variable
// capital of 1 yields a surplus of 1 (0.5 rounds up) and of 3 yields 2 (1.5).
func TestProduceByCapitals_PartsRoundHalfUp(t *testing.T) {
	t.Parallel()
	half := surplus.SurplusValueRate{SurplusLabour: 1, NecessaryLabour: 2}
	got, err := surplus.ProduceByCapitals(half, []surplus.CapitalOutlay{outlay("a", 0, 1), outlay("b", 0, 3), outlay("c", 0, 2)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	for i, want := range []surplus.SurplusValueMass{1, 2, 1} {
		if got.Capitals[i].Surplus != want {
			t.Errorf("v=%d: surplus %d, want %d", got.Capitals[i].Variable, got.Capitals[i].Surplus, want)
		}
	}
}

// Each capital's surplus is exactly MassByRate of its own variable capital, with
// exact and inexact divisions alike, so the two cannot drift apart.
func TestProduceByCapitals_EachPartIsMassByRateOfItsVariable(t *testing.T) {
	t.Parallel()
	for _, rate := range []surplus.SurplusValueRate{
		rate100, rate200,
		{SurplusLabour: 1, NecessaryLabour: 2},
		{SurplusLabour: 1, NecessaryLabour: 3},
		{SurplusLabour: 7, NecessaryLabour: 9},
	} {
		got, err := surplus.ProduceByCapitals(rate, []surplus.CapitalOutlay{
			outlay("a", 0, 1), outlay("b", 5, 3), outlay("c", 9, 10), outlay("d", 1, 11), outlay("e", 2, 999),
		})
		if err != nil {
			t.Fatalf("%+v: %v", rate, err)
		}
		for _, p := range got.Capitals {
			if want := surplus.MassByRate(rate, p.Variable); p.Surplus != want {
				t.Errorf("rate %+v, v=%d: surplus %d, want MassByRate = %d", rate, p.Variable, p.Surplus, want)
			}
		}
	}
}

// Each part is rounded half-up on its own, so with inexact divisions the sum of
// the parts can differ from rounding the whole once: by at most half a unit per
// capital, and the bound is reached. At a rate of 1/2, two capitals of v = 1
// give parts of 1 + 1 = 2 where the whole (v = 2) gives 1.
func TestProduceByCapitals_RoundingDifferenceWithinHalfAUnitPerCapital(t *testing.T) {
	t.Parallel()
	half := surplus.SurplusValueRate{SurplusLabour: 1, NecessaryLabour: 2}
	got, err := surplus.ProduceByCapitals(half, []surplus.CapitalOutlay{outlay("a", 0, 1), outlay("b", 0, 1)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	whole := surplus.MassByRate(half, got.TotalVariable)
	if got.TotalSurplus != 2 || whole != 1 {
		t.Fatalf("sum of parts %d, whole %d; want 2 and 1", got.TotalSurplus, whole)
	}
	diff := int64(got.TotalSurplus) - int64(whole)
	if 2*diff > int64(len(got.Capitals)) {
		t.Errorf("rounding difference %d exceeds half a unit per capital (%d capitals)", diff, len(got.Capitals))
	}

	// A sweep of other rates and splits never exceeds the bound either.
	for n := int64(1); n <= 7; n++ {
		for s := int64(0); s <= 9; s++ {
			rate := surplus.SurplusValueRate{SurplusLabour: s, NecessaryLabour: n}
			outlays := []surplus.CapitalOutlay{outlay("a", 0, 1), outlay("b", 0, 2), outlay("c", 0, 5), outlay("d", 0, 13)}
			r, err := surplus.ProduceByCapitals(rate, outlays)
			if err != nil {
				t.Fatalf("%+v: %v", rate, err)
			}
			d := int64(surplus.MassByRate(rate, r.TotalVariable)) - int64(r.TotalSurplus)
			if d < 0 {
				d = -d
			}
			if 2*d > int64(len(r.Capitals)) {
				t.Errorf("rate %d/%d: difference %d exceeds half a unit per capital", s, n, d)
			}
		}
	}
}

// A very large constant capital beside a normal variable part changes nothing
// and must not trip any overflow check: c is never summed or multiplied.
func TestProduceByCapitals_HugeConstantCapitalIsHarmless(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(rate100, []surplus.CapitalOutlay{outlay("a", math.MaxInt64, 10), outlay("b", math.MaxInt64, 20)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	if got.TotalSurplus != 30 || got.TotalNewValue != 60 {
		t.Errorf("totals = s %d, new value %d; want 30 and 60", got.TotalSurplus, got.TotalNewValue)
	}
}

// The 24-hour-limit-safe variable capital for a rate of 200% (12/6) is
// MaxInt64/12: exactly that passes, one more overflows v x surplus labour.
func TestProduceByCapitals_OverflowGuardIsExactAtTheBoundary(t *testing.T) {
	t.Parallel()
	limit := surplus.VariableCapital(math.MaxInt64 / 12)
	if _, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("at the limit", 0, limit)}); err != nil {
		t.Errorf("v = MaxInt64/12 should be accepted: %v", err)
	}
	if _, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("one over", 0, limit+1)}); !errors.Is(err, surplus.ErrCapitalOverflow) {
		t.Errorf("v = MaxInt64/12 + 1: err = %v, want ErrCapitalOverflow", err)
	}
}

// Negative parts are rejected before any arithmetic, so the error does not
// depend on where in the slice an oversized capital sits.
func TestProduceByCapitals_NegativeIsReportedBeforeOverflow(t *testing.T) {
	t.Parallel()
	_, err := surplus.ProduceByCapitals(rate200, []surplus.CapitalOutlay{outlay("huge", 0, math.MaxInt64), outlay("negative", 0, -1)})
	if !errors.Is(err, surplus.ErrNegativeCapital) {
		t.Errorf("err = %v, want ErrNegativeCapital", err)
	}
}

func TestProduceByCapitals_Rejects(t *testing.T) {
	t.Parallel()
	ok := []surplus.CapitalOutlay{outlay("a", 1, 1)}
	for _, tc := range []struct {
		name    string
		rate    surplus.SurplusValueRate
		outlays []surplus.CapitalOutlay
		want    error
	}{
		{"no capitals", rate100, nil, surplus.ErrNoCapitals},
		{"empty slice", rate100, []surplus.CapitalOutlay{}, surplus.ErrNoCapitals},
		{"negative constant", rate100, []surplus.CapitalOutlay{outlay("a", -1, 1)}, surplus.ErrNegativeCapital},
		{"negative variable", rate100, []surplus.CapitalOutlay{outlay("a", 1, -1)}, surplus.ErrNegativeCapital},
		{"variable times surplus labour overflows", rate200, []surplus.CapitalOutlay{outlay("a", 0, math.MaxInt64)}, surplus.ErrCapitalOverflow},
		{"total variable capital overflows", surplus.SurplusValueRate{NecessaryLabour: 6},
			[]surplus.CapitalOutlay{outlay("a", 0, math.MaxInt64), outlay("b", 0, 1)}, surplus.ErrCapitalOverflow},
		{"new value overflows", surplus.SurplusValueRate{SurplusLabour: 1, NecessaryLabour: 1},
			[]surplus.CapitalOutlay{outlay("a", 0, math.MaxInt64/2+1)}, surplus.ErrCapitalOverflow},
		// At 1/1 each capital's v, s and v+s fit, and so do the totals of v and s,
		// but the total of v+s (6v) does not.
		{"total new value overflows", surplus.SurplusValueRate{SurplusLabour: 1, NecessaryLabour: 1},
			[]surplus.CapitalOutlay{outlay("a", 0, math.MaxInt64/4), outlay("b", 0, math.MaxInt64/4), outlay("c", 0, math.MaxInt64/4)}, surplus.ErrCapitalOverflow},
		// At 1000/1 each surplus (1e18) fits, but ten of them (1e19) do not.
		{"total surplus overflows", surplus.SurplusValueRate{SurplusLabour: 1000, NecessaryLabour: 1},
			[]surplus.CapitalOutlay{
				outlay("1", 0, 1e15), outlay("2", 0, 1e15), outlay("3", 0, 1e15), outlay("4", 0, 1e15), outlay("5", 0, 1e15),
				outlay("6", 0, 1e15), outlay("7", 0, 1e15), outlay("8", 0, 1e15), outlay("9", 0, 1e15), outlay("10", 0, 1e15),
			}, surplus.ErrCapitalOverflow},
		{"rate exceeds the 24-hour day", surplus.SurplusValueRate{SurplusLabour: 1000, NecessaryLabour: 500}, ok, surplus.ErrExceedsWorkdayLimit},
		{"rate labours overflow when added", surplus.SurplusValueRate{SurplusLabour: math.MaxInt64, NecessaryLabour: math.MaxInt64}, ok, surplus.ErrExceedsWorkdayLimit},
		{"no necessary labour", surplus.SurplusValueRate{SurplusLabour: 6}, ok, surplus.ErrInvalidRate},
		{"negative necessary labour", surplus.SurplusValueRate{SurplusLabour: 6, NecessaryLabour: -6}, ok, surplus.ErrInvalidRate},
		{"negative surplus labour", surplus.SurplusValueRate{SurplusLabour: -1, NecessaryLabour: 6}, ok, surplus.ErrInvalidRate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := surplus.ProduceByCapitals(tc.rate, tc.outlays); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// A rate of 0% (no surplus labour) is valid: every surplus is 0 and the new
// value is the variable capital alone.
func TestProduceByCapitals_ZeroRateIsValid(t *testing.T) {
	t.Parallel()
	got, err := surplus.ProduceByCapitals(surplus.SurplusValueRate{NecessaryLabour: 6}, []surplus.CapitalOutlay{outlay("a", 5, 40)})
	if err != nil {
		t.Fatalf("ProduceByCapitals: %v", err)
	}
	if p := got.Capitals[0]; p.Surplus != 0 || p.NewValue != 40 {
		t.Errorf("surplus %d, new value %d; want 0 and 40", p.Surplus, p.NewValue)
	}
}
