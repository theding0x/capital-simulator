// Package reproduction — Vol. II Ch. 21: Accumulation and Reproduction on an Extended Scale.
//
// Marx's two-department extended reproduction scheme shows how accumulation
// of part of the surplus-value enables society to reproduce itself on a growing
// scale. Unlike simple reproduction (Ch. 20), part of s is converted to
// additional c and v. New capital is divided in the existing proportion c : v,
// so the composition of each department stays constant. Dept I sets its rate of
// accumulation; what Dept II accumulates is derived from it each year. Which of
// the two grows faster is a result of the opening magnitudes and the rate.
//
// The keystone equation for extended reproduction is:
//
//	I(v + Δv + consumed_s_I) == II(c + Δc)
//
// Marx's canonical fixture (period "Year I"):
//
//	Dept I:  4000c + 1000v + 1000s, 50% accumulation rate → ΔcI=400, ΔvI=100
//	Dept II: 1500c +  750v +  750s                         → ΔcII=100, ΔvII=50
//
// His second illustration (5000c + 1000v + 1000s and 1430c + 285v + 285s) is
// reckoned in the same way: 417c + 83v in Dept I and 153c + 31v in Dept II.
//
// Balance check: I.v(1000) + ΔvI(100) + consumed_I(500) = 1600 = II.c(1500) + ΔcII(100). Balanced.
//
// Monetary values are integer money units local to the reproduction package;
// the £-scale is package-local, NOT uniform, and not interchangeable with other
// packages' pence without conversion. See docs/architecture.md → "Money scale
// across packages" and the Pence type comment in surplus_circulation.go. The
// Ch. 20/21 reproduction-scheme fixtures scale Marx's figures ×1000 (e.g.
// £1000 → 1_000_000; Ch. 20 seed 00058:4, Ch. 21 fixture
// extended_reproduction_test.go:21), whereas Ch. 17 is 240 per £.
// Accumulation rates are in basis points (10000 bps = 100%).
package reproduction

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/bits"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
)

// --- Sentinel errors --------------------------------------------------------

var (
	// ErrExtendedImbalance is returned when the extended reproduction equation
	// is not satisfied.
	ErrExtendedImbalance = errors.New("reproduction: extended reproduction equation not satisfied")

	// ErrNegativeAccumulationRate is returned when an accumulation rate < 0 is
	// supplied.
	ErrNegativeAccumulationRate = errors.New("reproduction: accumulation rate must be non-negative")

	// ErrAccumulationRateExceeds100Pct is returned when an accumulation rate
	// exceeds 10000 bps (100%).
	ErrAccumulationRateExceeds100Pct = errors.New("reproduction: accumulation rate exceeds 100% (10000 bps)")

	// ErrCapitalOverflow is returned when a year of accumulation would take a
	// magnitude beyond int64.
	ErrCapitalOverflow = errors.New("reproduction: capital exceeds the representable range")

	// ErrProjectionLength is returned when a multi-year projection is asked for
	// fewer than 1 or more than MaxProjectionYears years.
	ErrProjectionLength = errors.New("reproduction: length_cycles must be between 1 and 50")
)

// --- ID types ---------------------------------------------------------------

// ExtendedReproductionSchemeID identifies an ExtendedReproductionScheme record.
type ExtendedReproductionSchemeID string

// NewExtendedReproductionSchemeID returns a 96-bit random hex identifier.
func NewExtendedReproductionSchemeID() ExtendedReproductionSchemeID {
	return ExtendedReproductionSchemeID(newExtendedReproHexID())
}

// ReinvestmentID identifies a Reinvestment record.
type ReinvestmentID string

// NewReinvestmentID returns a 96-bit random hex identifier.
func NewReinvestmentID() ReinvestmentID {
	return ReinvestmentID(newExtendedReproHexID())
}

// MultiPeriodSchemeID identifies a MultiPeriodScheme record.
type MultiPeriodSchemeID string

// NewMultiPeriodSchemeID returns a 96-bit random hex identifier.
func NewMultiPeriodSchemeID() MultiPeriodSchemeID {
	return MultiPeriodSchemeID(newExtendedReproHexID())
}

