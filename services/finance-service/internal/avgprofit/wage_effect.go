package avgprofit

// This file carries Ch. 11's argument: a general rise in wages does NOT raise
// all prices of production — it lowers the general rate of profit and shifts
// prices in opposite directions by organic composition.
//
//   - average-composition: price unchanged.
//   - lower-composition (more v): price rises.
//   - higher-composition (more c): price falls.
//
// A wage fall reverses all three directions and raises the general rate.
// Living labour (v+s) per sphere is fixed; a wage change only shifts the v/s
// split, leaving total value unchanged — so Σ price changes = 0.
//
// The wage factor makes v fractional (20 at 101% is 20.2), so every step is
// carried as an exact fraction and rounded half up once, on the value reported.
// Rounding v or the general rate on the way would move the average price.
//
// Units: all price/cost magnitudes are integer centi-units (×100). For example
// £120.00 is stored as 12000. Composition inputs c,v remain whole units.
// The web panel divides price fields by 100 for display.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"
)

// WageFluctuationKind indicates whether wages have risen, fallen, or are unchanged.
type WageFluctuationKind string

const (
	KindWageRise WageFluctuationKind = "rise"
	KindWageFall WageFluctuationKind = "fall"
)

// WageOutcomeDirection encodes how the price of production moves for a sphere.
type WageOutcomeDirection string

const (
	KindPriceRises     WageOutcomeDirection = "rises"
	KindPriceFalls     WageOutcomeDirection = "falls"
	KindPriceUnchanged WageOutcomeDirection = "unchanged"
)

// WageFluctuation is a value object encoding the direction of a wage change.
type WageFluctuation struct {
	Factor int64               `json:"factor"` // percent: 100 = no change, 125 = +25%, 75 = -25%
	Kind   WageFluctuationKind `json:"kind"`   // "rise" | "fall" | ""
}

// ComputeWageFluctuation derives a WageFluctuation from a percent factor.
// factor > 100 -> KindWageRise; factor < 100 -> KindWageFall; == 100 -> "".
func ComputeWageFluctuation(factor int64) WageFluctuation {
	var kind WageFluctuationKind
	switch {
	case factor > 100:
		kind = KindWageRise
	case factor < 100:
		kind = KindWageFall
	}
	return WageFluctuation{Factor: factor, Kind: kind}
}

// SphereWageOutcome records the price-of-production shift for one sphere under
// a given wage change. OldPrice, NewPrice, and PriceChange are in centi-units.
type SphereWageOutcome struct {
	SphereName      string               `json:"sphere_name"`
	ConstantCapital ConstantCapital      `json:"constant_capital"` // c, whole units
	VariableCapital VariableCapital      `json:"variable_capital"` // v, whole units
	WageFactor      int64                `json:"wage_factor"`
	Composition     CompositionKind      `json:"composition"`  // vs base: higher/average/lower
	OldPrice        ProductionPrice      `json:"old_price"`    // centi-units, at old general rate, factor 100
	NewPrice        ProductionPrice      `json:"new_price"`    // centi-units, at new general rate, wage factor
	PriceChange     ProductionPrice      `json:"price_change"` // NewPrice - OldPrice (signed)
	Direction       WageOutcomeDirection `json:"direction"`
}

// WageEffectAnalysisID identifies a persisted wage-effect analysis.
// 96-bit hex from crypto/rand.
type WageEffectAnalysisID string

// NewWageEffectAnalysisID returns a fresh random WageEffectAnalysisID.
func NewWageEffectAnalysisID() WageEffectAnalysisID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return WageEffectAnalysisID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty WageEffectAnalysisID.
func (id WageEffectAnalysisID) IsZero() bool { return id == "" }

