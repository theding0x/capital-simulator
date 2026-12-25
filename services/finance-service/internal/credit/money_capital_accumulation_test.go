package credit

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// ── Fixtures from Capital Vol. III Ch. 26 ────────────────────────────────────
//
// Marx observes the accumulation of money-capital across the industrial cycle:
// post-1847 inactivity (stagnation, abundant loanable funds, low rate), the
// revival phase (demand rising, rate moderate), and the 1847 crisis peak (bank
// rate 7-10% in November 1847; acute demand for means of payment).
//
// Marx gives directions, not figures, for the growth of money-capital and of
// real capital. Every growth rate below is ILLUSTRATIVE; only the sign pattern
// (opposite directions through the cycle, coinciding in revival) is the
// chapter's thesis, and the interest rates of the crisis are Marx's.

// fixtureInactivity returns the post-1847 inactivity observation.
func fixtureInactivity(t *testing.T) MoneyCapitalAccumulation {
	t.Helper()
	obs := InterestCycleObservation{
		Phase:          PhaseInactivity,
		InterestRateBP: 100,
		Period:         "post-1847 inactivity",
	}
	supply := LoanableCapitalSupply{Amount: 5_000_000, Abundant: true}
	idle := IdleIndustrialCapital{Amount: 2_000_000, Description: "idle cotton-mill capital"}
	gap := AccumulationGap{MoneyGrowthBP: 300, RealGrowthBP: -200, Description: "money-capital accumulates while productive capital contracts"}
	mca, err := NewMoneyCapitalAccumulation("Post-1847 Inactivity", obs, supply, idle, gap, "post-crisis stagnation; loanable money piles up")
	if err != nil {
		t.Fatalf("fixtureInactivity: %v", err)
	}
	return mca
}

// fixtureRevival returns the revival-phase observation.
func fixtureRevival(t *testing.T) MoneyCapitalAccumulation {
	t.Helper()
	obs := InterestCycleObservation{
		Phase:          PhaseRevival,
		InterestRateBP: 300,
		Period:         "revival 1850s",
	}
	supply := LoanableCapitalSupply{Amount: 4_000_000, Abundant: true}
	idle := IdleIndustrialCapital{Amount: 500_000, Description: "partially re-engaged capital"}
	gap := AccumulationGap{MoneyGrowthBP: 400, RealGrowthBP: 300, Description: "gap narrows as productive capital re-activates"}
	mca, err := NewMoneyCapitalAccumulation("Revival Phase", obs, supply, idle, gap, "rising demand, moderate rate")
	if err != nil {
		t.Fatalf("fixtureRevival: %v", err)
	}
	return mca
}

// fixtureCrisis returns the 1847 crisis peak observation (illustrative growths).
func fixtureCrisis(t *testing.T) MoneyCapitalAccumulation {
	t.Helper()
	obs := InterestCycleObservation{
		Phase:          PhaseCrisis,
		InterestRateBP: 1000,
		Period:         "1847 crisis",
	}
	supply := LoanableCapitalSupply{Amount: 500_000, Abundant: false}
	idle := IdleIndustrialCapital{Amount: 0, Description: "no idle capital — all scrambling for means of payment"}
	gap := AccumulationGap{MoneyGrowthBP: -500, RealGrowthBP: -300, Description: "loanable money-capital contracts and real capital is depreciated"}
	mca, err := NewMoneyCapitalAccumulation("Crisis Peak 1847", obs, supply, idle, gap, "acute demand; rate spikes to 10%")
	if err != nil {
		t.Fatalf("fixtureCrisis: %v", err)
	}
	return mca
}

// ── NewMoneyCapitalAccumulation happy paths ───────────────────────────────────

func TestNewMoneyCapitalAccumulation_Inactivity(t *testing.T) {
	t.Parallel()
	mca := fixtureInactivity(t)
	if mca.CycleObservation.Phase != PhaseInactivity {
		t.Errorf("Phase: got %d, want %d", mca.CycleObservation.Phase, PhaseInactivity)
	}
	if mca.CycleObservation.InterestRateBP != 100 {
		t.Errorf("InterestRateBP: got %d, want 100", mca.CycleObservation.InterestRateBP)
	}
	if !mca.LoanableSupply.Abundant {
		t.Error("LoanableSupply.Abundant must be true in inactivity")
	}
	if mca.IdleCapital.Amount != 2_000_000 {
		t.Errorf("IdleCapital.Amount: got %d, want 2000000", mca.IdleCapital.Amount)
	}
	if mca.Gap.GapBP != 500 {
		t.Errorf("Gap.GapBP: got %d, want 500", mca.Gap.GapBP)
	}
	// ID and CreatedAt must be zero — store assigns them.
	if !mca.ID.IsZero() {
		t.Error("ID must be zero before store persists")
	}
}

