package avgprofit

// This file carries Ch. 9's argument: competition of capitals equalises the
// divergent individual rates of profit (Ch. 8) into a single general rate
// p̄′ = ΣS / ΣC — total social surplus-value divided by total social capital,
// capital-weighted. Each capital then draws average profit = its capital × p̄′,
// regardless of how much surplus-value it itself produced. The commodity no
// longer sells at its value (c+v+s) but at its price of production = k + C·p̄′.
//
// Equalisation is zero-sum across society: higher-composition branches (more c,
// less v → produce LESS surplus-value than average) receive more profit than
// they produced → price of production > value (deviation positive). Lower-
// composition branches (more v → produce MORE) are net donors: price < value
// (deviation negative). Conservation: Σ prices = Σ values; Σ avg profits = Σ s.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"time"
)

// CostPrice is k = c + v consumed in a single period of production.
type CostPrice LabourMinutes

// ProductionPrice is the price of production = k + average profit.
type ProductionPrice LabourMinutes

// CommodityValue is the value of the commodity = c + v + s.
type CommodityValue LabourMinutes

// Profit is a profit magnitude (average profit or actual profit).
type Profit LabourMinutes

// ValueDeviation is signed: ProductionPrice − CommodityValue.
// Positive for higher-composition branches (receivers), negative for lower
// (donors), zero for average.
type ValueDeviation int64

// GeneralProfitRateID identifies a persisted general-rate computation.
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type GeneralProfitRateID string

// NewGeneralProfitRateID returns a fresh random GeneralProfitRateID.
func NewGeneralProfitRateID() GeneralProfitRateID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return GeneralProfitRateID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty GeneralProfitRateID.
func (id GeneralProfitRateID) IsZero() bool { return id == "" }

// generalProfitRate computes p̄′ = round_half_up(ΣS·10000 / ΣC).
// Mirrors individualProfitRate: if sumC<=0 returns 0;
// otherwise (sumS*10000 + sumC/2) / sumC.
func generalProfitRate(sumS SurplusValue, sumC TotalCapital) SphereProfitRate {
	if sumC <= 0 {
		return 0
	}
	return SphereProfitRate((int64(sumS)*basisPoints + int64(sumC)/2) / int64(sumC))
}

// GeneralProfitRate is the persisted capital-weighted general rate over a set
// of production spheres. Computed by ComputeGeneralProfitRate; persisted by
// the store.
type GeneralProfitRate struct {
	ID                     GeneralProfitRateID `json:"id"`
	Spheres                []ProductionSphere  `json:"spheres"`
	Rate                   SphereProfitRate    `json:"rate"` // p̄′ in bp
	SumSurplusValues       SurplusValue        `json:"sum_surplus_values"`
	SumTotalCapitals       TotalCapital        `json:"sum_total_capitals"`
	AverageVariablePercent int64               `json:"average_variable_percent"` // ΣV·100/ΣC
	// CommercialCapital is merchant's capital B, which shares in ΣS and
	// produces none of it: p̄′ = ΣS / (ΣC + B) (Ch. 17).
	CommercialCapital TotalCapital `json:"commercial_capital"`
	CreatedAt         time.Time    `json:"created_at"`
}

