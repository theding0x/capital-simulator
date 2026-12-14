package credit

import (
	"testing"
)

// ── Fixtures from Capital Vol. III Ch. 30 ────────────────────────────────────
//
// Marx contrasts the accumulation of money-capital with the accumulation of real
// capital. The 1847 crisis is the paradigm: commercial credit collapses not from
// a shortage of money but because returns are blocked (commodities will not sell)
// and mutual confidence evaporates. The revival case is the mirror image, where
// the two accumulations advance together. The cotton→yarn→cloth chain of bills is
// his illustration of commercial credit as the foundation of the credit system.
//
// Provenance of the magnitudes (R-b0d64d, R-a3d7dc). From the text: production
// in the English industrial districts "reduced by one-third after the crisis of
// 1847", hence the -3333 bp post-crisis real-capital figure (10000/3, exact to
// the basis point). Every other magnitude in this file (the +-800/600/400/450 bp
// growth rates, the reserve capitals and the TotalBillsAmount) is ILLUSTRATIVE:
// Ch. 30 states no such figures and none is attributed to Marx.

// fixtureCrisis1847 returns the 1847 crisis observation: credit suddenly stops,
// commercial credit contracts, the cause is blocked returns + lost confidence
// (not money scarcity), and loan capital collapses together with real capital:
// "a superabundance of idle industrial capital appears side by side with an
// almost absolute absence of loan capital". Magnitudes are illustrative.
func fixtureCrisis1847(t *testing.T) RealCapitalAccumulation {
	t.Helper()
	corr := AccumulationCorrespondence{
		MoneyCapitalGrowthBP: -800, // illustrative
		RealCapitalGrowthBP:  -600, // illustrative
		Corresponds:          false,
		Explanation:          "credit stops; idle industrial capital beside an almost absolute absence of loan capital",
	}
	limit := CreditLimit{ReserveCapital: 500_000, Description: "Bank of England banking reserve (illustrative magnitude)"}
	a, err := NewRealCapitalAccumulation(
		"Crisis 1847",
		PhaseCrisis,
		corr,
		limit,
		true,  // commercial credit contracts
		false, // cause is NOT money scarcity
		"blocked returns and lost confidence contract commercial credit",
	)
	if err != nil {
		t.Fatalf("fixtureCrisis1847: %v", err)
	}
	return a
}

// fixturePostCrisis1847 returns the stagnation that follows the crisis: loan
// capital lies idle in great quantities while production is curtailed by one-third
// (Ch. 30). Phase is PhaseInactivity, where the text places the superabundance of
// money. The +800 bp money-capital growth is illustrative; the one-third
// contraction of production is Marx's.
func fixturePostCrisis1847(t *testing.T) RealCapitalAccumulation {
	t.Helper()
	corr := AccumulationCorrespondence{
		MoneyCapitalGrowthBP: 800,   // illustrative
		RealCapitalGrowthBP:  -3333, // production reduced by one-third
		Corresponds:          false,
		Explanation:          "loan capital lies idle in great quantities while production is curtailed by one-third",
	}
	limit := CreditLimit{ReserveCapital: 50_000_000, Description: "illustrative reserve of the stagnation phase"}
	a, err := NewRealCapitalAccumulation("Post-crisis stagnation 1847-48", PhaseInactivity, corr, limit,
		false, false, "great superabundance of money after the crisis; low rate of interest")
	if err != nil {
		t.Fatalf("fixturePostCrisis1847: %v", err)
	}
	return a
}

// fixtureCh30Revival returns a revival observation where the two accumulations align.
func fixtureCh30Revival(t *testing.T) RealCapitalAccumulation {
	t.Helper()
	corr := AccumulationCorrespondence{
		MoneyCapitalGrowthBP: 400,
		RealCapitalGrowthBP:  450,
		Corresponds:          true,
		Explanation:          "loanable funds and productive investment expand together",
	}
	limit := CreditLimit{ReserveCapital: 3_000_000, Description: "ample reserve in the revival phase"}
	a, err := NewRealCapitalAccumulation(
		"Revival",
		PhaseRevival,
		corr,
		limit,
		false, // commercial credit not contracting
		false,
		"money- and real-capital accumulation advance together",
	)
	if err != nil {
		t.Fatalf("fixtureRevival: %v", err)
	}
	return a
}

