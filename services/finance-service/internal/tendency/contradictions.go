// This file holds Capital Vol. III, Part III, Ch. 15 ("Exposition of the
// Internal Contradictions of the Law"). It COMPLETES Part III.
//
// The chapter has four sections:
//
//	§I   The falling rate of profit and the rising mass of profit coexist —
//	     they do not cancel; they express the same underlying movement (rising
//	     composition) from two sides.
//	§II  Over-production as the form in which the contradiction appears in the
//	     sphere of circulation: excess commodities cannot be realised at value.
//	§III Over-accumulation / relative over-population: more capital than can
//	     be deployed at the average rate of profit; the reserve army grows.
//	§IV  Concentration and centralisation of capital: the fall of the rate
//	     accelerates both (small capitals squeezed out; credit centralises).
package tendency

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Sentinel errors for invariant violations in Ch. 15.
var (
	ErrInvalidContradictionKind = errors.New("tendency: invalid contradiction kind")
	ErrInvalidWritedown         = errors.New("tendency: constant_capital_writedown must be between 1 and 99 inclusive")
	ErrNoCapitalAdvanced        = errors.New("tendency: constant_capital + variable_capital must be positive")
	ErrInvalidPeriods           = errors.New("tendency: periods must be at least 1")
	ErrInvalidRevenueShare      = errors.New("tendency: revenue_share must be between 0 and 10000 basis points")
)

// ContradictionKind enumerates the four faces of the law's internal
// contradiction Marx exposes in Vol. III Ch. 15, §I–§IV.
type ContradictionKind string

const (
	// KindFallingRateRisingMass — §I: the falling rate and rising mass of
	// profit are two sides of the same movement.
	KindFallingRateRisingMass ContradictionKind = "falling_rate_rising_mass"
	// KindOverproductionUnderConsumption — §II: rising productivity expands the
	// mass of commodities beyond the limits of consumption.
	KindOverproductionUnderConsumption ContradictionKind = "overproduction_underconsumption"
	// KindOveraccumulationRelativeOverpopulation — §III: excess capital cannot be
	// deployed at the average rate of profit; the surplus population grows.
	KindOveraccumulationRelativeOverpopulation ContradictionKind = "overaccumulation_relative_overpopulation"
	// KindConcentrationCentralisation — §IV: the fall in the rate accelerates the
	// concentration and centralisation of capital.
	KindConcentrationCentralisation ContradictionKind = "concentration_centralisation"
)

// IsValid reports whether k is one of the four named contradiction kinds.
func (k ContradictionKind) IsValid() bool {
	switch k {
	case KindFallingRateRisingMass,
		KindOverproductionUnderConsumption,
		KindOveraccumulationRelativeOverpopulation,
		KindConcentrationCentralisation:
		return true
	default:
		return false
	}
}

// Description returns a one-line Marx-faithful gloss for each kind, or the empty
// string for an unknown kind.
func (k ContradictionKind) Description() string {
	switch k {
	case KindFallingRateRisingMass:
		return "The falling rate and rising mass of profit are two sides of the same movement: both express the tendential fall in the rate of profit."
	case KindOverproductionUnderConsumption:
		return "Rising productivity expands the mass of commodities beyond the limits of consumption, producing periodic crises of over-production."
	case KindOveraccumulationRelativeOverpopulation:
		return "Excess capital cannot be deployed at the average rate of profit; the surplus population grows as the organic composition rises."
	case KindConcentrationCentralisation:
		return "The fall in the rate of profit accelerates the concentration and centralisation of capital: small capitals are squeezed out and swallowed by large ones."
	default:
		return ""
	}
}

// InternalContradictionID identifies a persisted internal contradiction.
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type InternalContradictionID string

// NewInternalContradictionID returns a fresh random InternalContradictionID.
func NewInternalContradictionID() InternalContradictionID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("tendency: rand: %w", err))
	}
	return InternalContradictionID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty InternalContradictionID.
func (id InternalContradictionID) IsZero() bool { return id == "" }

// InternalContradiction is a persisted record of one face of the law's internal
// contradiction (Vol. III Ch. 15). Every contradiction in this chapter is
// dialectically paired — IsCoexistent is true for all four valid kinds.
type InternalContradiction struct {
	ID           InternalContradictionID `json:"id"`
	Kind         ContradictionKind       `json:"kind"`
	IsCoexistent bool                    `json:"is_coexistent"`
	Note         string                  `json:"note"`
	CreatedAt    time.Time               `json:"created_at"`
}