// Validate returns an error if any sphere in the set is invalid.
// An empty sphere slice is valid (rate will be 0).
func (g GeneralProfitRate) Validate() error {
	for _, s := range g.Spheres {
		if err := s.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// ComputeGeneralProfitRateWithCommercial is ComputeGeneralProfitRate with
// merchant's capital B in the equalisation. ΣS stays what industry produced, so
// the rate falls and the merchant's profit is a deduction from it (Ch. 17:
// 180/900 = 20% becomes 180/1,000 = 18%). B must be non-negative.
// SumTotalCapitals and AverageVariablePercent describe the productive spheres.
func ComputeGeneralProfitRateWithCommercial(spheres []ProductionSphere, commercial TotalCapital) GeneralProfitRate {
	g := ComputeGeneralProfitRate(spheres)
	g.CommercialCapital = commercial
	g.Rate = generalProfitRate(g.SumSurplusValues, g.SumTotalCapitals+commercial)
	return g
}

// MerchantCapitalRequired is the merchant's capital needed to buy
// annualPurchases over turnovers turnovers a year, rounded up; 0 when there is
// no turnover. A faster turnover needs less capital for the same purchases and
// so raises the general rate (Ch. 18).
func MerchantCapitalRequired(annualPurchases, turnovers int64) TotalCapital {
	if annualPurchases <= 0 || turnovers <= 0 {
		return 0
	}
	return TotalCapital((annualPurchases-1)/turnovers + 1)
}

// ComputeGeneralProfitRate sums SurplusValue and TotalCapital over all
// spheres (assumes each sphere is already Computed, i.e. SurplusValue filled),
// derives the capital-weighted general rate, and calculates AverageVariablePercent.
func ComputeGeneralProfitRate(spheres []ProductionSphere) GeneralProfitRate {
	var sumS SurplusValue
	var sumC TotalCapital
	var sumV int64
	for _, s := range spheres {
		sumS += s.SurplusValue
		sumC += s.C
		sumV += int64(s.V)
	}
	var avgVarPct int64
	if sumC > 0 {
		avgVarPct = sumV * 100 / int64(sumC)
	}
	return GeneralProfitRate{
		Spheres:                spheres,
		Rate:                   generalProfitRate(sumS, sumC),
		SumSurplusValues:       sumS,
		SumTotalCapitals:       sumC,
		AverageVariablePercent: avgVarPct,
	}
}

// AverageProfit is the average profit drawn by a capital at the general rate.
// It is pure and not persisted: Amount = capital × rate / 10000.
type AverageProfit struct {
	CapitalAdvanced TotalCapital     `json:"capital_advanced"`
	GeneralRate     SphereProfitRate `json:"general_rate"`
	Amount          Profit           `json:"amount"`
}

// ComputeAverageProfit returns the average profit for a capital advanced at
// the general rate: Amount = c * rate / 10000, rounded half-up. The rate is
// itself rounded, so truncating here would lose a unit on the social capital.
// A product too large for int64 saturates.
func ComputeAverageProfit(c TotalCapital, rate SphereProfitRate) AverageProfit {
	var amount int64
	if c > 0 && rate > 0 {
		var ok bool
		if amount, ok = mulDivHalfUp(int64(c), int64(rate), basisPoints); !ok {
			amount = math.MaxInt64
		}
	}
	return AverageProfit{
		CapitalAdvanced: c,
		GeneralRate:     rate,
		Amount:          Profit(amount),
	}
}

// GeneralRateAggregate is a compute-only (not persisted) aggregate over a
// set of production spheres. It derives the weighted general rate and each
// sphere's price of production, and checks the conservation laws.
type GeneralRateAggregate struct {
	Spheres                 []ProductionSphere  `json:"spheres"`
	WeightedGeneralRate     SphereProfitRate    `json:"weighted_general_rate"`
	SumSurplusValues        SurplusValue        `json:"sum_surplus_values"`
	SumTotalCapitals        TotalCapital        `json:"sum_total_capitals"`
	AverageVariablePercent  int64               `json:"average_variable_percent"`
	PricesOfProduction      []PriceOfProduction `json:"prices_of_production"`
	TotalValues             CommodityValue      `json:"total_values"`
	TotalPricesOfProduction ProductionPrice     `json:"total_prices_of_production"`
	SumAverageProfits       Profit              `json:"sum_average_profits"`
	ValueConserved          bool                `json:"value_conserved"`
	ProfitConserved         bool                `json:"profit_conserved"`
	// CommercialCapital is merchant's capital B and MerchantProfit its share
	// of ΣS. The industrial prices of production fall short of value by
	// exactly that share: the merchant adds it in selling (Ch. 17).
	CommercialCapital TotalCapital `json:"commercial_capital"`
	MerchantProfit    Profit       `json:"merchant_profit"`
}

// ErrUsedUpExceedsConstant marks a sphere said to consume more constant capital
// than it advances.
var ErrUsedUpExceedsConstant = errors.New("avgprofit: used-up constant capital exceeds constant capital")

// SphereOutlay is a sphere together with the constant capital that passes into
// its product. Marx's second table lets the five capitals of 100 use up 50, 51,
// 51, 40 and 10 of their constant part: the cost-prices then differ, while each
// capital still draws 22.
type SphereOutlay struct {
	Sphere         ProductionSphere
	UsedUpConstant ConstantCapital
}

// Validate checks the sphere and that 0 ≤ used-up constant capital ≤ c.
func (o SphereOutlay) Validate() error {
	if err := o.Sphere.Validate(); err != nil {
		return err
	}
	if o.UsedUpConstant < 0 {
		return ErrNegativeMagnitude
	}
	if o.UsedUpConstant > o.Sphere.ConstantCapital {
		return ErrUsedUpExceedsConstant
	}
	return nil
}

// allotProfits divides total surplus-value among capitals in proportion to
// their size. Each share is rounded down, and the units left over go to the
// largest remainders (ties to the earlier capital), so the shares sum to total.
// Inputs must be non-negative.
func allotProfits(total SurplusValue, capitals []TotalCapital) []Profit {
	out := make([]Profit, len(capitals))
	var sum uint64
	for _, c := range capitals {
		sum += uint64(c)
	}
	if sum == 0 {
		return out
	}
	rem := make([]uint64, len(capitals))
	order := make([]int, len(capitals))
	left := uint64(total)
	for i, c := range capitals {
		hi, lo := bits.Mul64(uint64(total), uint64(c))
		q, r := bits.Div64(hi, lo, sum) // q ≤ total, because c ≤ sum
		out[i], rem[i], order[i] = Profit(q), r, i
		left -= q
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case rem[a] > rem[b]:
			return -1
		case rem[a] < rem[b]:
			return 1
		}
		return 0
	})
	for _, i := range order[:left] {
		out[i]++
	}
	return out
}

