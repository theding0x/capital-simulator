// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 26 ("Accumulation of Money-Capital and Its Influence
// on the Rate of Interest").
//
// As money-capital accumulates during post-crisis inactivity, loanable funds
// become abundant while demand for them is low, driving interest rates down.
// When revival begins, idle industrial capital seeks loanable outlets and
// demand rises. Prosperity is the phase of the low rate: Ch. 22 has "a low rate
// of interest generally corresponds to periods of prosperity or extra profit",
// and the rise of interest that follows "separates prosperity and its reverse".
// In overproduction the rate climbs; in crisis it reaches its maximum as every
// capitalist scrambles for means of payment.
//
// The chapter's thesis is that the accumulation of money-capital (claims on
// production) is not the accumulation of real capital: Marx asks what good the
// accumulation of debtors' money claims is if no expansion of production has
// taken place. AccumulationGap therefore carries both growth rates and DERIVES
// their difference; it is not a free input (R-c17046). Marx gives directions,
// not figures, so every magnitude in the seeds and tests is illustrative.
//
// Key invariants:
//   - CycleObservation.Phase ∈ {1,2,3,4,5} (IndustrialCyclePhase.IsValid()).
//   - CycleObservation.InterestRateBP >= 0.
//   - IdleCapital.Amount >= 0.
//   - LoanableSupply.Amount >= 0.
//   - AccumulationGap.GapBP == MoneyGrowthBP - RealGrowthBP (derived).
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 26 sentinel errors.
var (
	// ErrNegativeInterestRate is returned when interest_rate_bp < 0.
	ErrNegativeInterestRate = errors.New("credit: interest_rate_bp must be >= 0")

	// ErrNegativeIdleAmount is returned when idle_capital.amount < 0 or
	// loanable_supply.amount < 0.
	ErrNegativeIdleAmount = errors.New("credit: amount must be >= 0")

	// ErrGrowthOutOfRange is returned when a growth rate lies outside
	// ±MaxGrowthBP, which would let GapBP subtraction overflow int64.
	ErrGrowthOutOfRange = errors.New("credit: growth rate must be within +/-1_000_000_000 bp")
)

// MaxGrowthBP bounds the absolute value of MoneyGrowthBP and RealGrowthBP.
const MaxGrowthBP int64 = 1_000_000_000

// ── Value objects ─────────────────────────────────────────────────────────────

// LoanableCapitalSupply records the aggregate supply of loanable money-capital
// at the observed phase of the industrial cycle.
type LoanableCapitalSupply struct {
	Amount   decpence.Pence `json:"amount"`   // decimal pence; >= 0
	Abundant bool           `json:"abundant"` // true when supply exceeds demand
}

// InterestCycleObservation records an interest-rate reading tied to a phase of
// the industrial cycle and a named historical period.
type InterestCycleObservation struct {
	Phase          IndustrialCyclePhase `json:"phase"`            // 1..5
	InterestRateBP int64                `json:"interest_rate_bp"` // bp; >= 0
	Period         string               `json:"period"`
}

// IdleIndustrialCapital is the portion of industrial capital that is
// temporarily idle — sitting as money-capital waiting for profitable
// employment. Its accumulation swells the supply of loanable funds.
type IdleIndustrialCapital struct {
	Amount      decpence.Pence `json:"amount"` // decimal pence; >= 0
	Description string         `json:"description"`
}

// AccumulationGap sets the growth of loanable money-capital against the growth
// of real (productive) capital. GapBP is DERIVED, MoneyGrowthBP - RealGrowthBP:
// positive when money-capital grows faster, negative when productive capital
// outpaces the loanable supply (as in crisis). Build it with NewAccumulationGap
// so the derivation cannot be bypassed.
type AccumulationGap struct {
	MoneyGrowthBP int64  `json:"money_growth_bp"` // growth of loanable money-capital, bp; signed
	RealGrowthBP  int64  `json:"real_growth_bp"`  // growth of real (productive) capital, bp; signed
	GapBP         int64  `json:"gap_bp"`          // DERIVED: MoneyGrowthBP - RealGrowthBP
	Description   string `json:"description"`
}

// NewAccumulationGap derives GapBP from the two growth rates.
func NewAccumulationGap(moneyGrowthBP, realGrowthBP int64, description string) AccumulationGap {
	return AccumulationGap{
		MoneyGrowthBP: moneyGrowthBP,
		RealGrowthBP:  realGrowthBP,
		GapBP:         moneyGrowthBP - realGrowthBP,
		Description:   description,
	}
}

// Divergent reports whether the two accumulations move in strictly opposite
// directions (one grows while the other contracts). A zero growth on either
// side is not a divergence.
func (g AccumulationGap) Divergent() bool {
	m, r := g.MoneyGrowthBP, g.RealGrowthBP
	return (m > 0 && r < 0) || (m < 0 && r > 0)
}

// RealCapitalExpanding reports whether real (productive) capital is growing.
func (g AccumulationGap) RealCapitalExpanding() bool {
	return g.RealGrowthBP > 0
}

// ── MoneyCapitalAccumulationID ────────────────────────────────────────────────

