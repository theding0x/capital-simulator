package agent_test

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// attrExpectError asserts that AttributeChange refuses with want, that the
// message names the side ("before scenario: ..." or "after scenario: ..."), and
// that nothing but the zero ChangeAttribution comes back with the error.
func attrExpectError(t *testing.T, before, after agent.LabourScenario, want error, side string) {
	t.Helper()
	got, err := agent.AttributeChange(before, after)
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
	if !strings.HasPrefix(err.Error(), side+" scenario: ") {
		t.Errorf("message %q should start with %q", err.Error(), side+" scenario: ")
	}
	if !reflect.DeepEqual(got, agent.ChangeAttribution{}) {
		t.Errorf("an error must come with the zero ChangeAttribution, got %+v", got)
	}
}

// attrExpectErrorOnEitherSide places bad in the before position, then in the
// after position, against an ordinary day, and expects want naming that side.
func attrExpectErrorOnEitherSide(t *testing.T, bad agent.LabourScenario, want error) {
	t.Helper()
	ordinary := attrScenario(720, 360, 1, 1)
	attrExpectError(t, bad, ordinary, want, "before")
	attrExpectError(t, ordinary, bad, want, "after")
}

// Validate comes first and names the side, so a caller can tell which of the
// two scenarios to fix; the sentinel of each failure is still reachable.
func TestAttributeChange_RejectsAnInvalidScenarioNamingTheSide(t *testing.T) {
	t.Parallel()
	ordinary := attrScenario(720, 360, 1, 1)
	negativeSurplus := attrScenario(720, 360, 1, 1)
	negativeSurplus.WorkingDay.SurplusLabourMinutes = -1
	overlay := attrScenario(720, 360, 1, 1)
	overlay.Pressure = &agent.ReserveArmyPressure{Magnitude: 5, WorkforceTotal: 1}

	for _, tc := range []struct {
		name   string
		before agent.LabourScenario
		after  agent.LabourScenario
		want   error
		side   string
	}{
		{"before without necessary labour", attrScenario(720, 0, 1, 1), ordinary, agent.ErrNecessaryLabourRequired, "before"},
		{"after without necessary labour", ordinary, attrScenario(720, 0, 1, 1), agent.ErrNecessaryLabourRequired, "after"},
		{"before with zero intensity", attrScenario(720, 360, 0, 1), ordinary, agent.ErrIntensityFactorNonPositive, "before"},
		{"after with negative productivity", ordinary, attrScenario(720, 360, 1, -1), agent.ErrProductivityFactorNonPositive, "after"},
		{"before longer than 24 h", attrScenario(1500, 360, 1, 1), ordinary, agent.ErrWorkingDayExceedsPhysicalMax, "before"},
		{"after with negative surplus labour", ordinary, negativeSurplus, agent.ErrSurplusLabourNegative, "after"},
		// The overlay is never compared, but a malformed one is refused rather than dropped.
		{"before with an impossible reserve army", overlay, ordinary, agent.ErrReserveArmyExceedsWorkforce, "before"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			attrExpectError(t, tc.before, tc.after, tc.want, tc.side)
		})
	}
}

// Both invalid: the before scenario is reported, then the after one once it is fixed.
func TestAttributeChange_ReportsTheBeforeSideWhenBothAreInvalid(t *testing.T) {
	t.Parallel()
	attrExpectError(t, attrScenario(720, 360, 0, 1), attrScenario(1500, 360, 1, 1), agent.ErrIntensityFactorNonPositive, "before")
}

// Check order: both scenarios are validated before either is range-checked, so a
// too-large before side does not hide an invalid after side.
func TestAttributeChange_ValidatesBothScenariosBeforeCheckingRange(t *testing.T) {
	t.Parallel()
	attrExpectError(t, attrScenario(720, 360, 1e300, 1), attrScenario(720, 0, 1, 1), agent.ErrNecessaryLabourRequired, "after")
}

// Validate beats the range guard, on the same side and across sides.
func TestAttributeChange_ValidateBeatsTheRangeGuard(t *testing.T) {
	t.Parallel()
	t.Run("same side", func(t *testing.T) {
		t.Parallel()
		attrExpectError(t, attrScenario(720, 360, -1, 1e-300), attrScenario(720, 360, 1, 1), agent.ErrIntensityFactorNonPositive, "before")
	})
	t.Run("before invalid, after out of range", func(t *testing.T) {
		t.Parallel()
		attrExpectError(t, attrScenario(720, 360, -1, 1), attrScenario(720, 360, 1, 1e-300), agent.ErrIntensityFactorNonPositive, "before")
	})
}

