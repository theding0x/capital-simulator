package tendency

import (
	"encoding/hex"
	"errors"
	"math"
	"slices"
	"testing"
)

// --- §I InternalContradiction / ContradictionKind ---

// TestContradictionKind_IsValid asserts all four named kinds are valid, an
// unknown string is invalid, and each const's string value is exactly the
// snake_case the spec names.
func TestContradictionKind_IsValid(t *testing.T) {
	t.Parallel()

	valid := map[ContradictionKind]string{
		KindFallingRateRisingMass:                  "falling_rate_rising_mass",
		KindOverproductionUnderConsumption:         "overproduction_underconsumption",
		KindOveraccumulationRelativeOverpopulation: "overaccumulation_relative_overpopulation",
		KindConcentrationCentralisation:            "concentration_centralisation",
	}
	for k, want := range valid {
		if !k.IsValid() {
			t.Errorf("%q.IsValid() = false, want true", k)
		}
		if string(k) != want {
			t.Errorf("kind string = %q, want %q", string(k), want)
		}
		if k.Description() == "" {
			t.Errorf("%q.Description() is empty, want a gloss", k)
		}
	}

	for _, bad := range []ContradictionKind{"", "usury", "Falling_Rate_Rising_Mass", "crisis"} {
		if bad.IsValid() {
			t.Errorf("%q.IsValid() = true, want false", bad)
		}
		if bad.Description() != "" {
			t.Errorf("%q.Description() = %q, want empty", bad, bad.Description())
		}
	}
}

// TestNewInternalContradiction_Coexistent covers §I: a contradiction built with
// KindFallingRateRisingMass is coexistent, and so are all four valid kinds.
func TestNewInternalContradiction_Coexistent(t *testing.T) {
	t.Parallel()

	c, err := NewInternalContradiction(KindFallingRateRisingMass, "Marx §I")
	if err != nil {
		t.Fatalf("NewInternalContradiction(falling_rate_rising_mass): %v", err)
	}
	if !c.IsCoexistent {
		t.Error("IsCoexistent = false, want true for falling_rate_rising_mass (§I)")
	}
	if c.Kind != KindFallingRateRisingMass {
		t.Errorf("Kind = %q, want %q", c.Kind, KindFallingRateRisingMass)
	}
	if c.Note != "Marx §I" {
		t.Errorf("Note = %q, want %q", c.Note, "Marx §I")
	}
	// Constructor assigns no ID or timestamp — the store does that.
	if !c.ID.IsZero() {
		t.Errorf("ID = %q, want empty (store assigns it)", c.ID)
	}
	if !c.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero (store assigns it)", c.CreatedAt)
	}

	for _, k := range []ContradictionKind{
		KindFallingRateRisingMass,
		KindOverproductionUnderConsumption,
		KindOveraccumulationRelativeOverpopulation,
		KindConcentrationCentralisation,
	} {
		got, err := NewInternalContradiction(k, "")
		if err != nil {
			t.Fatalf("NewInternalContradiction(%q): %v", k, err)
		}
		if !got.IsCoexistent {
			t.Errorf("%q: IsCoexistent = false, want true (all four kinds coexist)", k)
		}
	}
}

// TestNewInternalContradiction_InvalidKind returns ErrInvalidContradictionKind
// for an unknown kind.
func TestNewInternalContradiction_InvalidKind(t *testing.T) {
	t.Parallel()
	if _, err := NewInternalContradiction(ContradictionKind("usury"), ""); !errors.Is(err, ErrInvalidContradictionKind) {
		t.Errorf("unknown kind: err = %v, want ErrInvalidContradictionKind", err)
	}
	if _, err := NewInternalContradiction(ContradictionKind(""), ""); !errors.Is(err, ErrInvalidContradictionKind) {
		t.Errorf("empty kind: err = %v, want ErrInvalidContradictionKind", err)
	}
}

// --- §II Overproduction ---

