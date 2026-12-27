package simulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// Ch. 26: "The capitalist system presupposes the complete separation of the
// labourers from all property in the means by which they can realize their
// labour." With nobody separated there is no variable capital to seed.
func TestSeedCapitalStock_RequiresSeparation(t *testing.T) {
	t.Parallel()
	stage := simulation.HistoricalStage{PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
		{Period: "1500-1800", Method: "colonial plunder", CapitalFormed: 90000},
	}}
	_, err := simulation.SeedCapitalStock(stage, simulation.ProducerSeparation{}, 0.8)
	if !errors.Is(err, simulation.ErrNoSeparation) {
		t.Fatalf("want ErrNoSeparation, got %v", err)
	}
}

// All magnitudes are illustrative.
func TestSeparationForStage(t *testing.T) {
	t.Parallel()
	stage := englandStage() // 55,000 expropriated
	event := func(displaced, proletarians int64) simulation.EnclosureEvent {
		return simulation.EnclosureEvent{
			Period: "illustrative", AcresEnclosed: 1, PopulationDisplaced: displaced,
			NewProletarians: proletarians, Beneficiary: "illustrative landlord",
		}
	}
	cases := []struct {
		name   string
		events []simulation.EnclosureEvent
		free   int64
	}{
		{"no events", nil, 55000},
		{"unrecorded figure leaves the default", []simulation.EnclosureEvent{event(15000, 0)}, 55000},
		{"recorded shortfall is subtracted", []simulation.EnclosureEvent{event(15000, 10000), event(5000, 0)}, 50000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sep, err := simulation.SeparationForStage(stage, tc.events, 100000)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sep.DisplacedWorkers != 55000 || sep.FreeProletarians != tc.free {
				t.Errorf("got %+v, want displaced 55000 / free %d", sep, tc.free)
			}
		})
	}
}
