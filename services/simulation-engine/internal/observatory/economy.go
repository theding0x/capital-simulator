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
	// maxMarginalCompositionBP caps the composition of newly invested capital, so
	// it always hires some labour.
	maxMarginalCompositionBP = 9900
	// mechanisationBP is the share of its distance to that cap which each
	// capital's marginal composition closes per period.
	mechanisationBP = 300
	// displacementBP is the share of the old capital renewed at the marginal
	// composition per period (Vol. I Ch. 25 §2).
	displacementBP = 1000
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
	// when the working-day lever was last set. A capital's rate is
	// own × lever ÷ anchor, so the lever sets the average at that moment, ratios
	// between capitals are kept, and the average drifts as their weights change.
	anchorRateBP int64
	// The labouring population grows with the capital that employs it, so it is
	// the opening supply times c + v ÷ the opening c + v.
	openingSupply int64
	openingStock  int64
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
	e := economy{abode: seed, capitals: newCapitals(field)}
	seedEmployed := mulDiv(int64(seed.VariablePence), 1, seed.BaseWagePence)
	e.sumStock()
	e.abode.DisplacementRateBP = displacementBP
	e.abode.ProductivityGrowthBP = mechanisationBP

	e.anchorRateBP = e.averageOwnRateBP()
	e.abode.SurplusRateBaseBP = e.anchorRateBP

	employed := mulDiv(int64(e.abode.VariablePence), 1, seed.BaseWagePence)
	e.openingSupply = mulDiv(employed, seed.WorkerSupply, seedEmployed)
	e.openingStock = int64(e.abode.ConstantPence + e.abode.VariablePence)
	e.abode.WorkerSupply = e.supply()
	return e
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

func (e economy) supply() int64 {
	stock := int64(e.abode.ConstantPence + e.abode.VariablePence)
	return min(mulDiv(e.openingSupply, stock, e.openingStock), simulation.LondonWorkingPopulation)
}

// assess reads the economy: the reserve army sets the wage and raises every rate
// of surplus-value in one proportion; each capital produces s = v × s′ᵢ; and the
// total is shared out by capital advanced, so that each draws the average profit
// (Vol. III Ch. 9).
func (e economy) assess() assessment {
	r := e.abode.Readout()
	a := assessment{
		Capitals: make([]Capital, len(e.capitals)),
		C:        int64(e.abode.ConstantPence),
		V:        int64(e.abode.VariablePence),
		newC:     make([]int64, len(e.capitals)),
		newV:     make([]int64, len(e.capitals)),
	}
	copy(a.Capitals, e.capitals)

	advances := make([]int64, len(a.Capitals))
	for i := range a.Capitals {
		k := &a.Capitals[i]
		k.SurplusRateBP = mulDiv(
			mulDiv(k.OwnSurplusRateBP, e.abode.SurplusRateBaseBP, e.anchorRateBP),
			10000+r.ReserveArmyPressureBP, 10000)
		s := mulDiv(k.VariablePence, k.SurplusRateBP, 10000)
		k.SurplusPence = circulation.Pence(s)
		a.S += s
		advances[i] = int64(k.TotalPence)
		a.Advanced += advances[i]
	}
	a.GeneralRateBP = RateBP(a.S, a.Advanced)

	var accumulated int64
	for i, profit := range shareOut(a.S, advances) {
		k := &a.Capitals[i]
		k.ProfitPence = profit
		sum := mulDiv(profit, e.abode.AccumulationRateBP, 10000)
		a.newC[i] = mulDiv(sum, k.MarginalCompositionBP, 10000)
		a.newV[i] = sum - a.newC[i]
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

	// The abode's own estimate applies one rate to the whole of v. Replace it by
	// the sums over the capitals.
	r.TotalSurplusPence = a.S
	r.RateOfExploitationBP = RateBP(a.S, a.V)
	r.NecessaryLabourMinutes = simulation.SocialWorkingDayMinutes * 10000 / (10000 + r.RateOfExploitationBP)
	r.SurplusLabourMinutes = simulation.SocialWorkingDayMinutes - r.NecessaryLabourMinutes
	a.Readout = r
	return a
}

// advance moves the economy one period on from its own assessment: part of each
// old capital is renewed at the marginal composition, the accumulated profit is
// added to it, and the marginal composition climbs. It does not alter e.
func (e economy) advance(a assessment) economy {
	next := e
	next.capitals = make([]Capital, len(e.capitals))
	for i, k := range e.capitals {
		stock := k.ConstantPence + k.VariablePence
		renewed := mulDiv(stock, displacementBP, 10000)
		v := k.VariablePence - mulDiv(k.VariablePence, displacementBP, 10000) +
			renewed - mulDiv(renewed, k.MarginalCompositionBP, 10000)
		k.VariablePence = v + a.newV[i]
		k.ConstantPence = stock - v + a.newC[i]
		k.CostPricePence = circulation.Pence(k.ConstantPence + k.VariablePence)
		k.FieldCapital = grow(k.FieldCapital, a.newC[i]+a.newV[i])
		k.MarginalCompositionBP += mulDiv(maxMarginalCompositionBP-k.MarginalCompositionBP, mechanisationBP, 10000)
		next.capitals[i] = k
	}
	next.sumStock()
	next.abode.WorkerSupply = next.supply()
	next.abode.Period++
	return next
}

// applyLevers applies the clamped levers. All three act on every capital.
func (e economy) applyLevers(u simulation.LeverUpdate) economy {
	e.abode = e.abode.ApplyLevers(u)
	if u.SurplusRateBaseBP != nil {
		e.anchorRateBP = e.averageOwnRateBP()
	}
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
