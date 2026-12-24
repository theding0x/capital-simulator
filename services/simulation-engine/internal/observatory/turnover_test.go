package observatory

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func calibrated(change func(*calibration)) economy {
	cal := defaultCalibration()
	change(&cal)
	return newCalibratedEconomy(simulation.NewAbodeState(), seedField(), cal)
}

// crisisYears runs the economy and lists its years of crisis.
func crisisYears(e economy, years int64) []int64 {
	var out []int64
	for year := int64(0); year < years; year++ {
		a := e.assess()
		if a.Crisis {
			out = append(out, year)
		}
		e = e.advance(a)
	}
	return out
}

func TestIsqrt(t *testing.T) {
	t.Parallel()
	for _, x := range []uint64{0, 1, 2, 3, 4, 8, 9, 15, 16, 1 << 40, 999_999_999_999_999_999, 1<<63 - 1} {
		r := isqrt(x)
		if r*r > x || (r+1)*(r+1) <= x {
			t.Errorf("isqrt(%d) = %d", x, r)
		}
	}
}

// At sixteen times the opening composition, plant costs half as much.
func TestPlantPrice(t *testing.T) {
	t.Parallel()
	if got := plantPrice(priceUnit, 9_000_000, 16*9_000_000); abs(got-priceUnit/2) > 1 {
		t.Errorf("price = %d, want half of %d", got, int64(priceUnit))
	}
	if got := plantPrice(priceUnit/2, 9_000_000, 9_000_000); got != priceUnit/2 {
		t.Errorf("price rose to %d", got)
	}
}

// K = F + (cc + v) ÷ n, with K, c and v as seeded.
func TestOpeningPlantKeepsTheSeeds(t *testing.T) {
	t.Parallel()
	seeds := seedField()
	want := map[string][2]int64{"Gas-works": {6, 6169}, "Colliery": {8, 7291}, "Locomotive works": {2, 5684}, "Bakery": {12, 756}, "Farming": {1, 889}}
	var plant int64
	for i, k := range newCapitals(seeds, defaultCalibration()) {
		if k.TotalPence != seeds[i].TotalPence || k.CostPricePence != seeds[i].CostPricePence {
			t.Errorf("%s: K %d, k %d; seeded %d, %d", k.Name, k.TotalPence, k.CostPricePence, seeds[i].TotalPence, seeds[i].CostPricePence)
		}
		if k.ConstantPence != k.CirculatingPence+mulDiv(k.FixedPence(), 1, 10) || k.CirculatingPence < 0 {
			t.Errorf("%s: c %d is not materials %d and wear of %d", k.Name, k.ConstantPence, k.CirculatingPence, k.FixedPence())
		}
		if w, ok := want[k.Name]; ok && (k.TurnoversPerYear != w[0] || abs(k.FixedPence()-100*w[1]) > 60) {
			t.Errorf("%s: n %d, plant %d; want %v", k.Name, k.TurnoversPerYear, k.FixedPence(), w)
		}
		plant += k.FixedPence()
	}
	if abs(plant-4_344_600) > 100 {
		t.Errorf("plant = %d, want about £43,446", plant)
	}
}

// With the same plant, materials and wages, more turnovers a year need a smaller
// advance and so give a higher rate of profit (Vol. III Ch. 4).
func TestTurnoverRaisesTheRateOfProfit(t *testing.T) {
	t.Parallel()
	k := newCapitals(seedField(), defaultCalibration())[0]
	slow := k.FixedPence() + k.CirculatingAdvance()
	k.TurnoversPerYear *= 2
	if fast := k.FixedPence() + k.CirculatingAdvance(); fast >= slow || RateBP(int64(k.SurplusPence), fast) <= RateBP(int64(k.SurplusPence), slow) {
		t.Errorf("advance %d → %d with twice the turnovers", slow, fast)
	}
}

// No money appears from nowhere: each year the advance and the hoards grow by the
// accumulated profit less what a crisis or a crash destroys and writes off, to the penny.
func TestYearConservesMoney(t *testing.T) {
	t.Parallel()
	wealth := func(e economy) (sum int64) {
		for _, k := range e.capitals {
			sum += int64(k.TotalPence) + k.HoardPence
		}
		return sum
	}
	for name, u := range map[string]simulation.LeverUpdate{
		"default":      {},
		"slow":         {AccumulationRateBP: ptr(int64(3000))},
		"all invested": {AccumulationRateBP: ptr(int64(10000))},
	} {
		for _, mobility := range []int64{0, 10000} {
			e := seedEconomy().applyLevers(u)
			e.mobilityBP = mobility
			for year := 0; year < 400; year++ {
				a := e.assess()
				var accumulated int64
				for _, sum := range a.accumulated {
					accumulated += sum
				}
				next, f := e.move(a)
				if got, want := wealth(next), wealth(e)+accumulated-f.Destroyed-f.WrittenOff; got != want {
					t.Fatalf("%s, mobility %d, year %d: %d, want %d", name, mobility, year, got, want)
				}
				crash := a.exchange.crash != [2]bool{} // it may write off goods and close nothing
				if lost := f.Destroyed > 0; a.Crisis && !lost || lost && !a.Crisis && !crash || a.Crisis && f.Invested != 0 {
					t.Fatalf("%s, year %d: crisis %v with %+v", name, year, a.Crisis, f)
				}
				for _, k := range next.capitals {
					if k.VariablePence <= 0 || k.CirculatingPence <= 0 || k.HoardPence < 0 || k.shortfall < 0 || int64(len(k.plant)) > e.cal.plantLife {
						t.Fatalf("%s, year %d: %+v", name, year, k)
					}
				}
				e = next
			}
		}
	}
}

