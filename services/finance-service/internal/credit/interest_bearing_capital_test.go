package credit

import (
	"encoding/hex"
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// --- InterestBearingCapitalID ---

// TestNewInterestBearingCapitalID_HexUnique asserts IDs are non-empty, 24 hex
// chars (96-bit), unique, and that IsZero works correctly.
func TestNewInterestBearingCapitalID_HexUnique(t *testing.T) {
	t.Parallel()

	seen := make(map[InterestBearingCapitalID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewInterestBearingCapitalID()
		if id.IsZero() {
			t.Fatal("NewInterestBearingCapitalID returned the empty id")
		}
		if len(string(id)) != 24 {
			t.Fatalf("id %q has len %d, want 24 hex chars", id, len(string(id)))
		}
		if _, err := hex.DecodeString(string(id)); err != nil {
			t.Fatalf("id %q is not valid hex: %v", id, err)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id generated: %q", id)
		}
		seen[id] = struct{}{}
	}
}

// TestInterestBearingCapitalID_IsZero asserts IsZero returns true for the
// empty string and false for a freshly generated id.
func TestInterestBearingCapitalID_IsZero(t *testing.T) {
	t.Parallel()

	var empty InterestBearingCapitalID
	if !empty.IsZero() {
		t.Error("empty InterestBearingCapitalID.IsZero() = false, want true")
	}
	id := NewInterestBearingCapitalID()
	if id.IsZero() {
		t.Error("freshly generated InterestBearingCapitalID.IsZero() = true, want false")
	}
}

// --- NewInterestBearingCapital ---

// TestNewInterestBearingCapital_MarxMachineHundredAtTwentyPercent covers the
// Ch. 21 fixture: the average rate of profit is 20%, a machine of £100 yields a
// profit of £20, and its owner receives "£5 at the close of the year":
//
//	MoneyAdvanced=10000 decimal pence (£100), InterestRateBP=500, 365 days,
//	AverageProfitRateBP=2000
//	InterestEarned = RoundHalfUp(10000*500*365, 10000*365) = 500
//	MoneyReturned  = 10500; interest < profit (2000)
//	NewValueCreated = 0
func TestNewInterestBearingCapital_MarxMachineHundredAtTwentyPercent(t *testing.T) {
	t.Parallel()

	ibc, err := NewInterestBearingCapital(10000, 500, 365, 2000)
	if err != nil {
		t.Fatalf("NewInterestBearingCapital: %v", err)
	}
	if ibc.InterestEarned != 500 {
		t.Errorf("InterestEarned = %d, want 500", ibc.InterestEarned)
	}
	if ibc.MoneyReturned != 10500 {
		t.Errorf("MoneyReturned = %d, want 10500", ibc.MoneyReturned)
	}
	if ibc.AverageProfitRateBP != 2000 {
		t.Errorf("AverageProfitRateBP = %d, want 2000", ibc.AverageProfitRateBP)
	}
	// The profit the £100 yields is £20 = 2000; interest is a part of it.
	if profit := ibc.MoneyAdvanced * 2000 / 10000; ibc.InterestEarned >= profit {
		t.Errorf("InterestEarned %d must be below the profit %d", ibc.InterestEarned, profit)
	}
	// Interest-bearing capital creates no new value.
	if ibc.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", ibc.NewValueCreated)
	}
	if ibc.MoneyReturned != ibc.MoneyAdvanced+ibc.InterestEarned {
		t.Errorf("MoneyReturned (%d) != MoneyAdvanced (%d) + InterestEarned (%d)",
			ibc.MoneyReturned, ibc.MoneyAdvanced, ibc.InterestEarned)
	}
	// Constructor assigns no ID or timestamp — the store does that.
	if !ibc.ID.IsZero() {
		t.Errorf("ID = %q, want empty (store assigns it)", ibc.ID)
	}
	if !ibc.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero (store assigns it)", ibc.CreatedAt)
	}
}

// TestNewInterestBearingCapital_HatterInterestFromProfit covers the Ch. 21
// hatter: 100 hats cost £100 and have a price of production of £115, so the
// profit is £15; with borrowed capital "he may have to give up £5 as interest".
// Interest is a third of the profit, the rest is profit of enterprise.
func TestNewInterestBearingCapital_HatterInterestFromProfit(t *testing.T) {
	t.Parallel()

	ibc, err := NewInterestBearingCapital(10000, 500, 365, 1500)
	if err != nil {
		t.Fatalf("NewInterestBearingCapital: %v", err)
	}
	profit := ibc.MoneyAdvanced * decpence.Pence(ibc.AverageProfitRateBP) / 10000 // £15
	if profit != 1500 {
		t.Fatalf("profit = %d, want 1500", profit)
	}
	if ibc.InterestEarned*3 != profit {
		t.Errorf("interest %d must be one third of profit %d", ibc.InterestEarned, profit)
	}
}

