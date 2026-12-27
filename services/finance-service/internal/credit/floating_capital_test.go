package credit

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// ── Fixtures from Capital Vol. III Ch. 31 ────────────────────────────────────
//
// Three sources of loanable money-capital: the simple transformation of idle
// money into loan capital (inverse to real accumulation), the conversion of
// capital/revenue into money that becomes loan capital (accompanies real
// accumulation), and the technique of banking (without real accumulation). Bill-brokers redistribute surplus rural
// deposits to manufacturing. His arithmetical illustration: the same £20 lent
// five times performs £100 of loan-capital service. All fixtures here are
// ch31-prefixed because the whole chapter test-suite shares one package.
//
// Provenance (R-d36962). From the text: the £20-lent-five-times arithmetic, the
// Bank of England reserve (£580,751) and deposits (£22,500,000) of 12 November
// 1857, the four-fold increase of deposits near Ipswich and the £50 rent of its
// farmers. The Amounts of the Ipswich and post-crisis parcels, and the reserve
// savings (50,000 and 2,000,000), are ILLUSTRATIVE: the chapter gives none.

// ch31FixtureVelocity20x5 returns the £20-lent-5-times velocity: money=2000 pence,
// timesLent=5, with the four intervening purchases the text requires →
// loanCapitalCreated=10000 pence (£100).
func ch31FixtureVelocity20x5(t *testing.T) LoanCapitalVelocity {
	t.Helper()
	v, err := NewLoanCapitalVelocity(2000, 5, 4)
	if err != nil {
		t.Fatalf("ch31FixtureVelocity20x5: %v", err)
	}
	return v
}

// ch31FixtureIpswich returns the Ipswich-farmers parcel: former hoards that the
// spread of banking turns into deposits — Source=SourceBankingTechnique, growth
// of loan capital without real accumulation (Ch. 30 names Ipswich for this).
func ch31FixtureIpswich(t *testing.T) FloatingCapital {
	t.Helper()
	saving := CirculationReserveSaving{Amount: 50_000, Description: "country-bank till economies"}
	f, err := NewFloatingCapital(
		"Ipswich farmers' surplus deposits",
		2_000_000,
		SourceBankingTechnique,
		ch31FixtureVelocity20x5(t),
		saving,
		"rural surplus rediscounted to the manufacturing centres",
	)
	if err != nil {
		t.Fatalf("ch31FixtureIpswich: %v", err)
	}
	return f
}

// ch31FixturePostCrisisIdle returns the post-crisis idle parcel:
// Source=SourceSimpleTransformation, inverse to real accumulation.
func ch31FixturePostCrisisIdle(t *testing.T) FloatingCapital {
	t.Helper()
	saving := CirculationReserveSaving{Amount: 0, Description: "no economies recorded"}
	v, err := NewLoanCapitalVelocity(100_000, 1, 0)
	if err != nil {
		t.Fatalf("ch31FixturePostCrisisIdle velocity: %v", err)
	}
	f, err := NewFloatingCapital(
		"Post-crisis idle industrial capital",
		3_000_000,
		SourceSimpleTransformation,
		v,
		saving,
		"money lying fallow after a crisis, transformed into loan capital",
	)
	if err != nil {
		t.Fatalf("ch31FixturePostCrisisIdle: %v", err)
	}
	return f
}

// ── LoanCapitalVelocity ───────────────────────────────────────────────────────

func TestNewLoanCapitalVelocity_20x5(t *testing.T) {
	t.Parallel()
	v := ch31FixtureVelocity20x5(t)
	if v.MoneyAmount != 2000 {
		t.Errorf("MoneyAmount: got %d, want 2000", v.MoneyAmount)
	}
	if v.TimesLent != 5 {
		t.Errorf("TimesLent: got %d, want 5", v.TimesLent)
	}
	// £20 × 5 = £100 of loan capital — the invariant must hold exactly.
	if v.LoanCapitalCreated != 10000 {
		t.Errorf("LoanCapitalCreated: got %d, want 10000", v.LoanCapitalCreated)
	}
	if v.LoanCapitalCreated != v.MoneyAmount*decpence.Pence(v.TimesLent) {
		t.Errorf("invariant LoanCapitalCreated == MoneyAmount × TimesLent violated: %d != %d", v.LoanCapitalCreated, v.MoneyAmount*decpence.Pence(v.TimesLent))
	}
}