// CompositionShiftID identifies a CompositionShift record.
type CompositionShiftID string

// NewCompositionShiftID returns a 96-bit random hex identifier.
func NewCompositionShiftID() CompositionShiftID {
	return CompositionShiftID(newExtendedReproHexID())
}

// ExtendedMoneyRequirementID identifies an ExtendedMoneyRequirement record.
type ExtendedMoneyRequirementID string

// NewExtendedMoneyRequirementID returns a 96-bit random hex identifier.
func NewExtendedMoneyRequirementID() ExtendedMoneyRequirementID {
	return ExtendedMoneyRequirementID(newExtendedReproHexID())
}

// DepartmentIGrowthLeadID identifies a DepartmentIGrowthLead record.
type DepartmentIGrowthLeadID string

// NewDepartmentIGrowthLeadID returns a 96-bit random hex identifier.
func NewDepartmentIGrowthLeadID() DepartmentIGrowthLeadID {
	return DepartmentIGrowthLeadID(newExtendedReproHexID())
}

// --- Structs ----------------------------------------------------------------

// ExtendedReproductionScheme is the root of the extended reproduction model.
// It holds references to both departments and tracks the accumulation rates
// of each department.
//
// AccumulationRateIBps is set. AccumulationRateIIBps is a result: each tick
// stores the rate that Dept II needed in the year just reckoned.
//
// IsBalanced is the verdict on the year last reckoned, judged on the capital
// before accumulation plus one increment, and is true when:
//
//	I(v + Δv + consumed_s_I) == II(c + Δc)
//
// It is stored with the scheme and never recomputed on reading. A scheme
// created through the API is false until its first year is reckoned; the seeds carry
// the verdict on their first year.
//
// TickCount advances each time TickExtendedScheme is called.
type ExtendedReproductionScheme struct {
	ID                    ExtendedReproductionSchemeID `json:"id"`
	Period                string                       `json:"period"`
	DepartmentI           *DepartmentalCapital         `json:"department_i,omitempty"`
	DepartmentII          *DepartmentalCapital         `json:"department_ii,omitempty"`
	AccumulationRateIBps  int64                        `json:"accumulation_rate_i_bps"`
	AccumulationRateIIBps int64                        `json:"accumulation_rate_ii_bps"`
	IsBalanced            bool                         `json:"is_balanced"`
	TickCount             int64                        `json:"tick_count"`
}

// Reinvestment records how surplus-value was split into Δc, Δv, and consumed
// surplus for one department in one accumulation cycle.
type Reinvestment struct {
	ID                   ReinvestmentID               `json:"id"`
	SchemeID             ExtendedReproductionSchemeID `json:"scheme_id"`
	Department           CapitalDepartment            `json:"department"`
	DeltaConstantPence   int64                        `json:"delta_constant_pence"`
	DeltaVariablePence   int64                        `json:"delta_variable_pence"`
	ConsumedSurplusPence int64                        `json:"consumed_surplus_pence"`
	CycleNumber          int64                        `json:"cycle_number"`
}

// MultiPeriodScheme links a sequence of ExtendedReproductionSchemes representing
// successive accumulation periods, enabling cross-period analysis of organic
// composition and growth leads.
type MultiPeriodScheme struct {
	ID        MultiPeriodSchemeID            `json:"id"`
	Label     string                         `json:"label"`
	SchemeIDs []ExtendedReproductionSchemeID `json:"scheme_ids"`
}

// CompositionShift records the organic composition c/v (in basis points) for
// both departments and the social average across two consecutive periods.
type CompositionShift struct {
	ID                   CompositionShiftID  `json:"id"`
	MultiPeriodID        MultiPeriodSchemeID `json:"multi_period_id"`
	CycleNumber          int64               `json:"cycle_number"`
	DeptICompositionBps  int64               `json:"dept_i_composition_bps"`
	DeptIICompositionBps int64               `json:"dept_ii_composition_bps"`
	SocialCompositionBps int64               `json:"social_composition_bps"`
}

