// Package valorisation — Vol. II Ch. 16: The Turnover of Variable Capital.
//
// Marx derives the annual rate of surplus-value: where the per-circuit rate
// is s/v, the annual rate is n × s/v, where n is the number of turnovers per
// year of the variable capital. Two capitals with identical s/v but different
// n have dramatically different annual rates.
//
// Canonical contrast: Capitalist A (5-week turnover, n=10, £500 advance) vs
// Capitalist B (50-week turnover, n=1, £5,000 advance) — both produce £5,000
// of annual surplus, but A's annual rate is 1000% vs B's 100%.
//
// All monetary values are in pence (1 GBP = 240 pence). All rates and
// multipliers are expressed as basis points (100% = 10,000 bp) to avoid
// floating-point arithmetic.
package valorisation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/surplusrate"
	"github.com/theding0x/capital-simulator/pkg/turnover"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// --- Sentinel errors ---------------------------------------------------------

var (
	// ErrNegativeSurplus is returned when surplus_pence is negative.
	ErrNegativeSurplus = errors.New("valorisation: surplus_pence cannot be negative")

	// ErrZeroVariable is returned when variable_pence is zero or negative.
	ErrZeroVariable = errors.New("valorisation: variable_pence must be positive")

	// ErrZeroTurnoverPeriod is returned when turnover_period_minutes is zero or negative.
	ErrZeroTurnoverPeriod = errors.New("valorisation: turnover_period_minutes must be positive")

	// ErrZeroAdvancePence is returned when the advance pence is zero or negative.
	ErrZeroAdvancePence = errors.New("valorisation: advance pence must be positive")

	// ErrAdvanceTooLarge is returned for an advance above MaxAdvancePence.
	ErrAdvanceTooLarge = errors.New("valorisation: advance pence exceeds 1,000,000,000")

	// ErrTurnoversDisagreeWithPeriod is returned when a supplied n is not the
	// n that the turnover period gives under the named year (#526, R-0ff316).
	ErrTurnoversDisagreeWithPeriod = errors.New("valorisation: turnovers_per_year_basis_points disagrees with turnover_period_minutes")
)

// --- ID generation -----------------------------------------------------------

func newHexID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// --- Pence -------------------------------------------------------------------

// Pence is the canonical money-form magnitude, shared with every service via
// pkg/money (ADR 0001): pre-decimal pence, 1 GBP = 240 pence. This package
// already recorded money at that scale, so the alias changes no wire value.
type Pence = money.Pence

// --- ID types ----------------------------------------------------------------

// VariableCapitalAdvanceID identifies a VariableCapitalAdvance.
type VariableCapitalAdvanceID string

// NewVariableCapitalAdvanceID returns a 96-bit random hex identifier.
func NewVariableCapitalAdvanceID() VariableCapitalAdvanceID {
	return VariableCapitalAdvanceID(newHexID())
}

// PerCircuitSurplusRateID identifies a PerCircuitSurplusRate record.
type PerCircuitSurplusRateID string

// NewPerCircuitSurplusRateID returns a 96-bit random hex identifier.
func NewPerCircuitSurplusRateID() PerCircuitSurplusRateID {
	return PerCircuitSurplusRateID(newHexID())
}

// AnnualSurplusRateID identifies an AnnualSurplusRate snapshot.
type AnnualSurplusRateID string

// NewAnnualSurplusRateID returns a 96-bit random hex identifier.
func NewAnnualSurplusRateID() AnnualSurplusRateID {
	return AnnualSurplusRateID(newHexID())
}

// AnnualSurplusRateContrastID identifies an AnnualSurplusRateContrast.
type AnnualSurplusRateContrastID string

// NewAnnualSurplusRateContrastID returns a 96-bit random hex identifier.
func NewAnnualSurplusRateContrastID() AnnualSurplusRateContrastID {
	return AnnualSurplusRateContrastID(newHexID())
}

// WorkingPeriodAdvanceID identifies a WorkingPeriodAdvance link.
type WorkingPeriodAdvanceID string

// NewWorkingPeriodAdvanceID returns a 96-bit random hex identifier.
func NewWorkingPeriodAdvanceID() WorkingPeriodAdvanceID {
	return WorkingPeriodAdvanceID(newHexID())
}

// --- Domain types ------------------------------------------------------------

