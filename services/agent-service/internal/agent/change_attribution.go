package agent

import (
	"errors"
	"fmt"
	"slices"
)

var (
	// ErrScenarioMagnitudeOutOfRange is returned when a scenario's factors are so
	// large (or so small, or not numbers) that its outcomes could not be held as
	// whole numbers of minutes by the float arithmetic that computes them: see
	// AttributeChange.
	ErrScenarioMagnitudeOutOfRange = errors.New("agent: labour scenario magnitudes are too large to compare")
	// ErrScenarioSurplusNegative is returned when a scenario's value of
	// labour-power would exceed the value its day creates. Surplus-value is then
	// negative, which Marx's chapter never contemplates; exactly zero is allowed.
	ErrScenarioSurplusNegative = errors.New("agent: value of labour-power exceeds the value the day creates, so surplus-value would be negative")
)

// ChangeDriver names one of the three magnitudes whose variation Capital Vol. I,
// Ch. 17 takes in turn: the productiveness of labour (§1), its intensity (§2) and
// the length of the working day (§3).
type ChangeDriver string

const (
	// DriverProductivity is the productiveness of labour, §1. A change in the
	// baseline necessary labour is reported under it too, because Marx traces any
	// change in the value of labour-power to productiveness (§1 law 3, §4A).
	DriverProductivity ChangeDriver = "productivity"
	// DriverIntensity is the intensity of labour, §2.
	DriverIntensity ChangeDriver = "intensity"
	// DriverWorkingDay is the length of the working day, §3: the total of
	// necessary and surplus labour.
	DriverWorkingDay ChangeDriver = "working_day"
)

// ChangeEffect names one of the three outcomes a driver can reach: the value the
// day creates, the value of labour-power, and surplus-value.
type ChangeEffect string

const (
	EffectValueCreated     ChangeEffect = "value_created"
	EffectLabourPowerValue ChangeEffect = "labour_power_value"
	EffectSurplusValue     ChangeEffect = "surplus_value"
)

// ChangeAttribution is the result of comparing two LabourScenarios.
//
// Drivers are the inputs that differ between the two scenarios, in the
// canonical order productivity, intensity, working day. They are inputs, not
// outcomes that moved: inputs that offset each other (see AttributeChange) are
// listed although every delta is zero. It is never nil.
//
// Chain states the order of dependence among the effects when exactly one driver
// moved: each stage is a set of effects that move together, and a later stage
// follows from an earlier one. It is empty (never nil) for no driver and for two
// or more, where there is no single order and Marx (§4) takes each factor in
// turn. It states dependence, not a non-zero delta: rounding to whole minutes can
// leave an effect it names unmoved.
//
// The three deltas are after minus before. NecessaryLabourBaselineChanged says
// the baseline necessary labour differs (read as productivity).
// WearAndTearNotModelled is set whenever the working day is a driver: Marx's
// reaction of a longer day on the value of labour-power is deferred. Before and
// After are the outcomes the deltas are taken from, without any reserve-army
// overlay.
type ChangeAttribution struct {
	Drivers                        []ChangeDriver   `json:"drivers"`
	Chain                          [][]ChangeEffect `json:"chain"`
	DailyValueDelta                LabourMinutes    `json:"daily_value_delta_minutes"`
	LabourPowerDelta               LabourMinutes    `json:"labour_power_delta_minutes"`
	SurplusDelta                   LabourMinutes    `json:"surplus_delta_minutes"`
	NecessaryLabourBaselineChanged bool             `json:"necessary_labour_baseline_changed"`
	WearAndTearNotModelled         bool             `json:"wear_and_tear_not_modelled"`
	Before                         ScenarioOutcome  `json:"before"`
	After                          ScenarioOutcome  `json:"after"`
}

// maxExactMagnitude is 2^53, the largest value up to which float64 can represent
// every integer.
const maxExactMagnitude float64 = 1 << 53

