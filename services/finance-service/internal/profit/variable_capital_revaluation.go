package profit

import (
	"errors"
	"fmt"
)

// This file carries the variable-capital half of Vol. III Ch. 6 §II
// (#526, R-4f97ab). A depreciation of labour-power lowers the wage needed to
// employ the same labourers; an appreciation raises it. For newly invested
// capital the only effect is a higher or lower rate of surplus-value and "a
// corresponding, if in no way proportionate, change in the rate of profit".
// For capital already engaged there is a second effect: a depreciation
// releases part of the variable capital, an appreciation ties up additional
// capital if production is to continue on the same scale.
//
// Marx's figures: 500 labourers producing a value of £1,000 a week, with
// c = £2,000. At £500 in wages, 500v + 500s, s' = 100%, p' = 20%; at £400,
// 400v + 600s, s' = 150%, p' = 25%. The fall releases £100; the rise ties up
// £100, and without it "only 400 labourers could be employed … an aggregate
// surplus-value of only £400 … only a constant capital of £1,600".

// ErrInvalidRevaluation is returned for a revaluation outside its bounds.
var ErrInvalidRevaluation = errors.New("profit: invalid variable-capital revaluation")

// Bounds keep every product in Compute inside int64: labourers × magnitude
// stays below 10^18.
const (
	MaxRevaluationLabourers = 1_000_000_000
	MaxRevaluationMagnitude = 1_000_000_000
)

// RevaluationKind names the direction of the change in the value of
// labour-power.
type RevaluationKind string

const (
	// RevaluationDepreciation: labour-power cheapens; variable capital is released.
	RevaluationDepreciation RevaluationKind = "depreciation"
	// RevaluationAppreciation: labour-power dearens; variable capital is tied up.
	RevaluationAppreciation RevaluationKind = "appreciation"
	// RevaluationNone: the wage for the same labourers is unchanged.
	RevaluationNone RevaluationKind = "none"
)

// VariableCapitalRevaluation is a change in the variable capital needed to
// employ the same Labourers, who produce the same ValueProduct (v + s) and set
// ConstantCapital in motion. The length of the working day, and so the value
// product, is unchanged.
type VariableCapitalRevaluation struct {
	Labourers               int64           `json:"labourers"`
	ConstantCapital         ConstantCapital `json:"constant_capital"`
	ValueProduct            LabourMinutes   `json:"value_product"`
	OriginalVariableCapital VariableCapital `json:"original_variable_capital"`
	NewVariableCapital      VariableCapital `json:"new_variable_capital"`
}

// VariableCapitalRevaluationResult is what the revaluation does. Released is
// positive for a release and negative for a tie-up. The *AtOldOutlay fields
// are the "dual effect" on capital already engaged that keeps its old
// variable capital: how many labourers it can now employ, the surplus-value
// they produce, and the constant capital they set in motion.
type VariableCapitalRevaluationResult struct {
	Kind                        RevaluationKind `json:"kind"`
	Released                    VariableCapital `json:"released"`
	OldSurplusValue             SurplusValue    `json:"old_surplus_value"`
	NewSurplusValue             SurplusValue    `json:"new_surplus_value"`
	OldRateOfSurplusValueBP     int64           `json:"old_rate_of_surplus_value_bp"`
	NewRateOfSurplusValueBP     int64           `json:"new_rate_of_surplus_value_bp"`
	OldProfitRateBP             int64           `json:"old_profit_rate_bp"`
	NewProfitRateBP             int64           `json:"new_profit_rate_bp"`
	LabourersAtOldOutlay        int64           `json:"labourers_at_old_outlay"`
	SurplusValueAtOldOutlay     SurplusValue    `json:"surplus_value_at_old_outlay"`
	ConstantCapitalForLabourers ConstantCapital `json:"constant_capital_for_labourers"`
}

// Validate requires labourers, positive wages within the value product (so
// s ≥ 0 before and after), and magnitudes within bounds.
func (r VariableCapitalRevaluation) Validate() error {
	switch {
	case r.Labourers <= 0 || r.Labourers > MaxRevaluationLabourers:
		return fmt.Errorf("%w: labourers must be 1..%d", ErrInvalidRevaluation, MaxRevaluationLabourers)
	case r.ConstantCapital < 0 || int64(r.ConstantCapital) > MaxRevaluationMagnitude ||
		int64(r.ValueProduct) > MaxRevaluationMagnitude:
		return fmt.Errorf("%w: magnitudes must be 0..%d", ErrInvalidRevaluation, MaxRevaluationMagnitude)
	case r.OriginalVariableCapital <= 0 || r.NewVariableCapital <= 0:
		return fmt.Errorf("%w: variable capital must be positive", ErrInvalidRevaluation)
	case int64(r.OriginalVariableCapital) > int64(r.ValueProduct) || int64(r.NewVariableCapital) > int64(r.ValueProduct):
		return fmt.Errorf("%w: the wage cannot exceed the value product", ErrInvalidRevaluation)
	}
	return nil
}

// Compute derives the rates before and after, the release or tie-up, and the
// effect on capital already engaged at its old outlay. Divisions round down.
func (r VariableCapitalRevaluation) Compute() (VariableCapitalRevaluationResult, error) {
	if err := r.Validate(); err != nil {
		return VariableCapitalRevaluationResult{}, err
	}
	vp := int64(r.ValueProduct)
	oldV, newV := int64(r.OriginalVariableCapital), int64(r.NewVariableCapital)
	oldS, newS := vp-oldV, vp-newV
	res := VariableCapitalRevaluationResult{
		Kind:                    RevaluationNone,
		Released:                VariableCapital(oldV - newV),
		OldSurplusValue:         SurplusValue(oldS),
		NewSurplusValue:         SurplusValue(newS),
		OldRateOfSurplusValueBP: roundHalfUp(oldS*basisPoints, oldV),
		NewRateOfSurplusValueBP: roundHalfUp(newS*basisPoints, newV),
		OldProfitRateBP:         profitRateBP(SurplusValue(oldS), r.ConstantCapital, r.OriginalVariableCapital),
		NewProfitRateBP:         profitRateBP(SurplusValue(newS), r.ConstantCapital, r.NewVariableCapital),
	}
	switch {
	case newV < oldV:
		res.Kind = RevaluationDepreciation
	case newV > oldV:
		res.Kind = RevaluationAppreciation
	}
	// The old outlay at the new wage per labourer (newV / Labourers) employs
	// Labourers × oldV / newV labourers. Their surplus-value and constant
	// capital scale by the same oldV / newV, computed directly so the
	// labourer count cancels and every product stays below 10^18.
	res.LabourersAtOldOutlay = r.Labourers * oldV / newV
	res.SurplusValueAtOldOutlay = SurplusValue(oldV * newS / newV)
	res.ConstantCapitalForLabourers = ConstantCapital(oldV * int64(r.ConstantCapital) / newV)
	return res, nil
}