// ── NewRealCapitalAccumulation happy paths ────────────────────────────────────

func TestNewRealCapitalAccumulation_Crisis1847(t *testing.T) {
	t.Parallel()
	a := fixtureCrisis1847(t)
	if a.Phase != PhaseCrisis {
		t.Errorf("Phase: got %d, want %d", a.Phase, PhaseCrisis)
	}
	if !a.CommercialCreditContracts {
		t.Error("CommercialCreditContracts must be true in 1847")
	}
	if a.CauseIsMoneyScarcity {
		t.Error("CauseIsMoneyScarcity must be false — cause is blocked returns + lost confidence")
	}
	if a.Correspondence.Corresponds {
		t.Error("Correspondence.Corresponds must be false when money-/real-capital growth diverge")
	}
	if a.Correspondence.MoneyCapitalGrowthBP != -800 {
		t.Errorf("MoneyCapitalGrowthBP: got %d, want -800", a.Correspondence.MoneyCapitalGrowthBP)
	}
	if a.Correspondence.RealCapitalGrowthBP != -600 {
		t.Errorf("RealCapitalGrowthBP: got %d, want -600", a.Correspondence.RealCapitalGrowthBP)
	}
	if a.CreditLimit.ReserveCapital != 500_000 {
		t.Errorf("ReserveCapital: got %d, want 500000", a.CreditLimit.ReserveCapital)
	}
	// ID and CreatedAt must be zero — store assigns them.
	if !a.ID.IsZero() {
		t.Error("ID must be zero before store persists")
	}
}

// TestMoneyRealCapital_CrisisHasNoLoanCapital: in the crisis the loan capital
// collapses; it does not pile up (R-b0d64d).
func TestMoneyRealCapital_CrisisHasNoLoanCapital(t *testing.T) {
	t.Parallel()
	a := fixtureCrisis1847(t)
	if a.Correspondence.MoneyCapitalGrowthBP >= 0 {
		t.Errorf("crisis: loan capital must contract, got %d bp", a.Correspondence.MoneyCapitalGrowthBP)
	}
	if a.Correspondence.RealCapitalGrowthBP >= 0 {
		t.Errorf("crisis: real capital must contract, got %d bp", a.Correspondence.RealCapitalGrowthBP)
	}
}

// TestMoneyRealCapital_PostCrisisSuperabundance: the plethora of loan capital
// belongs to the phase after the crisis, with production cut by one-third.
func TestMoneyRealCapital_PostCrisisSuperabundance(t *testing.T) {
	t.Parallel()
	a := fixturePostCrisis1847(t)
	if a.Phase != PhaseInactivity {
		t.Errorf("Phase: got %d, want PhaseInactivity", a.Phase)
	}
	if a.Correspondence.MoneyCapitalGrowthBP <= 0 {
		t.Errorf("post-crisis: loan capital must be superabundant, got %d bp", a.Correspondence.MoneyCapitalGrowthBP)
	}
	if a.Correspondence.RealCapitalGrowthBP != -3333 {
		t.Errorf("RealCapitalGrowthBP: got %d, want -3333 (one-third reduction)", a.Correspondence.RealCapitalGrowthBP)
	}
}

func TestNewRealCapitalAccumulation_Revival(t *testing.T) {
	t.Parallel()
	a := fixtureCh30Revival(t)
	if a.Phase != PhaseRevival {
		t.Errorf("Phase: got %d, want %d", a.Phase, PhaseRevival)
	}
	if a.CommercialCreditContracts {
		t.Error("CommercialCreditContracts must be false in revival")
	}
	if !a.Correspondence.Corresponds {
		t.Error("Correspondence.Corresponds must be true when the two accumulations align")
	}
}