func TestNewMoneyCapitalAccumulation_Revival(t *testing.T) {
	t.Parallel()
	mca := fixtureRevival(t)
	if mca.CycleObservation.Phase != PhaseRevival {
		t.Errorf("Phase: got %d, want %d", mca.CycleObservation.Phase, PhaseRevival)
	}
	if mca.CycleObservation.InterestRateBP != 300 {
		t.Errorf("InterestRateBP: got %d, want 300", mca.CycleObservation.InterestRateBP)
	}
	if !mca.LoanableSupply.Abundant {
		t.Error("LoanableSupply.Abundant must be true in revival")
	}
}

func TestNewMoneyCapitalAccumulation_Crisis(t *testing.T) {
	t.Parallel()
	mca := fixtureCrisis(t)
	if mca.CycleObservation.Phase != PhaseCrisis {
		t.Errorf("Phase: got %d, want %d", mca.CycleObservation.Phase, PhaseCrisis)
	}
	if mca.CycleObservation.InterestRateBP != 1000 {
		t.Errorf("InterestRateBP: got %d, want 1000", mca.CycleObservation.InterestRateBP)
	}
	if mca.LoanableSupply.Abundant {
		t.Error("LoanableSupply.Abundant must be false in crisis")
	}
	if mca.IdleCapital.Amount != 0 {
		t.Errorf("IdleCapital.Amount: got %d, want 0", mca.IdleCapital.Amount)
	}
	if mca.Gap.GapBP != -200 {
		t.Errorf("Gap.GapBP: got %d, want -200", mca.Gap.GapBP)
	}
	// Spec fixture "Crisis peak 1847": RealCapitalExpanding=false (#601, R-8bdd76).
	if mca.Gap.RealCapitalExpanding() {
		t.Error("real capital must not be expanding at the crisis peak")
	}
}

// ── Invariant failures ────────────────────────────────────────────────────────

func TestNewMoneyCapitalAccumulation_InvalidPhase(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: 99, InterestRateBP: 100}
	supply := LoanableCapitalSupply{Amount: 100}
	idle := IdleIndustrialCapital{Amount: 0}
	gap := AccumulationGap{GapBP: 0}
	_, err := NewMoneyCapitalAccumulation("bad", obs, supply, idle, gap, "")
	if err != ErrInvalidCyclePhase {
		t.Errorf("got %v, want ErrInvalidCyclePhase", err)
	}
}

func TestNewMoneyCapitalAccumulation_NegativeInterestRate(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: PhaseInactivity, InterestRateBP: -1}
	supply := LoanableCapitalSupply{Amount: 100}
	idle := IdleIndustrialCapital{Amount: 0}
	gap := AccumulationGap{GapBP: 0}
	_, err := NewMoneyCapitalAccumulation("bad", obs, supply, idle, gap, "")
	if err != ErrNegativeInterestRate {
		t.Errorf("got %v, want ErrNegativeInterestRate", err)
	}
}

func TestNewMoneyCapitalAccumulation_NegativeIdle(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: PhaseInactivity, InterestRateBP: 100}
	supply := LoanableCapitalSupply{Amount: 100}
	idle := IdleIndustrialCapital{Amount: -1}
	gap := AccumulationGap{GapBP: 0}
	_, err := NewMoneyCapitalAccumulation("bad", obs, supply, idle, gap, "")
	if err != ErrNegativeIdleAmount {
		t.Errorf("got %v, want ErrNegativeIdleAmount", err)
	}
}

func TestNewMoneyCapitalAccumulation_NegativeLoanableAmount(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: PhaseInactivity, InterestRateBP: 100}
	supply := LoanableCapitalSupply{Amount: -1}
	idle := IdleIndustrialCapital{Amount: 0}
	gap := AccumulationGap{GapBP: 0}
	_, err := NewMoneyCapitalAccumulation("bad", obs, supply, idle, gap, "")
	if err != ErrNegativeIdleAmount {
		t.Errorf("got %v, want ErrNegativeIdleAmount", err)
	}
}

// ── NewMoneyCapitalAccumulationID ─────────────────────────────────────────────

func TestNewMoneyCapitalAccumulationID_Format(t *testing.T) {
	t.Parallel()
	id := NewMoneyCapitalAccumulationID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
}