// Check order: the range guard covers both sides before any surplus is
// computed, so an out-of-range after side is reported ahead of a before side
// whose surplus-value would be negative.
func TestAttributeChange_ChecksRangeOnBothSidesBeforeSurplus(t *testing.T) {
	t.Parallel()
	attrExpectError(t, attrScenario(720, 480, 1, 0.5), attrScenario(720, 360, 1e300, 1), agent.ErrScenarioMagnitudeOutOfRange, "after")
}

// A day whose minutes add up past int64 wraps to a negative total. WorkingDay's
// own check lets it through (the total is below 1,440), and LabourScenario's
// refusal says "necessary labour exceeds the day", which names the wrong cause
// but is a safe rejection before any arithmetic on it. The test pins that label.
func TestAttributeChange_RefusesWrappedWorkingDaySums(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name               string
		necessary, surplus int64
	}{
		{"necessary at the maximum, surplus 1", math.MaxInt64, 1},
		{"both at the maximum", math.MaxInt64, math.MaxInt64},
		{"necessary 1, surplus at the maximum", 1, math.MaxInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wrapped := attrScenario(720, 360, 1, 1)
			wrapped.WorkingDay.NecessaryLabourMinutes = agent.NecessaryLabourMinutes(tc.necessary)
			wrapped.WorkingDay.SurplusLabourMinutes = agent.SurplusLabourMinutes(tc.surplus)
			attrExpectErrorOnEitherSide(t, wrapped, agent.ErrScenarioNecessaryExceedsDay)
		})
	}
}

func TestAttributeChange_TheDayIsCappedAtTwentyFourHours(t *testing.T) {
	t.Parallel()
	if _, err := agent.AttributeChange(attrScenario(720, 360, 1, 1), attrScenario(1440, 360, 1, 1)); err != nil {
		t.Errorf("a 24-hour day is the physical maximum and must be accepted: %v", err)
	}
	attrExpectError(t, attrScenario(720, 360, 1, 1), attrScenario(1441, 360, 1, 1), agent.ErrWorkingDayExceedsPhysicalMax, "after")
}

// Validate bounds neither factor from above, and NaN and +Inf pass it. The
// guard refuses them, and a productivity so small that necessary labour
// overflows, so ComputeOutcome never converts such a float to int64.
func TestAttributeChange_RefusesMagnitudesTooLargeToCompare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                    string
		intensity, productivity float64
	}{
		{"intensity 1e300", 1e300, 1},
		{"intensity +Inf", math.Inf(1), 1},
		{"intensity NaN", math.NaN(), 1},
		{"productivity 1e-300", 1, 1e-300},
		{"productivity at the smallest positive float", 1, 5e-324},
		{"productivity NaN", 1, math.NaN()},
		// Necessary labour is truncated to int64 before intensity scales it, so the
		// guard must bound it on its own: here the scaled value looks harmless.
		{"necessary labour overflows but intensity shrinks it back", 1e-300, 1e-300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			attrExpectErrorOnEitherSide(t, attrScenario(720, 360, tc.intensity, tc.productivity), agent.ErrScenarioMagnitudeOutOfRange)
		})
	}
}

// Every magnitude must stay at or below 2^53, where float64 can represent every
// integer. That makes the results representable, not exact: ComputeOutcome's float
// arithmetic rounds, so at extreme magnitudes an outcome can differ from exact
// arithmetic by a minute (a property of ComputeOutcome, inherited here). These
// inputs happen to be exact: 720 minutes at intensity 1e13 is 7.2e15, inside the
// limit; at 2e13 the day's value (1.44e16) is outside it.
func TestAttributeChange_AcceptsIntensityUpToTheRepresentableIntegerLimit(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(720, 360, 1e13, 1))
	attrAssertDeltas(t, got, 7_200_000_000_000_000-720, 3_600_000_000_000_000-360, 3_600_000_000_000_000-360)

	attrExpectError(t, attrScenario(720, 360, 1, 1), attrScenario(720, 360, 2e13, 1), agent.ErrScenarioMagnitudeOutOfRange, "after")
}