// The base run and its controls, as in the design. The cycle follows the life of
// the plant, and exists only if renewals fall due together.
func TestCrisesFollowTheTurnoverOfPlant(t *testing.T) {
	t.Parallel()
	every := func(first, step, n int64) (out []int64) {
		for i := range n {
			out = append(out, first+i*step)
		}
		return out
	}
	alpha := func(bp int64) economy {
		return seedEconomy().applyLevers(simulation.LeverUpdate{AccumulationRateBP: &bp})
	}
	for name, tc := range map[string]struct {
		e    economy
		want []int64
	}{
		"default":          {seedEconomy(), every(14, 10, 10)},
		"no mobility":      {immobile(), []int64{14, 24, 30, 43, 53, 63, 73, 93, 103, 113, 123, 133, 141}},
		"without farming":  {townEconomy(), every(14, 10, 9)},
		"evenly aged":      {calibrated(func(c *calibration) { c.openingAges = every(0, 1, 10) }), nil},
		"wider bunch":      {calibrated(func(c *calibration) { c.openingAges = every(2, 1, 7) }), nil},
		"seven-year life":  {calibrated(func(c *calibration) { c.plantLife = 7; c.openingAges = []int64{3, 4, 5, 6, 6} }), append(every(9, 7, 8), 72)},
		"no accumulation":  {alpha(0), []int64{4}}, // the goods first unsold are written off, and little follows
		"all accumulated":  {alpha(10000), every(4, 10, 6)},
		"slow, 30 percent": {alpha(3000), every(24, 10, 12)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := crisisYears(tc.e, 200); !slices.Equal(got, tc.want) {
				t.Errorf("crises in %v, want %v", got, tc.want)
			}
		})
	}
}

// The first crisis, year by year.
func TestFirstCrisis(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	var years []assessment
	var moved []flows
	for range 18 {
		a := e.assess()
		next, f := e.move(a)
		years, moved = append(years, a), append(moved, f)
		e = next
	}
	for year, want := range map[int][4]int64{ // p′ (bp), capital advanced (£), s (£), wage (pence)
		12: {1121, 82247, 9217, 2229},
		13: {1106, 93497, 10339, 2227},
		14: {1014, 100427, 10182, 2316},
		15: {1109, 93089, 10319, 2299},
		16: {1025, 99683, 10212, 2272},
		17: {1049, 101439, 10642, 2227},
	} {
		a := years[year]
		got := [4]int64{a.GeneralRateBP, a.Advanced / 100, a.S / 100, a.Readout.WagePence}
		for i, slack := range [4]int64{4, 100, 20, 3} {
			if abs(got[i]-want[i]) > slack {
				t.Errorf("year %d: %v, want about %v", year, got, want)
				break
			}
		}
	}
	if lost := RateBP(moved[14].Destroyed, years[14].Advanced); abs(lost-603) > 10 {
		t.Errorf("destroyed %d bp of the advance, want about 603", lost)
	}
	if lost := RateBP(moved[14].WrittenOff, years[14].Advanced); abs(lost-760) > 10 {
		t.Errorf("wrote off %d bp of the advance, want about 760", lost)
	}
	if moved[15].Renewed < 3*moved[14].Destroyed {
		t.Errorf("renewed %d the year after: a crisis is the starting-point of large new investments", moved[15].Renewed)
	}
}

// Workers are dismissed when plant is renewed, not when capital is added to.
func TestRenewalRepelsWorkers(t *testing.T) {
	t.Parallel()
	k := newCapitals(seedField(), defaultCalibration())[0]
	k.plant = []batch{{pence: k.FixedPence(), age: 0, price: priceUnit}}
	k.ModernVariablePence = k.VariablePence / 2
	kept, _ := k.year(defaultCalibration(), 0, priceUnit, ppm)
	if kept.VariablePence != k.VariablePence {
		t.Errorf("v %d → %d without renewal", k.VariablePence, kept.VariablePence)
	}
	k.plant[0].age = 9
	renewed, f := k.year(defaultCalibration(), 0, priceUnit, ppm)
	if f.Renewed != k.FixedPence() || renewed.VariablePence >= k.VariablePence*6/10 {
		t.Errorf("v %d → %d on renewing all plant, want about half", k.VariablePence, renewed.VariablePence)
	}
}

