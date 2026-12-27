package avgprofit

// This file carries Ch. 12's third remark, which closes Part II: across the
// whole social capital, total price of production equals total value, and for
// the average-composition capital the surplus-value produced equals the average
// profit received (the conservation law established in Ch. 9). The summary is a
// read-only snapshot aggregated from the spheres, prices of production, and
// wage-effect analyses recorded across Part II. It is computed on demand and is
// NOT persisted.

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// PartIISummaryID identifies a Part II summary snapshot.
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type PartIISummaryID string

// NewPartIISummaryID returns a fresh random PartIISummaryID.
func NewPartIISummaryID() PartIISummaryID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return PartIISummaryID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty PartIISummaryID.
func (id PartIISummaryID) IsZero() bool { return id == "" }

// AverageCompositionCheck records the equality, for the social aggregate, of the
// surplus-value produced and the average profit drawn at the general rate. Both
// totals are taken over the same capitals, and the flag compares them.
type AverageCompositionCheck struct {
	TotalSurplusValue               SurplusValue `json:"total_surplus_value"`
	TotalAverageProfit              Profit       `json:"total_average_profit"`
	SurplusValueEqualsAverageProfit bool         `json:"surplus_value_equals_average_profit"`
}

// PartIISummary is the read-only Part II snapshot: the general rate, the counts
// of the records gathered, the conservation of value (Σ prices == Σ values), and
// the average-composition check. Computed by ComputePartIISummary.
type PartIISummary struct {
	ID                      PartIISummaryID  `json:"id"`
	GeneralRate             SphereProfitRate `json:"general_rate"`
	SphereCount             int              `json:"sphere_count"`
	PricesOfProductionCount int              `json:"prices_of_production_count"`
	WageEffectCount         int              `json:"wage_effect_count"`
	// UnvaluedCount is how many records state no commodity value. They yield no
	// surplus-value to compare, so every total leaves them out.
	UnvaluedCount           int                     `json:"unvalued_count"`
	TotalValues             CommodityValue          `json:"total_values"`
	TotalPricesOfProduction ProductionPrice         `json:"total_prices_of_production"`
	ValueConserved          bool                    `json:"value_conserved"`
	AverageCompositionCheck AverageCompositionCheck `json:"average_composition_check"`
	CreatedAt               time.Time               `json:"created_at"`
}

// ComputePartIISummary aggregates the Part II records into a conservation
// snapshot. Every total is taken over the same set, the prices of production
// whose commodity value is stated (the valued records):
//
//	TotalValues             = Σ valued.CommodityValue
//	TotalPricesOfProduction = Σ valued.Price
//	ValueConserved          = TotalValues == TotalPricesOfProduction
//	GeneralRate             = ΣS / Σ valued.CapitalAdvanced (half-up)
//	TotalSurplusValue       = Σ (valued.CommodityValue − valued.CostPrice)
//	TotalAverageProfit      = Σ valued.AverageProfit
//	SurplusValueEqualsAverageProfit = TotalSurplusValue == TotalAverageProfit
//	SphereCount             = distinct sphere names among the valued records
//	UnvaluedCount           = records with no stated value
//
// The Ch. 8 sphere table is not read: it is a different set of capitals, and
// its surplus-value cannot be set against these profits.
//
// It assigns no ID or timestamp — the handler/store do that as needed.
func ComputePartIISummary(prices []PriceOfProduction, wageAnalyses []WageEffectAnalysis) PartIISummary {
	var totalValues CommodityValue
	var totalPrices ProductionPrice
	var totalSurplus SurplusValue
	var totalAvgProfit Profit
	var totalCapital TotalCapital
	var unvalued int
	spheres := make(map[string]struct{})
	for _, p := range prices {
		if p.CommodityValue == 0 {
			unvalued++
			continue
		}
		spheres[p.SphereName] = struct{}{}
		totalValues += p.CommodityValue
		totalPrices += p.Price
		totalSurplus += SurplusValue(int64(p.CommodityValue) - int64(p.CostPrice))
		totalAvgProfit += p.AverageProfit
		totalCapital += p.CapitalAdvanced
	}

	return PartIISummary{
		GeneralRate:             generalProfitRate(totalSurplus, totalCapital),
		SphereCount:             len(spheres),
		PricesOfProductionCount: len(prices),
		WageEffectCount:         len(wageAnalyses),
		UnvaluedCount:           unvalued,
		TotalValues:             totalValues,
		TotalPricesOfProduction: totalPrices,
		ValueConserved:          int64(totalValues) == int64(totalPrices),
		AverageCompositionCheck: AverageCompositionCheck{
			TotalSurplusValue:               totalSurplus,
			TotalAverageProfit:              totalAvgProfit,
			SurplusValueEqualsAverageProfit: int64(totalSurplus) == int64(totalAvgProfit),
		},
	}
}
