package avgprofit

import (
	"errors"
	"testing"
)

// Ch. 8: "let the £100 of variable capital set in motion £200 of constant
// capital in A, and £400 in B". The technique is the same (200 units of means
// of production, 100 labourers at £1); B's means of production are dearer.
func TestComputeProductionSphereFromTechnique(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		unitValue int64
		wantC     TotalCapital
		wantRate  SphereProfitRate
	}{
		{"A", 1, 300, 3333},
		{"B", 2, 500, 2000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tech := PricedTechnique{MeansOfProduction: 200, Workers: 100, UnitValue: tc.unitValue, Wage: 1}
			got, err := ComputeProductionSphereFromTechnique(tc.name, tech, 10000)
			if err != nil {
				t.Fatal(err)
			}
			if got.C != tc.wantC || got.V != 100 || got.SurplusValue != 100 || got.IndividualProfitRate != tc.wantRate {
				t.Fatalf("got C=%d v=%d s=%d p'=%d", got.C, got.V, got.SurplusValue, got.IndividualProfitRate)
			}
			if got.Technique == nil || got.Technique.MpPerWorker != 2 {
				t.Fatalf("technique = %+v", got.Technique)
			}
		})
	}
}

func TestComputeProductionSphereFromTechniqueRejects(t *testing.T) {
	t.Parallel()
	if _, err := ComputeProductionSphereFromTechnique("x", PricedTechnique{MeansOfProduction: -1, Workers: 1, UnitValue: 1, Wage: 1}, 10000); !errors.Is(err, ErrNegativeMagnitude) {
		t.Fatalf("negative: %v", err)
	}
	if _, err := ComputeProductionSphereFromTechnique("x", PricedTechnique{MeansOfProduction: 1, Workers: 0, UnitValue: 1, Wage: 1}, 10000); !errors.Is(err, ErrNoWorkers) {
		t.Fatalf("no workers: %v", err)
	}
	if _, err := ComputeProductionSphereFromTechnique("x", PricedTechnique{MeansOfProduction: 1 << 62, Workers: 1, UnitValue: 4, Wage: 1}, 10000); !errors.Is(err, ErrCompositionOverflow) {
		t.Fatalf("overflow: %v", err)
	}
}

// Engels's note to Ch. 8: 90c + 10v turned over twice a year and 80c + 20v
// once both yield 20% annually, at s' = 100%.
func TestAnnualProfitRateEngelsNote(t *testing.T) {
	t.Parallel()
	a, err := ComputeProductionSphere("A", 100, 10, 10000).WithTurnovers(20)
	if err != nil {
		t.Fatal(err)
	}
	b := ComputeProductionSphere("B", 100, 20, 10000)
	if a.IndividualProfitRate != 1000 || b.IndividualProfitRate != 2000 {
		t.Fatalf("single-turnover rates %d %d", a.IndividualProfitRate, b.IndividualProfitRate)
	}
	if a.AnnualProfitRate != 2000 || b.AnnualProfitRate != 2000 || b.TurnoversTenths != 10 {
		t.Fatalf("annual %d %d n=%d", a.AnnualProfitRate, b.AnnualProfitRate, b.TurnoversTenths)
	}
}

func TestWithTurnoversRejects(t *testing.T) {
	t.Parallel()
	s := ComputeProductionSphere("A", 100, 10, 10000)
	if _, err := s.WithTurnovers(0); !errors.Is(err, ErrInvalidTurnovers) {
		t.Fatalf("zero: %v", err)
	}
	if _, err := s.WithTurnovers(1 << 62); !errors.Is(err, ErrCompositionOverflow) {
		t.Fatalf("overflow: %v", err)
	}
}