// WageEffectAnalysis is the persisted entity: a full analysis of how a general
// wage fluctuation shifts prices of production across production spheres.
type WageEffectAnalysis struct {
	ID             WageEffectAnalysisID `json:"id"`
	BaseConstant   ConstantCapital      `json:"base_constant"`    // average capital c
	BaseVariable   VariableCapital      `json:"base_variable"`    // average capital v
	SRate          RateOfSurplusValue   `json:"s_rate"`           // base s'
	WageFactor     int64                `json:"wage_factor"`
	Kind           WageFluctuationKind  `json:"kind"`
	OldGeneralRate SphereProfitRate     `json:"old_general_rate"`
	NewGeneralRate SphereProfitRate     `json:"new_general_rate"`
	AverageOutcome SphereWageOutcome    `json:"average_outcome"` // base sphere's outcome (always unchanged)
	Outcomes       []SphereWageOutcome  `json:"outcomes"`        // all provided spheres
	CreatedAt      time.Time            `json:"created_at"`
}

// ErrWageExceedsNewValue refuses a wage rise that would take more than the
// whole value the labour produces (v + s), leaving surplus-value negative.
var ErrWageExceedsNewValue = errors.New("avgprofit: wages would exceed the new value v+s, making surplus-value negative")

// CheckWageFactor requires v·factor/100 ≤ v + s′·v/10000, that is, factor ≤
// 100 + s′/100. Every sphere has the same s′, so one bound holds for all.
func CheckWageFactor(sRate RateOfSurplusValue, factor int64) error {
	if factor > 100+int64(sRate)/100 {
		return ErrWageExceedsNewValue
	}
	return nil
}

// Validate refuses negative inputs and wages exceeding the new value.
func (w WageEffectAnalysis) Validate() error {
	if w.BaseConstant < 0 || w.BaseVariable < 0 || w.SRate < 0 || w.WageFactor < 0 {
		return ErrNegativeMagnitude
	}
	return CheckWageFactor(w.SRate, w.WageFactor)
}

// SphereInput is a helper input type for ComputeWageEffectAnalysis.
// It is not persisted; only the computed WageEffectAnalysis is stored.
type SphereInput struct {
	Name string
	C    ConstantCapital
	V    VariableCapital
}

// sphereCost returns the cost-price k = c + v*factor/100, in whole units.
func sphereCost(c ConstantCapital, v VariableCapital, factor int64) *big.Rat {
	wages := new(big.Rat).Mul(big.NewRat(int64(v), 1), big.NewRat(factor, 100))
	return wages.Add(wages, big.NewRat(int64(c), 1))
}

// generalRate returns the exact general rate on the average capital, as a
// fraction. Living labour (v+s) is fixed; the wage factor only moves the split:
//
//	s    = v*sRate/10000
//	rate = (v + s - v*factor/100) / (c + v*factor/100)
//
// factor 100 gives the old rate. Returns 0 if the advanced capital is not positive.
func generalRate(c ConstantCapital, v VariableCapital, sRate RateOfSurplusValue, factor int64) *big.Rat {
	cost := sphereCost(c, v, factor)
	if cost.Sign() <= 0 {
		return new(big.Rat)
	}
	living := new(big.Rat).Mul(big.NewRat(int64(v), 1), big.NewRat(basisPoints+int64(sRate), basisPoints))
	surplus := living.Add(living, big.NewRat(int64(c), 1))
	surplus.Sub(surplus, cost)
	return surplus.Quo(surplus, cost)
}

// sphereWagePrice computes the price of production in centi-units:
//
//	price = (c + v*factor/100) * (1 + rate) * 100
func sphereWagePrice(c ConstantCapital, v VariableCapital, factor int64, rate *big.Rat) ProductionPrice {
	price := new(big.Rat).Add(big.NewRat(1, 1), rate)
	price.Mul(price, sphereCost(c, v, factor))
	return ProductionPrice(roundHalfUp(price.Mul(price, big.NewRat(100, 1))))
}

// rateBasisPoints rounds an exact rate to basis points for reporting.
func rateBasisPoints(rate *big.Rat) SphereProfitRate {
	return SphereProfitRate(roundHalfUp(new(big.Rat).Mul(rate, big.NewRat(basisPoints, 1))))
}

