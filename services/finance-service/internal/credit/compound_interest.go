// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 24 ("Externalisation of the Relations of Capital in
// the Form of Interest-Bearing Capital").
//
// Interest-bearing capital in the form M—M' is the most fetishised form of
// capital: money appears to breed money automatically, erasing all trace of
// production and surplus-labour. The compound-interest formula s=c(1+i)^n
// captures this fetish mathematically — Dr. Price's penny, put out at 5%
// compound interest at the birth of Christ, grows into more than "150 millions
// of earths, all solid gold", where simple interest yields a few shillings.
// The series leaves every representable magnitude: an integer model meets
// that as ErrCompoundOverflow, which is Marx's point and not a defect.
// The qualitative limit is the working day: surplus-value is bounded by living
// labour, not by a mathematical formula (AccumulationLimit.CheckClaim); and
// Price "entirely forgets that the interest of 5% presupposes a rate of profit
// of 15%" (note 1), which CheckProfitPresupposed expresses.
//
// Key invariants:
//   - CompoundInterestSchedule.FinalValue == principal plus simple interest for
//     FormSimpleInterest, otherwise integer iteration of
//     v_{k+1} = roundHalfUp(v_k*(10000+RateBP), 10000) for PeriodYears steps.
//   - CompoundInterestSchedule.NewValueCreated == 0 (fetish form).
//   - RateBP > 0 and PeriodYears > 0 and Principal > 0.
//   - The iteration never wraps: a value beyond int64 is ErrCompoundOverflow.
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 24 sentinel errors.
var (
	// ErrNonPositivePrincipal is returned when principal <= 0.
	ErrNonPositivePrincipal = errors.New("credit: principal must be positive")

	// ErrNonPositiveRateBP is returned when rate_bp <= 0.
	ErrNonPositiveRateBP = errors.New("credit: rate_bp must be positive")

	// ErrNonPositivePeriodYears is returned when period_years <= 0.
	ErrNonPositivePeriodYears = errors.New("credit: period_years must be positive")

	// ErrCompoundOverflow is returned when the compound value leaves int64.
	// Marx's point about Price's series is exactly that it outgrows any
	// magnitude that can be represented ("to mock all the powers of the
	// imagination").
	ErrCompoundOverflow = errors.New("credit: compound value overflows int64")

	// ErrClaimExceedsWorkingDay is returned when the interest claim of the last
	// period needs more labour-time than the working day can supply as
	// surplus-labour: the claim originates in production, so it is capped by it
	// (L-M2). The Ch. 21 sentinel ErrInterestExceedsProfit is reused for the
	// profit bound.
	ErrClaimExceedsWorkingDay = errors.New("credit: compound claim exceeds the surplus-labour the working day can yield")

	// ErrInvalidAccumulationLimit is returned for a negative field or a
	// necessary labour-time longer than the working day.
	ErrInvalidAccumulationLimit = errors.New("credit: accumulation limit needs non-negative fields and necessary_minutes <= workday_minutes")

	// ErrInvalidFetishForm is returned when fetish_form is not one of the
	// three forms Ch. 24 distinguishes (#581, R-329157).
	ErrInvalidFetishForm = errors.New("credit: fetish_form must be 1 (simple interest), 2 (compound interest) or 3 (M—M′)")
)

// ── CompoundInterestID ────────────────────────────────────────────────────────

// CompoundInterestID identifies a persisted compound-interest schedule.
// 96-bit hex from crypto/rand, matching every other domain ID in the simulator.
type CompoundInterestID string

// NewCompoundInterestID returns a fresh random CompoundInterestID.
func NewCompoundInterestID() CompoundInterestID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return CompoundInterestID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CompoundInterestID.
func (id CompoundInterestID) IsZero() bool { return id == "" }

// ── FetishForm ────────────────────────────────────────────────────────────────

// FetishForm classifies the degree of capital-fetishism in an interest form:
// it is the spec's CapitalFetish, the appearance of M—M′ as money begetting
// money, graded by how far each form hides the surplus-labour behind it.
type FetishForm int

