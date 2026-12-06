// Package value is the single value-magnitude vocabulary for every service
// (#526, R-c850e1; ADR 0001). It declares labour-time, LabourMinutes, and the
// three parts of a commodity's value, c, v and s, once. The names
// ConstantCapital, VariableCapital and SurplusValue therefore always mean
// labour-time: a service aliases them and never declares its own type under
// those names (decl_test.go enforces this).
//
// The money-form of c, v or s is a different magnitude: a sum of money.Pence.
// It is reached only through the MELT in pkg/money, never by reusing the name.
// Marx makes the same distinction in Vol. I Ch. 8: the value of the means of
// production and of labour-power appear first as sums of money advanced, and
// only in the labour-process become c and v as parts of the product's value.
package value

import (
	"fmt"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// LabourMinutes is the canonical value-magnitude unit: socially necessary
// labour-time in whole minutes. Marx, Ch. 1 §1: "The quantity of labour,
// however, is measured by its duration, and labour-time in its turn finds its
// standard in weeks, days and hours."
type LabourMinutes int64

// ConstantCapital (c) is the value transferred from the consumed means of
// production to the product. It reappears in the product's value but creates
// no new value of its own.
type ConstantCapital LabourMinutes

// VariableCapital (v) is the value advanced for labour-power; the sole index
// of living labour and therefore the sole source of surplus-value.
type VariableCapital LabourMinutes

// SurplusValue (s) is the unpaid labour appropriated by the capitalist: the
// excess of the new value created over the variable capital advanced.
type SurplusValue LabourMinutes

// Hours expresses the labour-time as fractional hours, for display.
func (lm LabourMinutes) Hours() float64 { return float64(lm) / 60.0 }

// String renders the labour-time as "Xh Ym", "Xh" or "Ym".
func (lm LabourMinutes) String() string {
	if lm < 60 {
		return fmt.Sprintf("%dm", int64(lm))
	}
	h, m := int64(lm)/60, int64(lm)%60
	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

// Pence is the money-form of the labour-time at the MELT, rounded half away
// from zero to the penny.
func (lm LabourMinutes) Pence() money.Pence { return money.FromLabourMinutes(int64(lm)) }

// Pence is the money-form of c at the MELT.
func (c ConstantCapital) Pence() money.Pence { return LabourMinutes(c).Pence() }

// Pence is the money-form of v at the MELT: the wage bill that v stands for.
func (v VariableCapital) Pence() money.Pence { return LabourMinutes(v).Pence() }

// Pence is the money-form of s at the MELT.
func (s SurplusValue) Pence() money.Pence { return LabourMinutes(s).Pence() }

// LabourMinutesFromPence is the labour-time a sum of money stands for at the
// MELT. It is exact: one penny is a whole number of labour-minutes.
func LabourMinutesFromPence(p money.Pence) LabourMinutes {
	return LabourMinutes(p.ToLabourMinutes())
}

// ConstantCapitalFromPence is c for a money advance in means of production.
func ConstantCapitalFromPence(p money.Pence) ConstantCapital {
	return ConstantCapital(LabourMinutesFromPence(p))
}

// VariableCapitalFromPence is v for a money advance in wages.
func VariableCapitalFromPence(p money.Pence) VariableCapital {
	return VariableCapital(LabourMinutesFromPence(p))
}

// SurplusValueFromPence is s for a sum of surplus-value in money.
func SurplusValueFromPence(p money.Pence) SurplusValue {
	return SurplusValue(LabourMinutesFromPence(p))
}
