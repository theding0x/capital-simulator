package rent

import (
	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// basisPoints is the fixed-point scale (1% = 100 bp), mirroring avgprofit, used
// for the average-profit-at-the-general-rate computation below.
const basisPoints = 10000

// GeneralRateExclusion expresses the law of Ch. 45: what landed property takes
// as absolute rent is barred from the equalisation of the general rate of profit,
// and what it leaves of the excess enters it. "So long as the rent does not equal
// the excess of the value of agricultural products over their price of
// production, a portion of this excess will always enter into the general
// equalisation".
type GeneralRateExclusion struct {
	// GeneralRateBP is p̄′ in basis points over all the capitals, agriculture's
	// included, after the rent is withdrawn.
	GeneralRateBP int64 `json:"general_rate_bp"`
	// AgriculturalCapital is C_agri advanced behind the barrier.
	AgriculturalCapital int64 `json:"agricultural_capital"`
	// AgriculturalSurplusValue is s_agri actually produced.
	AgriculturalSurplusValue int64 `json:"agricultural_surplus_value"`
	// AverageProfitAtGeneralRate is C_agri × p̄′.
	AverageProfitAtGeneralRate int64 `json:"average_profit_at_general_rate"`
	// RentLabourMinutes is the surplus-value withdrawn as ground-rent.
	RentLabourMinutes int64 `json:"rent_labour_minutes"`
	// EqualisedExcessLabourMinutes is the part of the excess over the
	// non-agricultural rate's average profit that was not taken as rent.
	EqualisedExcessLabourMinutes int64 `json:"equalised_excess_labour_minutes"`
	// RentEntersGeneralRate is always false: the law made explicit.
	RentEntersGeneralRate bool `json:"rent_enters_general_rate"`
}

// AverageProfitAtRate returns the average profit a capital draws at the general
// rate: capital × rateBP / 10000 (integer truncation, matching avgprofit's
// ComputeAverageProfit).
func AverageProfitAtRate(capital, rateBP int64) int64 {
	return capital * rateBP / basisPoints
}

// ComputeGeneralRateExclusion wires the Part VI rent law to the Part II general
// rate. The whole excess is what agriculture produces above average profit at the
// rate of the non-agricultural spheres alone; taken is the part landed property
// takes, nil meaning all of it, and it returns ErrAbsoluteRentAboveExcess when
// that is more than the excess. The general rate is then (ΣS + s_agri − rent) /
// (ΣC + C_agri). With nothing taken, agriculture's surplus-value is equalised
// like any other; with all taken, the rate is the non-agricultural one.
func ComputeGeneralRateExclusion(industrialSpheres []avgprofit.ProductionSphere, agriculturalCapital, agriculturalSurplusValue int64, taken *int64) (GeneralRateExclusion, error) {
	g := avgprofit.ComputeGeneralProfitRate(industrialSpheres)
	industrialRate := int64(g.Rate)
	excess := max(0, agriculturalSurplusValue-AverageProfitAtRate(agriculturalCapital, industrialRate))
	rent := excess
	if taken != nil {
		rent = *taken
	}
	if rent > excess {
		return GeneralRateExclusion{}, ErrAbsoluteRentAboveExcess
	}
	rate := industrialRate
	// Anything left in the pool (or no excess at all) is equalised with the rest.
	if rent < excess || excess == 0 {
		total := int64(g.SumTotalCapitals) + agriculturalCapital
		if total > 0 {
			rate = (int64(g.SumSurplusValues) + agriculturalSurplusValue - rent) * basisPoints / total
		}
	}
	return GeneralRateExclusion{
		GeneralRateBP:                rate,
		AgriculturalCapital:          agriculturalCapital,
		AgriculturalSurplusValue:     agriculturalSurplusValue,
		AverageProfitAtGeneralRate:   AverageProfitAtRate(agriculturalCapital, rate),
		RentLabourMinutes:            rent,
		EqualisedExcessLabourMinutes: excess - rent,
		RentEntersGeneralRate:        false,
	}, nil
}
