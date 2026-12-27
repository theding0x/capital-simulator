package profit

import "testing"

// R-70eb16, R-a6b0c3: Ch. 1's £1,200 instrument, £20 worn, £380 materials,
// £100 wages: £1,680 advanced, £1,180 remaining, £1,780 after production.
func TestCapitalAdvanced_Ch1Figures(t *testing.T) {
	t.Parallel()
	o := CapitalOutlay{Constant: 400, Variable: 100, FixedWearAndTear: 20, FixedAdvanced: 1200}
	cp := ComputeCostPrice(o)
	if cp.CapitalAdvanced != 1680 || cp.FixedRemaining != 1180 {
		t.Fatalf("advanced %d remaining %d, want 1680/1180", cp.CapitalAdvanced, cp.FixedRemaining)
	}
	after := ComputeCommodityValue(cp.K, 100).Total + cp.FixedRemaining
	if after != 1780 || after-cp.CapitalAdvanced != 100 {
		t.Errorf("after production %d, want 1780", after)
	}
	r := ComputeAdvancedRateOfProfit(100, o)
	if r.TotalCapital != 1680 || r.BasisPoints != 595 {
		t.Errorf("rate %d on %d, want 595 on 1680", r.BasisPoints, r.TotalCapital)
	}
}

func TestCapitalAdvanced_Unstated(t *testing.T) {
	t.Parallel()
	o := CapitalOutlay{Constant: 400, Variable: 100, FixedWearAndTear: 20}
	if o.CapitalAdvanced() != 0 || ComputeAdvancedRateOfProfit(100, o).BasisPoints != 0 {
		t.Error("wear with no fixed capital stated must leave the advance unstated")
	}
}

// R-8b613c: v/C constant (100c+20v) with s′ halved: rounded rates 1667 and 833
// are not in proportion, the rates themselves are.
func TestProportionalChange_ReadFromComposition(t *testing.T) {
	t.Parallel()
	a := ComputeVariationAnalysis(
		ProfitRateFormula{C: 100, V: 20, SRate: 10000},
		ProfitRateFormula{C: 100, V: 20, SRate: 5000},
	)
	if !a.ProportionalChange || a.Case != CaseSVariableVCConstant {
		t.Errorf("proportional %v case %q", a.ProportionalChange, a.Case)
	}
	// 1/3 and 1000/3001 round to the same basis points but differ.
	b := ComputeVariationAnalysis(
		ProfitRateFormula{C: 2, V: 1, SRate: 10000},
		ProfitRateFormula{C: 2001, V: 1000, SRate: 5000},
	)
	if b.ProportionalChange || b.Case != CaseBothVariable {
		t.Errorf("proportional %v case %q, want false/both", b.ProportionalChange, b.Case)
	}
}
