package observatory

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// checkDivision fails unless every trade's capitals sum to the trade's capital,
// none is negative and each trade holds between one and the most allowed.
func checkDivision(t *testing.T, r *Run) {
	t.Helper()
	for i, tr := range r.firms.trades {
		var sum int64
		for _, f := range tr.firms {
			if f.Pence < 0 {
				t.Fatalf("year %d %s: capital %d holds %d", r.tick, r.economy.capitals[i].Name, f.Number, f.Pence)
			}
			sum += f.Pence
		}
		if want := int64(r.economy.capitals[i].TotalPence); sum != want {
			t.Fatalf("year %d %s: capitals sum to %d, trade holds %d", r.tick, r.economy.capitals[i].Name, sum, want)
		}
		if n := len(tr.firms); n < 1 || n > r.firms.cal.most {
			t.Fatalf("year %d %s: %d capitals", r.tick, r.economy.capitals[i].Name, n)
		}
	}
}

func TestDefaultRunCentralises(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	first := r.Snapshot().Firms.Series[0]
	for r.tick < 200 {
		r.Advance(1)
		checkDivision(t, r)
		if testing.Verbose() && (r.tick%10 == 0 || r.tick == 15) {
			fmt.Printf("%+v\n", r.firms.reading(r.tick))
		}
	}
	last := r.firms.reading(r.tick)
	if first.Capitals != 84 || first.Absorbed != 0 {
		t.Errorf("opening = %+v, want 84 capitals and none absorbed", first)
	}
	if last.LargestShareBP <= first.LargestShareBP+800 {
		t.Errorf("largest share rose from %d to %d, want by more than 800", first.LargestShareBP, last.LargestShareBP)
	}
	if last.Absorbed == 0 || last.Founded == 0 {
		t.Errorf("year 200 = %+v, want capitals absorbed and founded", last)
	}
	s := r.Snapshot().Firms
	if len(s.Series) > maxHistory || s.Series[0].Period != 0 || s.Series[len(s.Series)-1].Period != 200 {
		t.Errorf("series of %d points from %d", len(s.Series), s.Series[0].Period)
	}
	if len(s.Events) == 0 || len(s.Events) > maxEvents {
		t.Errorf("%d events", len(s.Events))
	}
}

func TestNoCapitalIsAbsorbedBeforeACrisis(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	r.Advance(10)
	if got := r.firms.reading(r.tick).Absorbed; got != 0 {
		t.Errorf("absorbed %d before the first crisis", got)
	}
}

// Without an advantage of size, losses or new capitals, a growing trade keeps the
// shares of its capitals.
func TestSharesStandWithoutAdvantage(t *testing.T) {
	t.Parallel()
	c := defaultFirmCalibration()
	c.advantage, c.foundBP = 0, 0
	tr := tradeFirms{firms: []Firm{{Number: 1, Pence: 600}, {Number: 2, Pence: 300}, {Number: 3, Pence: 100}}}
	got := c.move(tr, 2000, 0).firms
	for i, want := range []int64{1200, 600, 200} {
		if got[i].Pence != want {
			t.Errorf("capital %d = %d, want %d", i+1, got[i].Pence, want)
		}
	}
	if tr.firms[0].Pence != 600 {
		t.Error("move altered the capitals it was given")
	}
}

func TestLargerGrowsFasterAndSmallerLosesMore(t *testing.T) {
	t.Parallel()
	c := defaultFirmCalibration()
	c.foundBP = 0
	tr := tradeFirms{firms: []Firm{{Number: 1, Pence: 80_000}, {Number: 2, Pence: 20_000}}}
	grown := c.move(tr, 200_000, 0).firms
	if grown[0].Pence <= 160_000 || grown[0].Pence+grown[1].Pence != 200_000 {
		t.Errorf("after growth %+v", grown)
	}
	lost := c.move(tr, 90_000, 10_000).firms
	// per pound the smaller loses more
	if (80_000-lost[0].Pence)*20_000 >= (20_000-lost[1].Pence)*80_000 || lost[0].Pence+lost[1].Pence != 90_000 {
		t.Errorf("after losses %+v", lost)
	}
	// a loss greater than a small capital can bear falls on the others
	all := c.move(tradeFirms{firms: []Firm{{Number: 1, Pence: 99_999}, {Number: 2, Pence: 1}}}, 10, 99_990).firms
	if all[0].Pence+all[1].Pence != 10 || all[1].Pence < 0 {
		t.Errorf("after a great loss %+v", all)
	}
}