// TestOverproduction_UnrealisedValue covers the subtraction, plus a
// zero/negative boundary. The figures are illustrative; Ch. 15 gives none.
func TestOverproduction_UnrealisedValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		excess  int64
		realisn int64
		want    int64
	}{
		{"50000/40000", 50000, 40000, 10000},
		{"all realised", 40000, 40000, 0},
		{"over-realised (negative)", 40000, 50000, -10000},
		{"zero", 0, 0, 0},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := Overproduction{ExcessCommodityValue: tc.excess, RealisableValue: tc.realisn}
			if got := o.UnrealisedValue(); got != tc.want {
				t.Errorf("UnrealisedValue() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestOverproduction_Validate covers the happy path and the negative-magnitude
// boundary, and confirms the constructor surfaces the same.
func TestOverproduction_Validate(t *testing.T) {
	t.Parallel()

	ok := Overproduction{ExcessCommodityValue: 50000, RealisableValue: 40000}
	if err := ok.Validate(); err != nil {
		t.Errorf("valid overproduction: err = %v, want nil", err)
	}

	for _, neg := range []Overproduction{
		{ExcessCommodityValue: -1, RealisableValue: 40000},
		{ExcessCommodityValue: 50000, RealisableValue: -1},
	} {
		if err := neg.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
			t.Errorf("%+v: err = %v, want ErrNegativeMagnitude", neg, err)
		}
	}

	o, err := ComputeOverproduction(50000, 40000)
	if err != nil {
		t.Fatalf("ComputeOverproduction: %v", err)
	}
	if o.UnrealisedValue() != 10000 {
		t.Errorf("UnrealisedValue() = %d, want 10000", o.UnrealisedValue())
	}
	if _, err := ComputeOverproduction(-1, 40000); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("ComputeOverproduction(-1,...): err = %v, want ErrNegativeMagnitude", err)
	}
}

// --- §III Overaccumulation ---

// TestOveraccumulation_AbsoluteAndShortfall covers §III: IsAbsolute is true when
// the actual rate on the excess capital is ≤ 0, and ShortfallBP is the signed
// gap between the average and actual rates.
func TestOveraccumulation_AbsoluteAndShortfall(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		excess       int64
		average      int64
		actual       int64
		wantAbsolute bool
		wantShortBP  int64
	}{
		{"relative (actual 1000 < average 2000)", 100000, 2000, 1000, false, 1000},
		{"absolute (actual 0)", 100000, 2000, 0, true, 2000},
		{"at par (actual == average)", 100000, 2000, 2000, false, 0},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := Overaccumulation{ExcessCapital: tc.excess, AverageProfitRate: tc.average, ActualProfitRate: tc.actual}
			if got := o.IsAbsolute(); got != tc.wantAbsolute {
				t.Errorf("IsAbsolute() = %v, want %v", got, tc.wantAbsolute)
			}
			if got := o.ShortfallBP(); got != tc.wantShortBP {
				t.Errorf("ShortfallBP() = %d, want %d", got, tc.wantShortBP)
			}
		})
	}
}

// TestOveraccumulation_Validate covers the happy path and the negative-magnitude
// boundary, and confirms the constructor surfaces the same.
func TestOveraccumulation_Validate(t *testing.T) {
	t.Parallel()

	ok := Overaccumulation{ExcessCapital: 100000, AverageProfitRate: 2000, ActualProfitRate: 1000}
	if err := ok.Validate(); err != nil {
		t.Errorf("valid overaccumulation: err = %v, want nil", err)
	}

	for _, neg := range []Overaccumulation{
		{ExcessCapital: -1, AverageProfitRate: 2000, ActualProfitRate: 1000},
		{ExcessCapital: 100000, AverageProfitRate: -1, ActualProfitRate: 1000},
	} {
		if err := neg.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
			t.Errorf("%+v: err = %v, want ErrNegativeMagnitude", neg, err)
		}
	}

	o, err := ComputeOveraccumulation(100000, 2000, 1000)
	if err != nil {
		t.Fatalf("ComputeOveraccumulation: %v", err)
	}
	if o.ShortfallBP() != 1000 || o.IsAbsolute() {
		t.Errorf("computed = shortfall %d absolute %v, want 1000/false", o.ShortfallBP(), o.IsAbsolute())
	}
	// §III: the increased capital produces "no more, or even less, profit than
	// capital C before its expansion by ΔC": the rate on the excess may be negative.
	less, err := ComputeOveraccumulation(100000, 2000, -500)
	if err != nil {
		t.Fatalf("ComputeOveraccumulation(negative rate): %v", err)
	}
	if !less.IsAbsolute() || less.ShortfallBP() != 2500 {
		t.Errorf("negative rate = shortfall %d absolute %v, want 2500/true", less.ShortfallBP(), less.IsAbsolute())
	}
}

