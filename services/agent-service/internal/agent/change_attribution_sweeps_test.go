package agent_test

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// The sweeps read each claimed chain off real ComputeOutcome results, one driver
// at a time. The factors and minutes are ILLUSTRATIVE, chosen around Marx's 3/4
// and 4/3 so that surplus-value never goes negative; the helpers they share
// (attrScenario, attrMust and the assertions) live in change_attribution_test.go.

// attrForEachPair calls fn for every ordered pair of distinct values.
func attrForEachPair[T comparable](values []T, fn func(from, to T)) {
	for _, from := range values {
		for _, to := range values {
			if from != to {
				fn(from, to)
			}
		}
	}
}

// Productivity alone (ILLUSTRATIVE factors around Marx's 3/4 and 4/3): at any
// intensity the day's value does not move (§1 law 1), surplus-value takes
// exactly what the value of labour-power gives up (law 2), and the value of
// labour-power moves against productivity (law 2). These are read off
// ComputeOutcome, not off the chain.
func TestAttributeChange_ProductivitySweep(t *testing.T) {
	t.Parallel()
	// LawConstantDailyValue is stated at normal intensity and answers false at 1.2;
	// comparing real outcomes still finds the day's value unmoved there.
	if agent.LawConstantDailyValue(attrScenario(720, 480, 1, 1).WorkingDay, agent.LabourIntensity{Factor: 1.2}, attrFourThirds) {
		t.Fatal("setup: LawConstantDailyValue should be false at intensity 1.2")
	}
	factors := []float64{0.75, 1, 1.25, attrFourThirds, 1.5, 2}
	for _, intensity := range []float64{1.0, 1.2} {
		attrForEachPair(factors, func(from, to float64) {
			t.Run(fmt.Sprintf("intensity %v productivity %v to %v", intensity, from, to), func(t *testing.T) {
				got := attrMust(t, attrScenario(720, 480, intensity, from), attrScenario(720, 480, intensity, to))

				attrAssertDrivers(t, got, agent.DriverProductivity)
				attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}})
				attrAssertFlags(t, got, false, false)
				if got.DailyValueDelta != 0 {
					t.Errorf("the day's value moved by %d under a productivity change", got.DailyValueDelta)
				}
				if got.SurplusDelta != -got.LabourPowerDelta {
					t.Errorf("surplus %+d does not mirror labour-power %+d", got.SurplusDelta, got.LabourPowerDelta)
				}
				if want := -cmp.Compare(to, from); cmp.Compare(got.LabourPowerDelta, 0) != want {
					t.Errorf("labour-power delta %+d should have the opposite sign to the productivity change %v -> %v", got.LabourPowerDelta, from, to)
				}
				attrAssertOmittedEffectsStill(t, got)
			})
		})
	}
}

// The working day alone (ILLUSTRATIVE surplus labour, necessary labour fixed at
// 6 h, totals 9 h to 24 h): the value of labour-power does not move, every minute
// the day gains or loses is surplus-value, and both follow the length of the day
// (§3 laws 1 and 2).
func TestAttributeChange_WorkingDaySweep(t *testing.T) {
	t.Parallel()
	surpluses := []int64{180, 240, 300, 360, 420, 480, 600, 1080}
	for _, intensity := range []float64{1.0, 1.2} {
		attrForEachPair(surpluses, func(from, to int64) {
			t.Run(fmt.Sprintf("intensity %v surplus labour %d to %d", intensity, from, to), func(t *testing.T) {
				got := attrMust(t, attrScenario(360+from, 360, intensity, 1), attrScenario(360+to, 360, intensity, 1))

				attrAssertDrivers(t, got, agent.DriverWorkingDay)
				attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectValueCreated}, {agent.EffectSurplusValue}})
				attrAssertFlags(t, got, false, true)
				if got.LabourPowerDelta != 0 {
					t.Errorf("the value of labour-power moved by %d under a working-day change", got.LabourPowerDelta)
				}
				if got.SurplusDelta != got.DailyValueDelta {
					t.Errorf("surplus %+d should equal the change in the day's value %+d", got.SurplusDelta, got.DailyValueDelta)
				}
				if want := cmp.Compare(to, from); cmp.Compare(got.DailyValueDelta, 0) != want {
					t.Errorf("value created %+d should share the sign of the change in the day %d -> %d", got.DailyValueDelta, 360+from, 360+to)
				}
				attrAssertOmittedEffectsStill(t, got)
			})
		})
	}
}

// Intensity alone (ILLUSTRATIVE factors around Marx's 4/3, necessary 4 h and
// surplus 8 h so that the day stays 12 h): the value created and both parts it
// divides into all move the same way as the intensity (§2).
func TestAttributeChange_IntensitySweep(t *testing.T) {
	t.Parallel()
	attrForEachPair([]float64{0.5, 0.75, 1, 1.25, attrFourThirds, 1.5, 2}, func(from, to float64) {
		t.Run(fmt.Sprintf("intensity %v to %v", from, to), func(t *testing.T) {
			got := attrMust(t, attrScenario(720, 240, from, 1), attrScenario(720, 240, to, 1))

			attrAssertDrivers(t, got, agent.DriverIntensity)
			attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectValueCreated}, {agent.EffectLabourPowerValue, agent.EffectSurplusValue}})
			attrAssertFlags(t, got, false, false)
			want := cmp.Compare(to, from)
			for name, delta := range map[string]agent.LabourMinutes{
				"value created": got.DailyValueDelta, "value of labour-power": got.LabourPowerDelta, "surplus-value": got.SurplusDelta,
			} {
				if cmp.Compare(delta, 0) != want {
					t.Errorf("%s moved %+d, want the sign of the intensity change %v -> %v", name, delta, from, to)
				}
			}
		})
	})
}
