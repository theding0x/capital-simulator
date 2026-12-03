// departments.go — Vol. III Ch. 49 restatement of the Vol. II Ch. XX
// simple-reproduction scheme. The aggregate c + v + s of the annual product is
// split into Class I (means of production) and Class II (means of consumption):
//
//	I.  4,000c + 1,000v + 1,000s = 6,000
//	II. 2,000c +   500v +   500s = 3,000   } = 9,000
//
// The revenue of I, I(v+s), exists in a form it cannot consume; the constant
// capital of II, IIc, exists in a form II cannot use productively. Each is the
// other's condition: "the sum of the values of wages, profit and rent in Class I
// must equal the value of the constant portion of capital of Class II.
// Otherwise either Class II will not be able to replace its constant capital,
// or Class I will not be able to convert its revenue from unconsumable into
// consumable form."
package revenue

import (
	"errors"
	"fmt"
)

// DepartmentKind names the two classes of the social product.
type DepartmentKind int

const (
	// DepartmentMeansOfProduction is Class I: means of labour, raw and auxiliary materials.
	DepartmentMeansOfProduction DepartmentKind = 1
	// DepartmentMeansOfConsumption is Class II: articles on which revenue is spent.
	DepartmentMeansOfConsumption DepartmentKind = 2
)

// IsValid reports whether k is Class I or Class II.
func (k DepartmentKind) IsValid() bool {
	return k == DepartmentMeansOfProduction || k == DepartmentMeansOfConsumption
}

// DepartmentComposition is one department's annual product as c + v + s.
type DepartmentComposition struct {
	Department        DepartmentKind `json:"department"`
	ConstantCapitalLM int64          `json:"constant_capital_lm"`
	VariableCapitalLM int64          `json:"variable_capital_lm"`
	SurplusValueLM    int64          `json:"surplus_value_lm"`
}

// TotalValueLM is the value of the department's product: c + v + s.
func (d DepartmentComposition) TotalValueLM() int64 {
	return d.ConstantCapitalLM + d.VariableCapitalLM + d.SurplusValueLM
}

// RevenueLM is the department's revenue (wages + profit + rent): v + s.
func (d DepartmentComposition) RevenueLM() int64 {
	return d.VariableCapitalLM + d.SurplusValueLM
}

// DepartmentalSplit divides an AnnualValueComposition between Class I and Class II.
type DepartmentalSplit struct {
	CompositionID string                `json:"composition_id"`
	DepartmentI   DepartmentComposition `json:"department_i"`
	DepartmentII  DepartmentComposition `json:"department_ii"`
}

// IntraDepartmentIReplacementLM is the part of I's product left after I has
// supplied II with means of production to the amount of IIc: Marx's
// "6,000 - 2,000". Only in balance (I(v+s) = IIc) does it equal Ic, the
// constant capital I replaces "partly through exchange by capitalists of I
// among themselves".
func (s DepartmentalSplit) IntraDepartmentIReplacementLM() int64 {
	return s.DepartmentI.TotalValueLM() - s.DepartmentII.ConstantCapitalLM
}

// Validate checks that the split labels I as means of production and II as
// means of consumption, and that no component is negative. It does not check
// the split against an aggregate; SplitAnnualProduct does that.
func (s DepartmentalSplit) Validate() error {
	if !s.DepartmentI.Department.IsValid() || s.DepartmentI.Department != DepartmentMeansOfProduction ||
		s.DepartmentII.Department != DepartmentMeansOfConsumption {
		return fmt.Errorf("%w: got I=%d, II=%d", ErrDepartmentalSplitInvalid, s.DepartmentI.Department, s.DepartmentII.Department)
	}
	for _, d := range []DepartmentComposition{s.DepartmentI, s.DepartmentII} {
		if d.ConstantCapitalLM < 0 || d.VariableCapitalLM < 0 || d.SurplusValueLM < 0 {
			return fmt.Errorf("%w: department %d has a negative component", ErrDepartmentalSplitInvalid, d.Department)
		}
	}
	return nil
}

// ErrDepartmentalSplitInvalid is returned when a split mislabels its
// departments, has a negative component, or does not sum to the aggregate.
var ErrDepartmentalSplitInvalid = errors.New("revenue: departmental split invalid (want I = means of production, II = means of consumption, parts >= 0, Ic+IIc = c, Iv+IIv = v, Is+IIs = s)")