// roundHalfUp rounds r to the nearest integer, halves away from zero.
func roundHalfUp(r *big.Rat) int64 {
	num := new(big.Int).Abs(r.Num())
	num.Lsh(num, 1).Add(num, r.Denom())
	q := num.Quo(num, new(big.Int).Lsh(r.Denom(), 1))
	if r.Sign() < 0 {
		q.Neg(q)
	}
	return q.Int64()
}

// ComputeSphereWageOutcome computes the price-of-production shift for one sphere.
//
//	OldPrice    = sphereWagePrice(c, v, 100, oldRate)
//	NewPrice    = sphereWagePrice(c, v, factor, newRate)
//	PriceChange = NewPrice - OldPrice
//	Direction   : >0 -> rises, <0 -> falls, ==0 -> unchanged
//	Composition : v/(c+v) below the base's -> KindHigher; above -> KindLower; equal -> KindAverage
//
// oldRate and newRate are the exact general rates from generalRate.
func ComputeSphereWageOutcome(name string, c ConstantCapital, v VariableCapital, factor int64, oldRate, newRate *big.Rat, baseC ConstantCapital, baseV VariableCapital) SphereWageOutcome {
	oldPrice := sphereWagePrice(c, v, 100, oldRate)
	newPrice := sphereWagePrice(c, v, factor, newRate)
	change := ProductionPrice(int64(newPrice) - int64(oldPrice))

	var dir WageOutcomeDirection
	switch {
	case change > 0:
		dir = KindPriceRises
	case change < 0:
		dir = KindPriceFalls
	default:
		dir = KindPriceUnchanged
	}

	var comp CompositionKind
	total := int64(c) + int64(v)
	baseTotal := int64(baseC) + int64(baseV)
	if total > 0 && baseTotal > 0 {
		switch big.NewRat(int64(v), total).Cmp(big.NewRat(int64(baseV), baseTotal)) {
		case -1:
			comp = KindHigher
		case 1:
			comp = KindLower
		default:
			comp = KindAverage
		}
	}

	return SphereWageOutcome{
		SphereName:      name,
		ConstantCapital: c,
		VariableCapital: v,
		WageFactor:      factor,
		Composition:     comp,
		OldPrice:        oldPrice,
		NewPrice:        newPrice,
		PriceChange:     change,
		Direction:       dir,
	}
}

// ComputeWageEffectAnalysis computes the full wage-effect analysis.
// baseC and baseV define the average-composition capital; sRate is the base s'.
// factor is the wage percent (100 = no change, 125 = +25%). spheres is the list
// of additional production spheres to compare.
func ComputeWageEffectAnalysis(baseC ConstantCapital, baseV VariableCapital, sRate RateOfSurplusValue, factor int64, spheres []SphereInput) WageEffectAnalysis {
	oldRate := generalRate(baseC, baseV, sRate, 100)
	newRate := generalRate(baseC, baseV, sRate, factor)
	fluctuation := ComputeWageFluctuation(factor)

	avgOutcome := ComputeSphereWageOutcome("average", baseC, baseV, factor, oldRate, newRate, baseC, baseV)

	outcomes := make([]SphereWageOutcome, 0, len(spheres))
	for _, s := range spheres {
		outcomes = append(outcomes, ComputeSphereWageOutcome(s.Name, s.C, s.V, factor, oldRate, newRate, baseC, baseV))
	}

	return WageEffectAnalysis{
		BaseConstant:   baseC,
		BaseVariable:   baseV,
		SRate:          sRate,
		WageFactor:     factor,
		Kind:           fluctuation.Kind,
		OldGeneralRate: rateBasisPoints(oldRate),
		NewGeneralRate: rateBasisPoints(newRate),
		AverageOutcome: avgOutcome,
		Outcomes:       outcomes,
	}
}