// AccumulationCorrespondence allows the two growth rates to diverge with no
// equality invariant — confirm the constructor does not reject a divergence.
func TestNewRealCapitalAccumulation_DivergenceAllowed(t *testing.T) {
	t.Parallel()
	corr := AccumulationCorrespondence{
		MoneyCapitalGrowthBP: 1000,
		RealCapitalGrowthBP:  -1000,
		Corresponds:          false,
		Explanation:          "extreme divergence",
	}
	limit := CreditLimit{ReserveCapital: 0}
	a, err := NewRealCapitalAccumulation("divergent", PhaseOverproduction, corr, limit, true, false, "")
	if err != nil {
		t.Fatalf("divergence must be allowed: %v", err)
	}
	if a.Correspondence.MoneyCapitalGrowthBP == a.Correspondence.RealCapitalGrowthBP {
		t.Error("growth rates should remain distinct")
	}
}

// ── Invariant failures ────────────────────────────────────────────────────────

func TestNewRealCapitalAccumulation_InvalidPhase(t *testing.T) {
	t.Parallel()
	corr := AccumulationCorrespondence{}
	limit := CreditLimit{ReserveCapital: 0}
	_, err := NewRealCapitalAccumulation("bad", 99, corr, limit, false, false, "")
	if err != ErrInvalidCyclePhase {
		t.Errorf("got %v, want ErrInvalidCyclePhase", err)
	}
}

func TestNewRealCapitalAccumulation_InvalidPhaseZero(t *testing.T) {
	t.Parallel()
	corr := AccumulationCorrespondence{}
	limit := CreditLimit{ReserveCapital: 0}
	_, err := NewRealCapitalAccumulation("bad", 0, corr, limit, false, false, "")
	if err != ErrInvalidCyclePhase {
		t.Errorf("got %v, want ErrInvalidCyclePhase", err)
	}
}

func TestNewRealCapitalAccumulation_NegativeReserve(t *testing.T) {
	t.Parallel()
	corr := AccumulationCorrespondence{}
	limit := CreditLimit{ReserveCapital: -1}
	_, err := NewRealCapitalAccumulation("bad", PhaseInactivity, corr, limit, false, false, "")
	if err != ErrNegativeReserveCapital {
		t.Errorf("got %v, want ErrNegativeReserveCapital", err)
	}
}

// ── CommercialCreditCircuit ───────────────────────────────────────────────────

// The chain is open at both ends: the cotton broker draws on the spinner, the
// spinner on the manufacturer of cotton goods, the manufacturer on the exporter,
// the exporter on the importer (Ch. 30). The 1,000,000 bills amount is illustrative.
func TestNewCommercialCreditCircuit_CottonChain(t *testing.T) {
	t.Parallel()
	stages := []string{"cotton broker", "cotton spinner", "manufacturer of cotton goods", "exporter", "importer"}
	c, err := NewCommercialCreditCircuit(stages, 1_000_000, "cotton broker to importer: ascending chain of bills (illustrative amount)")
	if err != nil {
		t.Fatalf("NewCommercialCreditCircuit: %v", err)
	}
	if c.TotalBillsAmount != 1_000_000 {
		t.Errorf("TotalBillsAmount: got %d, want 1000000", c.TotalBillsAmount)
	}
	if c.StageCount() != 5 {
		t.Errorf("StageCount: got %d, want 5", c.StageCount())
	}
	if c.Stages[0] != "cotton broker" || c.Stages[len(c.Stages)-1] != "importer" {
		t.Errorf("chain must open with the broker and close with the importer, got %v", c.Stages)
	}
}

func TestNewCommercialCreditCircuit_NonPositiveBills(t *testing.T) {
	t.Parallel()
	stages := []string{"spinner", "weaver"}
	if _, err := NewCommercialCreditCircuit(stages, 0, ""); err != ErrNonPositiveBills {
		t.Errorf("zero bills: got %v, want ErrNonPositiveBills", err)
	}
	if _, err := NewCommercialCreditCircuit(stages, -5, ""); err != ErrNonPositiveBills {
		t.Errorf("negative bills: got %v, want ErrNonPositiveBills", err)
	}
}