// SplitAnnualProduct checks that i and ii divide comp component by component,
// and returns the split. The aggregate is validated first (L-P2).
func SplitAnnualProduct(comp AnnualValueComposition, i, ii DepartmentComposition) (DepartmentalSplit, error) {
	if err := comp.Validate(); err != nil {
		return DepartmentalSplit{}, err
	}
	split := DepartmentalSplit{CompositionID: string(comp.ID), DepartmentI: i, DepartmentII: ii}
	if err := split.Validate(); err != nil {
		return DepartmentalSplit{}, err
	}
	if i.ConstantCapitalLM+ii.ConstantCapitalLM != comp.ConstantCapitalLabourMinutes ||
		i.VariableCapitalLM+ii.VariableCapitalLM != comp.VariableCapitalLabourMinutes ||
		i.SurplusValueLM+ii.SurplusValueLM != comp.SurplusValueLabourMinutes {
		return DepartmentalSplit{}, fmt.Errorf("%w: I+II = %d/%d/%d, aggregate = %d/%d/%d",
			ErrDepartmentalSplitInvalid,
			i.ConstantCapitalLM+ii.ConstantCapitalLM, i.VariableCapitalLM+ii.VariableCapitalLM, i.SurplusValueLM+ii.SurplusValueLM,
			comp.ConstantCapitalLabourMinutes, comp.VariableCapitalLabourMinutes, comp.SurplusValueLabourMinutes)
	}
	return split, nil
}

// ReproductionImbalanceKind names which side of the I(v+s) = IIc exchange fails.
type ReproductionImbalanceKind string

const (
	// ImbalanceIIConstantUnreplaced: I(v+s) < IIc, so "Class II will not be able
	// to replace its constant capital".
	ImbalanceIIConstantUnreplaced ReproductionImbalanceKind = "ii_constant_unreplaced"
	// ImbalanceIRevenueUnconverted: I(v+s) > IIc, so "Class I will not be able
	// to convert its revenue from unconsumable into consumable form".
	ImbalanceIRevenueUnconverted ReproductionImbalanceKind = "i_revenue_unconverted"
)

// ReproductionImbalanceError reports a departmental split that cannot
// reproduce itself on the same scale because I(v+s) != IIc.
type ReproductionImbalanceError struct {
	Kind                   ReproductionImbalanceKind `json:"kind"`
	DepartmentIRevenueLM   int64                     `json:"department_i_revenue_lm"`
	DepartmentIIConstantLM int64                     `json:"department_ii_constant_lm"`
	// GapLM is |I(v+s) - IIc|: the value that finds no counterpart in the exchange.
	GapLM int64 `json:"gap_lm"`
}

// Error implements the error interface.
func (e *ReproductionImbalanceError) Error() string {
	return fmt.Sprintf("revenue: simple reproduction out of balance: I(v+s) = %d, IIc = %d, gap %d (%s)",
		e.DepartmentIRevenueLM, e.DepartmentIIConstantLM, e.GapLM, e.Kind)
}

// CheckSimpleReproductionExchange tests the condition of simple reproduction,
// I(v+s) = IIc. It returns nil in balance, and a *ReproductionImbalanceError
// naming the failing side otherwise. Accumulation is left aside, as in Ch. 49.
// The split is validated first (ErrDepartmentalSplitInvalid); build it with
// SplitAnnualProduct to also tie it to an aggregate composition.
func CheckSimpleReproductionExchange(s DepartmentalSplit) error {
	if err := s.Validate(); err != nil {
		return err
	}
	rev, iic := s.DepartmentI.RevenueLM(), s.DepartmentII.ConstantCapitalLM
	switch {
	case rev < iic:
		return &ReproductionImbalanceError{Kind: ImbalanceIIConstantUnreplaced, DepartmentIRevenueLM: rev, DepartmentIIConstantLM: iic, GapLM: iic - rev}
	case rev > iic:
		return &ReproductionImbalanceError{Kind: ImbalanceIRevenueUnconverted, DepartmentIRevenueLM: rev, DepartmentIIConstantLM: iic, GapLM: rev - iic}
	}
	return nil
}