// ExtendedMoneyRequirement captures the additional money needed to circulate
// a growing commodity mass during an accumulation cycle.
type ExtendedMoneyRequirement struct {
	ID                   ExtendedMoneyRequirementID   `json:"id"`
	SchemeID             ExtendedReproductionSchemeID `json:"scheme_id"`
	BaseMoneyPence       int64                        `json:"base_money_pence"`
	AdditionalMoneyPence int64                        `json:"additional_money_pence"`
	TotalMoneyPence      int64                        `json:"total_money_pence"`
}

// DepartmentIGrowthLead records the difference in growth between the two
// departments over two consecutive periods. The lead is a result of the opening
// magnitudes and of the rate in Dept I, not a condition of the scheme: in the
// first year Dept I leads in Marx's first illustration and Dept II in his
// second, and from the second year both grow equally, up to rounding.
type DepartmentIGrowthLead struct {
	ID              DepartmentIGrowthLeadID `json:"id"`
	MultiPeriodID   MultiPeriodSchemeID     `json:"multi_period_id"`
	CycleNumber     int64                   `json:"cycle_number"`
	DeptIGrowthBps  int64                   `json:"dept_i_growth_bps"`
	DeptIIGrowthBps int64                   `json:"dept_ii_growth_bps"`
	// LeadBps is DeptIGrowthBps − DeptIIGrowthBps, negative when Dept II grew
	// faster.
	LeadBps int64 `json:"lead_bps"`
	// LeadConfirmed is true when Dept I grew faster in this year.
	LeadConfirmed bool `json:"lead_confirmed"`
}

// ExtendedYear is the reckoning of one year of accumulation.
type ExtendedYear struct {
	ReinvestmentI  Reinvestment
	ReinvestmentII Reinvestment
	// Next is the scheme after the year: both departments advanced, the derived
	// rate of Dept II, the verdict on the year and the raised tick count.
	Next ExtendedReproductionScheme
}

// --- Pure domain functions --------------------------------------------------

// ComputeExtendedBalance returns true iff the extended reproduction keystone
// equation holds:
//
//	I.v + reinvestI.DeltaVariablePence + reinvestI.ConsumedSurplusPence
//	  == II.c + reinvestII.DeltaConstantPence
//
// This ensures Dept II can absorb all of Dept I's wage and consumption
// output while replacing its worn-out constant capital.
func ComputeExtendedBalance(deptI, deptII DepartmentalCapital, reinvestI, reinvestII Reinvestment) bool {
	lhs := deptI.VariablePence + reinvestI.DeltaVariablePence + reinvestI.ConsumedSurplusPence
	rhs := deptII.ConstantPence + reinvestII.DeltaConstantPence
	return lhs == rhs
}

// ComputeReinvestment splits dept.SurplusPence into Δc, Δv, and consumed
// surplus according to accumulationRateBps (basis points; 5000 = 50%).
//
// The composition of the department determines the c:v split of the reinvested
// amount. Both shares are rounded half up, as Marx does (500 at 5 : 1 gives
// 417c + 83v):
//
//	reinvestedTotal      = SurplusPence * accumulationRateBps / 10000
//	DeltaConstantPence   = reinvestedTotal * ConstantPence / (ConstantPence + VariablePence)
//	DeltaVariablePence   = reinvestedTotal - DeltaConstantPence
//	ConsumedSurplusPence = SurplusPence - reinvestedTotal
//
// Returns ErrNegativeAccumulationRate if rate < 0.
// Returns ErrAccumulationRateExceeds100Pct if rate > 10000.
func ComputeReinvestment(dept DepartmentalCapital, accumulationRateBps int64) (Reinvestment, error) {
	if accumulationRateBps < 0 {
		return Reinvestment{}, ErrNegativeAccumulationRate
	}
	if accumulationRateBps > 10000 {
		return Reinvestment{}, ErrAccumulationRateExceeds100Pct
	}
	return splitSurplus(dept, mulDivHalfUp(dept.SurplusPence, accumulationRateBps, 10000)), nil
}

