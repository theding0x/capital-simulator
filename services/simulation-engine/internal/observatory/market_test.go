package observatory

import (
	"slices"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// marketRuns are runs under which the rules of the market must hold for 200 years.
func marketRuns() map[string]economy {
	runs := map[string]economy{
		"default": seedEconomy(), "towns": townEconomy(), "immobile": immobile(),
		"half mobile": seedEconomy(),
	}
	half := runs["half mobile"]
	half.mobilityBP = 5000
	runs["half mobile"] = half
	for name, u := range map[string]simulation.LeverUpdate{
		"no accumulation": {AccumulationRateBP: ptr(int64(0))}, "all accumulated": {AccumulationRateBP: ptr(int64(10000))},
		"long day": {SurplusRateBaseBP: ptr(int64(100000))}, "high wage": {BaseWagePence: ptr(int64(20000))},
	} {
		runs[name] = seedEconomy().applyLevers(u)
	}
	return runs
}

func TestDepartments(t *testing.T) {
	t.Parallel()
	var second []string
	for _, k := range seedEconomy().capitals {
		if k.Department == DepartmentII {
			second = append(second, k.Name)
		} else if k.Department != DepartmentI {
			t.Errorf("%s is in department %q", k.Name, k.Department)
		}
	}
	slices.Sort(second)
	if want := []string{"Bakery", "Brewery", "Calico print and dye", "Lucifer matches", "Pottery"}; !slices.Equal(second, want) {
		t.Errorf("Department II is %v, want %v", second, want)
	}
}

// Goods are made, bought, written off or left over, and none appears from nowhere.
func TestMarketAccountsForEveryGood(t *testing.T) {
	t.Parallel()
	for name, e := range marketRuns() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for year := range 200 {
				a := e.assess()
				next, _, m := e.moveMarket(a)
				returned := pair{m.ReturnedPence, 0}
				for d, y := range [2]DeptMarket{m.I, m.II} {
					had := y.MadePence + e.market.stock[d] + returned[d]
					if had != y.BoughtPence+y.WrittenOffPence+y.UnsoldPence || y.UnsoldPence != next.market.stock[d] {
						t.Fatalf("year %d, department %d: had %d, gone %+v", year, d+1, had, y)
					}
					if y.BoughtPence > y.MadePence+e.market.stock[d] || y.UnsoldPence < 0 || y.WrittenOffPence < 0 {
						t.Fatalf("year %d, department %d: %+v from a stock of %d", year, d+1, y, e.market.stock[d])
					}
				}
				if x := a.exchange; x.fromII > m.II.BoughtPence || x.fromI > m.I.BoughtPence {
					t.Fatalf("year %d: %d and %d pass between the departments, of %d and %d sold", year, x.fromII, x.fromI, m.II.BoughtPence, m.I.BoughtPence)
				}
				if m.SuppliedPPM < 0 || m.SuppliedPPM > ppm || m.SuppliedPPM < ppm && m.I.WantedPence <= m.I.MadePence+e.market.stock[0] {
					t.Fatalf("year %d: %d ppm supplied of %+v", year, m.SuppliedPPM, m.I)
				}
				e = next
			}
		})
	}
}

// One capital can only put money aside if another fails to sell: what is put aside less
// the unsold goods is the money there is, but for the wages closed works set free.
func TestPuttingAsideLeavesGoodsUnsold(t *testing.T) {
	t.Parallel()
	money := func(e economy) int64 {
		return e.reservesPence() + e.market.unspent - e.market.stock.sum()
	}
	if got := money(seedEconomy()); abs(got-1_659_260) > 100 {
		t.Errorf("the run opens with money of %d, want about £16,593", got)
	}
	for name, e := range marketRuns() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for year := range 200 {
				a := e.assess()
				next := e.advance(a)
				change := money(next) - money(e)
				if crash := a.exchange.crash != [2]bool{}; abs(change) > 100 && !crash || change < -100 {
					t.Fatalf("year %d: money changes by %d, crash %v", year, change, crash)
				}
				e = next
			}
		})
	}
}

