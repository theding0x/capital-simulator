package revenue

import (
	"errors"
	"testing"
)

// trinitySurplus is the surplus-value s behind trinityFixture.
const trinitySurplus = int64(20)

// trinityFixture builds the Ch. 48 seed trinity. Capital's revenue is the profit
// left after the deduction of rent, 17 (profit of enterprise 12 + interest 5);
// land's is the ground-rent 3. Profit + rent = 17 + 3 = 20 = the one
// surplus-value s. Wages 80 (= variable capital v) represent no surplus-value.
// Revenues 17 + 3 + 80 = 100 = v + s.
func trinityFixture() []RevenueStream {
	return []RevenueStream{
		{Source: RevenueSourceCapital, ApparentRevenue: 17, ActualSource: 17, IsFetishised: true},
		{Source: RevenueSourceLand, ApparentRevenue: 3, ActualSource: 3, IsFetishised: true},
		{Source: RevenueSourceLabour, ApparentRevenue: 80, ActualSource: 0, IsFetishised: true},
	}
}

func TestRevenueSourceKindIsValid(t *testing.T) {
	t.Parallel()
	valid := []RevenueSourceKind{RevenueSourceCapital, RevenueSourceLand, RevenueSourceLabour}
	for _, k := range valid {
		if !k.IsValid() {
			t.Errorf("RevenueSourceKind(%d).IsValid() = false, want true", k)
		}
	}
	for _, k := range []RevenueSourceKind{0, 4, -1} {
		if k.IsValid() {
			t.Errorf("RevenueSourceKind(%d).IsValid() = true, want false", k)
		}
	}
}

func TestSumApparentRevenue(t *testing.T) {
	t.Parallel()
	got := SumApparentRevenue(trinityFixture())
	if want := int64(100); got != want {
		t.Errorf("SumApparentRevenue = %d, want %d", got, want)
	}
	if got := SumApparentRevenue(nil); got != 0 {
		t.Errorf("SumApparentRevenue(nil) = %d, want 0", got)
	}
}

func TestSumActualSource(t *testing.T) {
	t.Parallel()
	got := SumActualSource(trinityFixture())
	if want := int64(20); got != want {
		t.Errorf("SumActualSource = %d, want %d (profit 17 + rent 3 = one s, no double-count)", got, want)
	}
}

func TestVariableCapital(t *testing.T) {
	t.Parallel()
	// Wages (the labour stream's apparent revenue) are the variable capital.
	if got, want := VariableCapital(trinityFixture()), int64(80); got != want {
		t.Errorf("VariableCapital = %d, want %d", got, want)
	}
}

// TestTrinityInvariants asserts the chapter's stated invariants on the seed fixture.
func TestTrinityInvariants(t *testing.T) {
	t.Parallel()
	streams := trinityFixture()
	tf := TrinityFormula{
		TotalApparentRevenue: SumApparentRevenue(streams),
		TotalSurplusValue:    SumActualSource(streams),
	}

	// Invariant 1: total apparent revenue is the sum of the streams' apparent yields.
	if tf.TotalApparentRevenue != SumApparentRevenue(streams) {
		t.Errorf("TotalApparentRevenue = %d, want %d", tf.TotalApparentRevenue, SumApparentRevenue(streams))
	}
	// Invariant 2: total surplus-value is partitioned, not created — sum of actual sources.
	if tf.TotalSurplusValue != SumActualSource(streams) {
		t.Errorf("TotalSurplusValue = %d, want %d", tf.TotalSurplusValue, SumActualSource(streams))
	}
	// Invariant 3: the three revenues are together the newly-created value v + s.
	if got, want := tf.TotalApparentRevenue, NewValue(streams); got != want {
		t.Errorf("apparent revenue = %d, want v + s = %d", got, want)
	}
	// Invariant 4: wages recover only variable capital — no surplus-value.
	for _, s := range streams {
		if s.Source == RevenueSourceLabour && s.ActualSource != 0 {
			t.Errorf("labour stream ActualSource = %d, want 0 (wages are v, not s)", s.ActualSource)
		}
	}
	// Invariant 5: every surface stream is fetishised.
	for _, s := range streams {
		if !s.IsFetishised {
			t.Errorf("stream source %d IsFetishised = false, want true", s.Source)
		}
	}
}

// TestProfitRentPartitionSurplus asserts profit and rent partition one s,
// rather than rent being added on top of profit (the #377 defect).
func TestProfitRentPartitionSurplus(t *testing.T) {
	t.Parallel()
	streams := trinityFixture()
	if got, want := ProfitShare(streams), int64(17); got != want {
		t.Errorf("Profit = %d, want 17 (profit of enterprise 12 + interest 5)", got)
	}
	if got, want := RentShare(streams), int64(3); got != want {
		t.Errorf("RentShare = %d, want 3", got)
	}
	// profit + rent == the single surplus-value s (nothing added on top).
	if got, want := ProfitShare(streams)+RentShare(streams), SumActualSource(streams); got != want {
		t.Errorf("profit+rent = %d, want = s %d", got, want)
	}
}

