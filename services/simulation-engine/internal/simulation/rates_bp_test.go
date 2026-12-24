package simulation_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// The rate crosses service boundaries in basis points, rounded half-up
// (#598, R-8fa63b): s = 2, v = 3 gives 6667, not int64(ratio*10000) = 6666.
func TestComputeRates_BasisPoints(t *testing.T) {
	t.Parallel()
	got := simulation.ComputeRates(simulation.RateScenario{
		NecessaryLabour: simulation.NecessaryLabour{Minutes: 3},
		SurplusLabour:   simulation.SurplusLabour{Minutes: 2},
	})
	if got.FormulaIBP != 6667 || got.FormulaIIBP != 4000 || got.FormulaIIIBP != 6667 {
		t.Errorf("basis points = %d, %d, %d; want 6667, 4000, 6667", got.FormulaIBP, got.FormulaIIBP, got.FormulaIIIBP)
	}
}
