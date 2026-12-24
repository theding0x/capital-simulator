package avgprofit

import "testing"

// A sphere whose s was produced in P keeps that s exactly: the rate of
// surplus-value is derived from it, not it from a rounded rate.
func TestProductionSphereFromSurplus(t *testing.T) {
	t.Parallel()
	got := ComputeProductionSphereFromSurplus("mill", 42200, 5000, 7801)
	if got.SurplusValue != 7801 || got.SRate != 15602 || got.ConstantCapital != 37200 || got.IndividualProfitRate != 1849 {
		t.Errorf("got s=%d s'=%d c=%d p'=%d", got.SurplusValue, got.SRate, got.ConstantCapital, got.IndividualProfitRate)
	}
}
