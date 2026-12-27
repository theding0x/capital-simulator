package observatory

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func immobile() economy {
	e := seedEconomy()
	e.mobilityBP = 0
	return e
}

func levers(surplusBP, wage, alphaBP int64) simulation.LeverUpdate {
	return simulation.LeverUpdate{SurplusRateBaseBP: &surplusBP, BaseWagePence: &wage, AccumulationRateBP: &alphaBP}
}

func TestEconomyOpening(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	a := e.assess()
	if abs(a.GeneralRateBP-1153) > 3 || abs(a.AverageRateBP-1015) > 3 {
		t.Errorf("opening rates = %d and %d bp, want about 1153, and 1015 after rent", a.GeneralRateBP, a.AverageRateBP)
	}
	if oc := a.Readout.OrganicCompositionBP; oc < 78500 || oc > 80000 {
		t.Errorf("opening c/v = %d bp, want about 79300", oc)
	}
	if a.Readout.EmployedCount != 223 || e.abode.WorkerSupply != 278 || a.Readout.WagePence != 2250 {
		t.Errorf("employed/supply/wage = %d/%d/%d, want 223/278/2250", a.Readout.EmployedCount, e.abode.WorkerSupply, a.Readout.WagePence)
	}
	if e.abode.SurplusRateBaseBP < 10600 || e.abode.SurplusRateBaseBP > 10750 {
		t.Errorf("average own rate = %d bp, want about 10660", e.abode.SurplusRateBaseBP)
	}
}

// The total social capital is the sum of the capitals, in every period.
func TestEconomyTotalsAreSumsOfCapitals(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	for period := 0; period <= 60; period++ {
		a := e.assess()
		var c, v, s, profit, rent, advanced int64
		lowest, highest := a.Capitals[0].SurplusRateBP, a.Capitals[0].SurplusRateBP
		for _, k := range a.Capitals {
			c += k.ConstantPence
			v += k.VariablePence
			s += int64(k.SurplusPence)
			profit += k.ProfitPence
			rent += k.RentPence
			advanced += int64(k.TotalPence)
			lowest, highest = min(lowest, k.SurplusRateBP), max(highest, k.SurplusRateBP)
			if k.ConstantPence+k.VariablePence != int64(k.CostPricePence) {
				t.Fatalf("period %d: %s c+v ≠ cost-price", period, k.ID)
			}
			// (S − rent) × advance ÷ total advance, and the seeded proportions of M and P
			if share := mulDiv(a.S-a.Rent.TotalPence(), int64(k.TotalPence), a.Advanced); abs(k.ProfitPence-share) > 1 {
				t.Fatalf("period %d: %s draws %d, want the average profit %d", period, k.ID, k.ProfitPence, share)
			}
			if m, p := RateBP(int64(k.MoneyPence), int64(k.TotalPence)), RateBP(int64(k.ProductionPence), int64(k.TotalPence)); m < 1990 || m > 2510 || p < 4990 || p > 6010 {
				t.Fatalf("period %d: %s has M, P = %d, %d bp of its total", period, k.ID, m, p)
			}
			if k.MoneyPence+k.ProductionPence+k.CommodityPence != k.TotalPence {
				t.Fatalf("period %d: %s M+P+C ≠ total", period, k.ID)
			}
		}
		r := a.Readout
		if int64(e.abode.ConstantPence) != c || r.TotalVariablePence != v || r.TotalSurplusPence != s {
			t.Fatalf("period %d: abode c/v/s = %d/%d/%d, capitals sum to %d/%d/%d", period,
				e.abode.ConstantPence, r.TotalVariablePence, r.TotalSurplusPence, c, v, s)
		}
		if profit+rent != s || rent != a.Rent.TotalPence() {
			t.Fatalf("period %d: Σ profit = %d, rent = %d, Σ s = %d", period, profit, rent, s)
		}
		if r.RateOfExploitationBP != RateBP(s, v) || r.RateOfExploitationBP <= lowest || r.RateOfExploitationBP >= highest {
			t.Fatalf("period %d: average s′ = %d, want Σs÷Σv within (%d, %d)", period, r.RateOfExploitationBP, lowest, highest)
		}
		if r.NecessaryLabourMinutes != 600*10000/(10000+r.RateOfExploitationBP) || r.NecessaryLabourMinutes+r.SurplusLabourMinutes != 600 {
			t.Fatalf("period %d: working day %d + %d", period, r.NecessaryLabourMinutes, r.SurplusLabourMinutes)
		}
		if a.GeneralRateBP != RateBP(s, advanced) {
			t.Fatalf("period %d: general rate = %d, want %d", period, a.GeneralRateBP, RateBP(s, advanced))
		}
		e = e.advance(a)
	}
}

