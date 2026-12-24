package credit_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Price (Ch. 24): the penny "put out to simple interest" amounts in the same
// time to no more than a few shillings. £100 at 10% for 70 years at simple
// interest is £800, against £78,981.34 compounded (#596, R-e3590e).
func TestSimpleInterestDoesNotCompound(t *testing.T) {
	t.Parallel()
	s, err := credit.NewCompoundInterestSchedule(10_000, 1000, 70, credit.FormSimpleInterest)
	if err != nil {
		t.Fatal(err)
	}
	if s.FinalValue != 80_000 {
		t.Errorf("FinalValue = %d, want 80000 (principal plus 70 x £10)", s.FinalValue)
	}
}

func TestSimpleInterestOverflow(t *testing.T) {
	t.Parallel()
	_, err := credit.NewCompoundInterestSchedule(1<<62, 10_000, 1<<40, credit.FormSimpleInterest)
	if !errors.Is(err, credit.ErrCompoundOverflow) {
		t.Errorf("err = %v, want ErrCompoundOverflow", err)
	}
}

// The last year's claim of a simple-interest schedule is one year's interest on
// the principal: £10 = 1,000 decimal pence = 24,000 labour-minutes.
func TestSimpleInterestLastPeriodClaim(t *testing.T) {
	t.Parallel()
	s, err := credit.NewCompoundInterestSchedule(10_000, 1000, 70, credit.FormSimpleInterest)
	if err != nil {
		t.Fatal(err)
	}
	if err := (credit.AccumulationLimit{WorkdayMinutes: 24_000}).CheckClaim(s); err != nil {
		t.Errorf("claim equal to capacity: %v", err)
	}
	if err := (credit.AccumulationLimit{WorkdayMinutes: 23_999}).CheckClaim(s); !errors.Is(err, credit.ErrClaimExceedsWorkingDay) {
		t.Errorf("err = %v, want ErrClaimExceedsWorkingDay", err)
	}
}

// Ch. 24: the limit is the total working-day and the "number of simultaneously
// exploitable working-days"; only the surplus part of each day can be claimed
// (#596, R-9c7d5f).
func TestAccumulationLimitCountsSurplusLabourOfAllDays(t *testing.T) {
	t.Parallel()
	s, err := credit.NewCompoundInterestSchedule(10_000, 1000, 1, credit.FormCompoundInterest)
	if err != nil {
		t.Fatal(err)
	}
	// Claim 1,000 decimal pence = 24,000 minutes. A 720-minute day, 360 of them
	// necessary, leaves 360 surplus; 10 labourers for 7 days give 25,200.
	l := credit.AccumulationLimit{WorkdayMinutes: 720, NecessaryMinutes: 360, Labourers: 10, WorkingDays: 7}
	if err := l.CheckClaim(s); err != nil {
		t.Errorf("25,200 minutes of surplus-labour should carry the claim: %v", err)
	}
	l.WorkingDays = 6 // 21,600
	if err := l.CheckClaim(s); !errors.Is(err, credit.ErrClaimExceedsWorkingDay) {
		t.Errorf("err = %v, want ErrClaimExceedsWorkingDay", err)
	}
}

func TestAccumulationLimitRejectsImpossibleDay(t *testing.T) {
	t.Parallel()
	s, err := credit.NewCompoundInterestSchedule(10_000, 1000, 1, credit.FormCompoundInterest)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []credit.AccumulationLimit{
		{WorkdayMinutes: -1},
		{WorkdayMinutes: 720, NecessaryMinutes: -1},
		{WorkdayMinutes: 720, NecessaryMinutes: 721},
		{WorkdayMinutes: 720, Labourers: -1},
		{WorkdayMinutes: 720, WorkingDays: -1},
	} {
		if err := l.CheckClaim(s); !errors.Is(err, credit.ErrInvalidAccumulationLimit) {
			t.Errorf("%+v: err = %v, want ErrInvalidAccumulationLimit", l, err)
		}
	}
}

