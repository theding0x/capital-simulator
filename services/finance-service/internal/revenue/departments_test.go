package revenue

import (
	"errors"
	"strings"
	"testing"
)

// Vol. III Ch. 49 restates the Vol. II Ch. XX simple-reproduction scheme:
//
//	I.  4,000c + 1,000v + 1,000s = 6,000
//	II. 2,000c +   500v +   500s = 3,000   } = 9,000
//
// "the sum of the values of wages, profit and rent in Class I must equal the
// value of the constant portion of capital of Class II."
func ch49DepartmentI() DepartmentComposition {
	return DepartmentComposition{Department: DepartmentMeansOfProduction, ConstantCapitalLM: 4000, VariableCapitalLM: 1000, SurplusValueLM: 1000}
}

func ch49DepartmentII() DepartmentComposition {
	return DepartmentComposition{Department: DepartmentMeansOfConsumption, ConstantCapitalLM: 2000, VariableCapitalLM: 500, SurplusValueLM: 500}
}

func TestDepartmentComposition_TotalAndRevenue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name               string
		d                  DepartmentComposition
		wantTotal, wantRev int64
	}{
		{"Class I", ch49DepartmentI(), 6000, 2000},
		{"Class II", ch49DepartmentII(), 3000, 1000},
		{"zero", DepartmentComposition{Department: DepartmentMeansOfProduction}, 0, 0},
	}
	for _, tc := range cases {
		if got := tc.d.TotalValueLM(); got != tc.wantTotal {
			t.Errorf("%s: TotalValueLM = %d, want %d", tc.name, got, tc.wantTotal)
		}
		if got := tc.d.RevenueLM(); got != tc.wantRev {
			t.Errorf("%s: RevenueLM = %d, want %d (v+s)", tc.name, got, tc.wantRev)
		}
	}
}

func TestDepartmentKind_IsValid(t *testing.T) {
	t.Parallel()
	for _, k := range []DepartmentKind{DepartmentMeansOfProduction, DepartmentMeansOfConsumption} {
		if !k.IsValid() {
			t.Errorf("DepartmentKind(%d).IsValid() = false, want true", k)
		}
	}
	for _, k := range []DepartmentKind{0, 3, -1} {
		if k.IsValid() {
			t.Errorf("DepartmentKind(%d).IsValid() = true, want false", k)
		}
	}
}

// The departmental split of the Ch. 49 aggregate (6000/1500/1500) is Marx's
// 4000/1000/1000 + 2000/500/500, and it is in simple-reproduction balance.
func TestSplitAnnualProduct_Ch49Scheme(t *testing.T) {
	t.Parallel()
	comp := ch49Composition()
	comp.ID = NewAnnualValueCompositionID()

	split, err := SplitAnnualProduct(comp, ch49DepartmentI(), ch49DepartmentII())
	if err != nil {
		t.Fatalf("SplitAnnualProduct: %v", err)
	}
	if split.CompositionID != string(comp.ID) {
		t.Errorf("CompositionID = %q, want %q", split.CompositionID, comp.ID)
	}
	if got := split.DepartmentI.TotalValueLM() + split.DepartmentII.TotalValueLM(); got != comp.TotalValueLabourMinutes {
		t.Errorf("I + II = %d, want aggregate W = %d", got, comp.TotalValueLabourMinutes)
	}
	if err := CheckSimpleReproductionExchange(split); err != nil {
		t.Fatalf("CheckSimpleReproductionExchange on Marx's scheme: %v", err)
	}

	// I(v+s) = IIc = 2000: the exchange between the departments.
	if got := split.DepartmentI.RevenueLM(); got != 2000 {
		t.Errorf("I(v+s) = %d, want 2000", got)
	}
	if got := split.DepartmentII.ConstantCapitalLM; got != 2000 {
		t.Errorf("IIc = %d, want 2000", got)
	}
	// Ic is replaced within I: 6000 - 2000 = 4000.
	if got := split.IntraDepartmentIReplacementLM(); got != 4000 {
		t.Errorf("intra-I replacement = %d, want 4000 (= 6000 - 2000 = Ic)", got)
	}
	// The whole product of II (3000) is the whole revenue of society (I(v+s) + II(v+s)).
	if got, want := split.DepartmentII.TotalValueLM(), split.DepartmentI.RevenueLM()+split.DepartmentII.RevenueLM(); got != want || got != comp.NewValueLabourMinutes {
		t.Errorf("II product = %d, want total revenue %d = new value %d", got, want, comp.NewValueLabourMinutes)
	}
}