// Accumulated surplus-value yields further surplus-value (#627). The reserve army
// is held as it was, so every wage and rate stays constant.
func TestEconomyAccumulatedSurplusYieldsSurplus(t *testing.T) {
	t.Parallel()
	before := seedEconomy().assess()
	next := seedEconomy().advance(before)
	next.pressureBP = 2000
	after := next.assess()
	for i := range before.Capitals {
		if before.Capitals[i].SurplusRateBP != after.Capitals[i].SurplusRateBP {
			t.Fatalf("%s: rate moved, so the comparison proves nothing", before.Capitals[i].ID)
		}
	}
	if after.S <= before.S {
		t.Errorf("s = %d after accumulation, want above %d", after.S, before.S)
	}
}

// Variable capital is the sum of the wages paid (#634), and no worker is counted
// who does not exist (#640), whatever the levers and however long the run.
func TestEconomyWagesBillIsWageTimesWorkers(t *testing.T) {
	t.Parallel()
	for name, u := range map[string]simulation.LeverUpdate{
		"as seeded":   {},
		"high wage":   {BaseWagePence: ptr(int64(6000))},
		"low wage":    {BaseWagePence: ptr(int64(500))},
		"all capital": {AccumulationRateBP: ptr(int64(10000))},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := seedEconomy().applyLevers(u)
			for period := 0; period < 1500; period++ {
				a := e.assess()
				r := a.Readout
				if gap := a.V - r.WagePence*r.EmployedCount; gap < 0 || gap >= r.WagePence {
					t.Fatalf("period %d: v %d − %d × %d = %d", period, a.V, r.WagePence, r.EmployedCount, gap)
				}
				if r.ReserveArmyCount < 0 || r.EmployedCount+r.ReserveArmyCount != e.abode.WorkerSupply {
					t.Fatalf("period %d: %d + %d ≠ %d workers", period, r.EmployedCount, r.ReserveArmyCount, e.abode.WorkerSupply)
				}
				if r.WagePence < e.abode.BaseWagePence/2 {
					t.Fatalf("period %d: wage %d under half the value of labour-power", period, r.WagePence)
				}
				e = e.advance(a)
			}
		})
	}
}

// What a worker adds in a period depends on the working day alone, so the wage
// and the surplus-value vary inversely (Vol. I Ch. 17).
func TestEconomyWageLeverLowersProfit(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	open := e.assess()
	dear := e.applyLevers(simulation.LeverUpdate{BaseWagePence: ptr(int64(3500))}).assess()
	if dear.GeneralRateBP >= open.GeneralRateBP || dear.Readout.EmployedCount >= open.Readout.EmployedCount {
		t.Errorf("p′ %d → %d, employed %d → %d: want both lower", open.GeneralRateBP, dear.GeneralRateBP,
			open.Readout.EmployedCount, dear.Readout.EmployedCount)
	}
	for i, k := range dear.Capitals {
		perWorker := func(k Capital, wage int64) int64 { return wage + mulDiv(wage, k.SurplusRateBP, 10000) }
		was, is := perWorker(open.Capitals[i], open.Readout.WagePence), perWorker(k, dear.Readout.WagePence)
		// The colliery's £40 and the matches' £67.50 stay above the wage of £31.50.
		if abs(was-is) > 1 {
			t.Errorf("%s: new value per worker %d → %d", k.ID, was, is)
		}
	}
	// The wage of £200 exceeds all a worker adds: no surplus-value, and no loss shown.
	if a := e.applyLevers(simulation.LeverUpdate{BaseWagePence: ptr(int64(20000))}).assess(); a.S != 0 {
		t.Errorf("s = %d at a wage above the new value, want 0", a.S)
	}
}

// Vol. I Ch. 25: at a constant composition accumulation absorbs the reserve army
// (§1) and raises the wage; as composition rises the reserve grows (§3).
func TestEconomyReserveArmyFollowsComposition(t *testing.T) {
	t.Parallel()
	rising := seedEconomy()
	constant := calibrated(func(c *calibration) { c.hiringBP = 10000 })
	open := rising.assess().Readout
	for i := 0; i < 60; i++ {
		rising = rising.advance(rising.assess())
		constant = constant.advance(constant.assess())
	}
	if got := rising.assess().Readout; got.ReserveArmyPressureBP <= open.ReserveArmyPressureBP || got.WagePence >= open.WagePence {
		t.Errorf("rising composition: reserve %d → %d bp, wage %d → %d", open.ReserveArmyPressureBP, got.ReserveArmyPressureBP, open.WagePence, got.WagePence)
	}
	if got := constant.assess().Readout; got.ReserveArmyPressureBP >= open.ReserveArmyPressureBP || got.WagePence <= open.WagePence {
		t.Errorf("constant composition: reserve %d → %d bp, wage %d → %d", open.ReserveArmyPressureBP, got.ReserveArmyPressureBP, open.WagePence, got.WagePence)
	}
}