// The limit itself is inside the range: a 1024-minute day at intensity 2^43
// creates exactly 2^53 minutes of value and is accepted, and the next float above
// that intensity (a day's value of 2^53 + 2) is refused.
func TestAttributeChange_TheLimitOf2To53IsInclusive(t *testing.T) {
	t.Parallel()
	const limit = int64(1) << 53
	intensity := math.Exp2(43)
	got := attrMust(t, attrScenario(1024, 512, 1, 1), attrScenario(1024, 512, intensity, 1))
	if int64(got.After.DailyValueMinutes) != limit {
		t.Errorf("the day's value = %d, want exactly 2^53 = %d", got.After.DailyValueMinutes, limit)
	}
	attrAssertDeltas(t, got, limit-1024, limit/2-512, limit/2-512)

	next := math.Nextafter(intensity, math.Inf(1))
	attrExpectError(t, attrScenario(1024, 512, 1, 1), attrScenario(1024, 512, next, 1), agent.ErrScenarioMagnitudeOutOfRange, "after")

	// The value of labour-power may reach 2^53 too: a day with no surplus labour
	// has value of labour-power equal to the day's value, and surplus-value of zero.
	whole := attrMust(t, attrScenario(1024, 1024, 1, 1), attrScenario(1024, 1024, intensity, 1))
	if int64(whole.After.LabourPowerValueMinutes) != limit || whole.After.SurplusLabourMinutes != 0 {
		t.Errorf("After = %+v, want value of labour-power 2^53 and no surplus-value", whole.After)
	}

	// Necessary labour of exactly 2^53 (productivity 360/2^53) is inside the range
	// as well, so the refusal here is the surplus-value one, not the range one.
	atLimit := attrScenario(720, 360, math.Exp2(-40), 360.0/float64(limit))
	attrExpectErrorOnEitherSide(t, atLimit, agent.ErrScenarioSurplusNegative)
}

// A value of labour-power beyond 2^53 is classified as out of range, not as
// negative surplus-value, even where it would also exceed the day's value: here
// the day's value is a modest 7.2e14 but 36,000 minutes of necessary labour at
// intensity 1e12 is 3.6e16.
func TestAttributeChange_AHugeValueOfLabourPowerIsOutOfRangeNotNegativeSurplus(t *testing.T) {
	t.Parallel()
	huge := attrScenario(720, 360, 1e12, 0.01)
	if out := agent.ComputeOutcome(huge); out.SurplusLabourMinutes >= 0 || out.LabourPowerValueMinutes <= 1<<53 {
		t.Fatalf("setup: surplus %d and value of labour-power %d, want a huge value of labour-power and negative surplus",
			out.SurplusLabourMinutes, out.LabourPowerValueMinutes)
	}
	attrExpectErrorOnEitherSide(t, huge, agent.ErrScenarioMagnitudeOutOfRange)
}

// The same clause also keeps a conversion defined: necessary labour of exactly
// 2^53 (productivity 360/2^53) and a day's value of 7.2e15 (intensity 1e13) are
// each inside the range, but their product, the value of labour-power, is about
// 9e28 and has no int64 value. ComputeOutcome would convert it anyway and the
// answer would depend on the platform, so it must be refused as out of range
// before it gets there.
func TestAttributeChange_AValueOfLabourPowerBeyondInt64IsRefusedBeforeItIsConverted(t *testing.T) {
	t.Parallel()
	beyondInt64 := attrScenario(720, 360, 1e13, 360.0/float64(int64(1)<<53))
	attrExpectErrorOnEitherSide(t, beyondInt64, agent.ErrScenarioMagnitudeOutOfRange)
}

// Value of labour-power above the value the day creates would make surplus-value
// negative. 8 h of necessary labour at half productivity is 16 h in a 12 h day.
func TestAttributeChange_RefusesAValueOfLabourPowerBeyondTheDaysValue(t *testing.T) {
	t.Parallel()
	attrExpectErrorOnEitherSide(t, attrScenario(720, 480, 1, 0.5), agent.ErrScenarioSurplusNegative)
}

// Surplus-value of exactly zero is the limit case Marx allows (the labourer works
// the whole day for himself); any deficit is refused, down to a single minute.
func TestAttributeChange_SurplusOfExactlyZeroIsAccepted(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(720, 360, 1, 0.5))
	attrAssertDrivers(t, got, agent.DriverProductivity)
	attrAssertDeltas(t, got, 0, 360, -360)
	if got.After.SurplusLabourMinutes != 0 || got.After.RateOfSurplusValue != 0 {
		t.Errorf("After = %+v, want no surplus-value and a rate of 0", got.After)
	}

	// 361 minutes of necessary labour at half productivity is 722 in a 720-minute
	// day: a deficit of 2.
	attrExpectErrorOnEitherSide(t, attrScenario(720, 361, 1, 0.5), agent.ErrScenarioSurplusNegative)
}