// NewInternalContradiction constructs an internal contradiction from a kind and
// an optional note. It returns ErrInvalidContradictionKind if kind is not one of
// the four named kinds, and sets IsCoexistent = true for every valid kind: the
// falling rate and rising mass are coexistent by §I, and the others are
// coexistent manifestations of the same tendency. That is taken on the
// chapter's word; NewRateMassInternalContradiction tests it against figures. It
// assigns no ID or timestamp — the store does that on persistence.
func NewInternalContradiction(kind ContradictionKind, note string) (InternalContradiction, error) {
	if !kind.IsValid() {
		return InternalContradiction{}, ErrInvalidContradictionKind
	}
	return InternalContradiction{
		Kind:         kind,
		IsCoexistent: true,
		Note:         note,
	}, nil
}

// NewRateMassInternalContradiction is the §I contradiction read from figures:
// IsCoexistent only if the rate fell while the mass rose.
func NewRateMassInternalContradiction(rm RateMassContradiction, note string) InternalContradiction {
	return InternalContradiction{
		Kind:         KindFallingRateRisingMass,
		IsCoexistent: rm.RateFellMassRose(),
		Note:         note,
	}
}

// Overproduction is the §II value object: the mass of commodities outruns the
// value that can be realised in the market. Computed on demand, not persisted.
type Overproduction struct {
	ExcessCommodityValue int64 `json:"excess_commodity_value"` // LabourMinutes
	RealisableValue      int64 `json:"realisable_value"`       // LabourMinutes
}

// UnrealisedValue is the value that cannot be realised: the excess of commodity
// value over what the market can absorb (ExcessCommodityValue − RealisableValue).
func (o Overproduction) UnrealisedValue() int64 {
	return o.ExcessCommodityValue - o.RealisableValue
}

// Validate returns ErrNegativeMagnitude if either field is negative.
func (o Overproduction) Validate() error {
	if o.ExcessCommodityValue < 0 || o.RealisableValue < 0 {
		return ErrNegativeMagnitude
	}
	return nil
}

// ComputeOverproduction builds and validates an Overproduction value object.
func ComputeOverproduction(excessCommodityValue, realisableValue int64) (Overproduction, error) {
	o := Overproduction{
		ExcessCommodityValue: excessCommodityValue,
		RealisableValue:      realisableValue,
	}
	if err := o.Validate(); err != nil {
		return Overproduction{}, err
	}
	return o, nil
}

// Overaccumulation is the §III value object: capital advanced in excess of what
// can be deployed at the average rate of profit. When the actual rate on the
// excess falls to zero or below, the over-accumulation is absolute. Computed on
// demand, not persisted.
type Overaccumulation struct {
	ExcessCapital     int64 `json:"excess_capital"`      // LabourMinutes; capital in excess
	AverageProfitRate int64 `json:"average_profit_rate"` // p̄' in basis points
	ActualProfitRate  int64 `json:"actual_profit_rate"`  // actual p' on excess capital; bp
}

// IsAbsolute reports absolute over-accumulation: the fresh capital sets no
// additional surplus-value in motion, so its actual rate of profit is ≤ 0.
func (o Overaccumulation) IsAbsolute() bool {
	return o.ActualProfitRate <= 0
}

// ShortfallBP is the signed gap between the average rate and the actual rate on
// the excess capital (AverageProfitRate − ActualProfitRate); positive = shortfall.
func (o Overaccumulation) ShortfallBP() int64 {
	return o.AverageProfitRate - o.ActualProfitRate
}

// Validate returns ErrNegativeMagnitude if the excess capital or the average
// rate is negative. The actual rate may be negative: §III's absolute case is the
// increased capital producing "no more, or even less, profit" than before.
func (o Overaccumulation) Validate() error {
	if o.ExcessCapital < 0 || o.AverageProfitRate < 0 {
		return ErrNegativeMagnitude
	}
	return nil
}

// ComputeOveraccumulation builds and validates an Overaccumulation value object.
func ComputeOveraccumulation(excessCapital, averageProfitRate, actualProfitRate int64) (Overaccumulation, error) {
	o := Overaccumulation{
		ExcessCapital:     excessCapital,
		AverageProfitRate: averageProfitRate,
		ActualProfitRate:  actualProfitRate,
	}
	if err := o.Validate(); err != nil {
		return Overaccumulation{}, err
	}
	return o, nil
}

