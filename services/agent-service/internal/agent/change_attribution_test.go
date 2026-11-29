package agent_test

import (
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// Marx's shillings are mapped at a 12-hour day = 6 s, so 1 s = 120
// labour-minutes and the 720-minute day is his "six shillings". Scenarios are
// written {day, necessary at normal productivity, intensity, productivity}.
// Marx gives the shilling figures for each law (Ch. 17 §§1-4); the numbers in the
// sweeps and the classification table are ILLUSTRATIVE, chosen to move one
// magnitude at a time.

// attrFourThirds is Marx's change by a third (3s -> 4s, 6 h -> 8 h, 12 h -> 16 h)
// as the exact float64 the web client also sends for JavaScript's 4/3.
const attrFourThirds = 4.0 / 3.0

func attrScenario(day, necessary int64, intensity, productivity float64) agent.LabourScenario {
	return agent.LabourScenario{
		WorkingDay: agent.WorkingDay{
			NecessaryLabourMinutes: agent.NecessaryLabourMinutes(necessary),
			SurplusLabourMinutes:   agent.SurplusLabourMinutes(day - necessary),
		},
		Intensity:    agent.LabourIntensity{Factor: intensity},
		Productivity: agent.LabourProductivity{Factor: productivity},
	}
}

// attrMust attributes the change and checks the guarantees every successful
// result gives: Drivers and Chain are never nil, the deltas are after minus
// before, and each outcome's daily value is the value of labour-power plus
// surplus-value (a consistency check on ComputeOutcome, not on the chain).
func attrMust(t *testing.T, before, after agent.LabourScenario) agent.ChangeAttribution {
	t.Helper()
	got, err := agent.AttributeChange(before, after)
	if err != nil {
		t.Fatalf("AttributeChange: %v", err)
	}
	if got.Drivers == nil || got.Chain == nil {
		t.Fatalf("Drivers and Chain must never be nil: %+v", got)
	}
	if got.DailyValueDelta != got.After.DailyValueMinutes-got.Before.DailyValueMinutes ||
		got.LabourPowerDelta != got.After.LabourPowerValueMinutes-got.Before.LabourPowerValueMinutes ||
		got.SurplusDelta != got.After.SurplusLabourMinutes-got.Before.SurplusLabourMinutes {
		t.Errorf("deltas %d/%d/%d are not after minus before", got.DailyValueDelta, got.LabourPowerDelta, got.SurplusDelta)
	}
	for _, o := range []agent.ScenarioOutcome{got.Before, got.After} {
		if o.DailyValueMinutes != o.LabourPowerValueMinutes+o.SurplusLabourMinutes {
			t.Errorf("daily value %d != value of labour-power %d + surplus %d", o.DailyValueMinutes, o.LabourPowerValueMinutes, o.SurplusLabourMinutes)
		}
	}
	return got
}

func attrAssertDrivers(t *testing.T, got agent.ChangeAttribution, want ...agent.ChangeDriver) {
	t.Helper()
	if got.Drivers == nil || !slices.Equal(got.Drivers, want) {
		t.Errorf("Drivers = %#v, want %#v (canonical order, non-nil)", got.Drivers, want)
	}
}

func attrAssertChain(t *testing.T, got agent.ChangeAttribution, want [][]agent.ChangeEffect) {
	t.Helper()
	if got.Chain == nil || !reflect.DeepEqual(got.Chain, want) {
		t.Errorf("Chain = %#v, want %#v (non-nil)", got.Chain, want)
	}
}

func attrAssertDeltas(t *testing.T, got agent.ChangeAttribution, daily, labourPower, surplus int64) {
	t.Helper()
	if int64(got.DailyValueDelta) != daily || int64(got.LabourPowerDelta) != labourPower || int64(got.SurplusDelta) != surplus {
		t.Errorf("deltas (daily, labour-power, surplus) = %d/%d/%d, want %d/%d/%d",
			got.DailyValueDelta, got.LabourPowerDelta, got.SurplusDelta, daily, labourPower, surplus)
	}
}

func attrAssertFlags(t *testing.T, got agent.ChangeAttribution, baselineChanged, wearAndTear bool) {
	t.Helper()
	if got.NecessaryLabourBaselineChanged != baselineChanged || got.WearAndTearNotModelled != wearAndTear {
		t.Errorf("flags (baseline changed, wear and tear not modelled) = %v/%v, want %v/%v",
			got.NecessaryLabourBaselineChanged, got.WearAndTearNotModelled, baselineChanged, wearAndTear)
	}
}

// attrAssertOutcome checks an outcome in ScenarioOutcome's field order: the day's
// value, necessary labour, surplus labour, the value of labour-power, the rate.
func attrAssertOutcome(t *testing.T, label string, got agent.ScenarioOutcome, daily, necessary, surplus, labourPower int64, rate float64) {
	t.Helper()
	if int64(got.DailyValueMinutes) != daily || int64(got.NecessaryLabourMinutes) != necessary ||
		int64(got.SurplusLabourMinutes) != surplus || int64(got.LabourPowerValueMinutes) != labourPower ||
		math.Abs(got.RateOfSurplusValue-rate) > 1e-9 {
		t.Errorf("%s = %+v, want %d/%d/%d/%d at rate %v", label, got, daily, necessary, surplus, labourPower, rate)
	}
}

func attrDelta(got agent.ChangeAttribution, effect agent.ChangeEffect) agent.LabourMinutes {
	switch effect {
	case agent.EffectValueCreated:
		return got.DailyValueDelta
	case agent.EffectLabourPowerValue:
		return got.LabourPowerDelta
	default:
		return got.SurplusDelta
	}
}

// attrAssertOmittedEffectsStill ties the claimed chain to the real outcomes: an
// effect the chain leaves out is one the driver does not reach, so its delta
// computed by ComputeOutcome must be zero.
func attrAssertOmittedEffectsStill(t *testing.T, got agent.ChangeAttribution) {
	t.Helper()
	if len(got.Chain) == 0 {
		t.Fatalf("a single driver must come with a chain: %+v", got)
	}
	named := map[agent.ChangeEffect]bool{}
	for _, stage := range got.Chain {
		for _, effect := range stage {
			named[effect] = true
		}
	}
	for _, effect := range []agent.ChangeEffect{agent.EffectValueCreated, agent.EffectLabourPowerValue, agent.EffectSurplusValue} {
		if !named[effect] && attrDelta(got, effect) != 0 {
			t.Errorf("chain %v leaves out %q but its delta is %d", got.Chain, effect, attrDelta(got, effect))
		}
	}
}

// Ch. 17 §1 (productiveness varies; day and intensity constant), the case Marx
// works from 4s to 3s: a 12-hour day, necessary labour 8 h (480) and surplus
// labour 4 h (240), productiveness up by a third. The day's value stays 6s
// (law 1), the value of labour-power falls to 3s and surplus-value rises to 3s
// (law 2), and the surplus-value changes because the value of labour-power did
// (law 3), so the chain runs labour-power value then surplus-value.
func TestAttributeChange_Ch17S1ProductivityRiseMovesLabourPowerThenSurplus(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 480, 1, 1), attrScenario(720, 480, 1, attrFourThirds))

	attrAssertDrivers(t, got, agent.DriverProductivity)
	attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}})
	attrAssertDeltas(t, got, 0, -120, 120)
	attrAssertFlags(t, got, false, false)
	attrAssertOutcome(t, "Before", got.Before, 720, 480, 240, 480, 0.5)
	attrAssertOutcome(t, "After", got.After, 720, 360, 360, 360, 1)
	attrAssertOmittedEffectsStill(t, got)

	if !agent.LawInverseRelation(got.Before, got.After) {
		t.Error("the value of labour-power and surplus-value must move in opposite directions (law 2)")
	}
	// The asymmetry Marx draws against Ricardo: labour-power falls by a quarter
	// while surplus-value rises by half.
	fall := float64(-got.LabourPowerDelta) / float64(got.Before.LabourPowerValueMinutes)
	rise := float64(got.SurplusDelta) / float64(got.Before.SurplusLabourMinutes)
	if math.Abs(fall-0.25) > 1e-9 || math.Abs(rise-0.50) > 1e-9 {
		t.Errorf("labour-power value falls %.4f (want 0.25), surplus-value rises %.4f (want 0.50)", fall, rise)
	}
}