func TestNewMoneyCapitalAccumulationID_Unique(t *testing.T) {
	t.Parallel()
	a := NewMoneyCapitalAccumulationID()
	b := NewMoneyCapitalAccumulationID()
	if a == b {
		t.Error("two IDs must not be equal")
	}
}

func TestMoneyCapitalAccumulationID_IsZero(t *testing.T) {
	t.Parallel()
	var id MoneyCapitalAccumulationID
	if !id.IsZero() {
		t.Error("zero value must be zero")
	}
	id = NewMoneyCapitalAccumulationID()
	if id.IsZero() {
		t.Error("fresh ID must not be zero")
	}
}

// ── ClassifyAccumulation ──────────────────────────────────────────────────────

func TestClassifyAccumulation_AllPhases(t *testing.T) {
	t.Parallel()
	cases := []struct {
		phase IndustrialCyclePhase
		want  string
	}{
		{PhaseInactivity, "post-crisis idle: loanable money abundant, low demand, depressed rate"},
		{PhaseRevival, "revival: loanable money still abundant, rising demand, moderate rate"},
		{PhaseProsperity, "prosperity: low rate of interest, abundant credit; the rise of interest that follows separates prosperity from its reverse"},
		{PhaseOverproduction, "overproduction: credit fully extended, rate high"},
		{PhaseCrisis, "crisis: acute demand for means of payment, rate peaks"},
	}
	for _, tc := range cases {
		obs := InterestCycleObservation{Phase: tc.phase}
		got := ClassifyAccumulation(obs, AccumulationGap{})
		if got != tc.want {
			t.Errorf("phase %d: got %q, want %q", tc.phase, got, tc.want)
		}
	}
}

func TestClassifyAccumulation_InvalidPhase(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: 99}
	got := ClassifyAccumulation(obs, AccumulationGap{})
	if got != "unknown phase" {
		t.Errorf("got %q, want %q", got, "unknown phase")
	}
}

// TestClassifyAccumulation_ProsperityIsLowRate: Ch. 22 has "a low rate of
// interest generally corresponds to periods of prosperity or extra profit, a
// rise in interest separates prosperity and its reverse", and Ch. 26 glosses
// Overstone's low-rate years 1844-45 as a period of prosperity (R-f468fb).
// The classification therefore must not call prosperity a phase of rising rates.
func TestClassifyAccumulation_ProsperityIsLowRate(t *testing.T) {
	t.Parallel()
	got := ClassifyAccumulation(InterestCycleObservation{Phase: PhaseProsperity}, AccumulationGap{})
	if !strings.Contains(got, "low rate of interest") {
		t.Errorf("prosperity must be the low-rate phase, got %q", got)
	}
	if strings.Contains(got, "rate rising above average") {
		t.Errorf("prosperity must not be described as a rising-rate phase, got %q", got)
	}
	// Overproduction keeps its rate-rising character (the rise that follows prosperity).
	over := ClassifyAccumulation(InterestCycleObservation{Phase: PhaseOverproduction}, AccumulationGap{})
	if !strings.Contains(over, "rate high") {
		t.Errorf("overproduction must keep a high rate, got %q", over)
	}
}

// ── AccumulationGap (R-c17046) ────────────────────────────────────────────────

// TestNewAccumulationGap_Derived: the gap is money growth minus real growth.
func TestNewAccumulationGap_Derived(t *testing.T) {
	t.Parallel()
	cases := []struct {
		money, real, want int64
	}{
		{300, -200, 500}, // illustrative: money grows, real contracts
		{400, 300, 100},  // illustrative: both grow, money a little faster
		{-500, 300, -800},
		{0, 0, 0},
	}
	for _, tc := range cases {
		g := NewAccumulationGap(tc.money, tc.real, "")
		if g.GapBP != tc.want {
			t.Errorf("NewAccumulationGap(%d, %d).GapBP = %d, want %d", tc.money, tc.real, g.GapBP, tc.want)
		}
	}
}

// TestAccumulationGap_RevivalCoincides: revival is the one phase in which the
// accumulation of money-capital and real accumulation coincide (illustrative
// magnitudes); the gap is then not a divergence.
func TestAccumulationGap_RevivalCoincides(t *testing.T) {
	t.Parallel()
	g := fixtureRevival(t).Gap
	if g.Divergent() {
		t.Errorf("revival: both growths positive (%d, %d), want not divergent", g.MoneyGrowthBP, g.RealGrowthBP)
	}
	if !g.RealCapitalExpanding() {
		t.Error("revival: real capital must be expanding")
	}
}