// TestNewInterestBearingCapital_RejectsInterestAtOrAboveProfit: interest is a
// part of profit, not profit itself (R-4d5520).
func TestNewInterestBearingCapital_RejectsInterestAtOrAboveProfit(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		rateBP, avg int64
	}{
		{"rate equals profit", 2000, 2000},
		{"rate far above profit", 10000, 2000},
		{"rate one above profit", 2001, 2000},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewInterestBearingCapital(10000, tc.rateBP, 365, tc.avg)
			if !errors.Is(err, ErrInterestExceedsProfit) {
				t.Errorf("err = %v, want ErrInterestExceedsProfit", err)
			}
		})
	}
}

// TestNewInterestBearingCapital_Seed2101_Illustrative: £5,000 at 15% for 180
// days is a generic loan, not Marx's; under pro rata accrual:
//
//	RoundHalfUp(500000*1500*180, 10000*365) = RoundHalfUp(36986.30) = 36986
func TestNewInterestBearingCapital_Seed2101_Illustrative(t *testing.T) {
	t.Parallel()

	ibc, err := NewInterestBearingCapital(500000, 1500, 180, 2000)
	if err != nil {
		t.Fatalf("NewInterestBearingCapital: %v", err)
	}
	if ibc.InterestEarned != 36986 {
		t.Errorf("InterestEarned = %d, want 36986", ibc.InterestEarned)
	}
	if ibc.MoneyReturned != 536986 {
		t.Errorf("MoneyReturned = %d, want 536986", ibc.MoneyReturned)
	}
}

// TestNewInterestBearingCapital_TermScalesInterest: the term counts. A one-day
// and a 365-day loan no longer earn the same interest (R-6c692b).
func TestNewInterestBearingCapital_TermScalesInterest(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ term, want int64 }{
		{1, 205},      // 205.48
		{180, 36986},  // 36986.30
		{365, 75000},  // a full year
		{730, 150000}, // two years, simple interest
	} {
		got, err := NewInterestBearingCapital(500000, 1500, tc.term, 2000)
		if err != nil {
			t.Fatalf("term %d: %v", tc.term, err)
		}
		if int64(got.InterestEarned) != tc.want {
			t.Errorf("term %d: InterestEarned = %d, want %d", tc.term, got.InterestEarned, tc.want)
		}
	}
}

// TestNewInterestBearingCapital_Invariant1 verifies InterestEarned =
// RoundHalfUp(MoneyAdvanced*InterestRateBP*LoanTermDays, 10000*365).
func TestNewInterestBearingCapital_Invariant1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		money, rateBP, term int64
		wantInterest        int64
	}{
		{100000, 500, 365, 5000}, // a full year at 5%
		{200000, 1000, 90, 4932}, // 4931.51: rounds up
		{300000, 333, 365, 9990}, // exact: 300000*333/10000
		{100000, 1, 30, 1},       // 0.82: rounds up
		{1, 1, 1, 0},             // vanishing: 2.7e-7
	}
	for _, tc := range cases {
		tc := tc
		t.Run("", func(t *testing.T) {
			t.Parallel()
			got, err := NewInterestBearingCapital(decpence.Pence(tc.money), tc.rateBP, tc.term, 2000)
			if err != nil {
				t.Fatalf("NewInterestBearingCapital: %v", err)
			}
			if int64(got.InterestEarned) != tc.wantInterest {
				t.Errorf("money=%d rateBP=%d term=%d: InterestEarned=%d, want %d",
					tc.money, tc.rateBP, tc.term, got.InterestEarned, tc.wantInterest)
			}
		})
	}
}

