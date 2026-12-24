package agent_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// ComputeOutcome must refuse, not report, a partition in which the necessary
// labour outruns the day (#595): s >= 0 on every path.
func TestComputeOutcome_SurplusNeverNegative(t *testing.T) {
	t.Parallel()
	scenario := func(necessary, surplus int64, intensity, productivity float64) agent.LabourScenario {
		return agent.LabourScenario{
			WorkingDay: agent.WorkingDay{
				NecessaryLabourMinutes: agent.NecessaryLabourMinutes(necessary),
				SurplusLabourMinutes:   agent.SurplusLabourMinutes(surplus),
			},
			Intensity:    agent.LabourIntensity{Factor: intensity},
			Productivity: agent.LabourProductivity{Factor: productivity},
		}
	}
	tests := []struct {
		name        string
		in          agent.LabourScenario
		wantErr     error
		wantSurplus agent.LabourMinutes
	}{
		{"productiveness halved", scenario(600, 120, 1, 0.5), agent.ErrScenarioSurplusNegative, 0},
		{"intensity does not rescue it", scenario(600, 120, 2, 0.5), agent.ErrScenarioSurplusNegative, 0},
		{"rounding does not hide it", scenario(600, 120, 0.001, 0.5), agent.ErrScenarioSurplusNegative, 0},
		{"surplus exactly zero", scenario(360, 360, 1, 0.5), nil, 0},
		{"surplus positive", scenario(360, 360, 1, 0.75), nil, 240},
		{"quotient beyond integers", scenario(600, 120, 1, 1e-300), agent.ErrScenarioMagnitudeOutOfRange, 0},
		{"infinite intensity", scenario(600, 120, math.Inf(1), 1), agent.ErrScenarioMagnitudeOutOfRange, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := agent.ComputeOutcome(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if out.SurplusLabourMinutes != tc.wantSurplus {
				t.Errorf("surplus = %d, want %d", out.SurplusLabourMinutes, tc.wantSurplus)
			}
		})
	}
}