func TestNewLoanCapitalVelocity_BoundaryOne(t *testing.T) {
	t.Parallel()
	v, err := NewLoanCapitalVelocity(2000, 1, 0)
	if err != nil {
		t.Fatalf("times_lent=1 must be allowed: %v", err)
	}
	if v.LoanCapitalCreated != 2000 {
		t.Errorf("LoanCapitalCreated: got %d, want 2000", v.LoanCapitalCreated)
	}
}

// Marx: £20 loaned five times is £100 of capital only because the £20 served at
// least four times as a means of purchase or payment in between.
func TestNewLoanCapitalVelocity_MarxTwentyPoundsFiveTimesFourPurchases(t *testing.T) {
	t.Parallel()
	v, err := NewLoanCapitalVelocity(2000, 5, 4)
	if err != nil {
		t.Fatalf("2000 x 5 with 4 purchases: %v", err)
	}
	if v.LoanCapitalCreated != 10000 || v.InterveningPurchases != 4 {
		t.Errorf("got created=%d purchases=%d, want 10000 and 4", v.LoanCapitalCreated, v.InterveningPurchases)
	}
}

// Without the purchases the repeated lendings are only five claims of £20 each.
func TestNewLoanCapitalVelocity_LendingAloneCreatesNoCapital(t *testing.T) {
	t.Parallel()
	if _, err := NewLoanCapitalVelocity(2000, 5, 0); err != ErrLendingWithoutPurchases {
		t.Errorf("2000 x 5, no purchases: got %v, want ErrLendingWithoutPurchases", err)
	}
	if _, err := NewLoanCapitalVelocity(2000, 5, 3); err != ErrLendingWithoutPurchases {
		t.Errorf("2000 x 5, 3 purchases: got %v, want ErrLendingWithoutPurchases", err)
	}
	if got := ClaimsOnly(2000, 5, 0); got != 10000 {
		t.Errorf("ClaimsOnly: got %d, want 10000 (five claims of 2000)", got)
	}
	if got := ClaimsOnly(2000, 5, 4); got != 0 {
		t.Errorf("ClaimsOnly with four purchases: got %d, want 0", got)
	}
}

func TestNewLoanCapitalVelocity_NegativeMoney(t *testing.T) {
	t.Parallel()
	if _, err := NewLoanCapitalVelocity(-1, 1, 0); err != ErrNegativeMoneyAmount {
		t.Errorf("negative money: got %v, want ErrNegativeMoneyAmount", err)
	}
}

func TestNewLoanCapitalVelocity_Overflow(t *testing.T) {
	t.Parallel()
	if _, err := NewLoanCapitalVelocity(1<<62, 4, 3); err != ErrLoanCapitalOverflow {
		t.Errorf("overflowing product: got %v, want ErrLoanCapitalOverflow", err)
	}
}

// Bank of England, 12 November 1857 (Ch. 31): reserve £580,751, deposits
// £22,500,000, in decimal pence.
func TestBankReserve_November1857_Marx(t *testing.T) {
	t.Parallel()
	b, err := NewBankReserve(58_075_100, 2_250_000_000)
	if err != nil {
		t.Fatalf("NewBankReserve: %v", err)
	}
	if got := b.ReserveRatioBP(); got != 258 {
		t.Errorf("ReserveRatioBP: got %d, want 258", got)
	}
	if _, err := NewBankReserve(-1, 100); err != ErrInvalidBankReserve {
		t.Errorf("negative reserve: got %v, want ErrInvalidBankReserve", err)
	}
	if _, err := NewBankReserve(0, 0); err != ErrInvalidBankReserve {
		t.Errorf("zero deposits: got %v, want ErrInvalidBankReserve", err)
	}
}

func TestNewLoanCapitalVelocity_TimesLentZero(t *testing.T) {
	t.Parallel()
	if _, err := NewLoanCapitalVelocity(2000, 0, 0); err != ErrTimesLentTooLow {
		t.Errorf("times_lent=0: got %v, want ErrTimesLentTooLow", err)
	}
	if _, err := NewLoanCapitalVelocity(2000, -3, 0); err != ErrTimesLentTooLow {
		t.Errorf("times_lent=-3: got %v, want ErrTimesLentTooLow", err)
	}
}