// Spec: MystificationIndex is 0..10000 bp (#596, R-19bcf9).
func TestProfitDivisionBoundsMystificationAndWages(t *testing.T) {
	t.Parallel()
	for _, m := range []credit.MystificationIndex{-1, 10_001} {
		if _, err := credit.NewProfitDivision(2000, 500, credit.FormSeparated, credit.WagesOfSuperintendence{}, m); !errors.Is(err, credit.ErrMystificationOutOfRange) {
			t.Errorf("%d: err = %v, want ErrMystificationOutOfRange", m, err)
		}
	}
	for _, m := range []credit.MystificationIndex{0, 10_000} {
		if _, err := credit.NewProfitDivision(2000, 500, credit.FormSeparated, credit.WagesOfSuperintendence{}, m); err != nil {
			t.Errorf("%d: %v", m, err)
		}
	}
	if _, err := credit.NewProfitDivision(2000, 500, credit.FormSeparated, credit.WagesOfSuperintendence{LabourMinutes: -1}, 0); !errors.Is(err, credit.ErrNegativeWages) {
		t.Errorf("err = %v, want ErrNegativeWages", err)
	}
}

// Ch. 32: revenue destined for consumption "does not by any means become
// capital"; passing it through the bank is not accumulation (#596, R-f0430c).
func TestRevenuePassthroughNeverReadsAsAccumulation(t *testing.T) {
	t.Parallel()
	for _, reinvested := range []bool{true, false} {
		v := credit.CapitalRelease{Cause: credit.CauseRevenuePassthrough, Reinvested: reinvested}.AccumulationVerdict()
		if !strings.HasPrefix(v, "overstates real accumulation") {
			t.Errorf("reinvested=%t: verdict %q", reinvested, v)
		}
	}
}

// Ch. 34 (Hubbard): "a decrease in the quantity of gold raises only the
// interest rate, whereas an increase in the quantity of gold lowers" it
// (#596, R-782345). The figures are illustrative.
func TestInterestRunsCounterToGold(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		gold, rate int64
		want       bool
	}{
		{-500, 300, true}, {500, -300, true}, {-500, -300, false}, {500, 300, false}, {0, 300, false}, {-500, 0, false},
	} {
		a, err := credit.NewCurrencyPrincipleAnalysis(decpence.Pence(tc.gold), 0, tc.rate, false, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := a.InterestRunsCounterToGold(); got != tc.want {
			t.Errorf("gold %d rate %d: got %t, want %t", tc.gold, tc.rate, got, tc.want)
		}
	}
}

// Ch. 28: demand between consumers and dealers predominates in prosperity,
// demand between capitalists in depression (#596, R-46011d).
func TestPredominantCurrencyDemandFollowsTheCycle(t *testing.T) {
	t.Parallel()
	for phase, want := range map[credit.IndustrialCyclePhase]credit.CurrencyFunction{
		credit.PhaseProsperity: credit.FunctionCoin,
		credit.PhaseCrisis:     credit.FunctionCapitalTransfer,
		credit.PhaseInactivity: credit.FunctionCapitalTransfer,
	} {
		got, ok := credit.PredominantCurrencyDemand(phase)
		if !ok || got != want {
			t.Errorf("phase %d: got %d/%t, want %d", phase, got, ok, want)
		}
	}
	for _, phase := range []credit.IndustrialCyclePhase{credit.PhaseRevival, credit.PhaseOverproduction} {
		if _, ok := credit.PredominantCurrencyDemand(phase); ok {
			t.Errorf("phase %d: Ch. 28 gives no ruling", phase)
		}
	}
}

// Ch. 30: commercial credit is limited by the drawers' own reserve capital and
// by the returns themselves (#596, R-642772).
func TestCreditLimitHasReserveAndReturns(t *testing.T) {
	t.Parallel()
	returns, err := credit.NewReturnFlow(90, 180)
	if err != nil {
		t.Fatal(err)
	}
	limit := credit.CreditLimit{ReserveCapital: 100, Returns: returns}
	if !limit.Returns.IsBlocked() {
		t.Error("delayed returns must read as blocked")
	}
	_, err = credit.NewRealCapitalAccumulation("x", credit.PhaseCrisis, credit.AccumulationCorrespondence{},
		credit.CreditLimit{Returns: credit.ReturnFlow{ExpectedDays: -1}}, true, false, "")
	if !errors.Is(err, credit.ErrNegativeReturnDays) {
		t.Errorf("err = %v, want ErrNegativeReturnDays", err)
	}
}
