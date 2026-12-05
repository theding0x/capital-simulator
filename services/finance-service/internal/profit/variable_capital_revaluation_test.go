package profit

import (
	"errors"
	"testing"
)

// Vol. III Ch. 6 §II, the depreciation of labour-power: "£500 per week were
// required at first to employ 500 labourers, and … now only £400 are needed …
// If the quantity of value produced in either case = £1,000, the amount of
// weekly surplus-value in the first case = £500 and the rate of surplus-value
// 500/500 = 100%. But after the wage reduction the quantity of surplus-value
// £1,000 - £400 = £600, and its rate 600/400 = 150% … [it] releases £100 of
// the variable capital" (#526, R-4f97ab). With Marx's c = 2,000 from the
// reverse case, p' goes from 500/2,500 = 20% to 600/2,400 = 25%.
func TestVariableCapitalRevaluation_DepreciationReleases(t *testing.T) {
	t.Parallel()
	r := VariableCapitalRevaluation{
		Labourers: 500, ConstantCapital: 2000, ValueProduct: 1000,
		OriginalVariableCapital: 500, NewVariableCapital: 400,
	}
	got, err := r.Compute()
	if err != nil {
		t.Fatal(err)
	}
	want := VariableCapitalRevaluationResult{
		Kind:                        RevaluationDepreciation,
		Released:                    100,
		OldSurplusValue:             500,
		NewSurplusValue:             600,
		OldRateOfSurplusValueBP:     10000,
		NewRateOfSurplusValueBP:     15000,
		OldProfitRateBP:             2000,
		NewProfitRateBP:             2500,
		LabourersAtOldOutlay:        625,
		SurplusValueAtOldOutlay:     750,
		ConstantCapitalForLabourers: 2500,
	}
	if got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// §II, the appreciation of labour-power: "400v + 600s = 1,000, making the rate
// of surplus-value = 150% … Should 500 labourers cost £500 per week … we have
// 500v + 500s = 1,000. The rate of surplus-value would fall from 150 to 100% …
// if c = 2,000 … the rate of profit = 600/2,400 = 25% … 500/2,500 = 20%." For
// capital already invested: "Only 400 labourers could be employed with a £400
// variable capital … an aggregate surplus-value of only £400 … 400 labourers
// can put into motion only a constant capital of £1,600 … £100 must be added
// to the variable capital" — a tie-up of £100.
func TestVariableCapitalRevaluation_AppreciationTiesUp(t *testing.T) {
	t.Parallel()
	r := VariableCapitalRevaluation{
		Labourers: 500, ConstantCapital: 2000, ValueProduct: 1000,
		OriginalVariableCapital: 400, NewVariableCapital: 500,
	}
	got, err := r.Compute()
	if err != nil {
		t.Fatal(err)
	}
	want := VariableCapitalRevaluationResult{
		Kind:                        RevaluationAppreciation,
		Released:                    -100,
		OldSurplusValue:             600,
		NewSurplusValue:             500,
		OldRateOfSurplusValueBP:     15000,
		NewRateOfSurplusValueBP:     10000,
		OldProfitRateBP:             2500,
		NewProfitRateBP:             2000,
		LabourersAtOldOutlay:        400,
		SurplusValueAtOldOutlay:     400,
		ConstantCapitalForLabourers: 1600,
	}
	if got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// Release and tie-up are one magnitude with opposite sign, as for the stock
// of raw material.
func TestVariableCapitalRevaluation_ReleaseIsMinusTieUp(t *testing.T) {
	t.Parallel()
	down, _ := VariableCapitalRevaluation{Labourers: 500, ConstantCapital: 2000, ValueProduct: 1000, OriginalVariableCapital: 500, NewVariableCapital: 400}.Compute()
	up, _ := VariableCapitalRevaluation{Labourers: 500, ConstantCapital: 2000, ValueProduct: 1000, OriginalVariableCapital: 400, NewVariableCapital: 500}.Compute()
	if down.Released+up.Released != 0 {
		t.Errorf("release %d + tie-up %d != 0", down.Released, up.Released)
	}
	same, _ := VariableCapitalRevaluation{Labourers: 500, ConstantCapital: 2000, ValueProduct: 1000, OriginalVariableCapital: 500, NewVariableCapital: 500}.Compute()
	if same.Kind != RevaluationNone || same.Released != 0 || same.LabourersAtOldOutlay != 500 {
		t.Errorf("unchanged wage: %+v", same)
	}
}

func TestVariableCapitalRevaluation_ExtremesDoNotOverflow(t *testing.T) {
	t.Parallel()
	r := VariableCapitalRevaluation{
		Labourers: MaxRevaluationLabourers, ConstantCapital: MaxRevaluationMagnitude, ValueProduct: MaxRevaluationMagnitude,
		OriginalVariableCapital: MaxRevaluationMagnitude, NewVariableCapital: 1,
	}
	got, err := r.Compute()
	if err != nil {
		t.Fatal(err)
	}
	if got.LabourersAtOldOutlay <= 0 || got.SurplusValueAtOldOutlay <= 0 || got.ConstantCapitalForLabourers <= 0 {
		t.Errorf("overflowed: %+v", got)
	}
}

func TestVariableCapitalRevaluation_Validate(t *testing.T) {
	t.Parallel()
	ok := VariableCapitalRevaluation{Labourers: 500, ConstantCapital: 2000, ValueProduct: 1000, OriginalVariableCapital: 500, NewVariableCapital: 400}
	for name, mutate := range map[string]func(*VariableCapitalRevaluation){
		"no labourers":           func(r *VariableCapitalRevaluation) { r.Labourers = 0 },
		"too many labourers":     func(r *VariableCapitalRevaluation) { r.Labourers = MaxRevaluationLabourers + 1 },
		"negative c":             func(r *VariableCapitalRevaluation) { r.ConstantCapital = -1 },
		"zero original v":        func(r *VariableCapitalRevaluation) { r.OriginalVariableCapital = 0 },
		"zero new v":             func(r *VariableCapitalRevaluation) { r.NewVariableCapital = 0 },
		"wage above the product": func(r *VariableCapitalRevaluation) { r.NewVariableCapital = 1001 },
		"magnitude too large":    func(r *VariableCapitalRevaluation) { r.ConstantCapital = MaxRevaluationMagnitude + 1 },
	} {
		r := ok
		mutate(&r)
		if _, err := r.Compute(); !errors.Is(err, ErrInvalidRevaluation) {
			t.Errorf("%s: err = %v, want ErrInvalidRevaluation", name, err)
		}
	}
}