func TestAbsorbOnlyInACrisis(t *testing.T) {
	t.Parallel()
	c := defaultFirmCalibration()
	mk := func() tradeFirms {
		return tradeFirms{firms: []Firm{{Number: 1, Pence: 900}, {Number: 2, Pence: 1000}, {Number: 3, Pence: 100}}}
	}
	quiet := mk()
	if got := c.absorb(&quiet, false); len(got) != 0 {
		t.Errorf("absorbed %+v without a crisis", got)
	}
	crisis := mk()
	want := []absorption{{Number: 3, By: 2, Pence: 100}}
	if got := c.absorb(&crisis, true); !reflect.DeepEqual(got, want) || crisis.firms[1].Pence != 1100 || len(crisis.firms) != 2 {
		t.Errorf("absorbed %+v, left %+v", got, crisis.firms)
	}
}

func TestFoundNeedsTheEntryMinimum(t *testing.T) {
	t.Parallel()
	c := defaultFirmCalibration()
	tr := tradeFirms{firms: []Firm{{Number: 1, Pence: 1000}, {Number: 2, Pence: 1000}}, pool: 399, last: 2}
	if _, ok := c.found(&tr, 1_000_000, 5); ok {
		t.Fatal("founded below the minimum")
	}
	tr.pool = 400
	born, ok := c.found(&tr, 1_000_000, 5)
	if !ok || born != (Firm{Number: 3, Pence: 400, FoundedYear: 5}) || tr.firms[0].Pence != 800 || tr.pool != 0 {
		t.Errorf("born %+v, trade %+v", born, tr)
	}
	// twice the composition, by the square root, raises the minimum
	tr.pool = 300
	if _, ok := c.found(&tr, 2_000_000, 6); ok {
		t.Error("founded below the raised minimum")
	}
}

func TestRelPow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ rel, exp, want int64 }{
		{relUnit, 154, relUnit},
		{4 * relUnit, 512, 2 * relUnit},
		{2 * relUnit, 154, 1_109_800_000},
	} {
		if got := relPow(tc.rel, tc.exp); got < tc.want-100_000 || got > tc.want+100_000 {
			t.Errorf("relPow(%d, %d) = %d, want about %d", tc.rel, tc.exp, got, tc.want)
		}
	}
}

// The division follows the run and does not act on it.
func TestDivisionLeavesTheRunAlone(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	e := seedEconomy()
	for range 120 {
		r.Advance(1)
		e = e.advance(e.assess())
	}
	if !reflect.DeepEqual(r.economy, e) {
		t.Error("the run with its capitals differs from the economy alone")
	}
}

func TestDivisionHoldsAtTheLimitsOfTheLevers(t *testing.T) {
	t.Parallel()
	for i, l := range []Levers{
		allLevers(0, 100, 10000, 0, 10000, 1000),
		allLevers(40000, 100, 10000, 10000, 10000, 0),
		allLevers(0, 100000, 0, 0, 0, 1000),
		allLevers(40000, 100, 10000, 0, 0, 0),
	} {
		r := &Run{economy: seedEconomy()}
		r.ApplyLevers(l)
		for r.tick < 2000 {
			r.Advance(10)
			checkDivision(t, r)
		}
		t.Log(i, r.firms.reading(r.tick))
	}
}

func allLevers(surplus, wage, accumulation, mobility, power, fall int64) Levers {
	return Levers{
		LeverUpdate:   simulation.LeverUpdate{SurplusRateBaseBP: &surplus, BaseWagePence: &wage, AccumulationRateBP: &accumulation},
		MobilityBP:    &mobility,
		LandedPowerBP: &power,
		YieldFallBP:   &fall,
	}
}

func TestDivisionIsDeterministic(t *testing.T) {
	t.Parallel()
	a, b := &Run{economy: seedEconomy()}, &Run{economy: seedEconomy()}
	for range 20 {
		a.Advance(10)
		b.Advance(10)
	}
	if !reflect.DeepEqual(a.Snapshot().Firms, b.Snapshot().Firms) {
		t.Error("two runs divide their trades differently")
	}
}