// ── FloatingCapital constructor ───────────────────────────────────────────────

func TestNewFloatingCapital_Ipswich_Illustrative(t *testing.T) {
	t.Parallel()
	f := ch31FixtureIpswich(t)
	if f.Amount != 2_000_000 {
		t.Errorf("Amount: got %d, want 2000000", f.Amount)
	}
	if f.Source != SourceBankingTechnique {
		t.Errorf("Source: got %d, want %d", f.Source, SourceBankingTechnique)
	}
	if f.Velocity.LoanCapitalCreated != 10000 {
		t.Errorf("Velocity.LoanCapitalCreated: got %d, want 10000", f.Velocity.LoanCapitalCreated)
	}
	if f.ReserveSaving.Amount != 50_000 {
		t.Errorf("ReserveSaving.Amount: got %d, want 50000", f.ReserveSaving.Amount)
	}
	// ID and CreatedAt must be zero — the store assigns them.
	if !f.ID.IsZero() {
		t.Error("ID must be zero before store persists")
	}
	if !f.CreatedAt.IsZero() {
		t.Error("CreatedAt must be zero before store persists")
	}
}

func TestNewFloatingCapital_ZeroAmountAllowed(t *testing.T) {
	t.Parallel()
	v := ch31FixtureVelocity20x5(t)
	f, err := NewFloatingCapital("zero", 0, SourceSimpleTransformation, v, CirculationReserveSaving{}, "")
	if err != nil {
		t.Fatalf("zero amount must be allowed: %v", err)
	}
	if f.Amount != 0 {
		t.Errorf("Amount: got %d, want 0", f.Amount)
	}
}

func TestNewFloatingCapital_NegativeAmount(t *testing.T) {
	t.Parallel()
	v := ch31FixtureVelocity20x5(t)
	if _, err := NewFloatingCapital("bad", -1, SourceSimpleTransformation, v, CirculationReserveSaving{}, ""); err != ErrNegativeFloatingAmount {
		t.Errorf("got %v, want ErrNegativeFloatingAmount", err)
	}
}

func TestNewFloatingCapital_InvalidSource(t *testing.T) {
	t.Parallel()
	v := ch31FixtureVelocity20x5(t)
	if _, err := NewFloatingCapital("bad", 100, 0, v, CirculationReserveSaving{}, ""); err != ErrInvalidFloatingSource {
		t.Errorf("source=0: got %v, want ErrInvalidFloatingSource", err)
	}
	if _, err := NewFloatingCapital("bad", 100, 5, v, CirculationReserveSaving{}, ""); err != ErrInvalidFloatingSource {
		t.Errorf("source=5: got %v, want ErrInvalidFloatingSource", err)
	}
}

func TestNewFloatingCapital_NegativeReserveSaving(t *testing.T) {
	t.Parallel()
	v := ch31FixtureVelocity20x5(t)
	saving := CirculationReserveSaving{Amount: -1}
	if _, err := NewFloatingCapital("bad", 100, SourceSimpleTransformation, v, saving, ""); err != ErrNegativeReserveSaving {
		t.Errorf("got %v, want ErrNegativeReserveSaving", err)
	}
}

// ── FloatingCapitalSource.IsValid ─────────────────────────────────────────────

func TestFloatingCapitalSource_IsValid(t *testing.T) {
	t.Parallel()
	if !SourceSimpleTransformation.IsValid() {
		t.Error("source 1 must be valid")
	}
	if !SourceCapitalRevenueConversion.IsValid() {
		t.Error("source 2 must be valid")
	}
	if FloatingCapitalSource(0).IsValid() {
		t.Error("source 0 must be invalid")
	}
	if !SourceBankingTechnique.IsValid() {
		t.Error("source 3 must be valid")
	}
	if !SourceImprovementSurplus.IsValid() {
		t.Error("source 4 must be valid")
	}
	if FloatingCapitalSource(5).IsValid() {
		t.Error("source 5 must be invalid")
	}
}