// Ch. 17 §2 (intensity varies; day and productiveness constant): a 12-hour day
// that creates 6s at normal intensity creates 8s at 4/3, and the 3s and 3s it
// divides into rise together to 4s and 4s. The value created is what moves
// first; the two parts then rise together, in no order between them.
func TestAttributeChange_Ch17S2IntensityRiseMovesValueCreatedThenBothParts(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(720, 360, attrFourThirds, 1))

	attrAssertDrivers(t, got, agent.DriverIntensity)
	attrAssertChain(t, got, [][]agent.ChangeEffect{
		{agent.EffectValueCreated},
		{agent.EffectLabourPowerValue, agent.EffectSurplusValue},
	})
	attrAssertDeltas(t, got, 240, 120, 120)
	attrAssertFlags(t, got, false, false)
	attrAssertOutcome(t, "Before", got.Before, 720, 360, 360, 360, 1)
	attrAssertOutcome(t, "After", got.After, 960, 360, 480, 480, 1)
	attrAssertOmittedEffectsStill(t, got)

	if got.LabourPowerDelta <= 0 || got.SurplusDelta <= 0 {
		t.Errorf("both parts must rise together, got labour-power %+d and surplus %+d", got.LabourPowerDelta, got.SurplusDelta)
	}
}

// Ch. 17 §3 (day varies; productiveness and intensity constant): with necessary
// labour fixed at 6 h, lengthening the day by 2 h adds 2 h of value and all of it
// is surplus-value, so surplus-value rises absolutely (3s -> 4s) and relatively
// (rate 1 -> 4/3). The value of labour-power does not move. Marx's §3 law 3 says
// it could move only as the effect of the longer day wearing the labourer out;
// that reaction is not modelled, hence the flag.
func TestAttributeChange_Ch17S3LongerDayMovesValueCreatedThenSurplus(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(840, 360, 1, 1))

	attrAssertDrivers(t, got, agent.DriverWorkingDay)
	attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectValueCreated}, {agent.EffectSurplusValue}})
	attrAssertDeltas(t, got, 120, 0, 120)
	attrAssertFlags(t, got, false, true)
	attrAssertOutcome(t, "Before", got.Before, 720, 360, 360, 360, 1)
	attrAssertOutcome(t, "After", got.After, 840, 360, 480, 360, 4.0/3.0)
	attrAssertOmittedEffectsStill(t, got)
}