// TestNewValueAndConservation asserts the load-bearing conservation invariant
// wages + profit + rent ≙ v + s on the faithful fixture.
func TestNewValueAndConservation(t *testing.T) {
	t.Parallel()
	streams := trinityFixture()
	if got, want := VariableCapital(streams)+ProfitShare(streams)+RentShare(streams), NewValue(streams); got != want {
		t.Errorf("wages+profit+rent = %d, want v+s = %d", got, want)
	}
	if got := NewValue(streams); got != 100 {
		t.Errorf("NewValue = %d, want 100 (v 80 + s 20)", got)
	}
	if err := CheckConservation(streams, trinitySurplus); err != nil {
		t.Errorf("CheckConservation(faithful trinity) = %v, want nil", err)
	}
}

// TestCheckConservation_DoubleCountRejected: with s = 20 and rent 3, profit is 17.
// A capital stream of 20 counts the rent twice, whether its actual source is
// given as 17 (the reading before #403) or as 20 (the #377 defect).
func TestCheckConservation_DoubleCountRejected(t *testing.T) {
	t.Parallel()
	trinity := func(apparent, actual, labourActual int64) []RevenueStream {
		return []RevenueStream{
			{Source: RevenueSourceCapital, ApparentRevenue: apparent, ActualSource: actual},
			{Source: RevenueSourceLand, ApparentRevenue: 3, ActualSource: 3},
			{Source: RevenueSourceLabour, ApparentRevenue: 80, ActualSource: labourActual},
		}
	}
	cases := map[string][]RevenueStream{
		"20 apparent, 17 actual":         trinity(20, 17, 0),
		"20 apparent, 20 actual":         trinity(20, 20, 0),
		"part of s unaccounted for":      trinity(12, 12, 0),
		"wages credited with surplus":    trinity(14, 14, 3),
		"offsetting apparent and actual": {{Source: RevenueSourceCapital, ApparentRevenue: 20, ActualSource: 17}, {Source: RevenueSourceLand, ApparentRevenue: 0, ActualSource: 3}, {Source: RevenueSourceLabour, ApparentRevenue: 80}},
	}
	for name, bad := range cases {
		if err := CheckConservation(bad, trinitySurplus); !errors.Is(err, ErrSurplusNotConserved) {
			t.Errorf("%s: CheckConservation = %v, want ErrSurplusNotConserved", name, err)
		}
	}
}

func TestNewIDsUniqueAndHex(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		for _, id := range []string{
			string(NewRevenueStreamID()),
			string(NewTrinityFormulaID()),
			string(NewRevenueFetishFormID()),
		} {
			if len(id) != 24 {
				t.Fatalf("id %q length = %d, want 24", id, len(id))
			}
			if seen[id] {
				t.Fatalf("duplicate id %q", id)
			}
			seen[id] = true
		}
	}
}

// The totals agree (103 − 100 = the rent of 3) but land's revenue is twice the
// part of surplus-value it is: the per-stream check must refuse it.
func TestCheckConservation_PerStreamMismatchRejected(t *testing.T) {
	t.Parallel()
	err := CheckConservation([]RevenueStream{
		{Source: RevenueSourceCapital, ApparentRevenue: 17, ActualSource: 17},
		{Source: RevenueSourceLand, ApparentRevenue: 6, ActualSource: 3},
		{Source: RevenueSourceLabour, ApparentRevenue: 80},
	}, 20)
	if !errors.Is(err, ErrSurplusNotConserved) {
		t.Errorf("err = %v, want ErrSurplusNotConserved", err)
	}
}

// Ch. 48 gives necessary and surplus-labour as 3 and 3 (rate 100%), then 9 and 3
// (33⅓%). The 20 = 5 + 15 split of the other fixtures is illustrative.
func TestRateOfSurplusValueBP_TextFigures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ v, s, want int64 }{{3, 3, 10000}, {9, 3, 3333}} {
		streams := []RevenueStream{
			{Source: RevenueSourceLabour, ApparentRevenue: tc.v},
			{Source: RevenueSourceCapital, ApparentRevenue: tc.s, ActualSource: tc.s},
		}
		if got := RateOfSurplusValueBP(streams); got != tc.want {
			t.Errorf("v %d, s %d: rate = %d, want %d", tc.v, tc.s, got, tc.want)
		}
	}
	if got := RateOfSurplusValueBP(nil); got != 0 {
		t.Errorf("no wages: rate = %d, want 0", got)
	}
}
