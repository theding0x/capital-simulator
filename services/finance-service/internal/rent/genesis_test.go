// Package rent — unit tests for Vol. III Ch. 47 (Genesis of Capitalist Ground-Rent)
// domain types and pure functions.
//
// Fixtures drawn from Marx, Capital Vol. III Ch. 47:
//   - Historical rent stages 1–4: labour-rent, product-rent, money-rent,
//     capitalist ground-rent (Marx's own ordering).
//   - Small peasant proprietor: conflates rent, profit, and wages into one
//     undifferentiated income. Marx gives no figures; splits are illustrative.
package rent

import (
	"errors"
	"testing"
)

// ── RentFormStage.IsValid ─────────────────────────────────────────────────────

// TestRentFormStageIsValid: stages 1–4 are valid; 0 and 5 are out-of-range.
func TestRentFormStageIsValid(t *testing.T) {
	t.Parallel()

	valid := []RentFormStage{
		RentFormLabour,
		RentFormProduct,
		RentFormMoney,
		RentFormCapitalist,
	}
	for _, s := range valid {
		if !s.IsValid() {
			t.Errorf("RentFormStage(%d).IsValid() = false, want true", s)
		}
	}

	invalid := []RentFormStage{0, 5}
	for _, s := range invalid {
		if s.IsValid() {
			t.Errorf("RentFormStage(%d).IsValid() = true, want false", s)
		}
	}
}

// ── ComputeTotalIncome ────────────────────────────────────────────────────────

// TestComputeTotalIncome: peasant's undifferentiated income = rent+profit+wages.
func TestComputeTotalIncome(t *testing.T) {
	t.Parallel()

	cases := []struct {
		rent, profit, wages int64
		want                int64
	}{
		{3333, 1667, 5000, 10000}, // illustrative split of the whole income
		{0, 0, 0, 0},              // degenerate: zero income
		{10, 20, 30, 60},          // proportional scaling
	}

	for _, tc := range cases {
		got := ComputeTotalIncome(tc.rent, tc.profit, tc.wages)
		if got != tc.want {
			t.Errorf("ComputeTotalIncome(%d,%d,%d) = %d, want %d",
				tc.rent, tc.profit, tc.wages, got, tc.want)
		}
	}
}

// ── Stage ordering & Validate guards ──────────────────────────────────────────

// Rent forms are historically ordered labour(1) < product(2) < money(3) <
// capitalist(4); the capitalist stage is terminal.
func TestRentFormStage_Ordering(t *testing.T) {
	t.Parallel()
	if !(RentFormLabour < RentFormProduct &&
		RentFormProduct < RentFormMoney &&
		RentFormMoney < RentFormCapitalist) {
		t.Error("rent form stages are not strictly ordered 1<2<3<4")
	}
	if RentFormCapitalist != 4 {
		t.Errorf("capitalist ground-rent stage = %d, want 4 (terminal)", RentFormCapitalist)
	}
}

// RentHistoricalForm.Validate accepts defined stages and rejects out-of-range ones.
func TestRentHistoricalForm_Validate(t *testing.T) {
	t.Parallel()
	if err := (RentHistoricalForm{Stage: RentFormMoney}).Validate(); err != nil {
		t.Errorf("money-rent form should validate, got %v", err)
	}
	if err := (RentHistoricalForm{Stage: 0}).Validate(); err != ErrInvalidRentFormStage {
		t.Errorf("stage 0 → %v, want ErrInvalidRentFormStage", err)
	}
}

// HistoricalRentTransition.Validate enforces a strictly progressive, well-formed
// transition: forward steps pass; stationary, regressive, and out-of-range fail.
func TestHistoricalRentTransition_Validate(t *testing.T) {
	t.Parallel()
	if err := (HistoricalRentTransition{FromStage: RentFormLabour, ToStage: RentFormMoney}).Validate(); err != nil {
		t.Errorf("progressive transition should validate, got %v", err)
	}
	if err := (HistoricalRentTransition{FromStage: RentFormMoney, ToStage: RentFormMoney}).Validate(); err != ErrRentTransitionNotProgressive {
		t.Errorf("stationary transition → %v, want ErrRentTransitionNotProgressive", err)
	}
	if err := (HistoricalRentTransition{FromStage: RentFormCapitalist, ToStage: RentFormLabour}).Validate(); err != ErrRentTransitionNotProgressive {
		t.Errorf("regressive transition → %v, want ErrRentTransitionNotProgressive", err)
	}
	if err := (HistoricalRentTransition{FromStage: 0, ToStage: RentFormMoney}).Validate(); err != ErrInvalidRentFormStage {
		t.Errorf("invalid from-stage → %v, want ErrInvalidRentFormStage", err)
	}
}