// The §3 mirror (derived, not a Marx figure): shortening the day from 12 h to
// 10 h with necessary labour fixed at 6 h takes 2 h of value, all of it
// surplus-value, and lowers the rate.
func TestAttributeChange_Ch17S3ShorterDayLowersSurplusAndRate(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(600, 360, 1, 1))

	attrAssertDrivers(t, got, agent.DriverWorkingDay)
	attrAssertDeltas(t, got, -120, 0, -120)
	attrAssertFlags(t, got, false, true)
	if got.After.RateOfSurplusValue >= got.Before.RateOfSurplusValue {
		t.Errorf("the rate must fall: %v -> %v", got.Before.RateOfSurplusValue, got.After.RateOfSurplusValue)
	}
	attrAssertOmittedEffectsStill(t, got)
}

// Ch. 17 §4A, first case: productiveness falls so that the value of labour-power
// rises from 3s to 4s (necessary labour 6 h -> 8 h) while the day stays 12 h.
// The scenario carries that as a change of the baseline necessary labour, with
// the day's total unchanged; it is read as a productivity change (§1 law 3: the
// value of labour-power changes only through productiveness), so the chain is
// the productivity chain, not a working-day change.
func TestAttributeChange_Ch17S4AFallingProductivityRaisesLabourPowerAtTheCostOfSurplus(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(720, 480, 1, 1))

	attrAssertDrivers(t, got, agent.DriverProductivity)
	attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}})
	attrAssertDeltas(t, got, 0, 120, -120)
	attrAssertFlags(t, got, true, false)
	attrAssertOmittedEffectsStill(t, got)
}

// Ch. 17 §4A, the day lengthened by 2 h while the value of labour-power rises
// from 3s to 4s: the day's value rises by 2 h, all of it eaten by the dearer
// labour-power, so surplus-value is unchanged at 3s while the rate falls from 1
// to 3/4. Two magnitudes moved, so there is no single order of dependence.
func TestAttributeChange_Ch17S4AAnHourLongerDayLeavesSurplusUnchangedAndRateFalling(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(840, 480, 1, 1))

	attrAssertDrivers(t, got, agent.DriverProductivity, agent.DriverWorkingDay)
	attrAssertChain(t, got, [][]agent.ChangeEffect{})
	attrAssertDeltas(t, got, 120, 120, 0)
	attrAssertFlags(t, got, true, true)
	if got.Before.RateOfSurplusValue != 1.0 || math.Abs(got.After.RateOfSurplusValue-0.75) > 1e-9 {
		t.Errorf("rate = %v -> %v, want 1 -> 0.75", got.Before.RateOfSurplusValue, got.After.RateOfSurplusValue)
	}
}

