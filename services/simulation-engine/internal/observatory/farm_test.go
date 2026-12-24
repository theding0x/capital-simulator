package observatory

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// twoCapitals is an economy of industry and farming, £1,000 each, with c, v and s given.
func twoCapitals(industry, farm [3]int64) assessment {
	a := assessment{Advanced: 200_000}
	for i, x := range [][3]int64{industry, farm} {
		id := circulation.IndustrialCapitalID("industry")
		if i == 1 {
			id = farmID
		}
		a.Capitals = append(a.Capitals, Capital{
			FieldCapital:  circulation.FieldCapital{ID: id, TotalPence: 100_000, CostPricePence: circulation.Pence(x[0] + x[1]), SurplusPence: circulation.Pence(x[2])},
			ConstantPence: x[0], VariablePence: x[1],
		})
		a.C, a.V, a.S = a.C+x[0], a.V+x[1], a.S+x[2]
	}
	return a
}

// oneSoil keeps differential rent out: the first investment alone is in use.
func oneSoil(a assessment, landedPower int64) RentReading {
	return readRent(a, priceUnit*100, landedPower, openingYieldFallBP) // £10 at opening prices
}

// Vol. III Ch. 45: industry 85c + 15v, farming 75c + 25v, s′ = 100%. Without landed
// property both sell at 120. With its full power the rate is 15%, and farming sells at its
// value of 125, of which 10 is rent.
func TestRent_MarxsCaseOfAbsoluteRent(t *testing.T) {
	t.Parallel()
	a := twoCapitals([3]int64{85_000, 15_000, 15_000}, [3]int64{75_000, 25_000, 25_000})
	for power, want := range map[int64][2]int64{0: {20_000, 0}, 10000: {15_000, 10_000}, 5000: {18_333, 3_333}} {
		r := oneSoil(a, power)
		if len(r.Investments) != 1 || r.DifferentialPence != 0 {
			t.Fatalf("differential rent %d on %d investments", r.DifferentialPence, len(r.Investments))
		}
		if abs(r.AverageProfitPence-want[0]) > 1 || abs(r.AbsolutePence-want[1]) > 1 {
			t.Errorf("power %d: profit %d and rent %d, want %v", power, r.AverageProfitPence, r.AbsolutePence, want)
		}
		if r.AbsoluteLimitPence != 10_000 {
			t.Errorf("limit %d, want 10000", r.AbsoluteLimitPence)
		}
		// Farming pays more than its value to no one: price ≤ 125 (#619).
		if price := r.CostPence + r.AverageProfitPence + r.TotalPence(); price > r.ValuePence {
			t.Errorf("power %d: price %d above the value %d", power, price, r.ValuePence)
		}
	}
}

// "If the average composition of agricultural capital were equal to, or higher than, that
// of the average social capital, then absolute rent … would disappear" (Ch. 45).
func TestRent_NoAbsoluteRentAtAverageComposition(t *testing.T) {
	t.Parallel()
	for _, farm := range [][3]int64{{85_000, 15_000, 15_000}, {90_000, 10_000, 10_000}, {85_000, 15_000, 60_000}} {
		a := twoCapitals([3]int64{85_000, 15_000, 15_000}, farm)
		for _, power := range []int64{0, 5000, 10000} {
			if r := readRent(a, priceUnit, power, openingYieldFallBP); r.AbsolutePence != 0 || r.AbsoluteLimitPence != 0 || r.DifferentialPence <= 0 {
				t.Errorf("%v at power %d: %+v", farm, power, r)
			}
		}
	}
}

// Engels's Table XI (Ch. 43): one capital of 50s. on each soil, at a price of production of
// 60s., gives rents of 0, 12, 24, 36 and 48 shillings.
func TestRent_TableXI(t *testing.T) {
	t.Parallel()
	const capital, price = 600, 60 // 50s. in pence, and shillings
	var in []Investment
	for i := len(soils) - 1; i >= 0; i-- {
		in = append(in, Investment{Soil: soils[i].Name, CapitalPence: capital, YieldPPM: soils[i].Bushels * perUnit})
	}
	var total int64
	for i, excess := range excessOverWorst(in) {
		rent := mulDiv(excess, price, capital)
		if want := int64(48 - 12*i); rent != want {
			t.Errorf("soil %s: %ds., want %ds.", in[i].Soil, rent, want)
		}
		total += rent
	}
	if total != 120 {
		t.Errorf("total rent %ds., want 120s.", total)
	}
}