// DeriveReinvestmentII returns what Dept II accumulates in a year, given what
// Dept I accumulates. Dept II buys the means of production that the workers and
// capitalists of Dept I exchange for articles of consumption beyond the
// replacement of IIc, and adds variable capital in its own composition:
//
//	Δc = I(v + Δv + consumed_s) − IIc
//	Δv = Δc * IIv / IIc
//
// Marx takes Δc in two parts, I(v + consumed_s) − IIc and then ΔvI, and rounds
// the Δv of each part half up (14 + 17 = 31 in his second illustration, where a
// single step gives 30). If the first part is negative and the whole is not,
// it is reckoned in one step.
//
// If the need is negative, Dept II accumulates nothing. If Δc + Δv would exceed
// its surplus-value, it accumulates all of it, divided by its own composition.
// ComputeExtendedBalance then shows the year as unbalanced.
func DeriveReinvestmentII(deptI, deptII DepartmentalCapital, rI Reinvestment) Reinvestment {
	first := deptI.VariablePence + rI.ConsumedSurplusPence - deptII.ConstantPence
	need := first + rI.DeltaVariablePence
	if need <= 0 || deptII.SurplusPence <= 0 {
		return splitSurplus(deptII, 0)
	}
	parts := [2]int64{first, rI.DeltaVariablePence}
	if first < 0 {
		parts = [2]int64{need, 0}
	}
	left := deptII.SurplusPence - need
	var deltaV int64
	for _, part := range parts {
		dv := mulDivHalfUp(part, deptII.VariablePence, deptII.ConstantPence)
		if dv > left {
			return splitSurplus(deptII, deptII.SurplusPence)
		}
		left -= dv
		deltaV += dv
	}
	if left < 0 {
		return splitSurplus(deptII, deptII.SurplusPence)
	}
	return Reinvestment{
		ID:                   NewReinvestmentID(),
		Department:           deptII.Department,
		DeltaConstantPence:   need,
		DeltaVariablePence:   deltaV,
		ConsumedSurplusPence: left,
	}
}

// ComputeAccumulationRateBps returns (Δc + Δv) / s in basis points, rounded
// half up. Returns 0 if there is no surplus-value.
func ComputeAccumulationRateBps(r Reinvestment) int64 {
	reinvested := r.DeltaConstantPence + r.DeltaVariablePence
	return mulDivHalfUp(reinvested, 10000, reinvested+r.ConsumedSurplusPence)
}

// AdvanceExtendedYear reckons one year of accumulation of s: Dept I accumulates
// at its own rate and Dept II as far as Dept I needs it. The balance is judged
// on the departments before accumulation plus one increment. Both stores use
// this function, so that they cannot differ.
//
// Returns ErrExtendedImbalance if a department is missing, the errors of
// ComputeReinvestment for an invalid rate of Dept I, and ErrCapitalOverflow if
// the two advanced departments together would not fit in int64.
func AdvanceExtendedYear(s ExtendedReproductionScheme) (ExtendedYear, error) {
	if s.DepartmentI == nil || s.DepartmentII == nil {
		return ExtendedYear{}, ErrExtendedImbalance
	}
	rI, err := ComputeReinvestment(*s.DepartmentI, s.AccumulationRateIBps)
	if err != nil {
		return ExtendedYear{}, err
	}
	rII := DeriveReinvestmentII(*s.DepartmentI, *s.DepartmentII, rI)

	cycle := s.TickCount + 1
	rI.SchemeID, rI.CycleNumber = s.ID, cycle
	rII.SchemeID, rII.CycleNumber = s.ID, cycle

	nextI := ComputeNextPeriodCapital(*s.DepartmentI, rI)
	nextII := ComputeNextPeriodCapital(*s.DepartmentII, rII)
	// ComputeNextPeriodCapital saturates at math.MaxInt64. Refuse the year
	// rather than store a capital that is no longer the accumulated one.
	if satAdd(nextI.TotalPence, nextII.TotalPence) == math.MaxInt64 {
		return ExtendedYear{}, ErrCapitalOverflow
	}

	next := s
	next.DepartmentI = &nextI
	next.DepartmentII = &nextII
	next.AccumulationRateIIBps = ComputeAccumulationRateBps(rII)
	next.IsBalanced = ComputeExtendedBalance(*s.DepartmentI, *s.DepartmentII, rI, rII)
	next.TickCount = cycle
	return ExtendedYear{ReinvestmentI: rI, ReinvestmentII: rII, Next: next}, nil
}

// MaxProjectionYears bounds ProjectExtendedYears.
const MaxProjectionYears = 50

