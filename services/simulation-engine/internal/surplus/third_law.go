package surplus

import (
	"errors"
	"math"
)

var (
	// ErrNoCapitals is returned when there is no capital to apply the law to [§3].
	ErrNoCapitals = errors.New("surplus: at least one capital is required")
	// ErrNegativeCapital is returned for a negative constant or variable part [§3].
	ErrNegativeCapital = errors.New("surplus: constant and variable capital must not be negative")
	// ErrCapitalOverflow is returned when a magnitude, a product or a total
	// would not fit in int64 [§3].
	ErrCapitalOverflow = errors.New("surplus: capital magnitudes are too large to compute")
	// ErrInvalidRate is returned for a rate whose necessary labour is not
	// positive or whose surplus labour is negative [§3].
	ErrInvalidRate = errors.New("surplus: necessary labour must be positive and surplus labour must not be negative")
)

// ConstantCapital is the value of the means of production advanced, in the same
// integer unit as VariableCapital. It re-appears in the value of the product
// but "does not enter into the newly produced value" [§3].
type ConstantCapital int64

// CapitalOutlay is one capital divided into its constant and variable parts [§3].
type CapitalOutlay struct {
	Label    string          `json:"label"`
	Constant ConstantCapital `json:"constant"`
	Variable VariableCapital `json:"variable"`
}

// CapitalProduct is what one capital produces at the given rate of
// surplus-value. NewValue is v + s, the value newly created; c is not part of it.
type CapitalProduct struct {
	Label    string           `json:"label"`
	Constant ConstantCapital  `json:"constant"`
	Variable VariableCapital  `json:"variable"`
	Surplus  SurplusValueMass `json:"surplus"`
	NewValue int64            `json:"new_value"`
}

// ThirdLaw is the result of applying the third law to a set of capitals.
type ThirdLaw struct {
	Rate          SurplusValueRate `json:"rate"`
	Capitals      []CapitalProduct `json:"capitals"`
	TotalVariable VariableCapital  `json:"total_variable"`
	TotalSurplus  SurplusValueMass `json:"total_surplus"`
	TotalNewValue int64            `json:"total_new_value"`
}

// ProduceByCapitals applies the third law to outlays at a common rate of
// surplus-value [§3]: "the masses of value and of surplus-value produced by
// different capitals — the value of labour-power being given and its degree of
// exploitation being equal — vary directly as the amounts of the variable
// constituents of these capitals".
//
// Each capital's surplus is MassByRate(rate, its Variable), rounded half-up on
// its own; its Constant never enters the computation (it is only checked for
// sign and echoed back), so however a capital divides into constant and
// variable parts, only the variable part sets the mass of surplus-value.
// TotalSurplus is the sum of the parts, which can differ from MassByRate of the
// total variable capital by at most half a unit per capital. A capital with no
// variable part creates nothing. Order and labels are preserved.
//
// It returns, in this order of precedence: ErrInvalidRate,
// ErrExceedsWorkdayLimit (the rate's necessary and surplus labour together must
// be under 24 hours), ErrNoCapitals, ErrNegativeCapital (checked for every
// capital before any arithmetic), then ErrCapitalOverflow.
func ProduceByCapitals(rate SurplusValueRate, outlays []CapitalOutlay) (ThirdLaw, error) {
	if rate.NecessaryLabour <= 0 || rate.SurplusLabour < 0 {
		return ThirdLaw{}, ErrInvalidRate
	}
	// Validate adds the two labours, which can wrap for absurd inputs.
	if rate.SurplusLabour > math.MaxInt64-rate.NecessaryLabour {
		return ThirdLaw{}, ErrExceedsWorkdayLimit
	}
	if err := rate.Validate(); err != nil {
		return ThirdLaw{}, err
	}
	if len(outlays) == 0 {
		return ThirdLaw{}, ErrNoCapitals
	}

	// Sign first, so which error a caller sees does not depend on where in the
	// slice an oversized capital sits.
	for _, o := range outlays {
		if o.Constant < 0 || o.Variable < 0 {
			return ThirdLaw{}, ErrNegativeCapital
		}
	}

	result := ThirdLaw{Rate: rate, Capitals: make([]CapitalProduct, 0, len(outlays))}
	var totalVariable, totalSurplus, totalNewValue int64
	for _, o := range outlays {
		v := int64(o.Variable)
		// MassByRate multiplies v by the surplus labour before dividing.
		if rate.SurplusLabour > 0 && v > math.MaxInt64/rate.SurplusLabour {
			return ThirdLaw{}, ErrCapitalOverflow
		}
		s := int64(MassByRate(rate, o.Variable))
		newValue, ok := addInt64(v, s)
		if !ok {
			return ThirdLaw{}, ErrCapitalOverflow
		}
		var okV, okS, okN bool
		if totalVariable, okV = addInt64(totalVariable, v); !okV {
			return ThirdLaw{}, ErrCapitalOverflow
		}
		if totalSurplus, okS = addInt64(totalSurplus, s); !okS {
			return ThirdLaw{}, ErrCapitalOverflow
		}
		if totalNewValue, okN = addInt64(totalNewValue, newValue); !okN {
			return ThirdLaw{}, ErrCapitalOverflow
		}
		result.Capitals = append(result.Capitals, CapitalProduct{
			Label:    o.Label,
			Constant: o.Constant,
			Variable: o.Variable,
			Surplus:  SurplusValueMass(s),
			NewValue: newValue,
		})
	}
	result.TotalVariable = VariableCapital(totalVariable)
	result.TotalSurplus = SurplusValueMass(totalSurplus)
	result.TotalNewValue = totalNewValue
	return result, nil
}

// addInt64 returns a+b for non-negative a and b, and false if it would overflow.
func addInt64(a, b int64) (int64, bool) {
	if a > math.MaxInt64-b {
		return 0, false
	}
	return a + b, true
}
