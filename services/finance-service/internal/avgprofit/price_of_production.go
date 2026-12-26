package avgprofit

// This file carries the price-of-production computation for Ch. 9. Once the
// general rate p̄′ is known, each capital's price of production is:
//
//	price = k + C·p̄′/10000   (k = cost-price; C = capital advanced)
//
// The profit falls "on the total capital invested (not merely consumed)". A
// capital of 500 whose cost-price is 410 therefore sells at 410 + 50 = 460 when
// the rate is 10%. k and C coincide only if the whole constant capital passes
// into the product.
//
// Deviation = price − value: positive for higher-composition branches
// (receivers of transferred surplus-value), negative for lower-composition
// branches (donors). The sign follows the FIXTURES, not the spec prose.

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// PriceOfProductionID identifies a persisted price-of-production record.
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type PriceOfProductionID string

// NewPriceOfProductionID returns a fresh random PriceOfProductionID.
func NewPriceOfProductionID() PriceOfProductionID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return PriceOfProductionID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty PriceOfProductionID.
func (id PriceOfProductionID) IsZero() bool { return id == "" }

// PriceOfProduction is the persisted price-of-production entity. Inputs are
// SphereName, CostPrice k, CapitalAdvanced C, GeneralRate p̄′, and
// CommodityValue (0 = unknown).
// Derived fields — AverageProfit, Price, Deviation, Composition — are filled
// by ComputePriceOfProduction.
type PriceOfProduction struct {
	ID              PriceOfProductionID `json:"id"`
	SphereName      string              `json:"sphere_name"`
	CostPrice       CostPrice           `json:"cost_price"`
	CapitalAdvanced TotalCapital        `json:"capital_advanced"`
	GeneralRate     SphereProfitRate    `json:"general_rate"`
	CommodityValue  CommodityValue      `json:"commodity_value"` // input; 0 = unknown
	AverageProfit   Profit              `json:"average_profit"`  // capital advanced × p̄′
	Price           ProductionPrice     `json:"price"`           // k + average profit
	Deviation       ValueDeviation      `json:"deviation"`       // price − value
	Composition     CompositionKind     `json:"composition"`     // by c:v where known, else from deviation sign
	CreatedAt       time.Time           `json:"created_at"`
}

// Validate returns an error if any input magnitude is negative.
func (p PriceOfProduction) Validate() error {
	if p.CostPrice < 0 || p.CapitalAdvanced < 0 || p.GeneralRate < 0 || p.CommodityValue < 0 {
		return ErrNegativeMagnitude
	}
	return nil
}

// ComputePriceOfProduction derives AverageProfit, Price, Deviation, and
// Composition from the supplied inputs:
//
//	avgProfit   = ComputeAverageProfit(advanced, rate).Amount
//	price       = ProductionPrice(int64(k) + int64(avgProfit))
//	deviation   = ValueDeviation(int64(price) - int64(value))
//	composition: if value<=0 -> ""; dev>0->KindHigher, dev<0->KindLower, ==0->KindAverage
//
// The deviation is only a proxy for composition, holding at an equal s'. Where
// v and the social average are known, use ClassifyByCapital.
func ComputePriceOfProduction(name string, k CostPrice, advanced TotalCapital, rate SphereProfitRate, value CommodityValue) PriceOfProduction {
	return priceAtProfit(name, k, advanced, rate, ComputeAverageProfit(advanced, rate).Amount, value)
}

// priceAtProfit builds the record from an average profit already determined, so
// that an aggregate can allot each capital its exact share of ΣS.
func priceAtProfit(name string, k CostPrice, advanced TotalCapital, rate SphereProfitRate, avgProfit Profit, value CommodityValue) PriceOfProduction {
	price := ProductionPrice(int64(k) + int64(avgProfit))
	dev := ValueDeviation(int64(price) - int64(value))

	var kind CompositionKind
	if value > 0 {
		switch {
		case dev > 0:
			kind = KindHigher
		case dev < 0:
			kind = KindLower
		default:
			kind = KindAverage
		}
	}

	return PriceOfProduction{
		SphereName:      name,
		CostPrice:       k,
		CapitalAdvanced: advanced,
		GeneralRate:     rate,
		CommodityValue:  value,
		AverageProfit:   avgProfit,
		Price:           price,
		Deviation:       dev,
		Composition:     kind,
	}
}

// ValuePriceDeviation is a simple helper that records the signed difference
// between a commodity's value and its price of production.
type ValuePriceDeviation struct {
	Value             CommodityValue  `json:"value"`
	PriceOfProduction ProductionPrice `json:"price_of_production"`
	Deviation         ValueDeviation  `json:"deviation"` // = price − value
}

// ComputeValuePriceDeviation returns the signed deviation price − value.
func ComputeValuePriceDeviation(value CommodityValue, price ProductionPrice) ValuePriceDeviation {
	return ValuePriceDeviation{
		Value:             value,
		PriceOfProduction: price,
		Deviation:         ValueDeviation(int64(price) - int64(value)),
	}
}
