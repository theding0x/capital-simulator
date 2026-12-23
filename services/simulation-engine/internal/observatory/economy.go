// Package observatory runs the Atlas Observatory as ephemeral, per-session,
// in-memory simulation runs. A Manager seeds each browser session's Run from an
// immutable template (loaded once from the store at boot) and advances it on
// poll; nothing is written back to the store, so a page reload (new session)
// starts a clean run from seed.
package observatory

import (
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

const (
	// newHiringBP is the labour newly invested capital employs per pound, relative
	// to the capital it joins: 40% less. The composition therefore rises only as
	// capital accumulates, the variable part grows "but in a constantly
	// diminishing proportion" (Vol. I Ch. 25 §3), and trades stay different. A
	// calibration, not a figure from Capital.
	newHiringBP = 6000
	// supplyGrowthBP is the growth of the labouring population relative to that of
	// c + v. It is above newHiringBP, so that a rising composition forms a reserve
	// army, and below 100%, so that at a constant one the reserve is absorbed
	// (Ch. 25 §§1, 3). Also a calibration.
	supplyGrowthBP = 8000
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
}

// assessment is the economy read at one instant: what every depth displays.
type assessment struct {
	Readout  simulation.AbodeReadout
	Capitals []Capital // SurplusPence, SurplusRateBP and ProfitPence filled in

	C, V, S       int64
	Advanced      int64 // total capital advanced, the denominator of the rate of profit
	GeneralRateBP int64 // S ÷ Advanced

	// The part of S accumulated this period, as new c and new v.
	NewConstantPence int64
	NewVariablePence int64

	newC, newV []int64 // the same, per capital
}

// newEconomy founds the economy on the seeded capitals. From the seeded abode it
// keeps the wage, the accumulation rate and the ratio of labour supply to
// employment; c, v and the average rate of surplus-value come from the capitals.
func newEconomy(seed simulation.AbodeState, field []circulation.FieldCapital) economy {
	e := economy{abode: seed, capitals: newCapitals(field), openingWagePence: seed.BaseWagePence, mobilityBP: 10000}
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
	return e
}

func (e *economy) setSupply(workersMilli int64) {
	e.supplyMilli = min(workersMilli, simulation.LondonWorkingPopulation*milli)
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
		Capitals: make([]Capital, len(e.capitals)),
		C:        int64(e.abode.ConstantPence),
		V:        int64(e.abode.VariablePence),
		newC:     make([]int64, len(e.capitals)),
		newV:     make([]int64, len(e.capitals)),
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

	var accumulated int64
	for i, profit := range e.distribute(a.Capitals, advances) {
		k := &a.Capitals[i]
		k.ProfitPence = profit
		sum := mulDiv(profit, e.abode.AccumulationRateBP, 10000)
		a.newV[i] = mulDiv(mulDiv(sum, newHiringBP, 10000), k.VariablePence, k.ConstantPence+k.VariablePence)
		a.newC[i] = sum - a.newV[i]
		accumulated += sum
	}
	if a.Advanced+accumulated > maxAdvancedPence {
		clear(a.newC)
		clear(a.newV)
	}
	for i := range a.newC {
		a.NewConstantPence += a.newC[i]
		a.NewVariablePence += a.newV[i]
	}
	a.Readout = e.readout(a, wage)
	return a
}

// distribute gives the profit of each capital: (1 − mobility) × its own
// surplus-value + mobility × the average profit on its advance (Vol. III
// Ch. 9–10). The profits sum to the total surplus-value exactly at every degree
// of mobility, so prices, cost-price + profit, sum to the total value.
func (e economy) distribute(capitals []Capital, advances []int64) []int64 {
	var pool int64
	kept := make([]int64, len(capitals))
	for i, k := range capitals {
		own := int64(k.SurplusPence)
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
		TotalPopulation:        simulation.LondonWorkingPopulation,
	}
}

// advance moves the economy one period on from its own assessment: the
// accumulated profit is added to each capital, the labouring population grows
// with c + v, and the reserve army now standing presses on the next wage. Without
// accumulation nothing changes but that wage. It does not alter e.
func (e economy) advance(a assessment) economy {
	next := e
	next.capitals = make([]Capital, len(e.capitals))
	for i, k := range e.capitals {
		k.VariablePence += a.newV[i]
		k.ConstantPence += a.newC[i]
		k.CostPricePence = circulation.Pence(k.ConstantPence + k.VariablePence)
		k.FieldCapital = grow(k.FieldCapital, a.newC[i]+a.newV[i])
		next.capitals[i] = k
	}
	next.sumStock()
	drawn := mulDiv(e.supplyMilli, a.NewConstantPence+a.NewVariablePence, a.C+a.V)
	next.setSupply(e.supplyMilli + mulDiv(drawn, supplyGrowthBP, 10000))
	next.pressureBP = a.Readout.ReserveArmyPressureBP
	next.abode.Period++
	return next
}

// applyLevers applies the clamped levers. All three act on every capital. The
// working-day lever scales each capital's own rate against the opening average, so
// that raising it always raises every rate, whatever the weights of the trades.
func (e economy) applyLevers(u simulation.LeverUpdate) economy {
	e.abode = e.abode.ApplyLevers(u)
	e.abode.BaseWagePence = max(e.abode.BaseWagePence, minWagePence)
	return e
}

// grow adds delta to the capital advanced and rescales its money, production and
// commodity forms, the last absorbing the rounding so that they sum to the total.
func grow(fc circulation.FieldCapital, delta int64) circulation.FieldCapital {
	if delta <= 0 {
		return fc
	}
	old := int64(fc.TotalPence)
	total := old + delta
	money, production := total, int64(0)
	if old > 0 {
		money = mulDiv(int64(fc.MoneyPence), total, old)
		production = min(mulDiv(int64(fc.ProductionPence), total, old), total-money)
	}
	fc.MoneyPence = circulation.Pence(money)
	fc.ProductionPence = circulation.Pence(production)
	fc.CommodityPence = circulation.Pence(total - money - production)
	fc.TotalPence = circulation.Pence(total)
	return fc
}