// ProjectExtendedYears reckons years successive years from initial, each as a
// new scheme, and leaves initial as it is. The Next of each year holds the
// capital after it, with the verdict and the rate of Dept II for that year, as
// a tick would have left it.
//
// Returns ErrProjectionLength and the errors of AdvanceExtendedYear.
func ProjectExtendedYears(initial ExtendedReproductionScheme, years int64) ([]ExtendedYear, error) {
	if years < 1 || years > MaxProjectionYears {
		return nil, ErrProjectionLength
	}
	out := make([]ExtendedYear, 0, years)
	current := initial
	for range years {
		y, err := AdvanceExtendedYear(current)
		if err != nil {
			return nil, err
		}
		id := NewExtendedReproductionSchemeID()
		y.Next.ID = id
		y.Next.Period = fmt.Sprintf("Year %d", y.Next.TickCount+1)
		for _, d := range []*DepartmentalCapital{y.Next.DepartmentI, y.Next.DepartmentII} {
			d.ID = NewDepartmentalCapitalID()
			d.SchemeID = SimpleReproductionSchemeID(id)
		}
		y.ReinvestmentI.SchemeID = id
		y.ReinvestmentII.SchemeID = id
		out = append(out, y)
		current = y.Next
	}
	return out, nil
}

// ComputeNextPeriodCapital advances dept by one accumulation cycle using r.
//
//	New constant = ConstantPence + DeltaConstantPence
//	New variable = VariablePence + DeltaVariablePence
//	New surplus at same rate: surplus_rate_bps = surplusrate.BasisPoints(s, v)
//	  NewSurplus = NewVariable * surplus_rate_bps / 10000, rounded half up
//	New total = NewConstant + NewVariable + NewSurplus
//
// The ID and SchemeID are preserved from dept. A magnitude beyond int64 becomes
// math.MaxInt64.
func ComputeNextPeriodCapital(dept DepartmentalCapital, r Reinvestment) DepartmentalCapital {
	newC := satAdd(dept.ConstantPence, r.DeltaConstantPence)
	newV := satAdd(dept.VariablePence, r.DeltaVariablePence)
	surplusRateBps, err := surplusrate.BasisPoints(dept.SurplusPence, dept.VariablePence)
	if err != nil {
		surplusRateBps = 0 // no variable capital, no surplus-value
	}
	newS := mulDivHalfUp(newV, surplusRateBps, surplusrate.BasisPointsPerUnit)
	return DepartmentalCapital{
		ID:               dept.ID,
		SchemeID:         dept.SchemeID,
		Department:       dept.Department,
		ConstantPence:    newC,
		VariablePence:    newV,
		SurplusPence:     newS,
		TotalPence:       satAdd(satAdd(newC, newV), newS),
		TurnoverNumberBP: dept.TurnoverNumberBP,
	}
}

// ComputeCompositionBps returns the organic composition c/v in basis points,
// rounded half up.
// Returns 0 if VariablePence == 0.
func ComputeCompositionBps(dept DepartmentalCapital) int64 {
	return mulDivHalfUp(dept.ConstantPence, 10000, dept.VariablePence)
}

// ComputeSocialCompositionBps returns the composition of the social capital,
// Σc / Σv, in basis points: each department counts by the capital it holds. A
// nil department contributes nothing.
func ComputeSocialCompositionBps(deptI, deptII *DepartmentalCapital) int64 {
	var social DepartmentalCapital
	for _, d := range []*DepartmentalCapital{deptI, deptII} {
		if d != nil {
			social.ConstantPence = satAdd(social.ConstantPence, d.ConstantPence)
			social.VariablePence = satAdd(social.VariablePence, d.VariablePence)
		}
	}
	return ComputeCompositionBps(social)
}

// ComputeGrowthBps returns (curr.TotalPence - prev.TotalPence) * 10000 / prev.TotalPence
// in basis points, rounded half up (half away from zero for a fall). Returns 0
// if prev.TotalPence == 0.
func ComputeGrowthBps(prev, curr DepartmentalCapital) int64 {
	if curr.TotalPence < prev.TotalPence {
		return -mulDivHalfUp(prev.TotalPence-curr.TotalPence, 10000, prev.TotalPence)
	}
	return mulDivHalfUp(curr.TotalPence-prev.TotalPence, 10000, prev.TotalPence)
}