// Capital goes to the best yield still open, and the parts sum to it.
func TestLayOut(t *testing.T) {
	t.Parallel()
	for _, capital := range []int64{1, 7000, 7001, 400_000, 30_000_000, maxAdvancedPence} {
		var sum int64
		last := int64(math.MaxInt64)
		orders := map[string]int64{}
		for _, in := range layOut(capital, openingYieldFallBP) {
			if in.YieldPPM > last || in.YieldPPM <= 0 || in.CapitalPence <= 0 || in.Order != orders[in.Soil]+1 {
				t.Fatalf("capital %d: %+v after a yield of %d", capital, in, last)
			}
			last, orders[in.Soil] = in.YieldPPM, in.Order
			sum += in.CapitalPence
		}
		if sum != capital {
			t.Errorf("laid out %d of %d", sum, capital)
		}
	}
	opening := layOut(400_000, openingYieldFallBP)
	if end := opening[len(opening)-1]; end.Soil != "E" || end.Order != 7 {
		t.Errorf("the opening is regulated by %+v, want the seventh investment on E", end)
	}
	for _, in := range opening {
		if in.Soil == "A" {
			t.Error("soil A is not in cultivation at the opening")
		}
	}
}

// The limit is what full power takes, also when rent takes the whole surplus-value, and
// no lesser power exceeds it.
func TestRent_LimitIsReached(t *testing.T) {
	t.Parallel()
	for _, wage := range []int64{2000, 4500, 5500} {
		e := seedEconomy()
		e.abode.BaseWagePence = wage
		for year := 0; year <= 100; year++ {
			var a assessment
			for _, power := range []int64{5000, 9999, 10000} {
				e.landedPowerBP = power
				a = e.assess()
				if r := a.Rent; r.AbsolutePence > r.AbsoluteLimitPence || power == 10000 && r.AbsolutePence != r.AbsoluteLimitPence {
					t.Fatalf("wage %d, year %d, power %d: %d of %d", wage, year, power, r.AbsolutePence, r.AbsoluteLimitPence)
				}
			}
			e = e.advance(a)
		}
	}
}

// The opening table of the design.
func TestRent_Opening(t *testing.T) {
	t.Parallel()
	r := seedEconomy().assess().Rent
	for name, x := range map[string][2]int64{
		"value": {r.ValuePence, 4178}, "cost-price": {r.CostPence, 3200}, "average profit": {r.AverageProfitPence, 406},
		"absolute": {r.AbsolutePence, 286}, "differential": {r.DifferentialPence, 489}, "price": {r.PricePence, 4381},
	} {
		if abs(x[0]-100*x[1]) > 100 {
			t.Errorf("%s = %d, want about £%d", name, x[0], x[1])
		}
	}
	if r.GrainPricePPM != ppm {
		t.Errorf("price of grain = %d, want %d", r.GrainPricePPM, ppm)
	}
}

// The figures of the default run.
func TestRent_TrialFigures(t *testing.T) {
	t.Parallel()
	ys, read := creditYears(seedEconomy(), 201, nil)
	for year, want := range map[int][6]int64{ // rent ÷ s (bp), differential and absolute (£), grain (‰), rate (bp), land (£)
		0:   {1192, 489, 286, 1000, 1015, 19_100},
		30:  {1441, 1371, 702, 987, 852, 52_450},
		60:  {1751, 3203, 1339, 968, 679, 130_600},
		100: {2254, 8081, 2605, 953, 506, 374_500},
	} {
		a := read[year]
		land := a.rentYear(int64(year), ys[year].AveragePPM).LandPricePence
		got := [6]int64{RateBP(a.Rent.TotalPence(), a.S), a.Rent.DifferentialPence / 100, a.Rent.AbsolutePence / 100, a.Rent.GrainPricePPM / 1000, a.AverageRateBP, *land / 100}
		for i := range got {
			if abs(got[i]-want[i]) > max(want[i]/200, 2) {
				t.Errorf("year %d: %v, want about %v", year, got, want)
				break
			}
		}
	}
	if a := read[60]; a.Rent.TotalPence() <= read[0].Rent.TotalPence() || a.Rent.GrainPricePPM >= ppm {
		t.Error("rent must rise while the price of grain falls (Ch. 46)")
	}
}

