package observatory

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func seedRun() *Run {
	return &Run{economy: newEconomy(simulation.NewAbodeState(), []circulation.FieldCapital{{
		ID: "ic1", TotalPence: 300000, MoneyPence: 300000, SurplusPence: 60000, CostPricePence: 240000,
	}})}
}

func TestRunAdvanceIncrementsTickGrowsFieldAndSeries(t *testing.T) {
	t.Parallel()
	r := seedRun()
	r.Advance(3)
	snap := r.Snapshot()
	if snap.Tick != 3 {
		t.Fatalf("Tick = %d, want 3", snap.Tick)
	}
	if len(snap.Periods) != 4 { // the opening, two later periods and the present
		t.Fatalf("len(Periods) = %d, want 4", len(snap.Periods))
	}
	if snap.Field[0].TotalPence <= 300000 {
		t.Fatalf("field did not accumulate: %d", snap.Field[0].TotalPence)
	}
}

func TestRunAdvanceZeroIsNoOp(t *testing.T) {
	t.Parallel()
	r := seedRun()
	r.Advance(0)
	snap := r.Snapshot()
	if snap.Tick != 0 || len(snap.Periods) != 1 {
		t.Fatalf("Advance(0) changed state: tick=%d periods=%d", snap.Tick, len(snap.Periods))
	}
}

func TestRunAdvanceClampsAndCapsSeries(t *testing.T) {
	t.Parallel()
	r := seedRun()
	for i := 0; i < 11; i++ {
		r.Advance(1000) // each call clamps to maxAdvancePerPoll
	}
	snap := r.Snapshot()
	if len(snap.Periods) > maxSeries {
		t.Fatalf("len(Periods) = %d, want <= %d", len(snap.Periods), maxSeries)
	}
	if snap.Tick != int64(11*maxAdvancePerPoll) {
		t.Fatalf("Tick = %d, want %d", snap.Tick, 11*maxAdvancePerPoll)
	}
}

func TestRunApplyLeversClampsAndPersistsInSession(t *testing.T) {
	t.Parallel()
	r := seedRun()
	over := int64(999999)
	abode := r.ApplyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &over})
	if abode.SurplusRateBaseBP != 100000 {
		t.Fatalf("returned SurplusRateBaseBP = %d, want clamped 100000", abode.SurplusRateBaseBP)
	}
	if got := r.Snapshot().Abode.SurplusRateBaseBP; got != 100000 {
		t.Fatalf("snapshot SurplusRateBaseBP = %d, want 100000", got)
	}
}

// The rail, the centre and the falling-rate chart must show one rate.
func TestRunSeriesEndsWithThePresent(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	for i := 0; i < 9; i++ {
		r.Advance(maxAdvancePerPoll)
		snap := r.Snapshot()
		series := snap.Distribution.DistSeries
		last := series[len(series)-1]
		if last.Period != snap.Tick || last.PprimeBP != snap.GeneralRateBP || last.ProfitMassPence != snap.SumSurplus {
			t.Fatalf("last point %+v disagrees with tick %d, p′ %d, S %d", last, snap.Tick, snap.GeneralRateBP, snap.SumSurplus)
		}
		law := snap.Periods[len(snap.Periods)-1]
		if law.Period != snap.Tick || law.RateOfExploitationBP != snap.Readout.RateOfExploitationBP {
			t.Fatalf("last law period %+v disagrees with the readout at tick %d", law, snap.Tick)
		}
		if snap.Distribution.GeneralRateBP != snap.GeneralRateBP {
			t.Fatalf("Vol. III rate %d ≠ aggregate %d", snap.Distribution.GeneralRateBP, snap.GeneralRateBP)
		}
		if want := min(snap.Tick+1, maxSeries); int64(len(series)) != want {
			t.Fatalf("series has %d points at tick %d, want %d", len(series), snap.Tick, want)
		}
	}
}

func TestRunLeversActWhilePaused(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	before := r.Snapshot()
	double := before.Abode.SurplusRateBaseBP * 2
	r.ApplyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &double})
	after := r.Snapshot()
	if after.Tick != before.Tick {
		t.Errorf("tick moved to %d", after.Tick)
	}
	if after.SumSurplus <= before.SumSurplus || after.GeneralRateBP <= before.GeneralRateBP {
		t.Errorf("s %d → %d, p′ %d → %d: want both to rise at once",
			before.SumSurplus, after.SumSurplus, before.GeneralRateBP, after.GeneralRateBP)
	}
}
