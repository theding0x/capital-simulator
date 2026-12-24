package observatory

import (
	"math/bits"
	"slices"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

const (
	// farmID is the seeded capital invested in farming, the only one that pays rent.
	farmID circulation.IndustrialCapitalID = "5eed000000000000009191"
	// firstInvestmentPence (£70, at the opening price of plant) is the first capital
	// laid out on each soil. Every investment after it doubles the capital there.
	firstInvestmentPence = 7000
	// openingYieldFallBP is how much less an investment yields than the one before it on
	// the same soil. Marx treats constant, falling and rising yields alike (Vol. III
	// Ch. 40–43), so the 7% is an assumption: above about 8%, grain grows dearer over
	// the first century, and without any fall there is no differential rent. The lever goes
	// no further than maxYieldFallBP.
	openingYieldFallBP = 700
	maxYieldFallBP     = 1000
	// openingLandedPowerBP is the part of its possible absolute rent that landed
	// property withholds. It "will depend wholly on the relation between supply and
	// demand" (Ch. 45), and half is an assumption.
	openingLandedPowerBP = 5000
	// perUnit measures yields and parts finely enough for one investment.
	perUnit = 1_000_000
	// grainUnit scales the price of grain before it is compared with the opening.
	grainUnit = 1_000_000_000
)

// Soil is a soil and the bushels that an equal capital yields on it.
type Soil struct {
	Name    string
	Bushels int64
}

// soils are those of Engels's Table XI (Vol. III Ch. 43), worst first.
var soils = [...]Soil{{"A", 10}, {"B", 12}, {"C", 14}, {"D", 16}, {"E", 18}}

// Soils lists the soils, worst first.
func Soils() []Soil { return slices.Clone(soils[:]) }

// Investment is one of the successive investments of capital on a soil.
type Investment struct {
	Soil              string
	Order             int64 // 1 for the first on its soil
	CapitalPence      int64 // at the opening price of plant, so that yields compare
	YieldPPM          int64 // bushels for equal capital, in millionths
	DifferentialPence int64
	AbsolutePence     int64
}

// RentReading is the ground-rent of one year, and the price that yields it. It is
// empty in a field without farming.
type RentReading struct {
	Investments        []Investment // in order of yield; the last regulates the price
	RegulatingYieldPPM int64
	DifferentialPence  int64
	AbsolutePence      int64
	AbsoluteLimitPence int64 // absolute rent if landed property withheld all it could
	ValuePence         int64 // of the farm's yearly product
	CostPence          int64
	AverageProfitPence int64 // on the farm's capital
	PricePence         int64 // at which the product sells
	GrainPricePPM      int64 // against the opening
	Reduced            bool  // the rents reckoned exceeded all surplus-value
	marginPence        int64 // the capital that would yield as much at the worst investment
	excessPence        int64 // marginPence less the capital laid out
}

// TotalPence is differential and absolute rent together.
func (r RentReading) TotalPence() int64 { return r.DifferentialPence + r.AbsolutePence }

// layOut divides the farming capital among the soils: each part goes to the investment
// with the best yield still open. The last one regulates the price. It need not be on the
// worst soil, which may then yield differential rent too (Vol. III Ch. 44).
func layOut(capital, yieldFallBP int64) []Investment {
	var out []Investment
	type next struct{ order, size, yield int64 }
	open := make([]next, len(soils))
	for i, s := range soils {
		open[i] = next{order: 1, size: firstInvestmentPence, yield: s.Bushels * perUnit}
	}
	for capital > 0 {
		best := len(open) - 1
		for i := best - 1; i >= 0; i-- {
			if open[i].yield > open[best].yield {
				best = i
			}
		}
		o := &open[best]
		laid := min(o.size, capital)
		out = append(out, Investment{Soil: soils[best].Name, Order: o.order, CapitalPence: laid, YieldPPM: o.yield})
		capital -= laid
		if o.order > 1 { // the second equals the first, which doubles the capital
			o.size *= 2
		}
		o.order++
		o.yield = mulDiv(o.yield, 10000-yieldFallBP, 10000)
	}
	return out
}

// excessOverWorst is, for each investment, the further capital it would have taken to
// yield as much at the worst investment, the last.
func excessOverWorst(in []Investment) []int64 {
	worst := in[len(in)-1].YieldPPM
	out := make([]int64, len(in))
	for i, x := range in {
		out[i] = mulDiv(x.CapitalPence, x.YieldPPM-worst, worst)
	}
	return out
}

// readRent finds the ground-rent of the year and the average profit it leaves.
//
// Differential rent is what better investments save against the worst one in use, at the
// worst one's price of production: ρ × (cost-price + average profit + absolute rent),
// where ρ is the excess of the farm's yield over what it would be if all of it were laid
// out as badly. Society "overpays" this sum (Vol. III Ch. 39); here it is taken from the
// surplus-value of all capitals, so that prices still sum to values.
//
// Absolute rent is landed property's part β of the excess of the farm's surplus-value sₐ
// over the average profit (Ch. 45). It exists only while farming has a lower composition
// than the average.
//
// Both depend on the average rate r and are linear in it, so that
//
//	r = (S − βsₐ − ρ(kₐ + βsₐ)) ÷ (K − βKₐ + ρKₐ(1 − β))
//
// solves average profit on K = S − both rents at once.
func readRent(a assessment, plantPrice, landedPowerBP, yieldFallBP int64) RentReading {
	var farm *Capital
	for i := range a.Capitals {
		if a.Capitals[i].ID == farmID {
			farm = &a.Capitals[i]
		}
	}
	if farm == nil || farm.TotalPence <= 0 {
		return RentReading{}
	}
	surplus, capital := int64(farm.SurplusPence), int64(farm.TotalPence)
	r := RentReading{
		Investments: layOut(max(mulDiv(capital, priceUnit, plantPrice), 1), yieldFallBP),
		CostPence:   farm.ConstantPence + farm.VariablePence,
	}
	r.ValuePence = r.CostPence + surplus
	r.RegulatingYieldPPM = r.Investments[len(r.Investments)-1].YieldPPM
	excess := excessOverWorst(r.Investments)
	laid := make([]int64, len(r.Investments))
	var total int64
	for i, in := range r.Investments {
		laid[i] = in.CapitalPence
		total += laid[i]
		r.excessPence += excess[i]
	}
	r.marginPence = total + r.excessPence

	rho := func(x int64) int64 { return mulDiv(x, r.excessPence, total) }
	averageProfit := func(beta int64) int64 {
		withheld := mulDiv(surplus, beta, 10000)
		left := a.S - withheld - rho(r.CostPence+withheld)
		return mulDiv(left, capital, a.Advanced-mulDiv(capital, beta, 10000)+rho(mulDiv(capital, 10000-beta, 10000)))
	}
	// within cuts both rents down to the surplus-value, which is all that rent can be. Marx
	// would call the rest "a deduction from profit" or wages, and no rent (Ch. 45, 47).
	within := func(differential, absolute int64) (int64, int64, bool) {
		if differential+absolute <= a.S {
			return differential, absolute, false
		}
		parts := shareOut(a.S, []int64{differential, absolute})
		return parts[0], parts[1], true
	}
	var withheld int64 // the absolute rent at full power, before any cut
	if lowerComposition(farm.ConstantPence, farm.VariablePence, a.C, a.V) {
		left := averageProfit(10000)
		withheld = max(surplus-left, 0)
		_, r.AbsoluteLimitPence, _ = within(rho(r.CostPence+left+withheld), withheld)
	} else {
		landedPowerBP = 0
	}
	r.AverageProfitPence = averageProfit(landedPowerBP)
	if surplus <= r.AverageProfitPence {
		landedPowerBP = 0
		r.AverageProfitPence = averageProfit(0)
	}
	if landedPowerBP > 0 {
		r.AbsolutePence = min(mulDiv(max(surplus-r.AverageProfitPence, 0), landedPowerBP, 10000), withheld)
	}
	r.DifferentialPence, r.AbsolutePence, r.Reduced = within(rho(r.CostPence+r.AverageProfitPence+r.AbsolutePence), r.AbsolutePence)
	if r.Reduced {
		r.AverageProfitPence = 0
	}
	for i, part := range shareOut(r.DifferentialPence, excess) {
		r.Investments[i].DifferentialPence = part
	}
	for i, part := range shareOut(r.AbsolutePence, laid) {
		r.Investments[i].AbsolutePence = part
	}
	return r
}

// lowerComposition tells whether c ÷ v < C ÷ V.
func lowerComposition(c, v, socialC, socialV int64) bool {
	h1, l1 := bits.Mul64(uint64(max(c, 0)), uint64(max(socialV, 0)))
	h2, l2 := bits.Mul64(uint64(max(socialC, 0)), uint64(max(v, 0)))
	return h1 < h2 || h1 == h2 && l1 < l2
}

// grainPrice is the price of the farm's product over its yield, in an arbitrary unit.
func (r RentReading) grainPrice() int64 {
	return mulDiv(mulDiv(r.PricePence, grainUnit, r.marginPence), soils[len(soils)-1].Bushels*perUnit, r.RegulatingYieldPPM)
}