// Every year, at every setting of the two levers of competition: the rents of the
// investments sum to the whole, the worst yields no differential rent, rent stays within
// the surplus-value, and the farm's profit is the average.
func TestRent_EveryYear(t *testing.T) {
	t.Parallel()
	for _, power := range []int64{0, 5000, 10000} {
		e := seedEconomy()
		e.landedPowerBP = power
		for year := 0; year <= 200; year++ {
			a := e.assess()
			r := a.Rent
			var dr, ar int64
			for i, in := range r.Investments {
				dr, ar = dr+in.DifferentialPence, ar+in.AbsolutePence
				if in.DifferentialPence < 0 || in.AbsolutePence < 0 || i == len(r.Investments)-1 && in.DifferentialPence != 0 {
					t.Fatalf("power %d, year %d: %+v", power, year, in)
				}
			}
			if dr != r.DifferentialPence || ar != r.AbsolutePence || r.Reduced || r.TotalPence() > a.S || (ar > 0) != (power > 0) || ar > r.ValuePence-r.CostPence {
				t.Fatalf("power %d, year %d: %+v of s = %d", power, year, r, a.S)
			}
			for _, k := range a.Capitals {
				if k.ID == farmID && abs(k.ProfitPence-r.AverageProfitPence) > 3 {
					t.Fatalf("power %d, year %d: the farmer draws %d, want %d", power, year, k.ProfitPence, r.AverageProfitPence)
				}
			}
			e = e.advance(a)
		}
	}
}

// The fall in yields is the lever that decides most. Without it all capital goes to the best
// soil, and only absolute rent is left. A steeper fall gives dearer grain. It gives more rent
// on the whole, though not at every step, since investments are made one at a time.
func TestRent_YieldFall(t *testing.T) {
	t.Parallel()
	var share, grain int64
	for _, fall := range []int64{0, 300, 700, 1000} {
		e := seedEconomy()
		e.yieldFallBP = fall
		for year := 0; year < 200; year++ {
			e = e.advance(e.assess())
			a := e.assess()
			if r := a.Rent; r.TotalPence()+profits(a) != a.S || r.AbsolutePence <= 0 || (r.DifferentialPence > 0) != (fall > 0) {
				t.Fatalf("fall %d, year %d: %+v of s = %d", fall, year+1, r, a.S)
			}
		}
		a := e.assess()
		if fall == 0 {
			for _, in := range a.Rent.Investments {
				if in.Soil != "E" {
					t.Errorf("without a fall, capital lies on soil %s", in.Soil)
				}
			}
		}
		s, g := RateBP(a.Rent.TotalPence(), a.S), a.Rent.GrainPricePPM
		if s <= share || g <= grain {
			t.Errorf("fall %d: rent %d bp and grain %d, no more than %d and %d at a lesser fall", fall, s, g, share, grain)
		}
		share, grain = s, g
	}
}

func profits(a assessment) int64 {
	var sum int64
	for _, k := range a.Capitals {
		sum += k.ProfitPence
	}
	return sum
}

// In one year, more power gives more rent and a lower average rate. Over a run, full
// power leaves less capital than none.
func TestRent_LandedPower(t *testing.T) {
	t.Parallel()
	at := func(e economy, power int64) assessment {
		e.landedPowerBP = power
		return e.assess()
	}
	e, free, full := seedEconomy(), seedEconomy(), seedEconomy()
	free.landedPowerBP, full.landedPowerBP = 0, 10000
	for year := 0; year <= 200; year++ {
		last := at(e, 0)
		for power := int64(2500); power <= 10000; power += 2500 {
			next := at(e, power)
			if next.Rent.TotalPence() <= last.Rent.TotalPence() || next.AverageRateBP > last.AverageRateBP || next.GeneralRateBP != last.GeneralRateBP {
				t.Fatalf("year %d: power %d gives rent %d at %d bp", year, power, next.Rent.TotalPence(), next.AverageRateBP)
			}
			last = next
		}
		if year > 0 && full.assess().Advanced >= free.assess().Advanced {
			t.Fatalf("year %d: landed property did not slow accumulation", year)
		}
		e, free, full = e.advance(e.assess()), free.advance(free.assess()), full.advance(full.assess())
	}
}