func TestSplitAnnualProduct_RejectsMismatch(t *testing.T) {
	t.Parallel()
	comp := ch49Composition()

	// Departments swapped: I must be means of production, II means of consumption.
	if _, err := SplitAnnualProduct(comp, ch49DepartmentII(), ch49DepartmentI()); !errors.Is(err, ErrDepartmentalSplitInvalid) {
		t.Errorf("swapped departments: err = %v, want ErrDepartmentalSplitInvalid", err)
	}

	// Split does not sum to the aggregate c.
	badI := ch49DepartmentI()
	badI.ConstantCapitalLM = 4001
	if _, err := SplitAnnualProduct(comp, badI, ch49DepartmentII()); !errors.Is(err, ErrDepartmentalSplitInvalid) {
		t.Errorf("c mismatch: err = %v, want ErrDepartmentalSplitInvalid", err)
	}

	// Negative component.
	// Negative component whose sums still match the aggregate (Iv 2000 + IIv -500 = 1500),
	// so only the non-negativity check can reject it.
	posI, negII := ch49DepartmentI(), ch49DepartmentII()
	posI.VariableCapitalLM, negII.VariableCapitalLM = 2000, -500
	if _, err := SplitAnnualProduct(comp, posI, negII); !errors.Is(err, ErrDepartmentalSplitInvalid) {
		t.Errorf("negative v: err = %v, want ErrDepartmentalSplitInvalid", err)
	}

	// Aggregate that does not itself conserve value.
	broken := comp
	broken.TotalValueLabourMinutes = 9001
	if _, err := SplitAnnualProduct(broken, ch49DepartmentI(), ch49DepartmentII()); !errors.Is(err, ErrCompositionNotConserved) {
		t.Errorf("broken aggregate: err = %v, want ErrCompositionNotConserved", err)
	}
}

// Marx: "Otherwise either Class II will not be able to replace its constant
// capital, or Class I will not be able to convert its revenue from
// unconsumable into consumable form."
func TestCheckSimpleReproductionExchange_Imbalances(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		iV, iS   int64
		iic      int64
		wantKind ReproductionImbalanceKind
		wantGap  int64
	}{
		// I(v+s) = 1800 < IIc = 2000: II cannot replace 200 of its constant capital.
		{"I(v+s) < IIc", 900, 900, 2000, ImbalanceIIConstantUnreplaced, 200},
		// I(v+s) = 2200 > IIc = 2000: 200 of I's revenue stays in unconsumable form.
		{"I(v+s) > IIc", 1100, 1100, 2000, ImbalanceIRevenueUnconverted, 200},
		// Boundary: off by one either way.
		{"short by one", 1000, 999, 2000, ImbalanceIIConstantUnreplaced, 1},
		{"over by one", 1000, 1001, 2000, ImbalanceIRevenueUnconverted, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			split := DepartmentalSplit{
				DepartmentI:  DepartmentComposition{Department: DepartmentMeansOfProduction, ConstantCapitalLM: 4000, VariableCapitalLM: tc.iV, SurplusValueLM: tc.iS},
				DepartmentII: DepartmentComposition{Department: DepartmentMeansOfConsumption, ConstantCapitalLM: tc.iic, VariableCapitalLM: 500, SurplusValueLM: 500},
			}
			err := CheckSimpleReproductionExchange(split)
			var imb *ReproductionImbalanceError
			if !errors.As(err, &imb) {
				t.Fatalf("%s: err = %v, want *ReproductionImbalanceError", tc.name, err)
			}
			if imb.Kind != tc.wantKind {
				t.Errorf("%s: Kind = %q, want %q", tc.name, imb.Kind, tc.wantKind)
			}
			if imb.GapLM != tc.wantGap {
				t.Errorf("%s: GapLM = %d, want %d", tc.name, imb.GapLM, tc.wantGap)
			}
			if imb.DepartmentIRevenueLM != tc.iV+tc.iS || imb.DepartmentIIConstantLM != tc.iic {
				t.Errorf("%s: carried I(v+s)=%d IIc=%d, want %d/%d", tc.name, imb.DepartmentIRevenueLM, imb.DepartmentIIConstantLM, tc.iV+tc.iS, tc.iic)
			}
			if !strings.Contains(imb.Error(), "I(v+s)") {
				t.Errorf("%s: Error() = %q, want it to name I(v+s)", tc.name, imb.Error())
			}
			// Out of balance, what is left of I's product after supplying IIc is not Ic.
			if got, ic := split.IntraDepartmentIReplacementLM(), split.DepartmentI.ConstantCapitalLM; got == ic {
				t.Errorf("%s: intra-I replacement = %d equals Ic out of balance", tc.name, got)
			}
		})
	}
}

func TestCheckSimpleReproductionExchange_RejectsInvalidSplit(t *testing.T) {
	t.Parallel()
	swapped := DepartmentalSplit{DepartmentI: ch49DepartmentII(), DepartmentII: ch49DepartmentI()}
	if err := CheckSimpleReproductionExchange(swapped); !errors.Is(err, ErrDepartmentalSplitInvalid) {
		t.Errorf("swapped: err = %v, want ErrDepartmentalSplitInvalid", err)
	}
	neg := DepartmentalSplit{DepartmentI: ch49DepartmentI(), DepartmentII: ch49DepartmentII()}
	neg.DepartmentII.SurplusValueLM = -1
	if err := CheckSimpleReproductionExchange(neg); !errors.Is(err, ErrDepartmentalSplitInvalid) {
		t.Errorf("negative: err = %v, want ErrDepartmentalSplitInvalid", err)
	}
}

func TestCheckSimpleReproductionExchange_ZeroScheme(t *testing.T) {
	t.Parallel()
	split := DepartmentalSplit{
		DepartmentI:  DepartmentComposition{Department: DepartmentMeansOfProduction},
		DepartmentII: DepartmentComposition{Department: DepartmentMeansOfConsumption},
	}
	if err := CheckSimpleReproductionExchange(split); err != nil {
		t.Errorf("zero scheme: err = %v, want nil (0 = 0)", err)
	}
}