// AttributeChange says which of the three magnitudes of Ch. 17 differ between two
// scenarios and, when exactly one does, in what order the outcomes follow from
// it. It is stateless and pure.
//
// The order comes from Marx's laws, which differ by driver. In §1 (productiveness
// varies) law 3 makes the value of labour-power the first mover: a change in
// surplus-value is always the consequence, never the cause, of the opposite
// change in it, so the chain is the value of labour-power, then surplus-value (the
// day's value, by law 1, does not move). In §2 (intensity varies) the value the
// day creates moves first, and the value of labour-power and surplus-value then
// move together with no order between them. In §3 (the day varies) laws 1 and 2
// make the value created move first and, necessary labour being fixed, all of the
// change falls to surplus-value.
//
// §3 law 3 is not §1 law 3 over again, though it is easy to read as such (the
// issue that asked for this function words both as "surplus-value follows the
// value of labour-power"). For the day Marx says the reverse: the value of
// labour-power can change only as the effect of prolonged surplus-labour, through
// the extra wear and tear of the labourer, so that change would be an effect of
// the longer day, never its cause. The model does not carry that reaction: when only
// the day changes the value of labour-power does not move, and it is deferred.
// WearAndTearNotModelled marks every result in which the day is a driver, so a
// reader does not take the unmoved value of labour-power for Marx's claim that a
// longer day costs the worker nothing.
//
// The productivity driver reads Marx's statement that the value of labour-power
// changes only through productiveness (§1 law 3; §4A, where it rises from 3s to
// 4s because productiveness falls). WorkingDay.NecessaryLabourMinutes is the
// necessary labour at normal productivity, so a change in it is a change in the
// value of labour-power, reported as DriverProductivity whether it arrives through
// Productivity.Factor or through that field, and NecessaryLabourBaselineChanged
// tells the two apart. By the same token the working day is the total of
// necessary and surplus labour: moving minutes between them at an equal total
// moves the value of labour-power, not the day.
//
// Drivers are compared on the inputs, exactly and without tolerance, so they are
// not outcomes that moved: a change in baseline necessary labour met by an
// opposite change in Productivity.Factor leaves every outcome where it was and
// still reports DriverProductivity. The WorkingDay's ID and CreatedAt and the
// scenario's Pressure are not magnitudes of this chapter and are ignored: they
// never make a driver and the outcomes returned are computed without the overlay.
// A malformed Pressure is still refused, as part of validating the scenario.
//
// Checks run in this order, and the first failure is returned, wrapped with the
// side it concerns ("before scenario: ..." or "after scenario: ..."):
//  1. before.Validate.
//  2. after.Validate.
//  3. The magnitude guard on before, then on after: ErrScenarioMagnitudeOutOfRange.
//  4. ComputeOutcome for both.
//  5. A negative surplus-value on before, then on after: ErrScenarioSurplusNegative.
//     Exactly zero is allowed.
//
// The guard exists because Validate bounds neither factor from above and lets NaN
// and +Inf through, while ComputeOutcome converts floats to int64 without a check
// and truncates the necessary labour (N / productivity) before intensity scales it.
// withinComparableRange therefore bounds that necessary labour, the day's value
// and the value of labour-power each by 2^53, the range where every integer is
// representable in a float64. With every magnitude that small no float-to-int64
// conversion is undefined, and since each magnitude is non-negative and at most
// 2^53, each delta (a difference of two of them) is at most 2^53 in size, far
// inside int64. This does not make the outcomes equal to the real-number answer:
// ComputeOutcome's float arithmetic rounds, so near the limit an outcome can
// differ from exact arithmetic by a minute. That is a property of ComputeOutcome,
// which the comparison inherits. A day whose minutes sum past int64 wraps to a
// negative total, which LabourScenario's own check refuses (as
// ErrScenarioNecessaryExceedsDay), before any of this.
func AttributeChange(before, after LabourScenario) (ChangeAttribution, error) {
	b, a, err := comparableOutcomes(before, after)
	if err != nil {
		return ChangeAttribution{}, err
	}
	drivers := changeDrivers(before, after)
	return ChangeAttribution{
		Drivers:                        drivers,
		Chain:                          causalChain(drivers),
		DailyValueDelta:                a.DailyValueMinutes - b.DailyValueMinutes,
		LabourPowerDelta:               a.LabourPowerValueMinutes - b.LabourPowerValueMinutes,
		SurplusDelta:                   a.SurplusLabourMinutes - b.SurplusLabourMinutes,
		NecessaryLabourBaselineChanged: before.WorkingDay.NecessaryLabourMinutes != after.WorkingDay.NecessaryLabourMinutes,
		WearAndTearNotModelled:         slices.Contains(drivers, DriverWorkingDay),
		Before:                         b,
		After:                          a,
	}, nil
}

// scenarioSide pairs a scenario with the name AttributeChange reports it under.
type scenarioSide struct {
	name     string
	scenario LabourScenario
}