// The default run of the design.
func TestMarketOfTheDefaultRun(t *testing.T) {
	t.Parallel()
	var short []int64
	e := seedEconomy()
	for year := int64(0); year <= 200; year++ {
		a := e.assess()
		next, _, m := e.moveMarket(a)
		if m.SuppliedPPM < ppm {
			short = append(short, year)
		}
		if m.Crashed != [2]bool{} || next.market.unspent != 0 {
			t.Errorf("year %d: crash %v, unspent %d", year, m.Crashed, next.market.unspent)
		}
		x := a.exchange
		if gap := RateBP(x.made[0], x.made.sum()) - x.calledFor/100; year > 10 && abs(gap) > 130 {
			t.Errorf("year %d: I stands %d bp from the share called for", year, gap)
		}
		if want, ok := map[int64]pair{60: {31_505_900, 8909}, 200: {391_322_000, 9569}}[year]; ok {
			if share := RateBP(x.made[0], x.made.sum()); abs(a.Advanced-want[0]) > want[0]/200 || abs(share-want[1]) > 30 {
				t.Errorf("year %d: K %d and I %d bp, want about %v", year, a.Advanced, share, want)
			}
		}
		e = next
	}
	if want := []int64{4, 5, 6, 15, 16, 25, 35}; !slices.Equal(short, want) {
		t.Errorf("means of production short in %v, want %v", short, want)
	}
}

// Without mobility no profit leaves its department, except through a crash, and it is
// there that the proportion is restored by force.
func TestImmobileCapitalCrashes(t *testing.T) {
	t.Parallel()
	e := immobile()
	first := int64(-1)
	for year := int64(0); year < 200; year++ {
		a := e.assess()
		var moved pair
		for i, k := range a.Capitals {
			moved[k.Department.index()] += a.accumulated[i] - a.saved[i]
		}
		if moved != (pair{}) {
			t.Fatalf("year %d: %v moved between departments", year, moved)
		}
		next, f, m := e.moveMarket(a)
		if m.Crashed[1] {
			if first < 0 {
				first = year
			}
			// Now and then it only writes goods off, and closes nothing.
			if closed := m.I.ClosedPence + m.II.ClosedPence; (f.Freed > 0) != (closed > 0) || closed < f.Freed {
				t.Errorf("year %d: crash frees %d of %d closed", year, f.Freed, closed)
			}
			if (f.Freed > 0) != (m.ReturnedPence > 0) {
				t.Errorf("year %d: crash frees %d and returns %d", year, f.Freed, m.ReturnedPence)
			}
			works, _ := e.works(a, a.accumulated, a.exchange.supplied)
			var before, after int64
			for i, k := range next.capitals {
				if k.Department == DepartmentII {
					before += int64(works[i].TotalPence)
					after += int64(k.TotalPence)
				}
			}
			if after >= before && f.Freed > 0 {
				t.Errorf("year %d: Department II goes from %d to %d", year, before, after)
			}
			if e.market.crashed[1] {
				t.Errorf("year %d: a crash follows directly on another", year)
			}
		}
		if m.Crashed[0] {
			t.Errorf("year %d: Department I crashes", year)
		}
		e = next
	}
	if first < 0 || first > 10 {
		t.Errorf("first crash in year %d, want one within ten years", first)
	}
}

// What capitalists cannot consume for want of goods they accumulate; rent stays consumed.
func TestAccumulateUnsupplied(t *testing.T) {
	t.Parallel()
	a := assessment{
		Capitals: []Capital{{ProfitPence: 100}, {ProfitPence: 60, RentPence: 40}},
		saved:    []int64{50, 60},
	}
	if !a.accumulateUnsupplied(30) || !slices.Equal(a.saved, []int64{80, 60}) {
		t.Errorf("saved %v, want all 30 from the first", a.saved)
	}
	if !a.accumulateUnsupplied(500) || !slices.Equal(a.saved, []int64{100, 60}) {
		t.Errorf("saved %v, want no more than the profit", a.saved)
	}
	if a.accumulateUnsupplied(500) || a.accumulateUnsupplied(0) {
		t.Error("nothing was left to accumulate")
	}
}

// New capital in proportion to sales: with equal product per pound, a department called on
// for three quarters of the product receives what it lacks, and no more than there is.
func TestDirectFollowsSales(t *testing.T) {
	t.Parallel()
	a := assessment{saved: []int64{100, 100}, Capitals: []Capital{
		{Department: DepartmentI}, {Department: DepartmentII},
	}}
	a.Capitals[0].TotalPence, a.Capitals[1].TotalPence = 500, 500
	for _, tc := range []struct {
		needed   pair
		mobility int64
		want     []int64
	}{
		{pair{3, 1}, 10000, []int64{200, 0}},   // lacks 400, receives all there is
		{pair{1, 1}, 10000, []int64{100, 100}}, // in proportion already
		{pair{55, 45}, 10000, []int64{160, 40}},
		{pair{55, 45}, 5000, []int64{130, 70}},
		{pair{55, 45}, 0, []int64{100, 100}},
		{pair{1, 3}, 10000, []int64{0, 200}},
	} {
		x := exchange{capital: pair{500, 500}, needed: tc.needed}
		if got := (economy{mobilityBP: tc.mobility}).direct(a, x); !slices.Equal(got, tc.want) {
			t.Errorf("needed %v at mobility %d: %v, want %v", tc.needed, tc.mobility, got, tc.want)
		}
	}
}