const (
	// FormSimpleInterest is the form where interest is calculated only on
	// the principal — one step removed from surplus-value.
	FormSimpleInterest FetishForm = 1
	// FormCompoundInterest is the compound form where interest compounds on
	// itself — the fetish intensifies as the formula obscures labour further.
	FormCompoundInterest FetishForm = 2
	// FormMM is the pure M—M' form: money advancing to return more money
	// with no visible intermediate circuit — the highest fetish form.
	FormMM FetishForm = 3
)

// Valid reports whether f is one of FormSimpleInterest, FormCompoundInterest
// or FormMM.
func (f FetishForm) Valid() bool {
	return f >= FormSimpleInterest && f <= FormMM
}

// ── AccumulationLimit ─────────────────────────────────────────────────────────

// AccumulationLimit expresses the qualitative boundary that living labour
// places on accumulation whatever the compound-interest formula says: Ch. 24,
// "the total working-day, and the prevailing development of the productive
// forces and of the population, which limits the number of simultaneously
// exploitable working-days". Only the surplus part of each day can be claimed.
type AccumulationLimit struct {
	WorkdayMinutes   int64 `json:"workday_minutes"`   // total working day of one labourer; >= 0
	NecessaryMinutes int64 `json:"necessary_minutes"` // part of the day that replaces labour-power; 0..WorkdayMinutes
	Labourers        int64 `json:"labourers"`         // simultaneously exploited; 0 reads as 1
	WorkingDays      int64 `json:"working_days"`      // days in the compounding period; 0 reads as 1
}

// Validate reports ErrInvalidAccumulationLimit for a negative field or a
// necessary labour-time longer than the day.
func (l AccumulationLimit) Validate() error {
	if l.WorkdayMinutes < 0 || l.NecessaryMinutes < 0 || l.NecessaryMinutes > l.WorkdayMinutes ||
		l.Labourers < 0 || l.WorkingDays < 0 {
		return ErrInvalidAccumulationLimit
	}
	return nil
}

// SurplusMinutes is the surplus-labour all the working days of the period can
// yield: (day − necessary) × labourers × days, saturating at MaxInt64.
func (l AccumulationLimit) SurplusMinutes() int64 {
	total := l.WorkdayMinutes - l.NecessaryMinutes
	for _, n := range []int64{max(l.Labourers, 1), max(l.WorkingDays, 1)} {
		if total > math.MaxInt64/n {
			return math.MaxInt64
		}
		total *= n
	}
	return total
}

// CheckClaim reports whether the schedule's claim in its last period, the
// interest that period added, is within the period's surplus-labour. The claim
// is read as decimal pence (decpence) and converted to labour-minutes at the
// MELT; it must not exceed SurplusMinutes (ErrClaimExceedsWorkingDay).
func (l AccumulationLimit) CheckClaim(s CompoundInterestSchedule) error {
	if err := l.Validate(); err != nil {
		return err
	}
	before, err := computeFinalValue(int64(s.Principal), s.RateBP, s.PeriodYears-1, s.FetishForm)
	if err != nil {
		return err
	}
	claim := s.FinalValue - decpence.Pence(before)
	if int64(claim) > math.MaxInt64/24 || int64(claim.LabourMinutes()) > l.SurplusMinutes() {
		return ErrClaimExceedsWorkingDay
	}
	return nil
}

// ── CompoundInterestSchedule ──────────────────────────────────────────────────

// CompoundInterestSchedule is the persisted entity for a compound-interest
// schedule (Vol. III Ch. 24). FinalValue is derived by integer iteration;
// NewValueCreated is always 0 — the fetish form conceals but does not create
// value.
//
// Invariants:
//
//	Principal > 0
//	RateBP > 0
//	PeriodYears > 0
//	FinalValue == integer compound (see computeFinalValue)
//	NewValueCreated == 0
type CompoundInterestSchedule struct {
	ID              CompoundInterestID `json:"id"`
	Principal       decpence.Pence     `json:"principal"`         // decimal pence; > 0; base amount in smallest currency unit
	RateBP          int64              `json:"rate_bp"`           // > 0; annual interest rate in basis points
	PeriodYears     int64              `json:"period_years"`      // > 0; number of compounding periods
	FinalValue      decpence.Pence     `json:"final_value"`       // decimal pence; DERIVED: integer compound
	NewValueCreated int64              `json:"new_value_created"` // always 0 — fetish form
	FetishForm      FetishForm         `json:"fetish_form"`       // classification
	CreatedAt       time.Time          `json:"created_at"`
}