// Ch. 17 §4A, the day lengthened by 4 h (12 h -> 16 h) against the same rise in
// the value of labour-power: surplus-value rises absolutely (3s -> 4s) but the
// rate s/v is unchanged at 1, the rise being absolute only.
func TestAttributeChange_Ch17S4AFourHoursLongerDayRaisesSurplusButNotTheRate(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(960, 480, 1, 1))

	attrAssertDrivers(t, got, agent.DriverProductivity, agent.DriverWorkingDay)
	attrAssertChain(t, got, [][]agent.ChangeEffect{})
	attrAssertDeltas(t, got, 240, 120, 120)
	attrAssertFlags(t, got, true, true)
	if got.Before.RateOfSurplusValue != got.After.RateOfSurplusValue {
		t.Errorf("rate must be unchanged: %v -> %v", got.Before.RateOfSurplusValue, got.After.RateOfSurplusValue)
	}
}

func TestAttributeChange_IdenticalScenariosHaveNoDriversAndNoDeltas(t *testing.T) {
	t.Parallel()
	s := attrScenario(720, 360, 1, 1)
	got := attrMust(t, s, s)

	attrAssertDrivers(t, got)
	attrAssertChain(t, got, [][]agent.ChangeEffect{})
	attrAssertDeltas(t, got, 0, 0, 0)
	attrAssertFlags(t, got, false, false)
	if got.Before != got.After {
		t.Errorf("Before %+v and After %+v must be equal", got.Before, got.After)
	}
}

// A stored working day carries an identity and a timestamp; neither is one of
// Marx's magnitudes, so two otherwise equal days are not a change.
func TestAttributeChange_IgnoresWorkingDayIdentityAndTimestamp(t *testing.T) {
	t.Parallel()
	before := attrScenario(720, 360, 1, 1)
	after := attrScenario(720, 360, 1, 1)
	before.WorkingDay.ID = agent.WorkingDayID("5eed0000000000000017aa01")
	before.WorkingDay.CreatedAt = time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	after.WorkingDay.ID = agent.WorkingDayID("5eed0000000000000017aa02")
	after.WorkingDay.CreatedAt = time.Date(1847, 6, 8, 0, 0, 0, 0, time.UTC)

	got := attrMust(t, before, after)
	attrAssertDrivers(t, got)
	attrAssertDeltas(t, got, 0, 0, 0)
}

// The reserve-army overlay is neither a driver nor part of the comparison: it
// changes the wage actually paid, not the value of labour-power, the day's value
// or surplus-value, and the outcomes returned describe the three magnitudes only.
func TestAttributeChange_IgnoresReserveArmyPressure(t *testing.T) {
	t.Parallel()
	before := attrScenario(720, 360, 1, 1)
	after := attrScenario(720, 360, 1, 1)
	after.Pressure = &agent.ReserveArmyPressure{Magnitude: 250_000, WorkforceTotal: 1_000_000}

	got := attrMust(t, before, after)
	attrAssertDrivers(t, got)
	attrAssertDeltas(t, got, 0, 0, 0)
	if got.Before != got.After {
		t.Errorf("Before %+v and After %+v must be equal", got.Before, got.After)
	}
	if got.After.ReserveArmyPressureBP != 0 || got.After.CompressedWageMinutes != 0 {
		t.Errorf("After must not carry the overlay, got %+v", got.After)
	}
}

type attrClassification struct {
	name          string
	before, after agent.LabourScenario
	drivers       []agent.ChangeDriver
	baselineMoved bool
}

const (
	attrP = agent.DriverProductivity
	attrI = agent.DriverIntensity
	attrD = agent.DriverWorkingDay
)