// VariableCapitalAdvance is the variable capital (v) advanced per turnover
// period. Its turnover is the specific turnover of the wage-labour component
// of capital.
//
// TurnoversPerYearBasisPoints encodes n as 10,000 × n (so n=10 → 100,000 bp).
// This allows fractional turnovers to be represented exactly without float64.
//
// n is derived from TurnoverPeriodMinutes under a named year by ResolveTurnovers
// (pkg/turnover), which the HTTP layer applies on creation (#526, R-0ff316); no
// year length is stored. Marx's Ch. 16 year is "a year of 50 weeks" (504,000
// minutes), so on his figures n = 504,000 / TurnoverPeriodMinutes (A: 5 weeks →
// n=10; B: 50 weeks → n=1). Ch. 7's 365-day year (525,600 minutes) gives a
// different n, so a caller who wants it must name it.
type VariableCapitalAdvance struct {
	ID                          VariableCapitalAdvanceID `json:"id"`
	IndustrialCapitalID         string                   `json:"industrial_capital_id"`
	Pence                       Pence                    `json:"pence"`
	TurnoverPeriodMinutes       int64                    `json:"turnover_period_minutes"`
	TurnoversPerYearBasisPoints int64                    `json:"turnovers_per_year_basis_points"`
}

// Value is v as labour-time: the money advanced for wages at the MELT, the
// unit Vol. III's VariableCapital is reckoned in (#526, R-c850e1). It is
// exact, because a penny is a whole number of labour-minutes.
func (a VariableCapitalAdvance) Value() value.VariableCapital {
	return value.VariableCapitalFromPence(a.Pence)
}

// Validate checks that the advance has a positive monetary amount and a
// positive turnover period.
func (a VariableCapitalAdvance) Validate() error {
	if a.Pence <= 0 {
		return ErrZeroAdvancePence
	}
	if a.Pence > MaxAdvancePence {
		return ErrAdvanceTooLarge
	}
	if a.TurnoverPeriodMinutes <= 0 {
		return ErrZeroTurnoverPeriod
	}
	return nil
}

// MaxAdvancePence bounds an advance (about £4.2m) so that pence × n, with n
// at most a one-minute period's 5.256e9 bp, stays within int64.
const MaxAdvancePence Pence = 1_000_000_000

// mulDivHalfUp returns a×b/den rounded half-up, formed exactly in big.Int,
// for non-negative a and b and positive den; a result past int64 saturates
// at math.MaxInt64, and a negative operand (only a row stored before n was
// checked) gives 0.
func mulDivHalfUp(a, b, den int64) int64 {
	if a < 0 || b < 0 || den <= 0 {
		return 0
	}
	num := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	num.Add(num, big.NewInt(den/2))
	num.Quo(num, big.NewInt(den))
	if !num.IsInt64() {
		return math.MaxInt64
	}
	return num.Int64()
}

// ImpliedYear reports which named year the advance's n is reckoned on: the
// year whose derivation from the period gives exactly n, Marx's 50-week
// year first. ok is false for an n neither year gives (rows stored before
// #526 checked n against the period).
func (a VariableCapitalAdvance) ImpliedYear() (year turnover.Year, ok bool) {
	for _, y := range []turnover.Year{turnover.MarxYear, turnover.CalendarYear} {
		if n, err := turnover.NumberBP(y, a.TurnoverPeriodMinutes); err == nil && n == a.TurnoversPerYearBasisPoints {
			return y, true
		}
	}
	return 0, false
}

// ResolveTurnovers derives n from the turnover period under the named year
// with pkg/turnover.NumberBP, the derivation every service shares (#526,
// R-0ff316). A zero n is filled in; a supplied n must equal the derived one,
// so a stored advance can no longer carry an n its own period contradicts.
// Ch. 16 reckons "a year of 50 weeks" (turnover.MarxYear).
func (a VariableCapitalAdvance) ResolveTurnovers(year turnover.Year) (VariableCapitalAdvance, error) {
	derived, err := turnover.NumberBP(year, a.TurnoverPeriodMinutes)
	if err != nil {
		return a, err
	}
	if a.TurnoversPerYearBasisPoints == 0 {
		a.TurnoversPerYearBasisPoints = derived
		return a, nil
	}
	if a.TurnoversPerYearBasisPoints != derived {
		return a, fmt.Errorf("%w: got %d bp, a %d-minute period in a %d-minute year gives %d bp",
			ErrTurnoversDisagreeWithPeriod, a.TurnoversPerYearBasisPoints, a.TurnoverPeriodMinutes, int64(year), derived)
	}
	return a, nil
}

