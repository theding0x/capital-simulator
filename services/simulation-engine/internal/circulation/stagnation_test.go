package circulation_test

import (
	"errors"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// "If this lasts for some time, production is restricted and the entire process
// brought to a halt": the duration of one open block halts, not the number.
func TestStatusAt_HaltsOnDuration(t *testing.T) {
	t.Parallel()
	opened := time.Date(1871, 1, 7, 8, 0, 0, 0, time.UTC)
	ic := circulation.IndustrialCapital{StagnationToleranceTicks: 3}
	block := []circulation.StageBlock{{Stage: circulation.StageMoney, OpenedAt: opened}}
	for _, tc := range []struct {
		after time.Duration
		want  circulation.IndustrialCapitalStatus
	}{
		{0, circulation.StatusActive},
		{3 * circulation.StagnationTick, circulation.StatusActive},
		{3*circulation.StagnationTick + time.Second, circulation.StatusHalted},
	} {
		if got := ic.StatusAt(block, opened.Add(tc.after)); got != tc.want {
			t.Errorf("after %v: status %s, want %s", tc.after, got, tc.want)
		}
	}
	closed := opened.Add(time.Hour)
	block[0].ClosedAt = &closed
	if got := ic.StatusAt(block, opened.Add(1000*time.Hour)); got != circulation.StatusActive {
		t.Errorf("closed block: status %s, want active", got)
	}
}

// The Spinning Mill's three weekly cohorts, £1,000 of yarn-money, £3,000 in
// production, £1,000 awaiting sale: all three stages are occupied at once.
func TestDistributionFromParts_Coexistence(t *testing.T) {
	t.Parallel()
	parts := []circulation.CapitalPart{
		{Pence: 100000, Stage: circulation.StageMoney},
		{Pence: 300000, Stage: circulation.StageProduction},
		{Pence: 100000, Stage: circulation.StageCommodity},
	}
	sd, err := circulation.DistributionFromParts(parts, 500000)
	if err != nil {
		t.Fatal(err)
	}
	if sd.MoneyPence != 100000 || sd.ProductionPence != 300000 || sd.CommodityPence != 100000 {
		t.Errorf("distribution = %+v", sd)
	}
	if _, err := circulation.DistributionFromParts(parts[:2], 500000); !errors.Is(err, circulation.ErrPartsIncomplete) {
		t.Errorf("incomplete parts: err = %v", err)
	}
}

// Only the elements of productive capital tie money up or set it free; a
// revaluation of the output does neither.
func TestApplyValueRevolution_Affecting(t *testing.T) {
	t.Parallel()
	for _, a := range []circulation.ValueRevolutionAffecting{circulation.AffectingOutput} {
		for _, d := range []circulation.Pence{5000, -5000} {
			res, err := circulation.ApplyValueRevolution(circulation.ValueRevolutionEvent{Affecting: a, DirectionPence: d})
			if err != nil || res.TiedUp != nil || res.SetFree != nil {
				t.Errorf("%s %d: %+v, %v; want no money-capital record", a, d, res, err)
			}
		}
	}
	res, err := circulation.ApplyValueRevolution(circulation.ValueRevolutionEvent{Affecting: circulation.AffectingLabourPower, DirectionPence: 5000})
	if err != nil || res.TiedUp == nil {
		t.Errorf("labour-power rise: %+v, %v; want tied up", res, err)
	}
	if _, err := circulation.ApplyValueRevolution(circulation.ValueRevolutionEvent{DirectionPence: 1}); !errors.Is(err, circulation.ErrUnknownAffecting) {
		t.Errorf("no affecting: err = %v", err)
	}
}

// £4,000 of fixed capital over ten years: £3,600 + £400 after the first, and
// nothing more once the fund holds the whole.
func TestSinkingFund_PreservesMagnitude(t *testing.T) {
	t.Parallel()
	sf := circulation.SinkingFund{FixedCapitalPence: 400000, LifetimeYears: 10, AnnualPaymentPence: 40000}
	for year := 1; year <= 10; year++ {
		var err error
		if sf, err = sf.Tick(); err != nil {
			t.Fatal(err)
		}
		if year == 1 && (sf.AccumulatedPence != 40000 || sf.UndepreciatedPence() != 360000) {
			t.Fatalf("year 1: fund %d, fixed %d", sf.AccumulatedPence, sf.UndepreciatedPence())
		}
		if sf.AccumulatedPence+sf.UndepreciatedPence() != 400000 {
			t.Fatalf("year %d: magnitude not preserved", year)
		}
	}
	got, err := sf.Tick()
	if !errors.Is(err, circulation.ErrSinkingFundComplete) || got.AccumulatedPence != 400000 {
		t.Errorf("11th tick: %d, %v", got.AccumulatedPence, err)
	}
	uneven := circulation.SinkingFund{FixedCapitalPence: 100, LifetimeYears: 3, AnnualPaymentPence: 33}
	if err := uneven.Validate(); !errors.Is(err, circulation.ErrSinkingFundMismatch) {
		t.Errorf("33 x 3 != 100: err = %v", err)
	}
}

func TestValidateSupplyDemandInput(t *testing.T) {
	t.Parallel()
	oc := circulation.OrganicComposition{ConstantPence: 80000, VariablePence: 20000}
	if err := circulation.ValidateSupplyDemandInput(oc, 20000); err != nil {
		t.Errorf("80c+20v+20s: %v", err)
	}
	if err := circulation.ValidateSupplyDemandInput(oc, -1); !errors.Is(err, circulation.ErrBadSupplyDemand) {
		t.Errorf("negative surplus: %v", err)
	}
}