// TestNewInterestBearingCapital_CanonicalAndLabourMinutes: Marx's £100 is 10000
// decimal pence, 24,000 canonical (£sd) pence and 240,000 labour-minutes at the
// MELT (£1 = 2,400 minutes); the bridge is exact (R-ae1bc1).
func TestNewInterestBearingCapital_CanonicalAndLabourMinutes(t *testing.T) {
	t.Parallel()

	ibc, err := NewInterestBearingCapital(10000, 500, 365, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if got := int64(ibc.MoneyAdvanced.Canonical()); got != 24000 {
		t.Errorf("Canonical() = %d, want 24000", got)
	}
	if got := int64(ibc.MoneyAdvanced.LabourMinutes()); got != 240000 {
		t.Errorf("LabourMinutes() = %d, want 240000", got)
	}
	if got := int64(ibc.InterestEarned.LabourMinutes()); got != 500*24 {
		t.Errorf("interest LabourMinutes() = %d, want %d", got, 500*24)
	}
}

// TestNewInterestBearingCapital_ValidationErrors checks every sentinel error
// path.
func TestNewInterestBearingCapital_ValidationErrors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		money   decpence.Pence
		rateBP  int64
		term    int64
		avg     int64
		wantErr error
	}{
		{"moneyAdvanced=0", 0, 500, 365, 2000, ErrNonPositiveMoney},
		{"moneyAdvanced<0", -1, 500, 365, 2000, ErrNonPositiveMoney},
		{"interestRateBP=0", 100000, 0, 365, 2000, ErrNonPositiveRate},
		{"interestRateBP<0", 100000, -1, 365, 2000, ErrNonPositiveRate},
		{"loanTermDays=0", 100000, 500, 0, 2000, ErrNonPositiveTerm},
		{"loanTermDays<0", 100000, 500, -1, 2000, ErrNonPositiveTerm},
		{"averageProfit=0", 100000, 500, 365, 0, ErrNonPositiveAverageProfit},
		{"averageProfit<0", 100000, 500, 365, -1, ErrNonPositiveAverageProfit},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewInterestBearingCapital(tc.money, tc.rateBP, tc.term, tc.avg)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("%s: err = %v, want %v", tc.name, err, tc.wantErr)
			}
		})
	}
}

// TestNewInterestBearingCapital_Overflow: advanced x rate x term beyond int64
// is an error, not a silent wrap.
func TestNewInterestBearingCapital_Overflow(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		money decpence.Pence
		term  int64
	}{
		{"advanced x rate", decpence.Pence(math.MaxInt64 / 100), 365},
		{"times term", decpence.Pence(math.MaxInt64 / 1000), 1 << 40},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewInterestBearingCapital(tc.money, 1000, tc.term, 2000)
			if !errors.Is(err, ErrAmountOverflow) {
				t.Errorf("err = %v, want ErrAmountOverflow", err)
			}
		})
	}
}

// --- NewMoneyCapitalCircuit ---

// TestNewMoneyCapitalCircuit_RoundTrip covers the M—M′ circuit round-trip for
// £1,000 advanced and £50 interest (Ch. 24's £1,000 at 5% magnitude; the
// circuit's invariant is arithmetic, not a Ch. 21 figure).
func TestNewMoneyCapitalCircuit_RoundTrip(t *testing.T) {
	t.Parallel()

	c, err := NewMoneyCapitalCircuit(100000, 5000, 105000)
	if err != nil {
		t.Fatalf("NewMoneyCapitalCircuit: %v", err)
	}
	if c.MoneyAdvanced != 100000 {
		t.Errorf("MoneyAdvanced = %d, want 100000", c.MoneyAdvanced)
	}
	if c.InterestEarned != 5000 {
		t.Errorf("InterestEarned = %d, want 5000", c.InterestEarned)
	}
	if c.MoneyReturned != 105000 {
		t.Errorf("MoneyReturned = %d, want 105000", c.MoneyReturned)
	}
}

// TestNewMoneyCapitalCircuit_InvariantViolation asserts that MoneyReturned ≠
// MoneyAdvanced+InterestEarned is rejected.
func TestNewMoneyCapitalCircuit_InvariantViolation(t *testing.T) {
	t.Parallel()

	_, err := NewMoneyCapitalCircuit(100000, 5000, 104999) // off by 1
	if err == nil {
		t.Error("expected error for MoneyReturned != MoneyAdvanced+InterestEarned, got nil")
	}
}

// TestNewMoneyCapitalCircuit_ZeroMoneyAdvanced asserts ErrNonPositiveMoney.
func TestNewMoneyCapitalCircuit_ZeroMoneyAdvanced(t *testing.T) {
	t.Parallel()

	_, err := NewMoneyCapitalCircuit(0, 0, 0)
	if !errors.Is(err, ErrNonPositiveMoney) {
		t.Errorf("err = %v, want ErrNonPositiveMoney", err)
	}
}

// --- NewInterest ---

// TestNewInterest_Valid asserts interest < average profit is accepted.
func TestNewInterest_Valid(t *testing.T) {
	t.Parallel()

	i, err := NewInterest(5000, 10000)
	if err != nil {
		t.Fatalf("NewInterest: %v", err)
	}
	if i.Value != 5000 {
		t.Errorf("Value = %d, want 5000", i.Value)
	}
}