// The trades stay different, and the rate goes on falling, for as long as the run
// lasts (#637, #638).
func TestEconomyTradesStayDifferent(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	last := e.assess()
	for period := 1; period <= 400; period++ {
		e = e.advance(e.assess())
		a := e.assess()
		lowest, highest := int64(1)<<62, int64(0)
		for _, k := range a.Capitals {
			cv := RateBP(k.ConstantPence, k.VariablePence)
			lowest, highest = min(lowest, cv), max(highest, cv)
		}
		if highest < 5*lowest {
			t.Fatalf("period %d: c/v from %d to %d", period, lowest, highest)
		}
		if a.V <= last.V && period > 1 {
			t.Fatalf("period %d: v fell from %d to %d", period, last.V, a.V)
		}
		if period == 60 || period == 190 || period == 400 {
			if a.GeneralRateBP >= last.GeneralRateBP || a.S <= last.S {
				t.Errorf("period %d: p′ %d → %d, S %d → %d", period, last.GeneralRateBP, a.GeneralRateBP, last.S, a.S)
			}
			last = a
		}
	}
}

// Vol. III Ch. 13: the rate of profit falls while its mass rises.
func TestEconomyRateFallsMassRises(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	open := e.assess()
	for i := 0; i < 60; i++ {
		e = e.advance(e.assess())
	}
	end := e.assess()
	t.Logf("period 60: p′ %d, S %d, c/v %d, pressure %d", end.GeneralRateBP, end.S, end.Readout.OrganicCompositionBP, end.Readout.ReserveArmyPressureBP)
	if end.GeneralRateBP >= open.GeneralRateBP {
		t.Errorf("rate at period 60 = %d, want below %d", end.GeneralRateBP, open.GeneralRateBP)
	}
	if end.S <= open.S {
		t.Errorf("mass at period 60 = %d, want above %d", end.S, open.S)
	}
	if end.Readout.OrganicCompositionBP <= open.Readout.OrganicCompositionBP {
		t.Error("the organic composition should have risen")
	}
}

// Pins the calibration: modern plant employs 40% less labour per pound, and the
// labouring population grows at 80% of the rate of the capital advanced.
func TestEconomyCalibration(t *testing.T) {
	t.Parallel()
	at := func(e economy, period int64) assessment {
		for e.abode.Period < period {
			e = e.advance(e.assess())
		}
		return e.assess()
	}
	for _, tc := range []struct {
		field                                    economy
		period, rate, composition, reserve, wage int64
	}{
		{seedEconomy(), 60, 823, 148600, 3351, 2085},
		{seedEconomy(), 190, 405, 452900, 5343, 1833},
		// Without farming there is no rent, and the run is that of the towns alone.
		{townEconomy(), 60, 734, 175600, 3539, 2062},
		{townEconomy(), 190, 322, 620900, 5676, 1792},
	} {
		a := at(tc.field, tc.period)
		for _, f := range []struct {
			name             string
			got, want, slack int64
		}{
			{"p′", a.GeneralRateBP, tc.rate, 3},
			{"c/v", a.Readout.OrganicCompositionBP, tc.composition, 2000},
			{"reserve", a.Readout.ReserveArmyPressureBP, tc.reserve, 30},
			{"wage", a.Readout.WagePence, tc.wage, 3},
		} {
			if abs(f.got-f.want) > f.slack {
				t.Errorf("period %d: %s = %d, want about %d", tc.period, f.name, f.got, f.want)
			}
		}
	}
}

// Without accumulation the capital stays near its opening. But simple reproduction does
// not succeed by itself: the plant is not renewed evenly, and the departments never come
// into proportion, since there is no new capital to move.
func TestEconomySimpleReproduction(t *testing.T) {
	t.Parallel()
	e := seedEconomy().applyLevers(simulation.LeverUpdate{AccumulationRateBP: ptr(int64(0))})
	open := e.assess().Advanced
	var short int
	for year := 0; year < 200; year++ {
		a := e.assess()
		if abs(a.Advanced-open) > open/10 {
			t.Fatalf("year %d: K %d, opened with %d", year, a.Advanced, open)
		}
		if year >= 100 && a.exchange.supplied < ppm {
			short++
		}
		e = e.advance(a)
	}
	if short < 80 {
		t.Errorf("plant ran short in %d of the last 100 years", short)
	}
}