// TestAccumulationGap_InactivityDiverges: loanable money piles up while
// production is contracted; the two accumulations run in opposite directions.
func TestAccumulationGap_InactivityDiverges(t *testing.T) {
	t.Parallel()
	g := fixtureInactivity(t).Gap
	if !g.Divergent() {
		t.Errorf("inactivity: money %d, real %d, want divergent", g.MoneyGrowthBP, g.RealGrowthBP)
	}
	if g.RealCapitalExpanding() {
		t.Error("inactivity: real capital must not be expanding")
	}
	if g.GapBP != 500 {
		t.Errorf("GapBP = %d, want 500", g.GapBP)
	}
}

// TestAccumulationGap_ZeroGrowthIsNotDivergence: a zero on either side is no
// opposition of directions.
func TestAccumulationGap_ZeroGrowthIsNotDivergence(t *testing.T) {
	t.Parallel()
	if NewAccumulationGap(300, 0, "").Divergent() || NewAccumulationGap(0, -300, "").Divergent() {
		t.Error("a zero growth rate must not count as divergence")
	}
}

// TestNewMoneyCapitalAccumulation_IgnoresCallerGapBP: the gap is derived from
// the two growth rates; a caller-supplied GapBP is discarded.
func TestNewMoneyCapitalAccumulation_IgnoresCallerGapBP(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: PhaseRevival, InterestRateBP: 300}
	gap := AccumulationGap{MoneyGrowthBP: 400, RealGrowthBP: 300, GapBP: 9999}
	mca, err := NewMoneyCapitalAccumulation("x", obs, LoanableCapitalSupply{}, IdleIndustrialCapital{}, gap, "")
	if err != nil {
		t.Fatal(err)
	}
	if mca.Gap.GapBP != 100 {
		t.Errorf("Gap.GapBP = %d, want 100 (derived), not the caller's 9999", mca.Gap.GapBP)
	}
}

// TestClassifyAccumulation_ReportsDivergence: the classification uses the gap
// it is given instead of discarding it.
func TestClassifyAccumulation_ReportsDivergence(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: PhaseInactivity}
	if got := ClassifyAccumulation(obs, fixtureInactivity(t).Gap); !strings.HasSuffix(got, "(money-capital and real accumulation diverge)") {
		t.Errorf("divergent gap not reported: %q", got)
	}
	rev := InterestCycleObservation{Phase: PhaseRevival}
	if got := ClassifyAccumulation(rev, fixtureRevival(t).Gap); !strings.HasSuffix(got, "(both expand together, as in revival)") {
		t.Errorf("coinciding gap not reported: %q", got)
	}
	if got := ClassifyAccumulation(rev, AccumulationGap{}); strings.Contains(got, "(") {
		t.Errorf("no gap, no qualification expected: %q", got)
	}
}

// TestNewMoneyCapitalAccumulation_GrowthOutOfRange: growth rates beyond
// +/-MaxGrowthBP are refused so GapBP cannot overflow; the bound itself is fine.
func TestNewMoneyCapitalAccumulation_GrowthOutOfRange(t *testing.T) {
	t.Parallel()
	obs := InterestCycleObservation{Phase: PhaseInactivity, InterestRateBP: 100}
	cases := []struct{ money, real int64 }{
		{math.MaxInt64, -math.MaxInt64},
		{MaxGrowthBP + 1, 0},
		{0, -MaxGrowthBP - 1},
	}
	for _, tc := range cases {
		_, err := NewMoneyCapitalAccumulation("x", obs, LoanableCapitalSupply{}, IdleIndustrialCapital{},
			AccumulationGap{MoneyGrowthBP: tc.money, RealGrowthBP: tc.real}, "")
		if !errors.Is(err, ErrGrowthOutOfRange) {
			t.Errorf("(%d, %d): got %v, want ErrGrowthOutOfRange", tc.money, tc.real, err)
		}
	}
	a, err := NewMoneyCapitalAccumulation("x", obs, LoanableCapitalSupply{}, IdleIndustrialCapital{},
		AccumulationGap{MoneyGrowthBP: MaxGrowthBP, RealGrowthBP: -MaxGrowthBP}, "")
	if err != nil {
		t.Fatalf("bound itself must be accepted: %v", err)
	}
	if a.Gap.GapBP != 2*MaxGrowthBP || !a.Gap.Divergent() {
		t.Errorf("GapBP = %d, divergent = %v", a.Gap.GapBP, a.Gap.Divergent())
	}
}