// PerCircuitSurplusRate captures the per-circuit surplus rate s/v as basis
// points. The per-circuit rate is determined by the labour-process (Vol. I),
// not by the number of turnovers — a faster-turnover capital does not have a
// higher per-circuit rate.
//
// BasisPoints = 10,000 × SurplusPence / VariablePence (integer division).
type PerCircuitSurplusRate struct {
	ID                       PerCircuitSurplusRateID  `json:"id"`
	VariableCapitalAdvanceID VariableCapitalAdvanceID `json:"variable_capital_advance_id"`
	SurplusPence             Pence                    `json:"surplus_pence"`
	VariablePence            Pence                    `json:"variable_pence"`
	BasisPoints              int64                    `json:"basis_points"`
}

// AnnualSurplusRate is the product n × (s/v) expressed in basis points.
// "The annual rate of surplus-value is … equal to the rate of surplus-value
// produced in one period of turnover, multiplied by the number of turnovers
// of the variable capital." — Marx.
//
// AnnualBasisPoints = NBasisPoints × PerCircuitBasisPoints / 10,000.
type AnnualSurplusRate struct {
	ID                       AnnualSurplusRateID      `json:"id"`
	VariableCapitalAdvanceID VariableCapitalAdvanceID `json:"variable_capital_advance_id"`
	Period                   string                   `json:"period"`
	NBasisPoints             int64                    `json:"n_basis_points"`
	PerCircuitBasisPoints    int64                    `json:"per_circuit_basis_points"`
	AnnualBasisPoints        int64                    `json:"annual_basis_points"`
}

// AnnualSurplusRateContrast compares two capitals' annual rates. In Ch. 16 §I,
// Marx's Capital A (£500 variable capital, 10 turnovers) reaches an annual rate
// of 1000% and Capital B (£5,000, 1 turnover) only 100%, though each pays out
// £5,000 in wages over the year.
//
// RatioBasisPoints = 10,000 × CapitalAAnnualBasisPoints / CapitalBAnnualBasisPoints.
type AnnualSurplusRateContrast struct {
	ID                        AnnualSurplusRateContrastID `json:"id"`
	CapitalAID                VariableCapitalAdvanceID    `json:"capital_a_id"`
	CapitalBID                VariableCapitalAdvanceID    `json:"capital_b_id"`
	CapitalAAnnualBasisPoints int64                       `json:"capital_a_annual_basis_points"`
	CapitalBAnnualBasisPoints int64                       `json:"capital_b_annual_basis_points"`
	RatioBasisPoints          int64                       `json:"ratio_basis_points"`
}

// WorkingPeriodAdvance links a VariableCapitalAdvance to a Ch. 12 working
// period. AdvanceMultiplier is the period's count of working-days, in either
// mode (workperiod.WorkingPeriod.Multiplier: Marx's twelve to one).
type WorkingPeriodAdvance struct {
	ID                       WorkingPeriodAdvanceID   `json:"id"`
	VariableCapitalAdvanceID VariableCapitalAdvanceID `json:"variable_capital_advance_id"`
	WorkingPeriodID          string                   `json:"working_period_id"`
	AdvanceMultiplier        int64                    `json:"advance_multiplier"`
}

// VariableCapitalReproduction captures the reproduction of variable capital
// over a full year.
//
// Invariant: TotalVariablePaidAnnualPence = Pence × TurnoversPerYearBasisPoints / 10,000.
// Invariant (at 100% per-circuit rate): TotalSurplusAnnualPence == TotalVariablePaidAnnualPence.
type VariableCapitalReproduction struct {
	VariableCapitalAdvanceID     VariableCapitalAdvanceID `json:"variable_capital_advance_id"`
	YearReferenceMinutes         int64                    `json:"year_reference_minutes"`
	TotalVariablePaidAnnualPence Pence                    `json:"total_variable_paid_annual_pence"`
	TotalSurplusAnnualPence      Pence                    `json:"total_surplus_annual_pence"`
}

// --- Pure functions ----------------------------------------------------------