func TestNewCommercialCreditCircuitID_Format(t *testing.T) {
	t.Parallel()
	id := NewCommercialCreditCircuitID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
}

// ── ReturnFlow ────────────────────────────────────────────────────────────────

func TestNewReturnFlow_OK(t *testing.T) {
	t.Parallel()
	rf, err := NewReturnFlow(30, 30)
	if err != nil {
		t.Fatalf("NewReturnFlow: %v", err)
	}
	if rf.IsBlocked() {
		t.Error("on-time return must not be blocked")
	}
}

func TestNewReturnFlow_Blocked(t *testing.T) {
	t.Parallel()
	rf, err := NewReturnFlow(30, 90)
	if err != nil {
		t.Fatalf("NewReturnFlow: %v", err)
	}
	if !rf.IsBlocked() {
		t.Error("late return must be blocked")
	}
}

func TestNewReturnFlow_Negative(t *testing.T) {
	t.Parallel()
	if _, err := NewReturnFlow(-1, 0); err != ErrNegativeReturnDays {
		t.Errorf("negative expected: got %v, want ErrNegativeReturnDays", err)
	}
	if _, err := NewReturnFlow(0, -1); err != ErrNegativeReturnDays {
		t.Errorf("negative actual: got %v, want ErrNegativeReturnDays", err)
	}
}

// ── RealCapitalAccumulationID ─────────────────────────────────────────────────

func TestNewRealCapitalAccumulationID_Format(t *testing.T) {
	t.Parallel()
	id := NewRealCapitalAccumulationID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
}

func TestNewRealCapitalAccumulationID_Unique(t *testing.T) {
	t.Parallel()
	a := NewRealCapitalAccumulationID()
	b := NewRealCapitalAccumulationID()
	if a == b {
		t.Error("two IDs must not be equal")
	}
}

func TestRealCapitalAccumulationID_IsZero(t *testing.T) {
	t.Parallel()
	var id RealCapitalAccumulationID
	if !id.IsZero() {
		t.Error("zero value must be zero")
	}
	id = NewRealCapitalAccumulationID()
	if id.IsZero() {
		t.Error("fresh ID must not be zero")
	}
}

// ── CorrespondenceVerdict ─────────────────────────────────────────────────────

func TestCorrespondenceVerdict_CrisisBlockedReturns(t *testing.T) {
	t.Parallel()
	a := fixtureCrisis1847(t)
	got := a.CorrespondenceVerdict()
	want := "commercial credit contracting — cause is blocked returns and lost confidence, not a money shortage"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCorrespondenceVerdict_CrisisMoneyScarcity(t *testing.T) {
	t.Parallel()
	corr := AccumulationCorrespondence{Corresponds: false}
	limit := CreditLimit{ReserveCapital: 0}
	a, err := NewRealCapitalAccumulation("x", PhaseCrisis, corr, limit, true, true, "")
	if err != nil {
		t.Fatalf("NewRealCapitalAccumulation: %v", err)
	}
	got := a.CorrespondenceVerdict()
	want := "commercial credit contracting — attributed to a scarcity of money-capital"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCorrespondenceVerdict_Corresponds(t *testing.T) {
	t.Parallel()
	a := fixtureCh30Revival(t)
	got := a.CorrespondenceVerdict()
	want := "money-capital and real-capital accumulation correspond"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCorrespondenceVerdict_Diverge(t *testing.T) {
	t.Parallel()
	corr := AccumulationCorrespondence{Corresponds: false}
	limit := CreditLimit{ReserveCapital: 0}
	a, err := NewRealCapitalAccumulation("x", PhaseProsperity, corr, limit, false, false, "")
	if err != nil {
		t.Fatalf("NewRealCapitalAccumulation: %v", err)
	}
	got := a.CorrespondenceVerdict()
	want := "money-capital and real-capital accumulation diverge"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