// The lever sets the average at the opening weights and value of labour-power; the weights
// of the trades have shifted a little since. Each capital keeps its ratio to it, even after a working day with no surplus labour at all.
func TestEconomyWorkingDayLeverKeepsRatios(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	for i := 0; i < 20; i++ {
		e = e.advance(e.assess())
	}
	e.pressureBP = 0 // wages at the value of labour-power
	zero, double := int64(0), int64(20000)
	e = e.applyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &zero})
	if a := e.assess(); a.S != 0 || a.GeneralRateBP != 0 {
		t.Errorf("s = %d, p′ = %d with no surplus labour, want 0", a.S, a.GeneralRateBP)
	}
	e = e.applyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &double})
	a := e.assess()
	if got := a.Readout.RateOfExploitationBP; abs(got-double) > 100 {
		t.Errorf("average s′ = %d, want %d", got, double)
	}
	byID := map[circulation.IndustrialCapitalID]int64{}
	for _, c := range a.Capitals {
		byID[c.ID] = c.SurplusRateBP
	}
	// matches 170% against tannery 100%
	got := RateBP(byID["5eed000000000000009111"], byID["5eed000000000000009001"])
	if abs(got-17000) > 5 {
		t.Errorf("ratio of matches to tannery = %d, want 17000", got)
	}
}

func TestEconomyEmptyField(t *testing.T) {
	t.Parallel()
	e := newEconomy(simulation.NewAbodeState(), nil)
	e = e.advance(e.assess())
	a := e.assess()
	if a.S != 0 || a.GeneralRateBP != 0 || a.Readout.TotalVariablePence != 0 {
		t.Errorf("empty field yields s=%d p′=%d v=%d, want zeros", a.S, a.GeneralRateBP, a.Readout.TotalVariablePence)
	}
}

func TestEconomyLongRunStaysInRange(t *testing.T) {
	t.Parallel()
	cases := map[string]*simulation.LeverUpdate{
		"as seeded": nil,
		"town":      nil,
		"extreme":   ptr(levers(100000, 1_000_000_000, 10000)),
		"cheap":     ptr(levers(100000, 1, 10000)),
		"immobile":  ptr(levers(100000, 1, 10000)),
	}
	for name, u := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := seedEconomy()
			if name == "town" {
				e = townEconomy()
			}
			if name == "immobile" {
				e.mobilityBP = 0
			}
			if u != nil {
				e = e.applyLevers(*u)
			}
			for period := 0; period < 10000; period++ {
				a := e.assess()
				r := a.Readout
				if a.C < 0 || a.V <= 0 || a.S < 0 || a.Advanced <= 0 || a.Advanced > maxAdvancedPence ||
					a.GeneralRateBP < 0 || r.TotalPopulation < e.abode.WorkerSupply || r.EmployedCount < 0 || r.ReserveArmyCount < 0 || r.SurplusLabourMinutes < 0 {
					t.Fatalf("period %d out of range: %+v", period, r)
				}
				e = e.advance(a)
			}
			// At a wage of £10m nothing is accumulated, so the population does not grow. As
			// seeded, rent has taken all surplus-value by about year 1,000 and growth ends.
			if name != "extreme" && name != "as seeded" && e.abode.WorkerSupply != simulation.IllustrativeSocietyPopulation {
				t.Errorf("supply = %d, want the ceiling", e.abode.WorkerSupply)
			}
			a := e.assess()
			t.Logf("p′ %d, advanced %d, c/v %d, pressure %d", a.GeneralRateBP, a.Advanced, a.Readout.OrganicCompositionBP, a.Readout.ReserveArmyPressureBP)
		})
	}
}