// ComputeGrowthLead compares the growth of the two departments from prev to
// curr. A department missing in either scheme counts as no growth.
func ComputeGrowthLead(prev, curr ExtendedReproductionScheme) DepartmentIGrowthLead {
	var growthI, growthII int64
	if prev.DepartmentI != nil && curr.DepartmentI != nil {
		growthI = ComputeGrowthBps(*prev.DepartmentI, *curr.DepartmentI)
	}
	if prev.DepartmentII != nil && curr.DepartmentII != nil {
		growthII = ComputeGrowthBps(*prev.DepartmentII, *curr.DepartmentII)
	}
	return DepartmentIGrowthLead{
		ID:              NewDepartmentIGrowthLeadID(),
		DeptIGrowthBps:  growthI,
		DeptIIGrowthBps: growthII,
		LeadBps:         growthI - growthII,
		LeadConfirmed:   growthI > growthII,
	}
}

// ComputeExtendedMoneyRequirement computes the money-stock needed to circulate
// the commodity mass after the next year of accumulation, at an unchanged
// velocity. baseMoneyPence is the stock that circulates the product of both
// departments as it stands, and the stock grows in the same proportion as the
// product, rounded half up:
//
//	AdditionalMoney = baseMoneyPence * (nextProduct - product) / product
//	TotalMoney = baseMoneyPence + AdditionalMoney
//
// Returns the errors of AdvanceExtendedYear, and ErrCapitalOverflow if the
// total does not fit.
func ComputeExtendedMoneyRequirement(s ExtendedReproductionScheme, baseMoneyPence int64) (ExtendedMoneyRequirement, error) {
	year, err := AdvanceExtendedYear(s)
	if err != nil {
		return ExtendedMoneyRequirement{}, err
	}
	product := satAdd(s.DepartmentI.TotalPence, s.DepartmentII.TotalPence)
	next := year.Next.DepartmentI.TotalPence + year.Next.DepartmentII.TotalPence
	additional := mulDivHalfUp(baseMoneyPence, next-product, product)
	total := satAdd(baseMoneyPence, additional)
	if total == math.MaxInt64 {
		return ExtendedMoneyRequirement{}, ErrCapitalOverflow
	}
	return ExtendedMoneyRequirement{
		ID:                   NewExtendedMoneyRequirementID(),
		SchemeID:             s.ID,
		BaseMoneyPence:       baseMoneyPence,
		AdditionalMoneyPence: additional,
		TotalMoneyPence:      total,
	}, nil
}

// --- helpers ----------------------------------------------------------------

// splitSurplus divides reinvested between c and v in the composition of dept,
// rounding Δc half up; the rest of the surplus-value is consumed.
func splitSurplus(dept DepartmentalCapital, reinvested int64) Reinvestment {
	deltaC := mulDivHalfUp(reinvested, dept.ConstantPence, dept.ConstantPence+dept.VariablePence)
	return Reinvestment{
		ID:                   NewReinvestmentID(),
		Department:           dept.Department,
		DeltaConstantPence:   deltaC,
		DeltaVariablePence:   reinvested - deltaC,
		ConsumedSurplusPence: dept.SurplusPence - reinvested,
	}
}

// mulDivHalfUp returns a*b/d rounded half up. The product is held in 128 bits,
// so it cannot overflow; a quotient beyond int64 becomes math.MaxInt64. Returns
// 0 unless all three are positive.
func mulDivHalfUp(a, b, d int64) int64 {
	if a <= 0 || b <= 0 || d <= 0 {
		return 0
	}
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(d)/2, 0)
	hi += carry
	if hi >= uint64(d) {
		return math.MaxInt64
	}
	q, _ := bits.Div64(hi, lo, uint64(d))
	if q > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(q)
}

// satAdd returns a+b for non-negative operands, or math.MaxInt64 if the sum does
// not fit.
func satAdd(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}

// newExtendedReproHexID returns a 24-character lowercase hex string (96 bits).
func newExtendedReproHexID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}