func TestWithoutCounteractingCauses(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	if a := e.assess(); a.WithoutCausesBP != a.GeneralRateBP {
		t.Errorf("opening: %d without the causes, %d with", a.WithoutCausesBP, a.GeneralRateBP)
	}
	for year := 0; year <= 190; year++ {
		a := e.assess()
		// Early on wages stand above their opening level, so the line lies higher.
		if early := year <= 9 || year == 14; year > 0 && !early && a.WithoutCausesBP > a.GeneralRateBP {
			t.Fatalf("year %d: %d without the causes, %d with", year, a.WithoutCausesBP, a.GeneralRateBP)
		}
		if year == 190 && abs(a.WithoutCausesBP-212) > 5 {
			t.Errorf("year 190: %d, want about 212", a.WithoutCausesBP)
		}
		e = e.advance(a)
	}
}

// Each of the three conditions is needed, and no crisis follows directly on another.
func TestBreaksOut(t *testing.T) {
	t.Parallel()
	e := economy{last: reading{advanced: 1000, surplus: 100, wage: 20, known: true}}
	for name, tc := range map[string]struct {
		advanced, s, wage int64
		change            func(*reading)
		want              bool
	}{
		"all three":            {1100, 100, 21, nil, true},
		"capital did not grow": {1000, 90, 21, nil, false},
		"grew by 1 percent":    {1010, 90, 21, nil, true},
		"grew by less":         {1009, 90, 21, nil, false},
		"surplus-value grew":   {1100, 101, 21, nil, false},
		"wage did not rise":    {1100, 90, 20, nil, false},
		"crisis last year":     {1100, 90, 21, func(r *reading) { r.crisis = true }, false},
		"first year":           {1100, 90, 21, func(r *reading) { r.known = false }, false},
	} {
		e := e
		if tc.change != nil {
			tc.change(&e.last)
		}
		if got := e.breaksOut(assessment{Advanced: tc.advanced, S: tc.s}, tc.wage); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestYearConservesMoneyForAnySmallCapital(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(1867, 1885))
	for range 20000 {
		cost := 1 + rng.Int64N(300)
		k := newCapitals([]circulation.FieldCapital{{
			ID: "x", TotalPence: circulation.Pence(1 + rng.Int64N(400)), CostPricePence: circulation.Pence(cost),
			SurplusPence: circulation.Pence(rng.Int64N(cost + 1)), TurnoverNumber: 1 + rng.Int64N(12),
		}}, defaultCalibration())[0]
		for range 12 {
			accumulated, before := rng.Int64N(30), int64(k.TotalPence)+k.HoardPence
			next, _ := k.year(defaultCalibration(), accumulated, priceUnit, ppm)
			if got := int64(next.TotalPence) + next.HoardPence; got != before+accumulated || next.CirculatingPence < 0 || next.VariablePence < 0 {
				t.Fatalf("%+v\nplus %d gives %+v", k, accumulated, next)
			}
			k = next
		}
	}
}

// Capitals no seed contains must still move without panic or loss.
func TestYearOfOddCapitals(t *testing.T) {
	t.Parallel()
	for _, fc := range []circulation.FieldCapital{
		{ID: "none"},
		{ID: "no constant capital", TotalPence: 100, CostPricePence: 100, SurplusPence: 500},
		{ID: "no surplus", TotalPence: 100000, CostPricePence: 80000, TurnoverNumber: 4},
		{ID: "all plant", TotalPence: 100_000_000, CostPricePence: 100, SurplusPence: 10, TurnoverNumber: 4},
		{ID: "a penny", TotalPence: 1, CostPricePence: 1, SurplusPence: 1},
		{ID: "no plant", TotalPence: 165, CostPricePence: 11, SurplusPence: 11, TurnoverNumber: 9},
	} {
		k := newCapitals([]circulation.FieldCapital{fc}, defaultCalibration())[0]
		for year := range 40 {
			before := int64(k.TotalPence) + k.HoardPence
			next, f := k.year(defaultCalibration(), 7, priceUnit*3/4, ppm-int64(year%3)*ppm/2)
			if year%14 == 13 {
				next, f = k.crisis(defaultCalibration(), 7, priceUnit*3/4)
			}
			if got := int64(next.TotalPence) + next.HoardPence; got != before+7-f.Destroyed {
				t.Fatalf("%s, year %d: %d, want %d", fc.ID, year, got, before+7-f.Destroyed)
			}
			k = next
		}
	}
}

// Every trade's days are one turnover, and its working period lies within the text.
func TestTurnoverDaysAreOneTurnover(t *testing.T) {
	t.Parallel()
	for _, k := range newCapitals(seedField(), defaultCalibration()) {
		d := k.Days
		if sum := d.Work + d.Nature + d.Stock + d.Sell + d.Buy; sum*k.TurnoversPerYear != 360 || d.Work <= 0 {
			t.Errorf("%s: %+v sums to %d at %d turnovers a year", k.Name, d, sum, k.TurnoversPerYear)
		}
		if k.Name == "Locomotive works" && d.Work != 90 || k.Name == "Tannery" && (d.Nature < 45 || d.Nature > 60) {
			t.Errorf("%s: %+v departs from Vol. II Ch. 12–13", k.Name, d)
		}
	}
}