// --- §IV CapitalConcentration ---

// TestCapitalConcentration_FinalCAndPath covers §IV: a capital grows by its
// profit less the revenue consumed, p′·C − revenue, and by nothing more.
func TestCapitalConcentration_FinalCAndPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		c    CapitalConcentration
		want []int64
	}{
		{
			"half the profit consumed",
			CapitalConcentration{InitialC: 1000000, ProfitRate: 2000, RevenueShare: 5000, Periods: 3},
			[]int64{1000000, 1100000, 1210000, 1331000},
		},
		// Ch. 15: "If the mass of the capital = 1,000 and the added labour =
		// 100, the reproduced capital = 1,100. If the mass = 100 and the added
		// labour = 20, the reproduced capital = 120 ... yet more can be
		// accumulated out of 100 than out of 20."
		{"1,000 at p′ 10%", CapitalConcentration{InitialC: 1000, ProfitRate: 1000, Periods: 1}, []int64{1000, 1100}},
		{"100 at p′ 20%", CapitalConcentration{InitialC: 100, ProfitRate: 2000, Periods: 1}, []int64{100, 120}},
		{
			"whole profit consumed is simple reproduction",
			CapitalConcentration{InitialC: 1000, ProfitRate: 2000, RevenueShare: 10000, Periods: 2},
			[]int64{1000, 1000, 1000},
		},
		{"no profit", CapitalConcentration{InitialC: 1000, Periods: 1}, []int64{1000, 1000}},
		{
			"profit and accumulation truncate",
			CapitalConcentration{InitialC: 999, ProfitRate: 1000, RevenueShare: 5000, Periods: 1},
			[]int64{999, 1048},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := tc.c.Path()
			if !slices.Equal(path, tc.want) {
				t.Errorf("Path() = %v, want %v", path, tc.want)
			}
			if got := tc.c.FinalC(); got != tc.want[len(tc.want)-1] {
				t.Errorf("FinalC() = %d, want %d", got, tc.want[len(tc.want)-1])
			}
		})
	}
}

// TestCapitalConcentration_Validate covers the happy path, the magnitude and
// revenue-share boundaries, and the Periods<1 invariant.
func TestCapitalConcentration_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                           string
		initialC, rate, share, periods int64
		want                           error
	}{
		{"valid", 1000000, 2000, 5000, 3, nil},
		{"all consumed", 1000000, 2000, 10000, 3, nil},
		{"negative capital", -1, 2000, 5000, 3, ErrNegativeMagnitude},
		{"negative rate", 1000000, -1, 5000, 3, ErrNegativeMagnitude},
		{"negative share", 1000000, 2000, -1, 3, ErrNegativeMagnitude},
		{"negative periods", 1000000, 2000, 5000, -1, ErrNegativeMagnitude},
		{"share beyond the profit", 1000000, 2000, 10001, 3, ErrInvalidRevenueShare},
		{"zero periods", 1000000, 2000, 5000, 0, ErrInvalidPeriods},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := ComputeCapitalConcentration(tc.initialC, tc.rate, tc.share, tc.periods)
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// --- §IV CapitalCentralisation ---

// TestCapitalCentralisation_ResultingCapital covers §IV: absorbing 10 capitals
// of 100,000 each yields a centralised capital of 1,000,000.
func TestCapitalCentralisation_ResultingCapital(t *testing.T) {
	t.Parallel()
	c := CapitalCentralisation{AbsorbedCapitals: 10, AbsorbedSize: 100000}
	if got := c.ResultingCapital(); got != 1000000 {
		t.Errorf("ResultingCapital() = %d, want 1000000", got)
	}

	// Boundary: zero absorbed capitals → zero result.
	zero := CapitalCentralisation{AbsorbedCapitals: 0, AbsorbedSize: 100000}
	if got := zero.ResultingCapital(); got != 0 {
		t.Errorf("ResultingCapital() = %d, want 0 for zero absorbed", got)
	}
}

// TestCapitalCentralisation_Validate covers the happy path and the
// negative-magnitude boundary, and confirms the constructor surfaces the same.
func TestCapitalCentralisation_Validate(t *testing.T) {
	t.Parallel()

	ok := CapitalCentralisation{AbsorbedCapitals: 10, AbsorbedSize: 100000}
	if err := ok.Validate(); err != nil {
		t.Errorf("valid centralisation: err = %v, want nil", err)
	}

	for _, neg := range []CapitalCentralisation{
		{AbsorbedCapitals: -1, AbsorbedSize: 100000},
		{AbsorbedCapitals: 10, AbsorbedSize: -1},
	} {
		if err := neg.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
			t.Errorf("%+v: err = %v, want ErrNegativeMagnitude", neg, err)
		}
	}

	c, err := ComputeCapitalCentralisation(10, 100000)
	if err != nil {
		t.Fatalf("ComputeCapitalCentralisation: %v", err)
	}
	if c.ResultingCapital() != 1000000 {
		t.Errorf("ResultingCapital() = %d, want 1000000", c.ResultingCapital())
	}
	if _, err := ComputeCapitalCentralisation(-1, 100000); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("ComputeCapitalCentralisation(neg): err = %v, want ErrNegativeMagnitude", err)
	}
}