// ── ID constructors ───────────────────────────────────────────────────────────

// TestCh47NewIDsDistinct: each New*ID returns a 24-char hex string and two
// successive calls differ.
func TestCh47NewIDsDistinct(t *testing.T) {
	t.Parallel()

	// RentHistoricalFormID
	id1 := NewRentHistoricalFormID()
	id2 := NewRentHistoricalFormID()
	if len(string(id1)) != 24 {
		t.Errorf("NewRentHistoricalFormID: len = %d, want 24", len(string(id1)))
	}
	if id1 == id2 {
		t.Error("NewRentHistoricalFormID: two consecutive calls returned identical IDs")
	}

	// HistoricalRentTransitionID
	tid1 := NewHistoricalRentTransitionID()
	tid2 := NewHistoricalRentTransitionID()
	if len(string(tid1)) != 24 {
		t.Errorf("NewHistoricalRentTransitionID: len = %d, want 24", len(string(tid1)))
	}
	if tid1 == tid2 {
		t.Error("NewHistoricalRentTransitionID: two consecutive calls returned identical IDs")
	}

	// SmallPeasantProductionID
	pid1 := NewSmallPeasantProductionID()
	pid2 := NewSmallPeasantProductionID()
	if len(string(pid1)) != 24 {
		t.Errorf("NewSmallPeasantProductionID: len = %d, want 24", len(string(pid1)))
	}
	if pid1 == pid2 {
		t.Error("NewSmallPeasantProductionID: two consecutive calls returned identical IDs")
	}
}

// ── ThreeClassSeparation (Ch. 47: capitalist rent presupposes three classes) ──

// TestThreeClassSeparation: distinct landowner, capitalist and labourer pass;
// the small peasant proprietor, who is all three, does not.
func TestThreeClassSeparation(t *testing.T) {
	t.Parallel()
	ok := ThreeClassSeparation{LandownerID: "landlord", CapitalistID: "farmer", LabourerID: "labourer"}
	if err := ok.Validate(); err != nil {
		t.Fatalf("separated classes rejected: %v", err)
	}
	bad := []ThreeClassSeparation{
		{LandownerID: "same", CapitalistID: "same", LabourerID: "labourer"},
		{LandownerID: "peasant", CapitalistID: "peasant", LabourerID: "peasant"},
		{LandownerID: "a", CapitalistID: "b", LabourerID: "a"},
		{LandownerID: "a", CapitalistID: "", LabourerID: "c"},
	}
	for _, sep := range bad {
		if err := sep.Validate(); !errors.Is(err, ErrClassesNotSeparated) {
			t.Errorf("%+v: got %v, want ErrClassesNotSeparated", sep, err)
		}
	}
}

// TestRentHistoricalForm_CapitalistStageRequiresSeparation: only stage 4 needs
// the three-class check.
func TestRentHistoricalForm_CapitalistStageRequiresSeparation(t *testing.T) {
	t.Parallel()
	sep := &ThreeClassSeparation{LandownerID: "landlord", CapitalistID: "farmer", LabourerID: "labourer"}
	same := &ThreeClassSeparation{LandownerID: "x", CapitalistID: "x", LabourerID: "labourer"}
	cap4 := RentHistoricalForm{Stage: RentFormCapitalist, SurplusForm: SurplusFormSurplusProfit}
	if err := cap4.ValidateWithClasses(sep); err != nil {
		t.Errorf("separated stage 4: %v", err)
	}
	if err := cap4.ValidateWithClasses(same); !errors.Is(err, ErrClassesNotSeparated) {
		t.Errorf("landowner==capitalist: got %v", err)
	}
	if err := cap4.ValidateWithClasses(nil); !errors.Is(err, ErrClassesNotSeparated) {
		t.Errorf("missing classes: got %v", err)
	}
	if err := (RentHistoricalForm{Stage: RentFormLabour}).ValidateWithClasses(nil); err != nil {
		t.Errorf("stage 1 needs no classes: %v", err)
	}
}

