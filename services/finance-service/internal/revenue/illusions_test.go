package revenue

import (
	"errors"
	"testing"
)

func TestComputeCostPriceAndActualValue(t *testing.T) {
	t.Parallel()
	// Individual capitalist: c=70, v=30 → cost-price 100; profit 20 → actual value 120.
	cost := ComputeCostPrice(70, 30)
	if cost != 100 {
		t.Errorf("ComputeCostPrice = %d, want 100", cost)
	}
	if got := ComputeActualValue(cost, 20); got != 120 {
		t.Errorf("ComputeActualValue = %d, want 120", got)
	}
}

func TestComputeNewValueAndTotalSocialProduct(t *testing.T) {
	t.Parallel()
	// Society-wide: c=6000, wages(v)=1500, profit+rent(s)=1500 → new value 3000, total 9000.
	newValue := ComputeNewValueCreated(1500, 1500)
	if newValue != 3000 {
		t.Errorf("ComputeNewValueCreated = %d, want 3000", newValue)
	}
	if got := ComputeTotalSocialProduct(6000, newValue); got != 9000 {
		t.Errorf("ComputeTotalSocialProduct = %d, want 9000", got)
	}
}

func TestCostPriceFetishInvariants(t *testing.T) {
	t.Parallel()
	f := CostPriceFetish{ConstantCapitalBP: 70, VariableCapitalBP: 30, ProfitBP: 20}
	f.CostPriceBP = ComputeCostPrice(f.ConstantCapitalBP, f.VariableCapitalBP)
	f.ActualValueBP = ComputeActualValue(f.CostPriceBP, f.ProfitBP)
	if f.CostPriceBP != f.ConstantCapitalBP+f.VariableCapitalBP {
		t.Errorf("CostPriceBP = %d, want c+v", f.CostPriceBP)
	}
	if f.ActualValueBP != f.CostPriceBP+f.ProfitBP {
		t.Errorf("ActualValueBP = %d, want cost+profit", f.ActualValueBP)
	}
}

func TestAnnualRevenueAccountInvariants(t *testing.T) {
	t.Parallel()
	newValue := ComputeNewValueCreated(1500, 1500)
	a := AnnualRevenueAccount{
		NewValueCreatedLM:    newValue,
		WagesShareLM:         1500,
		ProfitAndRentShareLM: 1500,
		ConstantCapitalLM:    6000,
		TotalSocialProductLM: ComputeTotalSocialProduct(6000, newValue),
	}
	if a.NewValueCreatedLM != a.WagesShareLM+a.ProfitAndRentShareLM {
		t.Errorf("NewValueCreatedLM = %d, want wages+profit&rent", a.NewValueCreatedLM)
	}
	if a.TotalSocialProductLM != a.ConstantCapitalLM+a.NewValueCreatedLM {
		t.Errorf("TotalSocialProductLM = %d, want c+new", a.TotalSocialProductLM)
	}
}

func TestCh50IDsUniqueAndHex(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		for _, id := range []string{
			string(NewCompetitionIllusionID()),
			string(NewCostPriceFetishID()),
			string(NewAnnualRevenueAccountID()),
			string(NewValueAppearanceContrastID()),
		} {
			if len(id) != 24 {
				t.Fatalf("id %q length = %d, want 24", id, len(id))
			}
			if seen[id] {
				t.Fatalf("duplicate id %q", id)
			}
			seen[id] = true
		}
	}
}

// Ch. 50: "400c + 100v + 150s = 650"; wages raised to 150 leave "the newly
// produced value" at 250 and the product at 650, and s falls to 100. The value
// is given first and divided; it is not the sum of independent revenues.
func TestDivideNewValue_WageRiseLeavesValueUnchanged(t *testing.T) {
	t.Parallel()
	const c, newValue = int64(400), int64(250)
	for _, tc := range []struct{ wages, wantS int64 }{{100, 150}, {150, 100}} {
		s, err := DivideNewValue(newValue, tc.wages)
		if err != nil {
			t.Fatal(err)
		}
		if s != tc.wantS || ComputeTotalSocialProduct(c, ComputeNewValueCreated(tc.wages, s)) != 650 {
			t.Errorf("wages %d: s = %d, want %d with product 650", tc.wages, s, tc.wantS)
		}
	}
	if _, err := DivideNewValue(newValue, 251); !errors.Is(err, ErrWagesExceedNewValue) {
		t.Errorf("err = %v, want ErrWagesExceedNewValue", err)
	}
}