// CheckProfitPresupposed reports whether the schedule's rate is sustainable by
// a rate of profit of profitRateBP: Marx's note 1 to Ch. 24, "the interest of
// 5% presupposes a rate of profit of 15%". Interest is a part of profit, so
// the rate must be strictly below it, else ErrInterestExceedsProfit. As
// accumulation proceeds the rate of profit falls (Marx's "from 15% to, say,
// 10%"), and the check fails once it falls to the interest rate.
func (s CompoundInterestSchedule) CheckProfitPresupposed(profitRateBP int64) error {
	if s.RateBP >= profitRateBP {
		return ErrInterestExceedsProfit
	}
	return nil
}

// computeFinalValue gives the value after periodYears. FormSimpleInterest
// charges interest on the principal only:
// principal + roundHalfUp(principal*rateBP*periodYears, 10000). The other
// forms apply integer fixed-point compound interest: start with v = principal; repeat periodYears times:
//
//	v = roundHalfUp(v*(10000+rateBP), 10000)
//
// It returns ErrCompoundOverflow instead of wrapping when a step would leave
// int64.
func computeFinalValue(principal, rateBP, periodYears int64, form FetishForm) (int64, error) {
	if form == FormSimpleInterest {
		return computeSimpleValue(principal, rateBP, periodYears)
	}
	v := principal
	scale := basisPoints + rateBP
	for i := int64(0); i < periodYears; i++ {
		if v > (math.MaxInt64-basisPoints/2)/scale {
			return 0, ErrCompoundOverflow
		}
		next := roundHalfUp(v*scale, basisPoints)
		if next == v {
			break // a fixed point of the rounding: no further period changes v
		}
		v = next
	}
	return v, nil
}

// computeSimpleValue is principal plus the simple interest on it, or
// ErrCompoundOverflow when that leaves int64.
func computeSimpleValue(principal, rateBP, periodYears int64) (int64, error) {
	if periodYears > 0 && rateBP > (math.MaxInt64-basisPoints/2)/periodYears/principal {
		return 0, ErrCompoundOverflow
	}
	interest := roundHalfUp(principal*rateBP*periodYears, basisPoints)
	if interest > math.MaxInt64-principal {
		return 0, ErrCompoundOverflow
	}
	return principal + interest, nil
}

// NewCompoundInterestSchedule constructs a CompoundInterestSchedule,
// deriving FinalValue according to form. NewValueCreated is always 0.
//
//	principal <= 0   → ErrNonPositivePrincipal
//	rateBP <= 0      → ErrNonPositiveRateBP
//	periodYears <= 0 → ErrNonPositivePeriodYears
//	form not 1–3     → ErrInvalidFetishForm
//
//	compound value beyond int64 → ErrCompoundOverflow
//
// Fixtures: Marx's Dr. Price puts out a penny at 5% compound interest "at our
// Saviour's birth", a span integer pence cannot carry; in integer pence that series first shows as 1 (a penny
// never grows by rounding at these rates) and then as overflow, so the tests
// use a scaled principal. Child's £100 at 10% for 70 years is quoted by Marx
// as £102,400; the integer model's value differs from it (see the test).
func NewCompoundInterestSchedule(principal decpence.Pence, rateBP, periodYears int64, form FetishForm) (CompoundInterestSchedule, error) {
	if principal <= 0 {
		return CompoundInterestSchedule{}, ErrNonPositivePrincipal
	}
	if rateBP <= 0 {
		return CompoundInterestSchedule{}, ErrNonPositiveRateBP
	}
	if periodYears <= 0 {
		return CompoundInterestSchedule{}, ErrNonPositivePeriodYears
	}
	if !form.Valid() {
		return CompoundInterestSchedule{}, ErrInvalidFetishForm
	}
	final, err := computeFinalValue(int64(principal), rateBP, periodYears, form)
	if err != nil {
		return CompoundInterestSchedule{}, err
	}
	return CompoundInterestSchedule{
		Principal:       principal,
		RateBP:          rateBP,
		PeriodYears:     periodYears,
		FinalValue:      decpence.Pence(final),
		NewValueCreated: 0,
		FetishForm:      form,
	}, nil
}