// TestHistoricalRentTransition_OutcomeBranch: money-rent forks into capitalist
// tenancy (to stage 4) or peasant freehold (no further rent form); no other
// transition has a branch (Ch. 47, section IV).
func TestHistoricalRentTransition_OutcomeBranch(t *testing.T) {
	t.Parallel()
	const tenancy, freehold = OutcomeCapitalistTenancy, OutcomePeasantFreehold
	cases := []struct {
		name     string
		from, to RentFormStage
		branch   string
		want     error
	}{
		{"money to tenancy", 3, 4, tenancy, nil},
		{"money to capitalist, unnamed", 3, 4, "", nil},
		{"money to freehold", 3, RentFormNone, freehold, nil},
		{"labour to product", 1, 2, "", nil},
		{"freehold is not capitalist rent", 3, 4, freehold, ErrOutcomeBranchOnlyAtMoneyRent},
		{"freehold from product-rent", 2, RentFormNone, freehold, ErrOutcomeBranchOnlyAtMoneyRent},
		{"freehold on labour to product", 1, 2, freehold, ErrOutcomeBranchOnlyAtMoneyRent},
		{"tenancy on labour to product", 1, 2, tenancy, ErrOutcomeBranchOnlyAtMoneyRent},
		{"no rent form without naming freehold", 3, RentFormNone, "", ErrInvalidRentFormStage},
		{"unknown branch", 3, 4, "metayer", ErrInvalidOutcomeBranch},
	}
	for _, tc := range cases {
		err := HistoricalRentTransition{FromStage: tc.from, ToStage: tc.to, OutcomeBranch: tc.branch}.Validate()
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}

// TestHistoricalRentTransition_WithDefaultOutcome: only money-rent to capitalist
// rent gets a branch by default.
func TestHistoricalRentTransition_WithDefaultOutcome(t *testing.T) {
	t.Parallel()
	got := HistoricalRentTransition{FromStage: 3, ToStage: 4}.WithDefaultOutcome()
	if got.OutcomeBranch != OutcomeCapitalistTenancy {
		t.Errorf("3->4: branch = %q", got.OutcomeBranch)
	}
	if got := (HistoricalRentTransition{FromStage: 1, ToStage: 2}).WithDefaultOutcome(); got.OutcomeBranch != "" {
		t.Errorf("1->2: branch = %q, want empty", got.OutcomeBranch)
	}
}

// TestSmallPeasantProduction_Validate: components are shares of 10000 bp, and
// IsConflated holds iff one person is owner, capitalist and labourer. The splits
// are illustrative.
func TestSmallPeasantProduction_Validate(t *testing.T) {
	t.Parallel()
	one := ThreeClassSeparation{LandownerID: "peasant", CapitalistID: "peasant", LabourerID: "peasant"}
	tenant := ThreeClassSeparation{LandownerID: "landlord", CapitalistID: "peasant", LabourerID: "peasant"}
	mk := func(sep ThreeClassSeparation, r, p, w int64, conflated bool) SmallPeasantProduction {
		return SmallPeasantProduction{
			ThreeClassSeparation: sep, RentComponentBP: r, ProfitComponentBP: p, WagesComponentBP: w,
			TotalIncomeBP: r + p + w, IsConflated: conflated,
		}
	}
	wrongTotal := mk(one, 3333, 1667, 5000, true)
	wrongTotal.TotalIncomeBP = 9999
	cases := []struct {
		name string
		in   SmallPeasantProduction
		want error
	}{
		{"proprietor", mk(one, 3333, 1667, 5000, true), nil},
		{"small tenant is not conflated", mk(tenant, 3333, 1667, 5000, false), nil},
		{"proprietor must be conflated", mk(one, 3333, 1667, 5000, false), ErrConflationMismatch},
		{"tenant cannot be conflated", mk(tenant, 3333, 1667, 5000, true), ErrConflationMismatch},
		{"shares of six, not bp", mk(one, 2, 1, 3, true), ErrInvalidPeasantIncome},
		{"over the whole", mk(one, 5000, 5000, 1, true), ErrInvalidPeasantIncome},
		{"negative", mk(one, -1, 5001, 5000, true), ErrInvalidPeasantIncome},
		{"total disagrees", wrongTotal, ErrInvalidPeasantIncome},
		{"unnamed", mk(ThreeClassSeparation{}, 3333, 1667, 5000, false), ErrPeasantClassesMissing},
	}
	for _, tc := range cases {
		if err := tc.in.Validate(); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}