// --- Crisis ---

// TestNewCrisis_WritesDownConstantCapitalOnly covers the §crisis fixture: for
// 80c + 20v + 10s a 30% writedown leaves 56c + 20v, so p′ rises from 1000 bp to
// 10/76 = 1316 bp. Writing down v as well would give 10/70 = 1429 bp (#610).
func TestNewCrisis_WritesDownConstantCapitalOnly(t *testing.T) {
	t.Parallel()
	c, err := NewCrisis(30, 80, 20, 10)
	if err != nil {
		t.Fatalf("NewCrisis(30, 80, 20, 10): %v", err)
	}
	want := Crisis{
		ConstantCapitalWritedown: 30,
		ConstantCapital:          80,
		VariableCapital:          20,
		SurplusValue:             10,
		PreCrisisProfitRate:      1000,
		PostCrisisProfitRate:     1316,
	}
	// The constructor assigns no ID or timestamp: the store does.
	if c != want {
		t.Errorf("NewCrisis = %+v, want %+v", c, want)
	}
}

func TestNewCrisis_Rates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name               string
		writedown, c, v, s int64
		wantPre, wantPost  int64
	}{
		{"84c+16v+8s, w=20", 20, 84, 16, 8, 800, 962},  // 8/83.2 = 961.54
		{"88c+12v+6s, w=50", 50, 88, 12, 6, 600, 1071}, // 6/56 = 1071.43
		{"half rounds up", 50, 3999, 1, 1, 3, 5},       // 2.5, then 1/2000.5 = 4.9988
		{"no constant capital: nothing to write down", 30, 0, 100, 50, 5000, 5000},
		{"no surplus-value: nothing to restore", 30, 80, 20, 0, 0, 0},
		{"no variable capital", 50, 100, 0, 10, 1000, 2000},
		{"c + v beyond int64", 50, math.MaxInt64, math.MaxInt64, math.MaxInt64, 5000, 6667},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewCrisis(tc.writedown, tc.c, tc.v, tc.s)
			if err != nil {
				t.Fatalf("NewCrisis: %v", err)
			}
			if got.PreCrisisProfitRate != tc.wantPre || got.PostCrisisProfitRate != tc.wantPost {
				t.Errorf("rates = %d -> %d, want %d -> %d",
					got.PreCrisisProfitRate, got.PostCrisisProfitRate, tc.wantPre, tc.wantPost)
			}
		})
	}
}