// MoneyCapitalAccumulationID identifies a persisted MoneyCapitalAccumulation.
type MoneyCapitalAccumulationID string

// NewMoneyCapitalAccumulationID returns a fresh random MoneyCapitalAccumulationID.
func NewMoneyCapitalAccumulationID() MoneyCapitalAccumulationID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return MoneyCapitalAccumulationID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty MoneyCapitalAccumulationID.
func (id MoneyCapitalAccumulationID) IsZero() bool { return id == "" }

// ── MoneyCapitalAccumulation ──────────────────────────────────────────────────

// MoneyCapitalAccumulation is the persisted entity for an observation of
// money-capital accumulation across the industrial cycle (Vol. III Ch. 26).
// It records the cycle phase, prevailing interest rate, the supply of loanable
// funds, idle industrial capital, and the accumulation gap.
//
// Invariants:
//
//	CycleObservation.Phase.IsValid()
//	CycleObservation.InterestRateBP >= 0
//	IdleCapital.Amount >= 0
//	LoanableSupply.Amount >= 0
type MoneyCapitalAccumulation struct {
	ID               MoneyCapitalAccumulationID `json:"id"`
	Name             string                     `json:"name"`
	CycleObservation InterestCycleObservation   `json:"cycle_observation"`
	LoanableSupply   LoanableCapitalSupply      `json:"loanable_supply"`
	IdleCapital      IdleIndustrialCapital      `json:"idle_capital"`
	Gap              AccumulationGap            `json:"gap"`
	Description      string                     `json:"description"`
	CreatedAt        time.Time                  `json:"created_at"`
}

// NewMoneyCapitalAccumulation constructs a MoneyCapitalAccumulation, enforcing
// invariants. ID and CreatedAt are left zero — the store assigns them. The gap
// is rebuilt through NewAccumulationGap from its two growth rates, so a
// caller-supplied GapBP is ignored: the divergence is derived, not asserted.
//
//	!cycleObs.Phase.IsValid()  → ErrInvalidCyclePhase
//	cycleObs.InterestRateBP<0 → ErrNegativeInterestRate
//	idleCapital.Amount<0      → ErrNegativeIdleAmount
//	loanableSupply.Amount<0   → ErrNegativeIdleAmount
//	|growth rate| > MaxGrowthBP → ErrGrowthOutOfRange
func NewMoneyCapitalAccumulation(
	name string,
	cycleObs InterestCycleObservation,
	loanableSupply LoanableCapitalSupply,
	idleCapital IdleIndustrialCapital,
	gap AccumulationGap,
	description string,
) (MoneyCapitalAccumulation, error) {
	if !cycleObs.Phase.IsValid() {
		return MoneyCapitalAccumulation{}, ErrInvalidCyclePhase
	}
	if cycleObs.InterestRateBP < 0 {
		return MoneyCapitalAccumulation{}, ErrNegativeInterestRate
	}
	if idleCapital.Amount < 0 {
		return MoneyCapitalAccumulation{}, ErrNegativeIdleAmount
	}
	if loanableSupply.Amount < 0 {
		return MoneyCapitalAccumulation{}, ErrNegativeIdleAmount
	}
	if absInt64(gap.MoneyGrowthBP) > MaxGrowthBP || absInt64(gap.RealGrowthBP) > MaxGrowthBP {
		return MoneyCapitalAccumulation{}, ErrGrowthOutOfRange
	}
	return MoneyCapitalAccumulation{
		Name:             name,
		CycleObservation: cycleObs,
		LoanableSupply:   loanableSupply,
		IdleCapital:      idleCapital,
		Gap:              NewAccumulationGap(gap.MoneyGrowthBP, gap.RealGrowthBP, gap.Description),
		Description:      description,
	}, nil
}

func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// ClassifyAccumulation returns a descriptive string for the accumulation
// dynamic at the given cycle phase, qualified by the gap between the growth of
// money-capital and of real capital. Prosperity is the low-rate phase (Ch. 22);
// it is the rise of interest after it that separates prosperity from its
// reverse. The gap suffix is Marx's distinction between a pile of money claims
// and an expansion of production: it names divergence, or the coincidence of
// the two as in revival, and is silent when neither holds.
func ClassifyAccumulation(obs InterestCycleObservation, gap AccumulationGap) string {
	var base string
	switch obs.Phase {
	case PhaseInactivity:
		base = "post-crisis idle: loanable money abundant, low demand, depressed rate"
	case PhaseRevival:
		base = "revival: loanable money still abundant, rising demand, moderate rate"
	case PhaseProsperity:
		base = "prosperity: low rate of interest, abundant credit; the rise of interest that follows separates prosperity from its reverse"
	case PhaseOverproduction:
		base = "overproduction: credit fully extended, rate high"
	case PhaseCrisis:
		base = "crisis: acute demand for means of payment, rate peaks"
	default:
		return "unknown phase"
	}
	switch {
	case gap.Divergent():
		return base + " (money-capital and real accumulation diverge)"
	case gap.MoneyGrowthBP > 0 && gap.RealGrowthBP > 0:
		return base + " (both expand together, as in revival)"
	}
	return base
}