// CapitalConcentration is the §IV value object for the concentration of capital:
// a single capital grows out of its own profit. Each period it adds the profit
// p′·C less the revenue the capitalist consumes, "being equal to the profit
// minus the revenue consumed by the capitalists". The rate that bounds its
// growth is the rate of profit on the whole capital, not the rate of
// surplus-value: the two are equal only if c = 0. Computed on demand, not
// persisted.
type CapitalConcentration struct {
	InitialC     int64 `json:"initial_c"`     // LabourMinutes
	ProfitRate   int64 `json:"profit_rate"`   // p′ on the whole capital, in basis points
	RevenueShare int64 `json:"revenue_share"` // share of profit consumed as revenue, in basis points
	Periods      int64 `json:"periods"`       // number of accumulation periods
}

// FinalC is the capital after every accumulation period.
func (c CapitalConcentration) FinalC() int64 {
	capital := c.InitialC
	for i := int64(0); i < c.Periods; i++ {
		capital += c.accumulated(capital)
	}
	return capital
}

// Path returns the per-period capital values, with InitialC as element [0] and
// one entry appended for each of the Periods accumulation steps.
func (c CapitalConcentration) Path() []int64 {
	path := make([]int64, 0, c.Periods+1)
	capital := c.InitialC
	path = append(path, capital)
	for i := int64(0); i < c.Periods; i++ {
		capital += c.accumulated(capital)
		path = append(path, capital)
	}
	return path
}

// accumulated is the part of one period's profit on capital that is reconverted
// into capital. Profit and accumulation are each truncated.
func (c CapitalConcentration) accumulated(capital int64) int64 {
	profit := capital * c.ProfitRate / basisPoints
	return profit * (basisPoints - c.RevenueShare) / basisPoints
}

// Validate returns ErrNegativeMagnitude if any field is negative,
// ErrInvalidRevenueShare if more than the whole profit is consumed, and
// ErrInvalidPeriods if Periods < 1.
func (c CapitalConcentration) Validate() error {
	if c.InitialC < 0 || c.ProfitRate < 0 || c.RevenueShare < 0 || c.Periods < 0 {
		return ErrNegativeMagnitude
	}
	if c.RevenueShare > basisPoints {
		return ErrInvalidRevenueShare
	}
	if c.Periods < 1 {
		return ErrInvalidPeriods
	}
	return nil
}

// ComputeCapitalConcentration builds and validates a CapitalConcentration.
func ComputeCapitalConcentration(initialC, profitRate, revenueShare, periods int64) (CapitalConcentration, error) {
	c := CapitalConcentration{
		InitialC:     initialC,
		ProfitRate:   profitRate,
		RevenueShare: revenueShare,
		Periods:      periods,
	}
	if err := c.Validate(); err != nil {
		return CapitalConcentration{}, err
	}
	return c, nil
}

// CapitalCentralisation is the §IV value object for the centralisation of
// capital: many existing capitals are absorbed into one. The result is the sum
// of the absorbed capitals (AbsorbedCapitals · AbsorbedSize). Unlike
// concentration, centralisation creates no new capital — it merely redistributes
// the existing mass. Computed on demand, not persisted.
type CapitalCentralisation struct {
	AbsorbedCapitals int64 `json:"absorbed_capitals"` // count of capitals absorbed
	AbsorbedSize     int64 `json:"absorbed_size"`     // average size of each; LabourMinutes
}

// ResultingCapital is the centralised capital: the count of absorbed capitals
// times their average size.
func (c CapitalCentralisation) ResultingCapital() int64 {
	return c.AbsorbedCapitals * c.AbsorbedSize
}

// Validate returns ErrNegativeMagnitude if either field is negative.
func (c CapitalCentralisation) Validate() error {
	if c.AbsorbedCapitals < 0 || c.AbsorbedSize < 0 {
		return ErrNegativeMagnitude
	}
	return nil
}

// ComputeCapitalCentralisation builds and validates a CapitalCentralisation.
func ComputeCapitalCentralisation(absorbedCapitals, absorbedSize int64) (CapitalCentralisation, error) {
	c := CapitalCentralisation{
		AbsorbedCapitals: absorbedCapitals,
		AbsorbedSize:     absorbedSize,
	}
	if err := c.Validate(); err != nil {
		return CapitalCentralisation{}, err
	}
	return c, nil
}

// CrisisID identifies a persisted crisis record.
// 96-bit hex from crypto/rand.
type CrisisID string

// NewCrisisID returns a fresh random CrisisID.
func NewCrisisID() CrisisID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("tendency: rand: %w", err))
	}
	return CrisisID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CrisisID.
func (id CrisisID) IsZero() bool { return id == "" }

