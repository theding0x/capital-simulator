package credit_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// TestNewFictitiousCapital_ConsolFixture tests Marx's government-bond fixture:
// AnnualIncome=500 pence (£5) at 5% (500 bp) → CapitalisedValue=10000 pence (£100).
// The original £100 loan is consumed — real_capital_exists=false.
func TestNewFictitiousCapital_ConsolFixture(t *testing.T) {
	t.Parallel()

	fc, err := credit.NewFictitiousCapital(credit.KindPublicDebt, "UK Consol", 500, 500, "Government bond, original capital consumed")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fc.CapitalisedValue != 10000 {
		t.Errorf("CapitalisedValue: got %d, want 10000 (500 income @ 5%%)", fc.CapitalisedValue)
	}
	if fc.RealCapitalExists {
		t.Error("RealCapitalExists must be false for KindPublicDebt")
	}
	if fc.AnnualIncome != 500 {
		t.Errorf("AnnualIncome: got %d, want 500", fc.AnnualIncome)
	}
	if fc.RateBP != 500 {
		t.Errorf("RateBP: got %d, want 500", fc.RateBP)
	}
	if fc.Kind != credit.KindPublicDebt {
		t.Errorf("Kind: got %d, want KindPublicDebt", fc.Kind)
	}
}

// TestNewFictitiousCapital_ShareFixture tests a stock (KindShare) where
// real capital exists — the productive investment is still in place.
func TestNewFictitiousCapital_ShareFixture(t *testing.T) {
	t.Parallel()

	fc, err := credit.NewFictitiousCapital(credit.KindShare, "Railway Co.", 1000, 500, "Railway stock, real capital in track and locomotives")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 1000 * 10000 / 500 = 20000
	if fc.CapitalisedValue != 20000 {
		t.Errorf("CapitalisedValue: got %d, want 20000", fc.CapitalisedValue)
	}
	if !fc.RealCapitalExists {
		t.Error("RealCapitalExists must be true for KindShare")
	}
}

// TestNewFictitiousCapital_CapitalisedValueInvariant verifies the formula
// CapitalisedValue == AnnualIncome*10000/RateBP rounded half up (law L-M3,
// package capitalise). Every wantCV is a pinned literal, not a recomputation.
func TestNewFictitiousCapital_CapitalisedValueInvariant(t *testing.T) {
	t.Parallel()

	cases := []struct {
		income decpence.Pence
		rateBP int64
		wantCV decpence.Pence
	}{
		{500, 500, 10000},   // £5 @ 5% → £100
		{1000, 1000, 10000}, // £10 @ 10% → £100
		{300, 500, 6000},    // 300 @ 5% → 6000
		{1, 10000, 1},       // 1 @ 100% → 1 (roundHalfUp(10000,10000)=1)
		{1000, 300, 33333},  // 33333.33 rounds down: the other branch from the tie below
	}
	for _, tc := range cases {
		tc := tc
		fc, err := credit.NewFictitiousCapital(credit.KindShare, "test", tc.income, tc.rateBP, "")
		if err != nil {
			t.Fatalf("income=%d rate=%d: unexpected error: %v", tc.income, tc.rateBP, err)
		}
		if fc.CapitalisedValue != tc.wantCV {
			t.Errorf("income=%d rate=%d: CapitalisedValue got %d, want %d", tc.income, tc.rateBP, fc.CapitalisedValue, tc.wantCV)
		}
	}
}

