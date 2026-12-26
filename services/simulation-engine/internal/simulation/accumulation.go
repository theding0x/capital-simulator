package simulation

import "math"

// AccumulationRate is the fraction of surplus-value reinvested as new capital.
// 0.0 == simple reproduction; 1.0 == full accumulation.
type AccumulationRate float64

// CompositionRatio is the fraction of new capital that is constant capital,
// fixed by the technical conditions of production (e.g. 0.8 for 4c + 1v).
type CompositionRatio float64

// AdditionalCapital is the portion of surplus-value converted into new means
// of production and new labour-power. It is a *flow* (new capital being added
// this period) rather than a stock, which is why its fields are named Constant
// and Variable rather than ConstantCapital and VariableCapital.
type AdditionalCapital struct {
	Constant Pence `json:"constant"`
	Variable Pence `json:"variable"`
}

// Accumulation is one period of extended reproduction: the whole capital
// entering the period, the surplus-value it produces, and how that is divided
// between new capital and revenue. LayerCapital and LayerSurplus single out
// the youngest layer of the capital — the original in period 1, afterwards what
// the layer before it begot.
type Accumulation struct {
	Period          int64        `json:"period"`
	CapitalStock    CapitalStock `json:"capital_stock"`
	SurplusProduced Pence        `json:"surplus_produced"`
	NewConstant     Pence        `json:"new_constant"`
	NewVariable     Pence        `json:"new_variable"`
	Revenue         Pence        `json:"revenue"`
	LayerCapital    CapitalStock `json:"layer_capital"`
	LayerSurplus    Pence        `json:"layer_surplus"`
}

// Bounds of an extended-reproduction run, which keep every product and sum of
// it inside int64.
const (
	MaxCapitalStock  Pence   = 1_000_000_000_000_000
	MaxSurplusRate   float64 = 100
	MaxAccumulations int64   = 200
)

// ProduceSurplus returns the pence-rounded surplus-value produced by variable
// capital v at the given surplus rate: round(v × s′).
func ProduceSurplus(v Pence, rate float64) Pence {
	return Pence(math.Round(float64(v) * rate))
}

// SplitSurplus divides surplus-value into new constant capital, new variable
// capital, and revenue consumed by the capitalist, according to the
// accumulation rate and organic composition ratio.
// accumulated is rounded first; variable is the exact complement of constant
// so that constant + variable == accumulated in all cases.
func SplitSurplus(surplus Pence, accumRate float64, compositionRatio float64) AdditionalCapital {
	accumulated := int64(math.Round(float64(surplus) * accumRate))
	constant := Pence(int64(math.Round(float64(accumulated) * compositionRatio)))
	variable := Pence(accumulated - int64(constant))
	return AdditionalCapital{Constant: constant, Variable: variable}
}

// RunExtendedReproduction accumulates for periods steps. The capital grows by
// the accumulated part of each period's surplus-value: "by the side of the
// newly-formed capital, the original capital continues to reproduce itself"
// (Vol. I Ch. 24 §1). Beside the whole, each step traces the youngest layer —
// the "Abraham begat Isaac" sequence, £2,000 → £400 → £80. The series ends
// early once the capital passes MaxCapitalStock.
func RunExtendedReproduction(initial CapitalStock, surplusRate, accumRate, compositionRatio float64, periods int64) []Accumulation {
	result := []Accumulation{}
	total, layer := initial, initial
	for i := int64(0); i < min(periods, MaxAccumulations); i++ {
		if total.ConstantCapital > MaxCapitalStock-total.VariableCapital {
			break
		}
		sv := ProduceSurplus(total.VariableCapital, surplusRate)
		additional := SplitSurplus(sv, accumRate, compositionRatio)
		layerSurplus := ProduceSurplus(layer.VariableCapital, surplusRate)
		result = append(result, Accumulation{
			Period:          i + 1,
			CapitalStock:    total,
			SurplusProduced: sv,
			NewConstant:     additional.Constant,
			NewVariable:     additional.Variable,
			Revenue:         sv - additional.Constant - additional.Variable,
			LayerCapital:    layer,
			LayerSurplus:    layerSurplus,
		})
		begotten := SplitSurplus(layerSurplus, accumRate, compositionRatio)
		layer = CapitalStock{ConstantCapital: begotten.Constant, VariableCapital: begotten.Variable}
		total.ConstantCapital += additional.Constant
		total.VariableCapital += additional.Variable
	}
	return result
}