// Crisis is the persisted entity exhibiting the violent resolution of the law's
// contradiction (Vol. III Ch. 15): a crisis devalues (writes down) a percentage
// of constant capital, which shrinks c in p′ = s/(c+v) and so tends to raise the
// rate of profit. "Ultimately, the depreciation of the elements of constant
// capital would itself tend to raise the rate of profit" (§III). Variable
// capital and surplus-value are held as they were, so only c shrinks. Both rates
// are derived from c, v, s and the writedown.
type Crisis struct {
	ID                       CrisisID `json:"id"`
	ConstantCapitalWritedown int64    `json:"constant_capital_writedown"` // percent of c; integer 1–99
	ConstantCapital          int64    `json:"constant_capital"`           // c before the writedown; LabourMinutes
	VariableCapital          int64    `json:"variable_capital"`           // v; LabourMinutes
	SurplusValue             int64    `json:"surplus_value"`              // s; LabourMinutes
	PreCrisisProfitRate      int64    `json:"pre_crisis_profit_rate"`     // bp; derived: s/(c+v)
	PostCrisisProfitRate     int64    `json:"post_crisis_profit_rate"`    // bp; derived: s/((1−w)c+v)
	// Signal is empty where the writedown was stated; otherwise the
	// contradiction it was derived from (crisis_signal.go).
	Signal          CrisisSignalKind `json:"signal"`
	UnrealisedValue int64            `json:"unrealised_value"` // LabourMinutes
	ExcessCapital   int64            `json:"excess_capital"`   // LabourMinutes
	CreatedAt       time.Time        `json:"created_at"`
}

// profitRateAfterWritedown is the rate of profit once w percent of constant
// capital, and of constant capital alone, has been written down:
//
//	p′ = s / ((1 − w)·c + v) = 100·s / ((100 − w)·c + 100·v)
//
// in basis points, rounded half-up once at the end. w = 0 gives s/(c+v).
func profitRateAfterWritedown(w, c, v, s int64) (int64, error) {
	return rateOfBig(weightedSum(100, s, 0, 0), weightedSum(100-w, c, 100, v))
}

// NewCrisis constructs a crisis from a writedown of constant capital (percent)
// and the c, v and s of the capital it strikes, deriving the rate of profit
// before and after. The rate rises whenever there is both constant capital to
// write down and surplus-value to measure against it (up to basis-point
// rounding); otherwise it stays as it was. It returns ErrInvalidWritedown if the
// writedown is not in 1–99, ErrNegativeMagnitude if c, v or s is negative,
// ErrNoCapitalAdvanced if c + v is zero, and ErrRateOutOfRange if a rate does
// not fit. It assigns no ID or timestamp — the store does that on persistence.
func NewCrisis(constantCapitalWritedown, constantCapital, variableCapital, surplusValue int64) (Crisis, error) {
	if constantCapitalWritedown <= 0 || constantCapitalWritedown >= 100 {
		return Crisis{}, ErrInvalidWritedown
	}
	if constantCapital < 0 || variableCapital < 0 || surplusValue < 0 {
		return Crisis{}, ErrNegativeMagnitude
	}
	if constantCapital == 0 && variableCapital == 0 {
		return Crisis{}, ErrNoCapitalAdvanced
	}
	pre, err := profitRateAfterWritedown(0, constantCapital, variableCapital, surplusValue)
	if err != nil {
		return Crisis{}, err
	}
	post, err := profitRateAfterWritedown(constantCapitalWritedown, constantCapital, variableCapital, surplusValue)
	if err != nil {
		return Crisis{}, err
	}
	return Crisis{
		ConstantCapitalWritedown: constantCapitalWritedown,
		ConstantCapital:          constantCapital,
		VariableCapital:          variableCapital,
		SurplusValue:             surplusValue,
		PreCrisisProfitRate:      pre,
		PostCrisisProfitRate:     post,
	}, nil
}

// PartIIISummary is the value object that closes Part III: the running counts of
// every Part III entity type and the latest record of each. Assembled by the
// summary handler from the store's list calls; never persisted. Pointer fields
// are nil when the corresponding list is empty, so the JSON omits them.
type PartIIISummary struct {
	TrajectoryCount     int64                  `json:"trajectory_count"`
	ScenarioCount       int64                  `json:"scenario_count"`
	CrisisCount         int64                  `json:"crisis_count"`
	ContradictionCount  int64                  `json:"contradiction_count"`
	LatestTrajectory    *CompositionTrajectory `json:"latest_trajectory,omitempty"`
	LatestScenario      *CounteractingScenario `json:"latest_scenario,omitempty"`
	LatestCrisis        *Crisis                `json:"latest_crisis,omitempty"`
	LatestContradiction *InternalContradiction `json:"latest_contradiction,omitempty"`
}