// comparableOutcomes runs checks 1 to 5 of AttributeChange and returns the
// outcomes of the two scenarios.
func comparableOutcomes(before, after LabourScenario) (ScenarioOutcome, ScenarioOutcome, error) {
	sides := [2]scenarioSide{{"before", before}, {"after", after}}
	for _, check := range []func(LabourScenario) error{LabourScenario.Validate, magnitudeInRange} {
		if err := firstSideError(sides, check); err != nil {
			return ScenarioOutcome{}, ScenarioOutcome{}, err
		}
	}
	b, a := outcomeWithoutPressure(before), outcomeWithoutPressure(after)
	if b.SurplusLabourMinutes < 0 {
		return ScenarioOutcome{}, ScenarioOutcome{}, sideError("before", ErrScenarioSurplusNegative)
	}
	if a.SurplusLabourMinutes < 0 {
		return ScenarioOutcome{}, ScenarioOutcome{}, sideError("after", ErrScenarioSurplusNegative)
	}
	return b, a, nil
}

// firstSideError applies check to the before side, then the after side, and
// returns the first failure wrapped with its side.
func firstSideError(sides [2]scenarioSide, check func(LabourScenario) error) error {
	for _, side := range sides {
		if err := check(side.scenario); err != nil {
			return sideError(side.name, err)
		}
	}
	return nil
}

func sideError(side string, err error) error {
	return fmt.Errorf("%s scenario: %w", side, err)
}

func magnitudeInRange(s LabourScenario) error {
	if !withinComparableRange(s) {
		return ErrScenarioMagnitudeOutOfRange
	}
	return nil
}

// withinComparableRange reports whether the necessary labour (N / productivity,
// before ComputeOutcome truncates it), the day's value and the value of
// labour-power of a validated scenario are each at most 2^53. The comparisons are
// written positively so that NaN fails them. The value-of-labour-power clause
// classifies a huge value of labour-power as out of range rather than as negative
// surplus-value. It also keeps the conversion of that value defined: necessary
// labour and the day's value can each be in range while their product is beyond
// int64, where ComputeOutcome's float-to-int64 conversion is platform-dependent
// and only by accident ends in a negative surplus.
func withinComparableRange(s LabourScenario) bool {
	necessary := float64(s.WorkingDay.NecessaryLabourMinutes) / s.Productivity.Factor
	daily := float64(s.WorkingDay.TotalMinutes()) * s.Intensity.Factor
	labourPower := necessary * s.Intensity.Factor
	return necessary <= maxExactMagnitude && daily <= maxExactMagnitude && labourPower <= maxExactMagnitude
}

// outcomeWithoutPressure evaluates s on a copy with the reserve-army overlay
// removed, so the outcomes describe the three magnitudes alone.
func outcomeWithoutPressure(s LabourScenario) ScenarioOutcome {
	s.Pressure = nil
	return ComputeOutcome(s)
}

// changeDrivers lists the inputs that differ, in the canonical order.
func changeDrivers(before, after LabourScenario) []ChangeDriver {
	drivers := []ChangeDriver{}
	if before.Productivity.Factor != after.Productivity.Factor ||
		before.WorkingDay.NecessaryLabourMinutes != after.WorkingDay.NecessaryLabourMinutes {
		drivers = append(drivers, DriverProductivity)
	}
	if before.Intensity.Factor != after.Intensity.Factor {
		drivers = append(drivers, DriverIntensity)
	}
	if before.WorkingDay.TotalMinutes() != after.WorkingDay.TotalMinutes() {
		drivers = append(drivers, DriverWorkingDay)
	}
	return drivers
}

// causalChain returns the stages of dependence for a single driver, and an empty
// non-nil chain for none or several. Each call builds new slices, so a caller
// that edits a result cannot change the next one.
func causalChain(drivers []ChangeDriver) [][]ChangeEffect {
	if len(drivers) != 1 {
		return [][]ChangeEffect{}
	}
	switch drivers[0] {
	case DriverProductivity:
		return [][]ChangeEffect{{EffectLabourPowerValue}, {EffectSurplusValue}}
	case DriverIntensity:
		return [][]ChangeEffect{{EffectValueCreated}, {EffectLabourPowerValue, EffectSurplusValue}}
	case DriverWorkingDay:
		return [][]ChangeEffect{{EffectValueCreated}, {EffectSurplusValue}}
	}
	return [][]ChangeEffect{}
}
