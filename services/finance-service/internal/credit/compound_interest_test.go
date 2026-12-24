package credit_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// TestNewCompoundInterestSchedule_PriceStyle_Illustrative is a scaled
// illustration of Dr. Price's series, not Marx's figure: Marx gives a penny put out
// at our Saviour's birth at 5% compound interest, which no integer pence model
// can carry (see the next two tests). A principal of 10000 base units at 5% for 100
// periods stands in for it, to show the series' shape.
func TestNewCompoundInterestSchedule_PriceStyle_Illustrative(t *testing.T) {
	t.Parallel()

	sched, err := credit.NewCompoundInterestSchedule(10000, 500, 100, credit.FormCompoundInterest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.Principal != 10000 {
		t.Errorf("Principal: got %d, want 10000", sched.Principal)
	}
	if sched.RateBP != 500 {
		t.Errorf("RateBP: got %d, want 500", sched.RateBP)
	}
	if sched.PeriodYears != 100 {
		t.Errorf("PeriodYears: got %d, want 100", sched.PeriodYears)
	}
	if sched.NewValueCreated != 0 {
		t.Errorf("NewValueCreated: got %d, want 0 (fetish form invariant)", sched.NewValueCreated)
	}
	if sched.FinalValue <= sched.Principal {
		t.Errorf("FinalValue %d must exceed Principal %d", sched.FinalValue, sched.Principal)
	}
	// 10000 * 1.05^100 ≈ 1,315,126 (integer iteration) — verify exact value.
	if sched.FinalValue != 1315126 {
		t.Errorf("FinalValue: got %d, want 1315126 (10000@5%%×100yr integer compound)", sched.FinalValue)
	}
}

// TestNewCompoundInterestSchedule_PricePennyNeverGrowsInIntegerPence: Marx's
// penny, at 5%, earns 0.05 of a penny a period, which rounds away; in integer
// pence the penny stays a penny. That is why the Price example is shown by
// scaled principal and by overflow, not by the literal penny.
func TestNewCompoundInterestSchedule_PricePennyNeverGrowsInIntegerPence(t *testing.T) {
	t.Parallel()

	sched, err := credit.NewCompoundInterestSchedule(1, 500, 100, credit.FormCompoundInterest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.FinalValue != 1 {
		t.Errorf("FinalValue: got %d, want 1", sched.FinalValue)
	}
}

// TestNewCompoundInterestSchedule_PriceHorizonOverflows: carried over Price's
// span of about two thousand years the series leaves every int64 magnitude.
// Marx's point is that the growth "mocks all the powers of the imagination";
// the model reports the departure instead of wrapping.
func TestNewCompoundInterestSchedule_PriceHorizonOverflows(t *testing.T) {
	t.Parallel()

	_, err := credit.NewCompoundInterestSchedule(10000, 500, 2000, credit.FormCompoundInterest)
	if !errors.Is(err, credit.ErrCompoundOverflow) {
		t.Errorf("err = %v, want ErrCompoundOverflow", err)
	}
}

// TestNewCompoundInterestSchedule_ChildHundredPoundsAtTenPercent: Ch. 24 quotes
// Josiah Child, that £100 at 10% would produce in 70 years £102,400. Annual
// compounding of £100 at 10% for 70 years gives 1.1^70 = about 789.8 times the
// principal, £78,981.34, not £102,400: Child's figure reckons a doubling every
// seven years (ten doublings, a factor 1,024), about 10.4% a year. The
// model's value is pinned here and the gap to Marx's quoted figure is the point.
func TestNewCompoundInterestSchedule_ChildHundredPoundsAtTenPercent(t *testing.T) {
	t.Parallel()

	// £100 = 10000 decimal pence.
	sched, err := credit.NewCompoundInterestSchedule(10000, 1000, 70, credit.FormCompoundInterest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.FinalValue != 7898134 {
		t.Errorf("FinalValue: got %d, want 7898134 (£78,981.34, annual 10%% compound)", sched.FinalValue)
	}
	if sched.FinalValue == 10240000 {
		t.Error("FinalValue must not equal Child's £102,400 (10,240,000 decimal pence): that is a doubling every seven years, not 10% a year")
	}
}

// TestNewCompoundInterestSchedule_PittSinkingFund_Illustrative: the £250,000 is
// Marx's (Pitt's law "ordered the accumulation of £250,000"); the 5% rate and
// the ten-year term are illustrative, since Marx gives neither. His target,
// that with the expired annuities the fund should have grown to £4,000,000
// annually, is quoted, not computed.
func TestNewCompoundInterestSchedule_PittSinkingFund_Illustrative(t *testing.T) {
	t.Parallel()

	// £250,000 at 5% compound for 10 periods — verifying growth direction.
	sched, err := credit.NewCompoundInterestSchedule(25_000_000, 500, 10, credit.FormMM)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.FinalValue <= 25_000_000 {
		t.Errorf("FinalValue %d must exceed Principal 25000000", sched.FinalValue)
	}
	if sched.NewValueCreated != 0 {
		t.Errorf("NewValueCreated must be 0, got %d", sched.NewValueCreated)
	}
	// £250,000 is 25,000,000 decimal pence; * 1.05^10 (integer iteration) — verify exact value.
	if sched.FinalValue != 40722366 {
		t.Errorf("FinalValue: got %d, want 40722366 (250000@5%%×10yr integer compound)", sched.FinalValue)
	}
}

// TestCheckProfitPresupposed_FivePercentNeedsFifteen: Ch. 24 note 1, "the
// interest of 5% presupposes a rate of profit of 15%"; as accumulation lowers
// the rate of profit toward 10% it still holds, and it fails once profit falls
// to the interest rate.
func TestCheckProfitPresupposed_FivePercentNeedsFifteen(t *testing.T) {
	t.Parallel()

	sched, err := credit.NewCompoundInterestSchedule(10000, 500, 10, credit.FormCompoundInterest)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		profitBP int64
		ok       bool
	}{
		{1500, true}, // Marx's 15%
		{1000, true}, // the fallen 10%
		{501, true},  // just above the interest rate
		{500, false}, // profit equal to the interest: nothing left for enterprise
		{400, false}, // below it
		{0, false},
	} {
		err := sched.CheckProfitPresupposed(tc.profitBP)
		if tc.ok && err != nil {
			t.Errorf("profit %d bp: unexpected %v", tc.profitBP, err)
		}
		if !tc.ok && !errors.Is(err, credit.ErrInterestExceedsProfit) {
			t.Errorf("profit %d bp: err = %v, want ErrInterestExceedsProfit", tc.profitBP, err)
		}
	}
}

// TestAccumulationLimit_CheckClaim_WorkingDayCapsCompoundClaim: the claim of
// the last period must be coverable by surplus-labour. A Pitt-style schedule
// (last-period claim 1,939,160 decimal pence, 46,539,840 labour-minutes) passes a
// large day; the Price-style 100-year schedule (62,625 pence, 1,503,000
// minutes) fails a 24-hour day of 1,440 minutes.
func TestAccumulationLimit_CheckClaim_WorkingDayCapsCompoundClaim(t *testing.T) {
	t.Parallel()

	pitt, err := credit.NewCompoundInterestSchedule(25_000_000, 500, 10, credit.FormMM)
	if err != nil {
		t.Fatal(err)
	}
	price, err := credit.NewCompoundInterestSchedule(10000, 500, 100, credit.FormCompoundInterest)
	if err != nil {
		t.Fatal(err)
	}
	if err := (credit.AccumulationLimit{WorkdayMinutes: 100_000_000}).CheckClaim(pitt); err != nil {
		t.Errorf("Pitt-style claim against a large day: %v", err)
	}
	if err := (credit.AccumulationLimit{WorkdayMinutes: 46_539_840}).CheckClaim(pitt); err != nil {
		t.Errorf("claim equal to the day is within it: %v", err)
	}
	if err := (credit.AccumulationLimit{WorkdayMinutes: 46_539_839}).CheckClaim(pitt); !errors.Is(err, credit.ErrClaimExceedsWorkingDay) {
		t.Errorf("claim one minute above the day: err = %v, want ErrClaimExceedsWorkingDay", err)
	}
	if err := (credit.AccumulationLimit{WorkdayMinutes: 1440}).CheckClaim(price); !errors.Is(err, credit.ErrClaimExceedsWorkingDay) {
		t.Errorf("Price-style claim against 1,440 minutes: err = %v, want ErrClaimExceedsWorkingDay", err)
	}
}

// TestNewCompoundInterestSchedule_SinglePeriod verifies one-period compound
// equals principal × (1 + rate).
func TestNewCompoundInterestSchedule_SinglePeriod(t *testing.T) {
	t.Parallel()

	// 10000 pence at 10% (1000 bp) for 1 period → 11000.
	sched, err := credit.NewCompoundInterestSchedule(10000, 1000, 1, credit.FormSimpleInterest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.FinalValue != 11000 {
		t.Errorf("FinalValue: got %d, want 11000", sched.FinalValue)
	}
}

// TestNewCompoundInterestSchedule_ValidationErrors tests invariant enforcement.
func TestNewCompoundInterestSchedule_ValidationErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		principal   int64
		rateBP      int64
		periodYears int64
		wantErr     error
	}{
		{"zero principal", 0, 500, 10, credit.ErrNonPositivePrincipal},
		{"negative principal", -1, 500, 10, credit.ErrNonPositivePrincipal},
		{"zero rate", 1000, 0, 10, credit.ErrNonPositiveRateBP},
		{"negative rate", 1000, -100, 10, credit.ErrNonPositiveRateBP},
		{"zero periods", 1000, 500, 0, credit.ErrNonPositivePeriodYears},
		{"negative periods", 1000, 500, -1, credit.ErrNonPositivePeriodYears},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := credit.NewCompoundInterestSchedule(decpence.Pence(tc.principal), tc.rateBP, tc.periodYears, credit.FormCompoundInterest)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if err != tc.wantErr {
				t.Errorf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// TestNewCompoundInterestSchedule_FetishFormValidated (#581, R-329157): Ch. 24
// grades three forms of the capital fetish (simple interest, compound
// interest, M—M′). Any other fetish_form is refused.
func TestNewCompoundInterestSchedule_FetishFormValidated(t *testing.T) {
	t.Parallel()

	for _, form := range []credit.FetishForm{credit.FormSimpleInterest, credit.FormCompoundInterest, credit.FormMM} {
		if _, err := credit.NewCompoundInterestSchedule(100000, 500, 1, form); err != nil {
			t.Errorf("form %d: unexpected error %v", form, err)
		}
	}
	for _, form := range []credit.FetishForm{0, -1, 4, 99} {
		if _, err := credit.NewCompoundInterestSchedule(100000, 500, 1, form); !errors.Is(err, credit.ErrInvalidFetishForm) {
			t.Errorf("form %d: err = %v, want ErrInvalidFetishForm", form, err)
		}
	}
}

// TestNewCompoundInterestID_Format verifies IDs are 24-char hex strings.
func TestNewCompoundInterestID_Format(t *testing.T) {
	t.Parallel()

	id := credit.NewCompoundInterestID()
	if len(string(id)) != 24 {
		t.Errorf("CompoundInterestID length: got %d, want 24", len(string(id)))
	}
	for _, c := range string(id) {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("non-hex character %q in ID %s", c, id)
		}
	}
}

// TestNewCompoundInterestSchedule_NewValueCreatedAlwaysZero verifies the fetish
// invariant holds for all valid inputs.
func TestNewCompoundInterestSchedule_NewValueCreatedAlwaysZero(t *testing.T) {
	t.Parallel()

	sched, err := credit.NewCompoundInterestSchedule(1000, 500, 20, credit.FormMM)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sched.NewValueCreated != 0 {
		t.Errorf("NewValueCreated must always be 0, got %d", sched.NewValueCreated)
	}
}
