package valorisation_test

import (
	"errors"
	"testing"

	val "github.com/theding0x/capital-simulator/services/simulation-engine/internal/valorisation"
)

// Vol. II Ch. 16: variable capital cannot turn over faster than the working
// period that binds it (#598, R-242dc2).
func TestNewWorkingPeriodAdvance(t *testing.T) {
	t.Parallel()
	adv := val.VariableCapitalAdvance{ID: "a", TurnoverPeriodMinutes: 50_400}
	got, err := val.NewWorkingPeriodAdvance(adv, "wp", 84, 600)
	if err != nil || got.AdvanceMultiplier != 84 || got.WorkingPeriodID != "wp" {
		t.Fatalf("got %+v, %v; want multiplier 84", got, err)
	}
	if _, err := val.NewWorkingPeriodAdvance(adv, "wp", 85, 600); !errors.Is(err, val.ErrTurnoverShorterThanWorkingPeriod) {
		t.Errorf("85 days of 600 min in a 50400-min turnover = %v, want ErrTurnoverShorterThanWorkingPeriod", err)
	}
}

// n falls by n × d / year for d minutes of interruption in the year. Capital A
// (n = 10) interrupted for 25 of the 50 weeks turns over 5 times.
func TestTurnoversAfterInterruption(t *testing.T) {
	t.Parallel()
	const year, week = 504_000, 10_080
	for _, tt := range []struct{ interrupted, want int64 }{
		{0, 100_000}, {25 * week, 50_000}, {5 * week, 90_000}, {year, 0}, {2 * year, 0},
	} {
		if got := val.TurnoversAfterInterruption(100_000, tt.interrupted, year); got != tt.want {
			t.Errorf("interrupted %d: n = %d bp, want %d", tt.interrupted, got, tt.want)
		}
	}
}