// As mobility nears 100% every profit nears the average.
func TestRent_MobilityIsContinuous(t *testing.T) {
	t.Parallel()
	at := func(mobility int64) assessment {
		e := seedEconomy()
		e.mobilityBP = mobility
		return e.assess()
	}
	near, whole := at(9995), at(10000)
	for i, k := range whole.Capitals {
		if got := near.Capitals[i]; abs(got.ProfitPence-k.ProfitPence) > int64(k.SurplusPence)/1000 || got.RentPence != k.RentPence {
			t.Errorf("%s: %d at 99.95%%, %d at 100%%", k.Name, got.ProfitPence, k.ProfitPence)
		}
	}
	for _, k := range at(0).Capitals {
		if k.ProfitPence >= int64(k.SurplusPence) || k.ProfitPence < 0 {
			t.Errorf("immobile %s draws %d of %d produced", k.Name, k.ProfitPence, k.SurplusPence)
		}
	}
}

// Rents reckoned above all surplus-value are reduced to it, and no profit is left.
func TestRent_NeverExceedsSurplusValue(t *testing.T) {
	t.Parallel()
	a := seedEconomy().applyLevers(simulation.LeverUpdate{BaseWagePence: ptr(int64(6000))}).assess()
	if !a.Rent.Reduced || a.Rent.TotalPence() != a.S || a.AverageRateBP != 0 || a.Rent.DifferentialPence <= a.Rent.AbsolutePence {
		t.Errorf("s = %d, rate %d, rent %+v", a.S, a.AverageRateBP, a.Rent)
	}
	for _, u := range []simulation.LeverUpdate{
		levers(100000, 1, 10000), levers(0, 2500, 5000), levers(100000, 1_000_000_000, 10000), levers(1, 100, 0),
	} {
		for _, mobility := range []int64{0, 9995, 10000} {
			for _, power := range []int64{0, 10000} {
				e := seedEconomy().applyLevers(u)
				e.mobilityBP, e.landedPowerBP = mobility, power
				for year := 0; year < 10_000; year++ {
					a := e.assess()
					var profit int64
					for _, k := range a.Capitals {
						profit += k.ProfitPence
						if k.ProfitPence < 0 {
							t.Fatalf("levers %+v, year %d: %s draws %d", u, year, k.Name, k.ProfitPence)
						}
					}
					if r := a.Rent; r.TotalPence() < 0 || profit+r.TotalPence() != a.S || r.GrainPricePPM <= 0 || r.PricePence <= 0 {
						t.Fatalf("levers %+v, year %d: s %d, %+v", u, year, a.S, r)
					}
					e = e.advance(a)
				}
			}
		}
	}
}

func TestRent_WithoutFarming(t *testing.T) {
	t.Parallel()
	a := townEconomy().assess()
	if a.Rent.TotalPence() != 0 || a.Rent.Investments != nil || a.AverageRateBP != a.GeneralRateBP {
		t.Errorf("towns alone pay no rent: %+v", a.Rent)
	}
}

// The money form of capital at the opening, and what quicker selling sets free.
func TestMoney_Opening(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	p := r.Snapshot().Circulation.Plant
	m := p.Money[0]
	if abs(m.PurchasePence-108_900) > 200 || abs(m.WearPence-2_172_300) > 500 || m.HoardPence != 0 || m.AwaitingPence != 0 {
		t.Errorf("opening money %+v", m)
	}
	if abs(p.FreedByTenDaysPence-110_600) > 200 {
		t.Errorf("ten days set free %d, want about £1,106", p.FreedByTenDaysPence)
	}
	for range 7 {
		r.Advance(10)
		snap := r.Snapshot()
		p = snap.Circulation.Plant
		now := p.Money[len(p.Money)-1]
		if len(p.Money) > maxSeries || len(p.Money) != len(p.Cycle) || now.Period != snap.Tick || now.HoardPence != p.HoardPence || now.AwaitingPence != p.AwaitingPence {
			t.Fatalf("year %d: %+v beside %+v", snap.Tick, now, p)
		}
		rent := snap.Distribution.Rent
		if y := rent.Series[len(rent.Series)-1]; len(rent.Series) != len(p.Money) || y.Period != snap.Tick || y.RentPence != rent.TotalPence() || *y.LandPricePence != *rent.LandPricePence {
			t.Fatalf("year %d: rent series ends with %+v", snap.Tick, y)
		}
	}
}