func TestNewCrisis_Invalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name               string
		writedown, c, v, s int64
		want               error
	}{
		{"writedown 0", 0, 80, 20, 10, ErrInvalidWritedown},
		{"writedown 100", 100, 80, 20, 10, ErrInvalidWritedown},
		{"writedown -1", -1, 80, 20, 10, ErrInvalidWritedown},
		{"negative c", 30, -80, 100, 10, ErrNegativeMagnitude},
		{"negative v", 30, 80, -20, 10, ErrNegativeMagnitude},
		{"negative s", 30, 80, 20, -10, ErrNegativeMagnitude},
		{"no capital advanced", 30, 0, 0, 10, ErrNoCapitalAdvanced},
		{"rate beyond int64", 30, 1, 0, math.MaxInt64, ErrRateOutOfRange},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewCrisis(tc.writedown, tc.c, tc.v, tc.s); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
	// 1 and 99 are the inclusive bounds.
	for _, w := range []int64{1, 99} {
		if _, err := NewCrisis(w, 80, 20, 10); err != nil {
			t.Errorf("writedown %d: err = %v, want nil", w, err)
		}
	}
}

// --- ID constructors ---

// TestNewCrisisID_HexUnique asserts crisis IDs are non-empty, valid hex, 24 chars
// (96 bits), and unique across a batch.
func TestNewCrisisID_HexUnique(t *testing.T) {
	t.Parallel()
	seen := make(map[CrisisID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewCrisisID()
		if id.IsZero() {
			t.Fatal("NewCrisisID returned the empty id")
		}
		if len(string(id)) != 24 {
			t.Fatalf("id %q has len %d, want 24 hex chars", id, len(string(id)))
		}
		if _, err := hex.DecodeString(string(id)); err != nil {
			t.Fatalf("id %q is not valid hex: %v", id, err)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id generated: %q", id)
		}
		seen[id] = struct{}{}
	}
}

// TestNewInternalContradictionID_HexUnique mirrors the crisis ID test for the
// contradiction ID constructor.
func TestNewInternalContradictionID_HexUnique(t *testing.T) {
	t.Parallel()
	seen := make(map[InternalContradictionID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewInternalContradictionID()
		if id.IsZero() {
			t.Fatal("NewInternalContradictionID returned the empty id")
		}
		if len(string(id)) != 24 {
			t.Fatalf("id %q has len %d, want 24 hex chars", id, len(string(id)))
		}
		if _, err := hex.DecodeString(string(id)); err != nil {
			t.Fatalf("id %q is not valid hex: %v", id, err)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id generated: %q", id)
		}
		seen[id] = struct{}{}
	}
}

// Ch. 15 §I: 50c + 50v becomes 75c + 25v at s' = 100%; 1,000 yields 500 and
// 4,000 yields 1,000. Coexistence follows from those figures.
func TestNewRateMassInternalContradiction(t *testing.T) {
	t.Parallel()
	rm := ComputeRateMassContradiction(1_000, 5000, 4_000, 2500)
	if rm.OldMass != 500 || rm.NewMass != 1_000 {
		t.Fatalf("masses = %d, %d; want 500, 1000", rm.OldMass, rm.NewMass)
	}
	c := NewRateMassInternalContradiction(rm, "§I")
	if c.Kind != KindFallingRateRisingMass || !c.IsCoexistent {
		t.Errorf("kind, coexistent = %q, %v", c.Kind, c.IsCoexistent)
	}
	// The same capital at the lower rate: the mass falls with the rate.
	if NewRateMassInternalContradiction(ComputeRateMassContradiction(1_000, 5000, 1_000, 2500), "").IsCoexistent {
		t.Error("IsCoexistent = true though the mass fell")
	}
}

// Ch. 15 §III: "If a total capital of 1,000 yielded a profit of 100, and after
// being increased to 1,500 still yielded 100", the added 500 sets no further
// surplus-value in motion.
func TestOveraccumulation_AddedCapitalYieldsNothing(t *testing.T) {
	t.Parallel()
	before := ComputeFallingProfitRateLaw(900, 100, 10000)
	after := ComputeFallingProfitRateLaw(1400, 100, 10000)
	if before.ProfitRate != 1000 || after.ProfitRate != 667 {
		t.Fatalf("rates = %d, %d; want 1000, 667", before.ProfitRate, after.ProfitRate)
	}
	over := ComputeAbsoluteOveraccumulation(500, after.SurplusValue-before.SurplusValue)
	if !over.IsAbsolute {
		t.Error("IsAbsolute = false, want true")
	}
}