// ComputePerCircuitRate derives the per-circuit surplus rate for the given
// surplus and variable-capital magnitudes.
//
// Returns ErrNegativeSurplus if surplusPence < 0, ErrZeroVariable if
// variablePence ≤ 0.
func ComputePerCircuitRate(
	advanceID VariableCapitalAdvanceID,
	surplusPence, variablePence Pence,
) (PerCircuitSurplusRate, error) {
	if surplusPence < 0 {
		return PerCircuitSurplusRate{}, ErrNegativeSurplus
	}
	if variablePence <= 0 {
		return PerCircuitSurplusRate{}, ErrZeroVariable
	}
	bp := surplusrate.RoundHalfUpDiv(10_000*int64(surplusPence), int64(variablePence))
	return PerCircuitSurplusRate{
		ID:                       NewPerCircuitSurplusRateID(),
		VariableCapitalAdvanceID: advanceID,
		SurplusPence:             surplusPence,
		VariablePence:            variablePence,
		BasisPoints:              bp,
	}, nil
}

// ComputeAnnualSurplusRate computes the annual rate of surplus-value.
//
// AnnualBasisPoints = nBasisPoints × perCircuitBasisPoints / 10,000.
// "Doubling n and s/v simultaneously quadruples the annual rate" —
// this multiplicative structure is why faster-turnover capital is more
// powerful despite identical per-circuit exploitation.
func ComputeAnnualSurplusRate(
	advanceID VariableCapitalAdvanceID,
	nBasisPoints, perCircuitBasisPoints int64,
	period string,
) AnnualSurplusRate {
	var annual int64
	if nBasisPoints > 0 && perCircuitBasisPoints > 0 {
		annual = surplusrate.RoundHalfUpDiv(nBasisPoints*perCircuitBasisPoints, 10_000)
	}
	return AnnualSurplusRate{
		ID:                       NewAnnualSurplusRateID(),
		VariableCapitalAdvanceID: advanceID,
		Period:                   period,
		NBasisPoints:             nBasisPoints,
		PerCircuitBasisPoints:    perCircuitBasisPoints,
		AnnualBasisPoints:        annual,
	}
}

// ComputeAnnualSurplusRateContrast builds the canonical A-vs-B comparison.
//
// RatioBasisPoints = 10,000 × CapitalAAnnualBasisPoints / CapitalBAnnualBasisPoints.
// Returns zero ratio when CapitalBAnnualBasisPoints == 0.
func ComputeAnnualSurplusRateContrast(
	aID, bID VariableCapitalAdvanceID,
	aAnnualBP, bAnnualBP int64,
) AnnualSurplusRateContrast {
	var ratio int64
	if bAnnualBP > 0 {
		ratio = surplusrate.RoundHalfUpDiv(10_000*aAnnualBP, bAnnualBP)
	}
	return AnnualSurplusRateContrast{
		ID:                        NewAnnualSurplusRateContrastID(),
		CapitalAID:                aID,
		CapitalBID:                bID,
		CapitalAAnnualBasisPoints: aAnnualBP,
		CapitalBAnnualBasisPoints: bAnnualBP,
		RatioBasisPoints:          ratio,
	}
}

// ErrTurnoverShorterThanWorkingPeriod refuses a variable capital that would
// return before the product it was laid out on is finished.
var ErrTurnoverShorterThanWorkingPeriod = errors.New("valorisation: turnover_period_minutes is shorter than the working period")

// NewWorkingPeriodAdvance binds adv to a working period of days working-days of
// dayMinutes each. The period is a floor on the turnover period (Ch. 12/16).
func NewWorkingPeriodAdvance(adv VariableCapitalAdvance, workingPeriodID string, days, dayMinutes int64) (WorkingPeriodAdvance, error) {
	if days <= 0 || dayMinutes <= 0 || days > adv.TurnoverPeriodMinutes/dayMinutes {
		return WorkingPeriodAdvance{}, ErrTurnoverShorterThanWorkingPeriod
	}
	return WorkingPeriodAdvance{
		ID:                       NewWorkingPeriodAdvanceID(),
		VariableCapitalAdvanceID: adv.ID,
		WorkingPeriodID:          workingPeriodID,
		AdvanceMultiplier:        days,
	}, nil
}

// TurnoversAfterInterruption reduces n (in basis points) by n × d / year, where
// d is the whole time interrupted during the year. A year wholly interrupted
// leaves no turnover.
func TurnoversAfterInterruption(nBasisPoints, interruptedMinutes, yearMinutes int64) int64 {
	if interruptedMinutes <= 0 || yearMinutes <= 0 {
		return nBasisPoints
	}
	return mulDivHalfUp(nBasisPoints, max(yearMinutes-interruptedMinutes, 0), yearMinutes)
}

