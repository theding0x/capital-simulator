package observatory

import (
	"slices"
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
	abode := r.ApplyLevers(Levers{LeverUpdate: simulation.LeverUpdate{SurplusRateBaseBP: &over}}).Abode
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
		if snap.Distribution.GeneralRateBP != snap.AverageRateBP || snap.AverageRateBP >= snap.GeneralRateBP {
			t.Fatalf("rate after rent %d ≠ aggregate %d, or not below %d", snap.Distribution.GeneralRateBP, snap.AverageRateBP, snap.GeneralRateBP)
		}
	}
}

// The falling-rate chart covers the whole run: every period while they fit, then
// evenly thinned, with the opening always kept.
func TestRunHistoryCoversTheWholeRun(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	opening := r.Snapshot().GeneralRateBP
	for tick := int64(1); tick <= 1000; tick++ {
		r.Advance(1)
		series := r.Snapshot().Distribution.DistSeries
		if series[0].Period != 0 || series[0].PprimeBP != opening {
			t.Fatalf("tick %d: series opens with %+v", tick, series[0])
		}
		if n := int64(len(series)); n > maxHistory || n < min(tick+1, maxHistory/2) {
			t.Fatalf("tick %d: %d points", tick, n)
		}
		step := series[1].Period - series[0].Period
		for i := 1; i < len(series); i++ {
			gap := series[i].Period - series[i-1].Period
			if gap <= 0 || gap > step || (gap < step && i < len(series)-1) {
				t.Fatalf("tick %d: uneven step from %d to %d", tick, series[i-1].Period, series[i].Period)
			}
		}
	}
}

func TestRunLeversActWhilePaused(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	before := r.Snapshot()
	double := before.Abode.SurplusRateBaseBP * 2
	r.ApplyLevers(Levers{LeverUpdate: simulation.LeverUpdate{SurplusRateBaseBP: &double}})
	after := r.Snapshot()
	if after.Tick != before.Tick {
		t.Errorf("tick moved to %d", after.Tick)
	}
	if after.SumSurplus <= before.SumSurplus || after.GeneralRateBP <= before.GeneralRateBP {
		t.Errorf("s %d → %d, p′ %d → %d: want both to rise at once",
			before.SumSurplus, after.SumSurplus, before.GeneralRateBP, after.GeneralRateBP)
	}
}

// A snapshot is a copy: the run may go on, and thin its history, without altering
// one already returned.
func TestRunSnapshotIsUnalteredByLaterPeriods(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	for r.tick < maxHistory-1 { // full, so that the next period thins it
		r.Advance(1)
	}
	snap := r.Snapshot()
	periods, series := slices.Clone(snap.Periods), slices.Clone(snap.Distribution.DistSeries)
	for i := 0; i < 2*maxHistory; i++ {
		r.Advance(1)
		r.Snapshot()
	}
	if !slices.Equal(snap.Periods, periods) || !slices.Equal(snap.Distribution.DistSeries, series) {
		t.Error("a returned snapshot changed as the run went on")
	}
}

func TestRunCompetitionLevers(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	if got := r.Snapshot().MobilityBP; got != 10000 {
		t.Errorf("opening mobility = %d, want 10000", got)
	}
	if got := r.Snapshot().LandedPowerBP; got != 5000 {
		t.Errorf("opening power of landed property = %d, want 5000", got)
	}
	if got := r.Snapshot().Distribution.Rent.YieldFallBP; got != 700 {
		t.Errorf("opening fall in yields = %d, want 700", got)
	}
	for given, want := range map[int64]int64{-5: 0, 300: 300, 20000: 1000} {
		if got := r.ApplyLevers(Levers{YieldFallBP: &given}); got.YieldFallBP != want || r.Snapshot().Distribution.Rent.YieldFallBP != want {
			t.Errorf("fall in yields %d applied as %d, want %d", given, got.YieldFallBP, want)
		}
	}
	for given, want := range map[int64]int64{-5: 0, 4000: 4000, 20000: 10000} {
		if got := r.ApplyLevers(Levers{MobilityBP: &given}); got.MobilityBP != want {
			t.Errorf("mobility %d applied as %d, want %d", given, got.MobilityBP, want)
		}
		if got := r.ApplyLevers(Levers{LandedPowerBP: &given}); got.LandedPowerBP != want || r.Snapshot().Distribution.Rent.LandedPowerBP != want {
			t.Errorf("landed power %d applied as %d, want %d", given, got.LandedPowerBP, want)
		}
	}
}

// The chart is thinned, but no crisis is ever lost; each has the rate before it and,
// from the next year, the rate after.
func TestRunKeepsEveryCrisis(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	for r.tick < 14 {
		r.Advance(1)
	}
	during := r.Snapshot()
	if c := during.Distribution.Crises; len(c) != 1 || c[0].Period != 14 || c[0].RateAfterBP != 0 || c[0].RateBP != during.GeneralRateBP {
		t.Fatalf("year 14: %+v", c)
	}
	if again := r.Snapshot(); len(again.Distribution.Crises) != 1 {
		t.Fatalf("reading the run again gives %+v", again.Distribution.Crises)
	}
	r.Advance(1)
	if after := r.Snapshot(); after.Distribution.Crises[0].RateAfterBP != after.GeneralRateBP {
		t.Errorf("year 15: %+v, rate %d", after.Distribution.Crises, after.GeneralRateBP)
	}
	for r.tick < 1000 {
		r.Advance(1)
	}
	snap := r.Snapshot()
	// Ten in the first century and a half. Others follow once rent takes most of the
	// surplus-value, after year 600.
	if len(snap.Distribution.Crises) < 10 {
		t.Fatalf("%d crises kept, want at least 10", len(snap.Distribution.Crises))
	}
	for i, c := range snap.Distribution.Crises[:10] {
		if c.Period != int64(14+10*i) || c.RateBP >= c.RateBeforeBP || c.RateAfterBP <= c.RateBP || c.DestroyedPence <= 0 {
			t.Errorf("crisis %d: %+v", i, c)
		}
	}
}

// The plant shown by age, with what awaits replacement, is the fixed capital of the
// capitals, and the last year of the cycle is what the next step does.
func TestRunPlantAgreesWithTheCapitals(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	for range 130 {
		snap := r.Snapshot()
		p := snap.Circulation.Plant
		sum, fixed, hoard := p.AwaitingPence, int64(0), int64(0)
		for _, pence := range p.ByAge {
			sum += pence
		}
		for _, k := range snap.Field {
			fixed += k.FixedPence()
			hoard += k.HoardPence
			if k.FixedPence()+k.CirculatingAdvance() != int64(k.TotalPence) {
				t.Fatalf("year %d: %s: plant %d + %d ≠ %d", snap.Tick, k.Name, k.FixedPence(), k.CirculatingAdvance(), k.TotalPence)
			}
		}
		if sum != fixed || hoard != p.HoardPence || len(p.Cycle) > maxSeries {
			t.Fatalf("year %d: plant %d of %d, hoard %d of %d, %d years", snap.Tick, sum, fixed, p.HoardPence, hoard, len(p.Cycle))
		}
		present := p.Cycle[len(p.Cycle)-1]
		r.Advance(1)
		next := r.Snapshot().Circulation.Plant
		if past := next.Cycle[len(next.Cycle)-2]; past != present || next.HoardPence-p.HoardPence != p.HoardedPence {
			t.Fatalf("year %d: shown %+v, done %+v", snap.Tick, present, past)
		}
	}
}