// Every lever at its limits, for a thousand years: no department dies, nothing turns negative,
// and no good is counted that does not exist.
func TestMarketAtTheLimits(t *testing.T) {
	t.Parallel()
	for _, alpha := range []int64{0, 10000} {
		for _, wage := range []int64{minWagePence, 1_000_000} {
			for _, day := range []int64{0, 100000} {
				for _, rest := range []int64{0, 10000} { // mobility, landed power and, by a tenth, the fall in yields
					e := seedEconomy().applyLevers(levers(day, wage, alpha))
					e.mobilityBP, e.landedPowerBP, e.yieldFallBP = rest, rest, rest/10
					for year := range 1000 {
						a := e.assess()
						e = e.advance(a)
						if min(a.exchange.made[0], a.exchange.made[1], e.market.stock[0]+1, e.market.stock[1]+1, e.market.unspent+1) <= 0 || !a.exchange.open {
							t.Fatalf("α %d, wage %d, day %d, rest %d, year %d: %+v, %+v", alpha, wage, day, rest, year, a.exchange, e.market)
						}
						for _, k := range e.capitals {
							if k.HoardPence < 0 || k.awaiting < 0 || k.shortfall < 0 || k.VariablePence <= 0 || k.CirculatingPence <= 0 || k.TotalPence <= 0 {
								t.Fatalf("α %d, wage %d, day %d, rest %d, year %d: %+v", alpha, wage, day, rest, year, k)
							}
						}
					}
				}
			}
		}
	}
}

// The year a snapshot shows is the year then recorded, and the last sixty are kept.
func TestMarketSeriesOfARun(t *testing.T) {
	t.Parallel()
	r := &Run{economy: immobile()}
	for range 7 {
		r.Advance(10)
	}
	shown := r.Snapshot().Circulation
	if len(shown.Market) != maxSeries || shown.Market[maxSeries-1].Period != 70 {
		t.Fatalf("%d years, the last %+v", len(shown.Market), shown.Market[len(shown.Market)-1])
	}
	now := shown.Market[maxSeries-1]
	if put := shown.ReservesPence + shown.UnspentPence; put != shown.MoneyPutAsidePence+now.I.UnsoldPence+now.II.UnsoldPence {
		t.Errorf("put aside %d, money %d, unsold %d and %d", put, shown.MoneyPutAsidePence, now.I.UnsoldPence, now.II.UnsoldPence)
	}
	r.Advance(1)
	if got := r.Snapshot().Circulation.Market[maxSeries-2]; got != now {
		t.Errorf("recorded %+v, shown %+v", got, now)
	}
}

// A field with only one department has no exchange to reckon, and simply grows.
func TestMarketNeedsTwoDepartments(t *testing.T) {
	t.Parallel()
	r := seedRun()
	r.Advance(10)
	c := r.Snapshot().Circulation
	if c.StandingShareBP != 0 || c.KeystoneExchangePence != 0 || c.Market[0].I != (DeptMarket{}) {
		t.Errorf("one capital alone gives %+v", c)
	}
}

// Where consumption goods run short, more is accumulated than the rate, and the snapshot
// says so: at 0% capitalists of the first year still cannot consume all of their profit.
func TestSnapshotShowsForcedAccumulation(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	e.abode.AccumulationRateBP = 0
	a := e.assess()
	circ := DeriveCirculation(a, 0)
	if missing := a.exchange.wanted[1] - a.exchange.made[1] - e.market.stock[1]; missing <= 0 || circ.AccumulatedPence < missing ||
		circ.AccumulatedPence > missing+missing/50 { // what is accumulated also hires workers, who buy goods

		t.Errorf("%d accumulated, goods worth %d are missing", circ.AccumulatedPence, missing)
	}
}

// A loss on unsold goods is written off only as far as the hoards reach, those of the
// department first.
func TestWriteOffStopsAtTheHoards(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	for i := range e.capitals {
		e.capitals[i].HoardPence = 100
	}
	if got := e.writeOff(1, 700); got != 700 {
		t.Fatalf("wrote off %d of 700", got)
	}
	for _, k := range e.capitals {
		if k.Department == DepartmentII && k.HoardPence != 0 {
			t.Errorf("%s keeps %d although others bear a loss of its department", k.Name, k.HoardPence)
		}
	}
	if got := e.writeOff(1, 5000); got != 700 {
		t.Errorf("wrote off %d of the 700 left", got)
	}
}
