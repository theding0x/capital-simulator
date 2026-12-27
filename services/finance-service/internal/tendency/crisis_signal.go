package tendency

import (
	"errors"
	"math/big"
)

// This file is the path from the chapter's contradictions to its crisis: the
// over-production and over-accumulation computations yield a CrisisSignal, and
// a signalled capital is written down.
//
// Ch. 15 supplies the direction: commodities sold "only at prices below the
// prices of production", or not at all, leave surplus-value unrealised;
// over-production of capital "is therefore simply over-accumulation of
// capital"; and equilibrium is restored by "the withdrawal and even the partial
// destruction of capital amounting to the full value of additional capital ΔC,
// or at least a part of it". It gives no thresholds and no formula for the
// writedown. The following are this model's own assumptions:
//
//   - any unrealised value at all signals a realisation failure;
//   - excess capital earning less than the average rate signals relative
//     over-accumulation, and earning nothing, absolute;
//   - the capital depreciated is the larger of the excess capital and the
//     unrealised value (not their sum, since over-production of capital
//     includes that of commodities);
//   - all of it falls on constant capital, as a whole percentage from 1 to 99.

// Sentinel errors for deriving a crisis.
var (
	ErrNoCrisisSignal    = errors.New("tendency: the figures signal no crisis")
	ErrNoConstantCapital = errors.New("tendency: a derived writedown needs positive constant_capital")
)

// CrisisSignalKind names which contradiction signals a crisis.
type CrisisSignalKind string

const (
	// SignalNone: no signal; on a stored Crisis, the writedown was stated.
	SignalNone                     CrisisSignalKind = ""
	SignalRealisationFailure       CrisisSignalKind = "realisation_failure"
	SignalRelativeOveraccumulation CrisisSignalKind = "relative_overaccumulation"
	SignalAbsoluteOveraccumulation CrisisSignalKind = "absolute_overaccumulation"
)

// CrisisSignal is what the over-production and over-accumulation computations
// say about an impending crisis.
type CrisisSignal struct {
	Kind            CrisisSignalKind `json:"signal"`
	UnrealisedValue int64            `json:"unrealised_value"` // LabourMinutes
	ExcessCapital   int64            `json:"excess_capital"`   // LabourMinutes; only when over-accumulated
}

// Depreciated is the capital value the crisis is taken to destroy.
func (s CrisisSignal) Depreciated() int64 {
	return max(s.UnrealisedValue, s.ExcessCapital)
}

// DeriveCrisisSignal reads a signal from either computation or both; nil means
// not given. Over-accumulation names the signal when both hold.
func DeriveCrisisSignal(op *Overproduction, oa *Overaccumulation) (CrisisSignal, error) {
	var s CrisisSignal
	if op != nil {
		if err := op.Validate(); err != nil {
			return CrisisSignal{}, err
		}
		if u := op.UnrealisedValue(); u > 0 {
			s.Kind, s.UnrealisedValue = SignalRealisationFailure, u
		}
	}
	if oa != nil {
		if err := oa.Validate(); err != nil {
			return CrisisSignal{}, err
		}
		switch {
		case oa.ExcessCapital == 0:
		case oa.IsAbsolute():
			s.Kind, s.ExcessCapital = SignalAbsoluteOveraccumulation, oa.ExcessCapital
		case oa.ShortfallBP() > 0:
			s.Kind, s.ExcessCapital = SignalRelativeOveraccumulation, oa.ExcessCapital
		}
	}
	return s, nil
}

// NewCrisisFromSignal is NewCrisis with the writedown derived from the signal:
// the depreciated capital as a percentage of c, half-up, held within 1–99.
func NewCrisisFromSignal(signal CrisisSignal, constantCapital, variableCapital, surplusValue int64) (Crisis, error) {
	if signal.Kind == SignalNone || signal.Depreciated() <= 0 {
		return Crisis{}, ErrNoCrisisSignal
	}
	if constantCapital <= 0 {
		return Crisis{}, ErrNoConstantCapital
	}
	// floor((200·d + c) / 2c)
	n := new(big.Int).Mul(big.NewInt(signal.Depreciated()), big.NewInt(200))
	n.Add(n, big.NewInt(constantCapital))
	n.Quo(n, new(big.Int).Lsh(big.NewInt(constantCapital), 1))
	w := int64(99)
	if n.Cmp(big.NewInt(w)) < 0 {
		w = max(n.Int64(), 1)
	}
	crisis, err := NewCrisis(w, constantCapital, variableCapital, surplusValue)
	if err != nil {
		return Crisis{}, err
	}
	crisis.Signal = signal.Kind
	crisis.UnrealisedValue = signal.UnrealisedValue
	crisis.ExcessCapital = signal.ExcessCapital
	return crisis, nil
}