// PriceAdjustedAnnualRate records how a Ch. 15 value revolution on output
// shifts what the Ch. 16 annual rate is realised as (issue #222). The
// surplus-value itself is made in production (BaseSurplusPence); a change of
// price only moves money in circulation (PriceTransferPence). The adjusted
// figures are the realised gain over the advance. A fall that exceeds the
// surplus leaves no gain, and the excess is capital-value lost.
type PriceAdjustedAnnualRate struct {
	VariablePence                 Pence `json:"variable_pence"`
	BaseSurplusPence              Pence `json:"base_surplus_pence"`
	PriceBasisPointsChange        int64 `json:"price_basis_points_change"`
	PriceTransferPence            Pence `json:"price_transfer_pence"`
	CapitalLostPence              Pence `json:"capital_lost_pence"`
	AdjustedSurplusPence          Pence `json:"adjusted_surplus_pence"`
	NBasisPoints                  int64 `json:"n_basis_points"`
	BasePerCircuitBasisPoints     int64 `json:"base_per_circuit_basis_points"`
	AdjustedPerCircuitBasisPoints int64 `json:"adjusted_per_circuit_basis_points"`
	BaseAnnualBasisPoints         int64 `json:"base_annual_basis_points"`
	AdjustedAnnualBasisPoints     int64 `json:"adjusted_annual_basis_points"`
}

// ComputeAdjustedAnnualRate re-prices the value added (v + s) by priceBP (basis
// points, signed) and re-annualises the gain realised by n. A non-positive
// variable capital yields zero rates.
func ComputeAdjustedAnnualRate(variablePence, baseSurplusPence Pence, nBasisPoints, priceBasisPointsChange int64) PriceAdjustedAnnualRate {
	v := int64(variablePence)
	s := int64(baseSurplusPence)
	change := priceBasisPointsChange
	if change < 0 {
		change = -change
	}
	transfer := mulDivHalfUp(v+s, change, 10_000)
	if priceBasisPointsChange < 0 {
		transfer = -transfer
	}
	realised := max(s+transfer, 0)

	var basePerCircuit, adjPerCircuit int64
	if v > 0 {
		basePerCircuit = mulDivHalfUp(10_000, s, v)
		adjPerCircuit = mulDivHalfUp(10_000, realised, v)
	}
	return PriceAdjustedAnnualRate{
		VariablePence:                 variablePence,
		BaseSurplusPence:              baseSurplusPence,
		PriceBasisPointsChange:        priceBasisPointsChange,
		PriceTransferPence:            Pence(transfer),
		CapitalLostPence:              Pence(max(-(s + transfer), 0)),
		AdjustedSurplusPence:          Pence(realised),
		NBasisPoints:                  nBasisPoints,
		BasePerCircuitBasisPoints:     basePerCircuit,
		AdjustedPerCircuitBasisPoints: adjPerCircuit,
		BaseAnnualBasisPoints:         mulDivHalfUp(nBasisPoints, basePerCircuit, 10_000),
		AdjustedAnnualBasisPoints:     mulDivHalfUp(nBasisPoints, adjPerCircuit, 10_000),
	}
}

// ComputeVariableCapitalReproduction derives the annual reproduction magnitudes.
//
// TotalVariablePaidAnnualPence = adv.Pence × adv.TurnoversPerYearBasisPoints / 10,000, rounded half-up.
// TotalSurplusAnnualPence = TotalVariablePaid × perCircuitBP / 10,000.
//
// yearMinutes is only echoed into YearReferenceMinutes as a label: neither total
// depends on it, both come from adv's n. Both totals round half-up like the rates
// (#526, R-0ff316), so an n that is itself rounded, such as 50/12 weeks, leaves them a
// few pence off the exact amount. The products are formed exactly; a total past the
// int64 range (possible only for a per-circuit rate in the trillions of percent)
// saturates at math.MaxInt64 rather than wrapping.
func ComputeVariableCapitalReproduction(
	adv VariableCapitalAdvance,
	perCircuitBP int64,
	yearMinutes int64,
) VariableCapitalReproduction {
	// Rounded half-up like the annual rates beside it, never truncated
	// (#526, R-0ff316).
	totalVariable := Pence(mulDivHalfUp(int64(adv.Pence), adv.TurnoversPerYearBasisPoints, 10_000))
	totalSurplus := Pence(mulDivHalfUp(int64(totalVariable), perCircuitBP, 10_000))
	return VariableCapitalReproduction{
		VariableCapitalAdvanceID:     adv.ID,
		YearReferenceMinutes:         yearMinutes,
		TotalVariablePaidAnnualPence: totalVariable,
		TotalSurplusAnnualPence:      totalSurplus,
	}
}
