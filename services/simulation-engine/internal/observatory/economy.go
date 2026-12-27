// Package observatory runs the Atlas Observatory as ephemeral, per-session,
// in-memory simulation runs. A Manager seeds each browser session's Run from an
// immutable template (loaded once from the store at boot) and advances it on
// poll; nothing is written back to the store, so a page reload (new session)
// starts a clean run from seed.
package observatory

import (
	"slices"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

const (
	// newHiringBP is the labour modern plant employs per pound, relative to the
	// plant before it: 40% less. As capital accumulates and its plant is renewed,
	// the composition rises, the variable part grows "but in a constantly
	// diminishing proportion" (Vol. I Ch. 25 §3), and trades stay different. A
	// calibration, not a figure from Capital.
	newHiringBP = 6000
	// supplyGrowthBP is the growth of the labouring population relative to that of
	// the capital advanced, averaged over growthYears, since a population cannot
	// follow one year's wave of investment. It is above newHiringBP, so that a
	// rising composition forms a reserve army, and below 100%, so that at a
	// constant one the reserve is absorbed (Ch. 25 §§1, 3). Also a calibration.
	supplyGrowthBP = 8000
	growthYears    = 10
	// openingGrowth, 5%, stands for the growth of capital before the run opens.
	openingGrowth = 50_000
	// crisisGrowthPercent is the least growth of the capital advanced, in a year, that a
	// crisis presupposes. A calibration.
	crisisGrowthPercent = 1
	growthUnit          = 1_000_000
	// milli counts the labouring population in thousandths of a worker, so that
	// slow growth is not lost to rounding.
	milli = 1000
	// minWagePence (£1) keeps the rate of surplus-value, and so every product of
	// it, inside int64.
	minWagePence = 100
	// maxAdvancedPence (£1 trillion) ends accumulation in a run left going for
	// thousands of periods. It keeps every later product inside int64.
	maxAdvancedPence = 100_000_000_000_000
)

// economy is the one economy the whole Atlas reads. The capitals are its base;
// abode holds their totals, the levers and the labouring population.
type economy struct {
	abode    simulation.AbodeState
	capitals []Capital

	// anchorRateBP is the average of the capitals' own rates of surplus-value
	// at the opening. A capital's rate is own × lever ÷ anchor, so ratios between
	// capitals are kept, and the average drifts as their weights change.
	anchorRateBP int64
	// openingWagePence is the value of labour-power as seeded. With the working
	// day it fixes the new value a worker creates, which a later change in the
	// wage leaves alone (Vol. I Ch. 17).
	openingWagePence int64
	supplyMilli      int64 // the labouring population × milli
	// pressureBP is the reserve army of the period before, as a part of the
	// labouring population. It presses on the wage paid now.
	pressureBP int64
	// mobilityBP is the degree to which competition equalises the rates of profit,
	// "to a greater or lesser degree, depending on the extent of capitalist
	// development" (Vol. III Ch. 10). 10000: every capital draws the average
	// profit. 0: each keeps the surplus-value it produces.
	mobilityBP int64
	// landedPowerBP is the part of the excess of the farm's surplus-value over the
	// average profit that landowners withhold as absolute rent (farm.go).
	landedPowerBP int64
	// yieldFallBP is how much less each investment on a soil yields than the one before it.
	yieldFallBP int64

	cal calibration
	// openingRateBP is the average rate of surplus-value at the opening.
	openingRateBP int64
	openingRatio  int64   // c/v at the opening × ratioUnit
	plantPrice    int64   // of the year before; it never rises
	openingGrain  int64   // the price of grain at the opening; 0 without farming
	growth        []int64 // of the capital advanced in the last growthYears × growthUnit
	last          reading // the year before, against which a crisis shows itself
	market        market  // what the departments have sold and what lies unsold
}

// reading is what the test for a crisis remembers of a year.
type reading struct {
	advanced, surplus, wage int64
	crisis                  bool
	known                   bool
}

// assessment is the economy read at one instant: what every depth displays.
type assessment struct {
	Readout  simulation.AbodeReadout
	Capitals []Capital // SurplusPence, SurplusRateBP and ProfitPence filled in

	C, V, S       int64
	Advanced      int64 // total capital advanced, the denominator of the rate of profit
	GeneralRateBP int64 // S ÷ Advanced, before "the division of profit into different independent categories" (Vol. III Ch. 13)
	AverageRateBP int64 // (S − rent) ÷ Advanced, the average profit "already limited by the deduction of rent" (Ch. 48)
	Rent          RentReading

	Crisis bool
	// WithoutCausesBP is the rate of profit on the same plant and the same v, at the
	// opening rate of surplus-value and the opening price of plant: without the causes
	// that "hamper, retard, and partly paralyse this fall" (Vol. III Ch. 14).
	WithoutCausesBP int64
	plantPrice      int64
	saved           []int64 // the profit each capital accumulates
	accumulated     []int64 // the same sum as new capital moves it between the trades
	full            bool    // the run has reached maxAdvancedPence and accumulates no more
	exchange        exchange

	// The part of S accumulated this period, as it would divide into new c and new v
	// if it were all invested at once. The opening proportion of the departments is
	// drawn from it, before any sales are known.
	NewConstantPence int64
	NewVariablePence int64
}

// newEconomy founds the economy on the seeded capitals. From the seeded abode it
// keeps the wage, the accumulation rate and the ratio of labour supply to
// employment; c, v and the average rate of surplus-value come from the capitals.
func newEconomy(seed simulation.AbodeState, field []circulation.FieldCapital) economy {
	return newCalibratedEconomy(seed, field, defaultCalibration())
}

func newCalibratedEconomy(seed simulation.AbodeState, field []circulation.FieldCapital, cal calibration) economy {
	e := economy{
		abode:            seed,
		capitals:         newCapitals(field, cal),
		openingWagePence: seed.BaseWagePence,
		mobilityBP:       10000,
		landedPowerBP:    openingLandedPowerBP,
		yieldFallBP:      openingYieldFallBP,
		cal:              cal,
		plantPrice:       priceUnit,
	}
	e.sumStock()
	// The marginal composition, displacement and mechanisation of the persisted
	// general law have no part in this economy.
	e.abode.MarginalCompositionBP = 0
	e.abode.DisplacementRateBP = 0
	e.abode.ProductivityGrowthBP = 0

	e.anchorRateBP = e.averageOwnRateBP()
	e.abode.SurplusRateBaseBP = e.anchorRateBP

	seedEmployed := mulDiv(int64(seed.VariablePence), 1, seed.BaseWagePence)
	e.pressureBP = RateBP(seed.WorkerSupply-seedEmployed, seed.WorkerSupply)
	employedMilli := mulDiv(int64(e.abode.VariablePence), milli, e.pressedWage())
	e.setSupply(mulDiv(employedMilli, seed.WorkerSupply, seedEmployed))
	e.openingRatio = e.modernRatio()
	opening := e.assess()
	e.market = openingMarket(opening)
	e.openingRateBP = opening.Readout.RateOfExploitationBP
	e.openingGrain = opening.Rent.grainPrice()
	return e
}

func (e *economy) setSupply(workersMilli int64) {
	e.supplyMilli = min(workersMilli, simulation.IllustrativeSocietyPopulation*milli)
	e.abode.WorkerSupply = e.supplyMilli / milli
}

// sumStock makes the social c and v the sums over the capitals.
func (e *economy) sumStock() {
	var c, v int64
	for _, k := range e.capitals {
		c += k.ConstantPence
		v += k.VariablePence
	}
	e.abode.ConstantPence, e.abode.VariablePence = simulation.Pence(c), simulation.Pence(v)
}

// modernRatio is c/v with the labour that wholly modern plant would employ.
func (e economy) modernRatio() int64 {
	var v int64
	for _, k := range e.capitals {
		v += k.ModernVariablePence
	}
	return mulDiv(int64(e.abode.ConstantPence), ratioUnit, v)
}

// averageOwnRateBP is the capitals' own rates averaged by variable capital.
func (e economy) averageOwnRateBP() int64 {
	var s, v int64
	for _, k := range e.capitals {
		s += mulDiv(k.VariablePence, k.OwnSurplusRateBP, 10000)
		v += k.VariablePence
	}
	return RateBP(s, v)
}

// pressedWage is the value of labour-power as the reserve army of the period
// before presses it down (Vol. I Ch. 25 §3). The limit, half that value, is a
// calibration.
func (e economy) pressedWage() int64 {
	return e.abode.BaseWagePence - mulDiv(e.abode.BaseWagePence, e.pressureBP, 20000)
}

// paidWage is the wage at which v is spent. While labour is to be had it is the
// pressed wage. Once v would hire more workers than there are, the capitals bid
// for them and the wage rises until v is absorbed (Ch. 25 §1), so no worker is
// counted who does not exist.
func (e economy) paidWage() int64 {
	wage := e.pressedWage()
	if e.supplyMilli > 0 {
		// Rounded up, so that no more workers are hired than there are.
		wage = max(wage, (int64(e.abode.VariablePence)*milli+e.supplyMilli-1)/e.supplyMilli)
	}
	return wage
}

// newValuePerWorker is the value a worker of the capital adds in a period: the
// opening value of labour-power × (1 + s′ᵢ), as the working-day lever sets s′ᵢ.
func (e economy) newValuePerWorker(k Capital) int64 {
	rate := mulDiv(k.OwnSurplusRateBP, e.abode.SurplusRateBaseBP, e.anchorRateBP)
	return mulDiv(e.openingWagePence, 10000+rate, 10000)
}

// assess reads the economy: v at the wage paid gives the workers employed; each
// capital produces s = v × (new value per worker − wage) ÷ wage; and competition
// equalises the profits as far as capital is mobile (distribute). A capital whose
// workers add no more than their wage produces no surplus-value; the loss is not
// shown.
func (e economy) assess() assessment {
	a := assessment{
		Capitals:   make([]Capital, len(e.capitals)),
		C:          int64(e.abode.ConstantPence),
		V:          int64(e.abode.VariablePence),
		saved:      make([]int64, len(e.capitals)),
		plantPrice: plantPrice(e.plantPrice, e.openingRatio, e.modernRatio()),
	}
	copy(a.Capitals, e.capitals)

	wage := e.paidWage()
	advances := make([]int64, len(a.Capitals))
	for i := range a.Capitals {
		k := &a.Capitals[i]
		unpaid := max(e.newValuePerWorker(*k)-wage, 0)
		k.SurplusRateBP = RateBP(unpaid, wage)
		s := mulDiv(k.VariablePence, unpaid, wage)
		k.SurplusPence = circulation.Pence(s)
		a.S += s
		advances[i] = int64(k.TotalPence)
		a.Advanced += advances[i]
	}
	a.GeneralRateBP = RateBP(a.S, a.Advanced)
	a.Crisis = e.breaksOut(a, wage)
	a.WithoutCausesBP = e.withoutCauses(a)

	a.Rent = readRent(a, a.plantPrice, e.landedPowerBP, e.yieldFallBP)
	a.AverageRateBP = RateBP(a.S-a.Rent.TotalPence(), a.Advanced)

	var accumulated int64
	for i, profit := range e.distribute(a.Capitals, advances, a.Rent) {
		k := &a.Capitals[i]
		k.ProfitPence = profit
		k.AverageProfitPence = mulDiv(a.S-a.Rent.TotalPence(), advances[i], a.Advanced)
		if k.ID == farmID {
			k.RentPence = a.Rent.TotalPence()
			a.Rent.PricePence = k.PricePence()
			a.Rent.GrainPricePPM = ppm
			if e.openingGrain > 0 {
				a.Rent.GrainPricePPM = mulDiv(a.Rent.grainPrice(), ppm, e.openingGrain)
			}
		}
		sum := mulDiv(profit, e.abode.AccumulationRateBP, 10000)
		newV := mulDiv(mulDiv(sum, e.cal.hiringBP, 10000), k.VariablePence, k.ConstantPence+k.VariablePence)
		a.saved[i] = sum
		a.NewVariablePence += newV
		a.NewConstantPence += sum - newV
		accumulated += sum + k.HoardPence
	}
	if a.Advanced+accumulated > maxAdvancedPence {
		clear(a.saved)
		a.full = true
		a.NewConstantPence, a.NewVariablePence = 0, 0
	}
	a.Readout = e.readout(a, wage)
	e.trade(&a)
	return a
}

// breaksOut tells whether the year is one of crisis. The model is the limiting case
// Marx calls absolute over-production of capital: "the increased capital C + ΔC would
// produce no more, or even less, profit than capital C before its expansion by ΔC",
// owing to "a rise in the money-value of the variable capital (because of increased
// wages)" (Vol. III Ch. 15 §3). C must have grown by crisisGrowthPercent, so that a rise
// of a few pence is not taken for expansion. No crisis follows directly on another.
func (e economy) breaksOut(a assessment, wage int64) bool {
	return e.last.known && !e.last.crisis &&
		(a.Advanced-e.last.advanced)*100 >= e.last.advanced*crisisGrowthPercent && a.S <= e.last.surplus && wage > e.last.wage
}

func (e economy) withoutCauses(a assessment) int64 {
	advanced := a.Advanced
	for _, k := range e.capitals {
		// What waits to replace scrapped plant was written down at last year's price.
		advanced += atOpeningPrices(k.plant) + mulDiv(k.awaiting, priceUnit, e.plantPrice) - k.FixedPence()
	}
	return RateBP(mulDiv(a.V, e.openingRateBP, 10000), advanced)
}

// distribute gives the profit of each capital: (1 − mobility) × its own
// surplus-value + mobility × the average profit on its advance (Vol. III
// Ch. 9–10). Its own is what rent leaves of it: the farm first pays absolute rent, then
// every capital its part of differential rent. Profits and rent sum to the total
// surplus-value exactly at every degree of mobility, so prices sum to the total value.
func (e economy) distribute(capitals []Capital, advances []int64, rent RentReading) []int64 {
	var pool int64
	kept, owns := make([]int64, len(capitals)), make([]int64, len(capitals))
	for i, k := range capitals {
		owns[i] = int64(k.SurplusPence)
		if k.ID == farmID {
			owns[i] -= rent.AbsolutePence
		}
	}
	for i, part := range shareOut(rent.DifferentialPence, owns) {
		owns[i] -= part
	}
	for i, own := range owns {
		pooled := mulDiv(own, e.mobilityBP, 10000)
		kept[i] = own - pooled
		pool += pooled
	}
	for i, share := range shareOut(pool, advances) {
		kept[i] += share
	}
	return kept
}

// readout is the class relation of the assessment. Wage × employed is v, to
// within one wage.
func (e economy) readout(a assessment, wage int64) simulation.AbodeReadout {
	employed := a.V / wage
	idleMilli := e.supplyMilli - mulDiv(a.V, milli, wage)
	rate := RateBP(a.S, a.V)
	necessary := simulation.SocialWorkingDayMinutes * 10000 / (10000 + rate)
	return simulation.AbodeReadout{
		TotalVariablePence:     a.V,
		TotalSurplusPence:      a.S,
		RateOfExploitationBP:   rate,
		NecessaryLabourMinutes: necessary,
		SurplusLabourMinutes:   simulation.SocialWorkingDayMinutes - necessary,
		OrganicCompositionBP:   RateBP(a.C, a.V),
		ReserveArmyCount:       e.abode.WorkerSupply - employed,
		ReserveArmyPressureBP:  RateBP(idleMilli, e.supplyMilli),
		EmployedCount:          employed,
		WagePence:              wage,
		TotalPopulation:        simulation.IllustrativeSocietyPopulation,
	}
}

// advance moves the economy one year on from its own assessment: every capital
// renews its plant and invests, or in a crisis writes it down; what is not sold stays in
// stock, is written off or closes works (market.go); the labouring
// population follows the growth of capital; and the reserve army now standing
// presses on the next wage. It does not alter e.
func (e economy) advance(a assessment) economy {
	next, _ := e.move(a)
	return next
}

// move is advance with the sums that moved.
func (e economy) move(a assessment) (economy, flows) {
	next, total, _ := e.moveMarket(a)
	return next, total
}

// moveMarket is move with the year's record of the market.
func (e economy) moveMarket(a assessment) (economy, flows, MarketYear) {
	next := e
	capitals, each := e.works(a, a.accumulated, a.exchange.supplied)
	next.capitals = capitals
	var total flows
	for _, f := range each {
		total.add(f)
	}
	year := next.clear(a, &total)
	next.sumStock()
	next.plantPrice = a.plantPrice
	next.growth = e.growthWith(a.Advanced)
	next.setSupply(e.supplyMilli + mulDiv(mulDiv(e.supplyMilli, mean(next.growth), growthUnit), supplyGrowthBP, 10000))
	next.pressureBP = a.Readout.ReserveArmyPressureBP
	next.last = reading{advanced: a.Advanced, surplus: a.S, wage: a.Readout.WagePence, crisis: a.Crisis, known: true}
	next.abode.Period++
	return next, total, year
}

// growthWith is the record of the growth of capital with the year now read added.
func (e economy) growthWith(advanced int64) []int64 {
	latest := int64(openingGrowth)
	if e.last.known {
		change := advanced - e.last.advanced
		latest = mulDiv(max(change, -change), growthUnit, e.last.advanced)
		if change < 0 {
			latest = -latest
		}
	}
	return capped(append(slices.Clone(e.growth), latest), growthYears)
}

func mean(xs []int64) int64 {
	var sum int64
	for _, x := range xs {
		sum += x
	}
	return sum / int64(max(len(xs), 1))
}

// applyLevers applies the clamped levers. All three act on every capital. The
// working-day lever scales each capital's own rate against the opening average, so
// that raising it always raises every rate, whatever the weights of the trades.
func (e economy) applyLevers(u simulation.LeverUpdate) economy {
	e.abode = e.abode.ApplyLevers(u)
	e.abode.BaseWagePence = max(e.abode.BaseWagePence, minWagePence)
	return e
}

// rescale sets the capital advanced and keeps the proportions of its money,
// production and commodity forms, the last absorbing the rounding so that they sum
// to the total.
func rescale(fc circulation.FieldCapital, total int64) circulation.FieldCapital {
	old := int64(fc.TotalPence)
	if total == old {
		return fc
	}
	money, production := total, int64(0)
	if old > 0 {
		money = min(mulDiv(int64(fc.MoneyPence), total, old), total)
		production = min(mulDiv(int64(fc.ProductionPence), total, old), total-money)
	}
	fc.MoneyPence = circulation.Pence(money)
	fc.ProductionPence = circulation.Pence(production)
	fc.CommodityPence = circulation.Pence(total - money - production)
	fc.TotalPence = circulation.Pence(total)
	return fc
}
