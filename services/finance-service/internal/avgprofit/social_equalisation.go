package avgprofit

// Ch. 10's redistribution of the social capital among the spheres, taken all
// together. SimulateEqualisation follows one sphere toward a general rate
// given from outside; here the general rate is the result, capital leaving one
// sphere is the capital entering another, and "the sum of the profits in all
// spheres of production must equal the sum of the surplus-values".
//
// The model holds each sphere's social demand at D = C × (1 + p′), what it pays
// for the product at the starting rate, so the surplus-value of the whole is
// ΣD − ΣC. Every sphere yields the same rate when its capital stands to the
// social capital as its demand to the whole demand: C* = ΣC × D / ΣD. It
// compares the two states only, not the rounds between them.

import (
	"errors"
)

// ErrTooFewSpheres marks a redistribution with nowhere for capital to go.
var ErrTooFewSpheres = errors.New("avgprofit: a redistribution of capital needs at least two spheres")

// MaxSocialCapital bounds ΣC and each sphere's capital, so that demand, its
// sum and the rate stay well inside int64.
const MaxSocialCapital = 1_000_000_000_000

// ErrSocialCapitalTooLarge refuses capitals beyond MaxSocialCapital.
var ErrSocialCapitalTooLarge = errors.New("avgprofit: social capital exceeds the supported magnitude")

// SocialSphere is one sphere before equalisation.
type SocialSphere struct {
	SphereName    string           `json:"sphere_name"`
	SphereCapital TotalCapital     `json:"sphere_capital"`
	InitialRate   SphereProfitRate `json:"initial_rate"`
}

// SocialSphereResult is one sphere after capital has moved. CapitalMoved is
// positive for an inflow and negative for an outflow.
type SocialSphereResult struct {
	SphereName     string               `json:"sphere_name"`
	InitialCapital TotalCapital         `json:"initial_capital"`
	InitialRate    SphereProfitRate     `json:"initial_rate"`
	InitialProfit  Profit               `json:"initial_profit"`
	FinalCapital   TotalCapital         `json:"final_capital"`
	CapitalMoved   int64                `json:"capital_moved"`
	FinalProfit    Profit               `json:"final_profit"`
	FinalRate      SphereProfitRate     `json:"final_rate"`
	Direction      CapitalFlowDirection `json:"direction"`
}

// SocialEqualisation is the whole redistribution. Social capital and total
// profit are the same before and after.
type SocialEqualisation struct {
	Spheres      []SocialSphereResult `json:"spheres"`
	GeneralRate  SphereProfitRate     `json:"general_rate"` // ΣS / ΣC
	TotalCapital TotalCapital         `json:"total_capital"`
	TotalProfit  Profit               `json:"total_profit"`
}

// ComputeSocialEqualisation redistributes the social capital so that each
// sphere draws the general rate, to the nearest unit.
func ComputeSocialEqualisation(spheres []SocialSphere) (SocialEqualisation, error) {
	if len(spheres) < 2 {
		return SocialEqualisation{}, ErrTooFewSpheres
	}
	demands := make([]TotalCapital, len(spheres))
	var sumC, sumD int64
	for i, s := range spheres {
		if s.SphereCapital <= 0 {
			return SocialEqualisation{}, ErrNonPositiveSphereCapital
		}
		if s.InitialRate < 0 {
			return SocialEqualisation{}, ErrNegativeMagnitude
		}
		if s.InitialRate > MaxEqualisationRateBP {
			return SocialEqualisation{}, ErrRateOutOfRange
		}
		if int64(s.SphereCapital) > MaxSocialCapital-sumC {
			return SocialEqualisation{}, ErrSocialCapitalTooLarge
		}
		d, ok := mulDivHalfUp(int64(s.SphereCapital), basisPoints+int64(s.InitialRate), basisPoints)
		if !ok {
			return SocialEqualisation{}, ErrEqualisationOverflow
		}
		demands[i] = TotalCapital(d)
		sumC += int64(s.SphereCapital)
		sumD += d
	}

	// Largest remainders, so the capitals still sum to ΣC.
	capitals := allotProfits(SurplusValue(sumC), demands)
	out := SocialEqualisation{
		GeneralRate:  generalProfitRate(SurplusValue(sumD-sumC), TotalCapital(sumC)),
		TotalCapital: TotalCapital(sumC),
		TotalProfit:  Profit(sumD - sumC),
	}
	for i, s := range spheres {
		final := int64(capitals[i])
		profit := int64(demands[i]) - final
		var rate SphereProfitRate
		if final > 0 {
			rate = generalProfitRate(SurplusValue(profit), TotalCapital(final))
		}
		moved := final - int64(s.SphereCapital)
		out.Spheres = append(out.Spheres, SocialSphereResult{
			SphereName:     s.SphereName,
			InitialCapital: s.SphereCapital,
			InitialRate:    s.InitialRate,
			InitialProfit:  Profit(int64(demands[i]) - int64(s.SphereCapital)),
			FinalCapital:   TotalCapital(final),
			CapitalMoved:   moved,
			FinalProfit:    Profit(profit),
			FinalRate:      rate,
			Direction:      capitalFlowDirection(moved, 0),
		})
	}
	return out, nil
}