// A deficit of exactly one minute is refused, so the boundary sits at zero and
// not at -1. Productivity 361/721 makes the 361 minutes of necessary labour 721.
func TestAttributeChange_SurplusOfMinusOneIsRefused(t *testing.T) {
	t.Parallel()
	deficit := attrScenario(720, 361, 1, 361.0/721.0)
	if out := agent.ComputeOutcome(deficit); out.LabourPowerValueMinutes != 721 || out.SurplusLabourMinutes != -1 {
		t.Fatalf("setup: value of labour-power %d and surplus %d, want 721 and -1", out.LabourPowerValueMinutes, out.SurplusLabourMinutes)
	}
	attrExpectError(t, attrScenario(720, 360, 1, 1), deficit, agent.ErrScenarioSurplusNegative, "after")
	attrExpectError(t, deficit, attrScenario(720, 360, 1, 1), agent.ErrScenarioSurplusNegative, "before")
}

func TestAttributeChange_ReportsTheBeforeSideWhenBothSurplusesAreNegative(t *testing.T) {
	t.Parallel()
	attrExpectError(t, attrScenario(720, 480, 1, 0.5), attrScenario(720, 481, 1, 0.5), agent.ErrScenarioSurplusNegative, "before")
}

func TestChangeAttribution_JSONNamesTheDriversAndTheChain(t *testing.T) {
	t.Parallel()
	got := attrMust(t, attrScenario(720, 480, 1, 1), attrScenario(720, 480, 1, attrFourThirds))
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for _, want := range []string{
		`"drivers":["productivity"]`,
		`"chain":[["labour_power_value"],["surplus_value"]]`,
		`"daily_value_delta_minutes":0`,
		`"labour_power_delta_minutes":-120`,
		`"surplus_delta_minutes":120`,
		`"necessary_labour_baseline_changed":false`,
		`"wear_and_tear_not_modelled":false`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("JSON %s is missing %s", raw, want)
		}
	}
}

func TestChangeAttribution_JSONNamesEveryDriverAndEffect(t *testing.T) {
	t.Parallel()
	drivers, err := json.Marshal([]agent.ChangeDriver{agent.DriverProductivity, agent.DriverIntensity, agent.DriverWorkingDay})
	if err != nil || string(drivers) != `["productivity","intensity","working_day"]` {
		t.Errorf("drivers = %s (%v)", drivers, err)
	}
	effects, err := json.Marshal([]agent.ChangeEffect{agent.EffectValueCreated, agent.EffectLabourPowerValue, agent.EffectSurplusValue})
	if err != nil || string(effects) != `["value_created","labour_power_value","surplus_value"]` {
		t.Errorf("effects = %s (%v)", effects, err)
	}
}

// With nothing to attribute the lists are empty arrays, never null, so a client
// can read them without a nil check.
func TestChangeAttribution_JSONEmptyListsAreArraysNotNull(t *testing.T) {
	t.Parallel()
	s := attrScenario(720, 360, 1, 1)
	raw, err := json.Marshal(attrMust(t, s, s))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for _, want := range []string{`"drivers":[]`, `"chain":[]`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("JSON %s is missing %s", raw, want)
		}
	}
	if strings.Contains(string(raw), "null") {
		t.Errorf("JSON %s must not contain null", raw)
	}
}

func TestChangeAttribution_JSONKeysAreSnakeCaseAndComplete(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(attrMust(t, attrScenario(720, 360, 1, 1), attrScenario(840, 360, 1, 1)))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	attrAssertKeys(t, "result", top, []string{
		"drivers", "chain", "daily_value_delta_minutes", "labour_power_delta_minutes", "surplus_delta_minutes",
		"necessary_labour_baseline_changed", "wear_and_tear_not_modelled", "before", "after",
	})
	for _, side := range []string{"before", "after"} {
		var outcome map[string]json.RawMessage
		if err := json.Unmarshal(top[side], &outcome); err != nil {
			t.Fatalf("Unmarshal %s: %v", side, err)
		}
		attrAssertKeys(t, side, outcome, []string{
			"daily_value_minutes", "necessary_labour_minutes", "surplus_labour_minutes", "labour_power_value_minutes", "rate_of_surplus_value",
		})
	}
}

func attrAssertKeys(t *testing.T, label string, got map[string]json.RawMessage, want []string) {
	t.Helper()
	keys := make([]string, 0, len(got))
	for key := range got {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	slices.Sort(want)
	if !slices.Equal(keys, want) {
		t.Errorf("%s keys = %v, want %v", label, keys, want)
	}
}

func TestChangeAttribution_JSONRoundTrips(t *testing.T) {
	t.Parallel()
	for _, tc := range attrClassifications() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			want := attrMust(t, tc.before, tc.after)
			raw, err := json.Marshal(want)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			var got agent.ChangeAttribution
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("round trip = %+v, want %+v", got, want)
			}
		})
	}
}