// ── RelationToAccumulation ────────────────────────────────────────────────────

func TestRelationToAccumulation_Inverse(t *testing.T) {
	t.Parallel()
	f := ch31FixturePostCrisisIdle(t)
	got := f.RelationToAccumulation()
	want := "inverse to real accumulation — idle money transformed into loan capital swells when production stagnates"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Section 2: revenue held as money before it is spent or invested is "an
// expression and result of actual accumulation".
func TestRelationToAccumulation_Accompanies(t *testing.T) {
	t.Parallel()
	f, err := NewFloatingCapital("Revenue awaiting expenditure", 100_000, SourceCapitalRevenueConversion,
		ch31FixtureVelocity20x5(t), CirculationReserveSaving{}, "")
	if err != nil {
		t.Fatalf("NewFloatingCapital: %v", err)
	}
	got := f.RelationToAccumulation()
	want := "accompanies real accumulation — capital and revenue converted into money on the way to fresh investment"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Ch. 30 on Ipswich: the expansion of money-capital that arises from the
// expansion of banking "does not indicate a growth in productive capital".
func TestRelationToAccumulation_IpswichWithoutAccumulation(t *testing.T) {
	t.Parallel()
	got := ch31FixtureIpswich(t).RelationToAccumulation()
	want := "without real accumulation — the expansion of banking turns hoards and reserves into loan capital, which indicates no growth in productive capital"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// ── FloatingCapitalID ─────────────────────────────────────────────────────────

func TestNewFloatingCapitalID_Format(t *testing.T) {
	t.Parallel()
	id := NewFloatingCapitalID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
}

func TestNewFloatingCapitalID_Unique(t *testing.T) {
	t.Parallel()
	a := NewFloatingCapitalID()
	b := NewFloatingCapitalID()
	if a == b {
		t.Error("two IDs must not be equal")
	}
}

func TestFloatingCapitalID_IsZero(t *testing.T) {
	t.Parallel()
	var id FloatingCapitalID
	if !id.IsZero() {
		t.Error("zero value must be zero")
	}
	id = NewFloatingCapitalID()
	if id.IsZero() {
		t.Error("fresh ID must not be zero")
	}
}

// ── LoanCapitalVelocityID / BillBrokerID ──────────────────────────────────────

func TestNewLoanCapitalVelocityID_Format(t *testing.T) {
	t.Parallel()
	id := NewLoanCapitalVelocityID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
	if id.IsZero() {
		t.Error("fresh ID must not be zero")
	}
}

func TestNewBillBrokerID_Format(t *testing.T) {
	t.Parallel()
	id := NewBillBrokerID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
	if id.IsZero() {
		t.Error("fresh ID must not be zero")
	}
}

// ── BillBroker / Rediscount value types ───────────────────────────────────────

func TestBillBroker_LombardStreet(t *testing.T) {
	t.Parallel()
	b := BillBroker{
		ID:               NewBillBrokerID(),
		Name:             "Overend, Gurney & Co.",
		RediscountVolume: 5_000_000,
		Description:      "Lombard Street bill-broker redistributing rural deposits to manufacturing",
	}
	if b.RediscountVolume != 5_000_000 {
		t.Errorf("RediscountVolume: got %d, want 5000000", b.RediscountVolume)
	}
	if b.ID.IsZero() {
		t.Error("broker ID must not be zero")
	}
}

func TestRediscount_RuralToCentre(t *testing.T) {
	t.Parallel()
	r := Rediscount{
		OriginalDiscounter: "Ipswich country bank",
		Broker:             "Overend, Gurney & Co.",
		BillAmount:         2000,
	}
	if r.BillAmount != 2000 {
		t.Errorf("BillAmount: got %d, want 2000", r.BillAmount)
	}
}

// TestClaimsOnly_SaturatesOnOverflow: the lent total saturates at MaxInt64
// instead of wrapping when moneyAmount x timesLent overflows.
func TestClaimsOnly_SaturatesOnOverflow(t *testing.T) {
	t.Parallel()
	if got := ClaimsOnly(math.MaxInt64/2+1, 2, 0); got != math.MaxInt64 {
		t.Errorf("ClaimsOnly overflow: got %d, want MaxInt64", got)
	}
}