// TestNewFictitiousCapital_ValidationErrors tests invariant enforcement.
func TestNewFictitiousCapital_ValidationErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		income  decpence.Pence
		rateBP  int64
		wantErr error
	}{
		{"zero income", 0, 500, credit.ErrNonPositiveAnnualIncome},
		{"negative income", -1, 500, credit.ErrNonPositiveAnnualIncome},
		{"zero rate", 500, 0, credit.ErrNonPositiveRateBPFict},
		{"negative rate", 500, -1, credit.ErrNonPositiveRateBPFict},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := credit.NewFictitiousCapital(credit.KindPublicDebt, "x", tc.income, tc.rateBP, "")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if err != tc.wantErr {
				t.Errorf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// TestNewBillOfExchange_1839UKBills tests Marx's 1839 UK bills fixture.
// £132,123,460 face value, 90-day maturity (standard commercial bill).
func TestNewBillOfExchange_1839UKBills(t *testing.T) {
	t.Parallel()

	// 1839 UK bills outstanding: £132,123,460 represented as pence×100.
	bill, err := credit.NewBillOfExchange("Manchester Spinner", "London Merchant", 13212346000, 90, "1839 UK bill of exchange")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bill.FaceValue != 13212346000 {
		t.Errorf("FaceValue: got %d, want 13212346000", bill.FaceValue)
	}
	if bill.MaturityDays != 90 {
		t.Errorf("MaturityDays: got %d, want 90", bill.MaturityDays)
	}
	if bill.Drawer != "Manchester Spinner" {
		t.Errorf("Drawer: got %q", bill.Drawer)
	}
}

// TestNewBillOfExchange_ValidationErrors tests invariant enforcement.
func TestNewBillOfExchange_ValidationErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name         string
		faceValue    decpence.Pence
		maturityDays int64
		wantErr      error
	}{
		{"zero face value", 0, 90, credit.ErrNonPositiveFaceValue},
		{"negative face value", -1, 90, credit.ErrNonPositiveFaceValue},
		{"zero maturity", 1000, 0, credit.ErrNonPositiveMaturityDays},
		{"negative maturity", 1000, -1, credit.ErrNonPositiveMaturityDays},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := credit.NewBillOfExchange("A", "B", tc.faceValue, tc.maturityDays, "")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if err != tc.wantErr {
				t.Errorf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// TestNewBillOfExchangeID_Format verifies IDs are 24-char hex strings.
func TestNewBillOfExchangeID_Format(t *testing.T) {
	t.Parallel()

	id := credit.NewBillOfExchangeID()
	if len(string(id)) != 24 {
		t.Errorf("BillOfExchangeID length: got %d, want 24", len(string(id)))
	}
	for _, c := range string(id) {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("non-hex character %q in ID %s", c, id)
		}
	}
}

// TestNewFictitiousCapitalID_Format verifies IDs are 24-char hex strings.
func TestNewFictitiousCapitalID_Format(t *testing.T) {
	t.Parallel()

	id := credit.NewFictitiousCapitalID()
	if len(string(id)) != 24 {
		t.Errorf("FictitiousCapitalID length: got %d, want 24", len(string(id)))
	}
	for _, c := range string(id) {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("non-hex character %q in ID %s", c, id)
		}
	}
}

// TestNewFictitiousCapital_HalfwayTieRoundsUp pins the "half up" of law L-M3:
// an income of 1 capitalised at 800 bp is 10000/800 = 12.5, which rounds to 13.
// A floor division gives 12, so a regression to floor fails here (R-47e7a5).
func TestNewFictitiousCapital_HalfwayTieRoundsUp(t *testing.T) {
	t.Parallel()

	fc, err := credit.NewFictitiousCapital(credit.KindShare, "tie", 1, 800, "")
	if err != nil {
		t.Fatal(err)
	}
	if fc.CapitalisedValue != 13 {
		t.Errorf("CapitalisedValue: got %d, want 13 (12.5 rounds up; floor would give 12)", fc.CapitalisedValue)
	}
}

// TestNewFictitiousCapital_UsesSharedCapitalisation: the consol of Vol. III
// Ch. 25, £5 a year at 5%, is £100 through the single capitalisation helper
// (R-c27726).
func TestNewFictitiousCapital_UsesSharedCapitalisation(t *testing.T) {
	t.Parallel()

	fc, err := credit.NewFictitiousCapital(credit.KindPublicDebt, "Consol", 500, 500, "")
	if err != nil {
		t.Fatal(err)
	}
	if fc.CapitalisedValue != 10000 {
		t.Errorf("CapitalisedValue: got %d, want 10000 (£5 at 5%% is £100)", fc.CapitalisedValue)
	}
}

// TestNewFictitiousCapital_OverflowIsReported: income x 10,000 beyond int64 is
// an error, never a wrapped value.
func TestNewFictitiousCapital_OverflowIsReported(t *testing.T) {
	t.Parallel()

	_, err := credit.NewFictitiousCapital(credit.KindShare, "huge", decpence.Pence(math.MaxInt64/10000+1), 500, "")
	if !errors.Is(err, credit.ErrCapitalisedOverflow) {
		t.Errorf("err = %v, want ErrCapitalisedOverflow", err)
	}
}

// TestFictitiousCapital_CanonicalBridge shows the typed pence bridge (R-ae1bc1)
// on Marx's Ch. 25 consol: £5 income is 500 decimal pence, 1,200 canonical
// pence (240 to the pound); the £100 capital value is 10,000 decimal pence,
// 24,000 canonical pence and 240,000 labour-minutes at the MELT (£1 = 2,400).
func TestFictitiousCapital_CanonicalBridge(t *testing.T) {
	t.Parallel()

	fc, err := credit.NewFictitiousCapital(credit.KindPublicDebt, "Consol", 500, 500, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := fc.AnnualIncome.Canonical(); int64(got) != 1200 {
		t.Errorf("income canonical = %d, want 1200", got)
	}
	if got := fc.CapitalisedValue.Canonical(); int64(got) != 24000 {
		t.Errorf("value canonical = %d, want 24000", got)
	}
	if got := fc.CapitalisedValue.LabourMinutes(); int64(got) != 240000 {
		t.Errorf("value labour-minutes = %d, want 240000", got)
	}
}

// A bill runs for a period and is discounted, and a bank-note yields no income,
// so neither is capitalised as a perpetual revenue (Ch. 29); an unknown kind is
// refused too.
func TestNewFictitiousCapital_OnlyDebtAndSharesAreCapitalised(t *testing.T) {
	t.Parallel()

	for kind, want := range map[credit.FictitiousKind]error{
		credit.KindBill:     credit.ErrKindNotCapitalisable,
		credit.KindBankNote: credit.ErrKindNotCapitalisable,
		0:                   credit.ErrInvalidFictitiousKind,
		99:                  credit.ErrInvalidFictitiousKind,
	} {
		if _, err := credit.NewFictitiousCapital(kind, "x", 500, 500, ""); !errors.Is(err, want) {
			t.Errorf("kind %d: err = %v, want %v", kind, err, want)
		}
	}
}