// ComputeSocialCapitalAggregate treats the whole constant capital of every
// sphere as used up, as in Marx's first table (k = C).
func ComputeSocialCapitalAggregate(spheres []ProductionSphere) GeneralRateAggregate {
	outlays := make([]SphereOutlay, len(spheres))
	for i, s := range spheres {
		outlays[i] = SphereOutlay{Sphere: s, UsedUpConstant: ConstantCapital(int64(s.C) - int64(s.V))}
	}
	return ComputeOutlayAggregate(outlays)
}

// ComputeOutlayAggregate derives the weighted general rate over all
// spheres and computes per-sphere prices of production, then checks both halves
// of L-dM6 conservation: ValueConserved (Σprice = Σvalue) and ProfitConserved
// (Σprofit = Σsurplus-value).
// For each sphere, k = used-up c + v, value = k + s, and price = k + its share
// of ΣS. The share is taken from ΣS itself and not from the rounded rate: on
// 200, 300, 1,000 and 4,000 the profits make 720 and the prices 6,220.
func ComputeOutlayAggregate(outlays []SphereOutlay) GeneralRateAggregate {
	return ComputeOutlayAggregateWithCommercial(outlays, 0)
}

// ComputeOutlayAggregateWithCommercial is ComputeOutlayAggregate with
// merchant's capital B sharing in ΣS beside the spheres. Conservation then
// reads Σprice + merchant profit = Σvalue and Σprofit + merchant profit = ΣS.
func ComputeOutlayAggregateWithCommercial(outlays []SphereOutlay, commercial TotalCapital) GeneralRateAggregate {
	spheres := make([]ProductionSphere, len(outlays))
	capitals := make([]TotalCapital, len(outlays))
	for i, o := range outlays {
		spheres[i], capitals[i] = o.Sphere, o.Sphere.C
	}
	g := ComputeGeneralProfitRateWithCommercial(spheres, commercial)
	rate := g.Rate
	profits := allotProfits(g.SumSurplusValues, append(capitals, commercial))
	merchantProfit := profits[len(outlays)]

	var sumV int64
	for _, sp := range spheres {
		sumV += int64(sp.V)
	}

	pops := make([]PriceOfProduction, 0, len(spheres))
	var totalValues CommodityValue
	var totalPrices ProductionPrice
	var sumAvgProfits Profit

	for i, o := range outlays {
		k := CostPrice(int64(o.UsedUpConstant) + int64(o.Sphere.V))
		value := CommodityValue(int64(k) + int64(o.Sphere.SurplusValue))
		pop := priceAtProfit("", k, o.Sphere.C, rate, profits[i], value)
		// Higher and lower composition are a matter of c and v against the
		// social average, not of which way price departs from value.
		pop.Composition = ClassifyByCapital(o.Sphere.V, o.Sphere.C, VariableCapital(sumV), g.SumTotalCapitals)
		pops = append(pops, pop)
		totalValues += value
		totalPrices += pop.Price
		sumAvgProfits += pop.AverageProfit
	}

	return GeneralRateAggregate{
		Spheres:                 spheres,
		WeightedGeneralRate:     rate,
		SumSurplusValues:        g.SumSurplusValues,
		SumTotalCapitals:        g.SumTotalCapitals,
		AverageVariablePercent:  g.AverageVariablePercent,
		PricesOfProduction:      pops,
		TotalValues:             totalValues,
		TotalPricesOfProduction: totalPrices,
		SumAverageProfits:       sumAvgProfits,
		ValueConserved:          totalValues == CommodityValue(int64(totalPrices)+int64(merchantProfit)),
		ProfitConserved:         sumAvgProfits+merchantProfit == Profit(g.SumSurplusValues),
		CommercialCapital:       commercial,
		MerchantProfit:          merchantProfit,
	}
}
