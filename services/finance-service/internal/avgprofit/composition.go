package avgprofit

// This file carries the two composition concepts that underpin Ch. 8's argument.
//
// TechnicalComposition is the physical ratio of means of production to workers —
// the real, material basis of the organic composition. A more mechanised branch
// has a higher technical composition (more Mp per worker).
//
// OrganicComposition is the value expression of that physical ratio: c/(c+v), the
// share of total capital that is constant. A branch with a higher organic
// composition has more constant capital per unit of variable capital and therefore
// sets less living labour in motion per pound of total capital — and therefore
// generates less surplus-value and shows a lower individual rate of profit.

import (
	"errors"
	"math/bits"
)

// ErrCompositionOverflow marks a value composition too large to represent.
var ErrCompositionOverflow = errors.New("avgprofit: value composition overflows int64")

// CompositionKind names the relation of a branch's organic composition to the
// social average. HIGHER organic composition means MORE constant capital, i.e. a
// LOWER variable percent — the branch sets less living labour in motion per £100
// of total capital and shows a lower individual rate of profit.
type CompositionKind string

const (
	// KindHigher: more constant capital than the social average → lower p′.
	KindHigher CompositionKind = "higher"
	// KindAverage: organic composition equal to the social average.
	KindAverage CompositionKind = "average"
	// KindLower: less constant capital than the social average → higher p′.
	KindLower CompositionKind = "lower"
)

// TechnicalComposition is the physical ratio of means of production to workers —
// the real foundation of the organic composition. It changes whenever a branch
// adopts new machinery or methods; the organic composition follows in value terms.
type TechnicalComposition struct {
	MeansOfProduction int64 `json:"means_of_production"` // physical units of Mp
	Workers           int64 `json:"workers"`             // number of labourers
}

// MpPerWorker returns the number of means-of-production units per worker.
// Returns 0 when there are no workers (avoiding division by zero).
func (t TechnicalComposition) MpPerWorker() int64 {
	if t.Workers <= 0 {
		return 0
	}
	return t.MeansOfProduction / t.Workers
}

// ValueComposition expresses a technical composition in value: c is the means
// of production at unitValue each, v the workers at wage each. The same
// technique gives a different value composition when the means of production
// are dearer (Ch. 8's copper and iron). Persisted spheres do not store a
// technical composition; this is the step from the one to the other.
func (t TechnicalComposition) ValueComposition(unitValue, wage int64) (OrganicComposition, error) {
	if t.MeansOfProduction < 0 || t.Workers < 0 || unitValue < 0 || wage < 0 {
		return OrganicComposition{}, ErrNegativeMagnitude
	}
	c, okC := mulNonNeg(t.MeansOfProduction, unitValue)
	v, okV := mulNonNeg(t.Workers, wage)
	if !okC || !okV {
		return OrganicComposition{}, ErrCompositionOverflow
	}
	if _, ok := addNonNeg(c, v); !ok {
		return OrganicComposition{}, ErrCompositionOverflow
	}
	return OrganicComposition{Constant: ConstantCapital(c), Variable: VariableCapital(v)}, nil
}

// ClassifyByCapital compares a capital's variable share v/c with the social
// average's avgV/avgC exactly, by cross-multiplying. It returns "" when either
// total is not positive or a part is negative.
func ClassifyByCapital(v VariableCapital, c TotalCapital, avgV VariableCapital, avgC TotalCapital) CompositionKind {
	if v < 0 || c <= 0 || avgV < 0 || avgC <= 0 {
		return ""
	}
	hi, lo := bits.Mul64(uint64(v), uint64(avgC))
	avgHi, avgLo := bits.Mul64(uint64(avgV), uint64(c))
	switch {
	case hi < avgHi || (hi == avgHi && lo < avgLo):
		return KindHigher
	case hi > avgHi || (hi == avgHi && lo > avgLo):
		return KindLower
	default:
		return KindAverage
	}
}

// OrganicComposition is the value-ratio c/(c+v), expressed as the absolute
// magnitudes of constant and variable capital. The percentage methods derive
// the share of each component in total capital C = c + v.
type OrganicComposition struct {
	Constant ConstantCapital `json:"constant"`
	Variable VariableCapital `json:"variable"`
}

// Total returns C = c + v.
func (o OrganicComposition) Total() TotalCapital {
	return TotalCapital(int64(o.Constant) + int64(o.Variable))
}

// ConstantPercent returns c·100/(c+v) as an integer percentage.
// Returns 0 when total capital is zero.
func (o OrganicComposition) ConstantPercent() int64 {
	total := o.Total()
	if total <= 0 {
		return 0
	}
	return int64(o.Constant) * 100 / int64(total)
}

// VariablePercent returns v·100/(c+v) as an integer percentage.
// Returns 0 when total capital is zero. Note: VariablePercent + ConstantPercent
// may not sum to exactly 100 due to integer truncation.
func (o OrganicComposition) VariablePercent() int64 {
	total := o.Total()
	if total <= 0 {
		return 0
	}
	return int64(o.Variable) * 100 / int64(total)
}

// ClassifyComposition compares a sphere's variable-percent to the social average:
//   - below average → KindHigher (more constant capital; less living labour per £100)
//   - above average → KindLower  (less constant capital; more living labour per £100)
//   - equal         → KindAverage
func ClassifyComposition(sphereVariablePercent, averageVariablePercent int64) CompositionKind {
	switch {
	case sphereVariablePercent < averageVariablePercent:
		return KindHigher
	case sphereVariablePercent > averageVariablePercent:
		return KindLower
	default:
		return KindAverage
	}
}