// Vol. III Ch. 9–10: whatever the degree of equalisation, Σ profit + rent = Σ s and
// Σ prices = Σ values. Without it each capital keeps what it produces.
func TestEconomyProfitsAndPricesConserve(t *testing.T) {
	t.Parallel()
	for _, mobility := range []int64{0, 3333, 5000, 9995, 10000} {
		e := seedEconomy()
		e.mobilityBP = mobility
		for period := 0; period <= 60; period++ {
			a := e.assess()
			var profit, value, price int64
			for _, k := range a.Capitals {
				s, average := int64(k.SurplusPence), mulDiv(a.S-a.Rent.TotalPence(), int64(k.TotalPence), a.Advanced)
				own := s
				if k.ID == farmID {
					own -= a.Rent.AbsolutePence
				}
				own -= mulDiv(own, a.Rent.DifferentialPence, a.S-a.Rent.AbsolutePence)
				if want := own + mulDiv(average, mobility, 10000) - mulDiv(own, mobility, 10000); abs(k.ProfitPence-want) > 3 {
					t.Fatalf("mobility %d, period %d: %s draws %d, want %d", mobility, period, k.Name, k.ProfitPence, want)
				}
				profit += k.ProfitPence + k.RentPence
				value += int64(k.CostPricePence) + s
				price += k.PricePence()
			}
			if profit != a.S || price != value || value != a.C+a.V+a.S {
				t.Fatalf("mobility %d, period %d: Σ profit and rent %d of %d, Σ prices %d of %d", mobility, period, profit, a.S, price, value)
			}
			e = e.advance(a)
		}
	}
}

// Where capital moves it leaves Department II, whose goods are wanted less as the
// composition rises. Where it does not, crashes move part of it, and more stays.
func TestEconomyDepartmentsGrowUnevenly(t *testing.T) {
	t.Parallel()
	second := func(mobility int64) int64 {
		e := seedEconomy()
		e.mobilityBP = mobility
		for range 60 {
			e = e.advance(e.assess())
		}
		a := e.assess()
		return RateBP(a.exchange.capital[1], a.Advanced)
	}
	open := seedEconomy().assess()
	if got := RateBP(open.exchange.capital[1], open.Advanced); abs(got-1897) > 5 {
		t.Errorf("Department II opens with %d bp of the capital, want about 1897", got)
	}
	if got := second(10000); abs(got-1101) > 20 {
		t.Errorf("Department II at full mobility = %d bp, want about 1101", got)
	}
	if got := second(0); abs(got-1276) > 30 {
		t.Errorf("Department II without mobility = %d bp, want about 1276", got)
	}
}

// A longer working day raises the rate of surplus-value, and returning the lever
// restores it, although the weights of the trades have shifted since the opening.
func TestEconomyWorkingDayLeverAfterDivergence(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	e.mobilityBP = 0
	for i := 0; i < 60; i++ {
		e = e.advance(e.assess())
	}
	if drift := abs(e.averageOwnRateBP() - e.anchorRateBP); drift < 50 {
		t.Fatalf("the average drifted by only %d bp, so the test proves nothing", drift)
	}
	opening, before := e.abode.SurplusRateBaseBP, e.assess()
	for _, step := range []int64{100, 500, 5000} {
		up := e.applyLevers(simulation.LeverUpdate{SurplusRateBaseBP: ptr(opening + step)})
		if got := up.assess(); got.S <= before.S || got.Readout.RateOfExploitationBP <= before.Readout.RateOfExploitationBP {
			t.Errorf("lever raised by %d bp: s %d → %d, s′ %d → %d", step, before.S, got.S,
				before.Readout.RateOfExploitationBP, got.Readout.RateOfExploitationBP)
		}
		if back := up.applyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &opening}).assess(); back.S != before.S {
			t.Errorf("lever returned from +%d bp: s = %d, want %d", step, back.S, before.S)
		}
	}
}

// The opening table of the design, in pounds: value and price of production.
func TestEconomyOpeningPricesOfProduction(t *testing.T) {
	t.Parallel()
	want := map[string][2]int64{"Bakery": {886, 681}, "Colliery": {6789, 7212}, "Farming": {4178, 4381}}
	var value, price int64
	for _, k := range seedEconomy().assess().Capitals {
		v, p := int64(k.CostPricePence)+int64(k.SurplusPence), k.PricePence()
		value += v
		price += p
		if w, ok := want[k.Name]; ok {
			delete(want, k.Name)
			if got := [2]int64{mulDiv(v, 1, 100), mulDiv(p, 1, 100)}; got != w {
				t.Errorf("%s: value and price £%v, want £%v", k.Name, got, w)
			}
		}
	}
	if len(want) != 0 {
		t.Errorf("trades not found: %v", want)
	}
	if v, p := mulDiv(value, 1, 100), mulDiv(price, 1, 100); v != 51302 || p != 51302 {
		t.Errorf("Σ values £%d, Σ prices £%d, want £51302 each", v, p)
	}
}