func attrClassifications() []attrClassification {
	return []attrClassification{
		{"no change", attrScenario(720, 360, 1, 1), attrScenario(720, 360, 1, 1), []agent.ChangeDriver{}, false},
		{"productivity rises (§1)", attrScenario(720, 480, 1, 1), attrScenario(720, 480, 1, attrFourThirds), []agent.ChangeDriver{attrP}, false},
		{"productivity falls", attrScenario(720, 360, 1, 1), attrScenario(720, 360, 1, 0.75), []agent.ChangeDriver{attrP}, false},
		{"intensity rises (§2)", attrScenario(720, 360, 1, 1), attrScenario(720, 360, attrFourThirds, 1), []agent.ChangeDriver{attrI}, false},
		{"day lengthened by surplus (§3)", attrScenario(720, 360, 1, 1), attrScenario(840, 360, 1, 1), []agent.ChangeDriver{attrD}, false},
		{"day shortened by surplus (§3)", attrScenario(720, 360, 1, 1), attrScenario(600, 360, 1, 1), []agent.ChangeDriver{attrD}, false},
		{"necessary moves, total equal (§4A)", attrScenario(720, 360, 1, 1), attrScenario(720, 480, 1, 1), []agent.ChangeDriver{attrP}, true},
		{"necessary offset by productivity", attrScenario(720, 360, 1, 1), attrScenario(720, 480, 1, attrFourThirds), []agent.ChangeDriver{attrP}, true},
		{"productivity and intensity", attrScenario(720, 480, 1, 1), attrScenario(720, 480, 1.2, attrFourThirds), []agent.ChangeDriver{attrP, attrI}, false},
		{"productivity and day", attrScenario(720, 360, 1, 1), attrScenario(840, 360, 1, 1.25), []agent.ChangeDriver{attrP, attrD}, false},
		{"intensity and day", attrScenario(720, 360, 1, 1), attrScenario(840, 360, 1.2, 1), []agent.ChangeDriver{attrI, attrD}, false},
		{"all three", attrScenario(720, 360, 1, 1), attrScenario(840, 360, 1.2, 1.25), []agent.ChangeDriver{attrP, attrI, attrD}, false},
		{"necessary and intensity", attrScenario(720, 360, 1, 1), attrScenario(720, 480, 1.2, 1), []agent.ChangeDriver{attrP, attrI}, true},
		{"necessary and day, +2 h (§4A)", attrScenario(720, 360, 1, 1), attrScenario(840, 480, 1, 1), []agent.ChangeDriver{attrP, attrD}, true},
		{"necessary and day, +4 h (§4A)", attrScenario(720, 360, 1, 1), attrScenario(960, 480, 1, 1), []agent.ChangeDriver{attrP, attrD}, true},
	}
}

// Every combination of the three magnitudes is classified, in the canonical
// order productivity, intensity, working day; only a single driver has a chain.
func TestAttributeChange_ClassifiesEachCombinationOfDrivers(t *testing.T) {
	t.Parallel()
	for _, tc := range attrClassifications() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := attrMust(t, tc.before, tc.after)
			attrAssertDrivers(t, got, tc.drivers...)
			attrAssertFlags(t, got, tc.baselineMoved, slices.Contains(tc.drivers, attrD))
			if len(tc.drivers) == 1 {
				attrAssertOmittedEffectsStill(t, got)
				return
			}
			attrAssertChain(t, got, [][]agent.ChangeEffect{})
		})
	}
}

// Drivers are the inputs that differ, not the outcomes that moved: necessary
// labour 6 h -> 8 h (the value of labour-power up a third) met by productivity up
// by a third leaves every outcome where it was, yet both inputs changed, and the
// baseline flag says which way productivity was read.
func TestAttributeChange_DriversAreInputsNotNonZeroOutcomes(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(720, 480, 1, attrFourThirds))

	attrAssertDrivers(t, got, agent.DriverProductivity)
	attrAssertChain(t, got, [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}})
	attrAssertDeltas(t, got, 0, 0, 0)
	attrAssertFlags(t, got, true, false)
	if got.Before != got.After {
		t.Errorf("the outcomes must be identical: %+v vs %+v", got.Before, got.After)
	}
}

// Swapping before and after negates every delta and keeps the drivers, the chain
// and both flags: the claim is about which inputs differ, not their direction.
func TestAttributeChange_SwappingTheScenariosNegatesTheDeltas(t *testing.T) {
	t.Parallel()
	for _, tc := range attrClassifications() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			forward := attrMust(t, tc.before, tc.after)
			back := attrMust(t, tc.after, tc.before)

			attrAssertDeltas(t, back, int64(-forward.DailyValueDelta), int64(-forward.LabourPowerDelta), int64(-forward.SurplusDelta))
			attrAssertDrivers(t, back, forward.Drivers...)
			attrAssertChain(t, back, forward.Chain)
			attrAssertFlags(t, back, forward.NecessaryLabourBaselineChanged, forward.WearAndTearNotModelled)
			if back.Before != forward.After || back.After != forward.Before {
				t.Errorf("the outcomes must swap: forward %+v/%+v, back %+v/%+v", forward.Before, forward.After, back.Before, back.After)
			}
		})
	}
}

// The chain is built fresh for every call: a caller that edits one result must
// not change what the next one reports.
func TestAttributeChange_ResultsDoNotShareChainStorage(t *testing.T) {
	t.Parallel()
	first := attrMust(t, attrScenario(720, 480, 1, 1), attrScenario(720, 480, 1, attrFourThirds))
	first.Chain[0][0] = agent.EffectValueCreated
	first.Drivers[0] = agent.DriverIntensity

	second := attrMust(t, attrScenario(720, 480, 1, 1), attrScenario(720, 480, 1, attrFourThirds))
	attrAssertDrivers(t, second, agent.DriverProductivity)
	attrAssertChain(t, second, [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}})
}