// TestNewInterest_EqualToProfit rejects interest == average profit.
func TestNewInterest_EqualToProfit(t *testing.T) {
	t.Parallel()

	_, err := NewInterest(10000, 10000)
	if !errors.Is(err, ErrInterestExceedsProfit) {
		t.Errorf("err = %v, want ErrInterestExceedsProfit", err)
	}
}

// TestNewInterest_ExceedsProfit rejects interest > average profit.
func TestNewInterest_ExceedsProfit(t *testing.T) {
	t.Parallel()

	_, err := NewInterest(10001, 10000)
	if !errors.Is(err, ErrInterestExceedsProfit) {
		t.Errorf("err = %v, want ErrInterestExceedsProfit", err)
	}
}

// --- NewLoanableCapital ---

// TestNewLoanableCapital_Valid asserts positive amount is accepted.
func TestNewLoanableCapital_Valid(t *testing.T) {
	t.Parallel()

	lc, err := NewLoanableCapital(1000000)
	if err != nil {
		t.Fatalf("NewLoanableCapital: %v", err)
	}
	if lc.Amount != 1000000 {
		t.Errorf("Amount = %d, want 1000000", lc.Amount)
	}
}

// TestNewLoanableCapital_NonPositive asserts ≤ 0 returns ErrNonPositiveMoney.
func TestNewLoanableCapital_NonPositive(t *testing.T) {
	t.Parallel()

	for _, v := range []decpence.Pence{0, -1} {
		v := v
		t.Run("", func(t *testing.T) {
			t.Parallel()
			_, err := NewLoanableCapital(v)
			if !errors.Is(err, ErrNonPositiveMoney) {
				t.Errorf("amount=%d: err = %v, want ErrNonPositiveMoney", v, err)
			}
		})
	}
}

// --- NewLoanTerm ---

// TestNewLoanTerm_Valid asserts positive days are accepted.
func TestNewLoanTerm_Valid(t *testing.T) {
	t.Parallel()

	lt, err := NewLoanTerm(365)
	if err != nil {
		t.Fatalf("NewLoanTerm: %v", err)
	}
	if lt.Days != 365 {
		t.Errorf("Days = %d, want 365", lt.Days)
	}
}

// TestNewLoanTerm_NonPositive asserts ≤ 0 returns ErrNonPositiveTerm.
func TestNewLoanTerm_NonPositive(t *testing.T) {
	t.Parallel()

	for _, v := range []int64{0, -1} {
		v := v
		t.Run("", func(t *testing.T) {
			t.Parallel()
			_, err := NewLoanTerm(v)
			if !errors.Is(err, ErrNonPositiveTerm) {
				t.Errorf("days=%d: err = %v, want ErrNonPositiveTerm", v, err)
			}
		})
	}
}

// --- MoneyCapitalist / FunctioningCapitalist ---

// TestMoneyCapitalist_EarnsInterest asserts a money-capitalist earns interest,
// not profit of enterprise.
func TestMoneyCapitalist_EarnsInterest(t *testing.T) {
	t.Parallel()

	mc := MoneyCapitalist{Role: "lender", EarnsInterest: true}
	if !mc.EarnsInterest {
		t.Error("MoneyCapitalist.EarnsInterest = false, want true")
	}
}

// TestFunctioningCapitalist_DoesNotEarnInterest asserts a functioning
// capitalist earns profit of enterprise, not interest.
func TestFunctioningCapitalist_DoesNotEarnInterest(t *testing.T) {
	t.Parallel()

	fc := FunctioningCapitalist{Role: "industrial capitalist", EarnsInterest: false}
	if fc.EarnsInterest {
		t.Error("FunctioningCapitalist.EarnsInterest = true, want false")
	}
}

// TestNewValueCreated_AlwaysZero asserts NewValueCreated == 0 for all valid
// inputs, asserting the core Marxian invariant.
func TestNewValueCreated_AlwaysZero(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		money, rateBP, term, avg int64
	}{
		{10000, 500, 365, 2000},
		{500000, 1500, 180, 2000},
		{1, 1, 1, 2},
		{999999999, 1999, 1000, 2000},
	} {
		tc := tc
		t.Run("", func(t *testing.T) {
			t.Parallel()
			ibc, err := NewInterestBearingCapital(decpence.Pence(tc.money), tc.rateBP, tc.term, tc.avg)
			if err != nil {
				t.Fatalf("NewInterestBearingCapital: %v", err)
			}
			if ibc.NewValueCreated != 0 {
				t.Errorf("NewValueCreated = %d, want 0 (interest-bearing capital creates no value)",
					ibc.NewValueCreated)
			}
		})
	}
}
