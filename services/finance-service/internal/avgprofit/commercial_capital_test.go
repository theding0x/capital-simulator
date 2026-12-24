package avgprofit

import "testing"

func ch17Sphere() ProductionSphere {
	// Ch. 17: 720c + 180v = 900, s = 180.
	return ComputeProductionSphere("industry", 900, 180, 10000)
}

// Merchant's capital produces no s but enters the equalisation: 180/900 = 20%
// becomes 180/1,000 = 18% (#600, R-c82fc7, R-711772).
func TestGeneralRateWithCommercialCapital(t *testing.T) {
	t.Parallel()
	g := ComputeGeneralProfitRateWithCommercial([]ProductionSphere{ch17Sphere()}, 100)
	if g.Rate != 1800 || g.CommercialCapital != 100 || g.SumTotalCapitals != 900 || g.SumSurplusValues != 180 {
		t.Errorf("got %+v", g)
	}
	if without := ComputeGeneralProfitRate([]ProductionSphere{ch17Sphere()}); without.Rate != 2000 {
		t.Errorf("without merchant capital: %d", without.Rate)
	}
}

// Industrial prices fall below value by exactly the merchant's profit:
// 1,062 + 18 = 1,080.
func TestOutlayAggregateWithCommercialCapital(t *testing.T) {
	t.Parallel()
	sphere := ch17Sphere()
	agg := ComputeOutlayAggregateWithCommercial(
		[]SphereOutlay{{Sphere: sphere, UsedUpConstant: sphere.ConstantCapital}}, 100)
	if agg.TotalPricesOfProduction != 1062 || agg.MerchantProfit != 18 || agg.TotalValues != 1080 {
		t.Errorf("price=%d merchant=%d value=%d", agg.TotalPricesOfProduction, agg.MerchantProfit, agg.TotalValues)
	}
	if !agg.ValueConserved || !agg.ProfitConserved {
		t.Errorf("not conserved: %+v", agg)
	}
}

// Ch. 18: a faster turnover needs less merchant's capital for the same annual
// purchases, and so raises the general rate.
func TestFasterMerchantTurnoverRaisesGeneralRate(t *testing.T) {
	t.Parallel()
	spheres := []ProductionSphere{ch17Sphere()}
	slow := ComputeGeneralProfitRateWithCommercial(spheres, MerchantCapitalRequired(1000, 2))
	fast := ComputeGeneralProfitRateWithCommercial(spheres, MerchantCapitalRequired(1000, 10))
	if slow.CommercialCapital != 500 || fast.CommercialCapital != 100 || fast.Rate <= slow.Rate {
		t.Errorf("slow=%d@%d fast=%d@%d", slow.CommercialCapital, slow.Rate, fast.CommercialCapital, fast.Rate)
	}
	if MerchantCapitalRequired(1000, 3) != 334 || MerchantCapitalRequired(1000, 0) != 0 {
		t.Error("rounding up, and no turnover, no capital")
	}
}
