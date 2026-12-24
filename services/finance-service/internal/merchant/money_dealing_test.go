package merchant

import (
	"encoding/hex"
	"errors"
	"math"
	"testing"
)

// --- MoneyDealingCapitalID ---

// TestNewMoneyDealingCapitalID_HexUnique asserts IDs are non-empty, 24 hex chars
// (96-bit), unique, and that IsZero works correctly.
func TestNewMoneyDealingCapitalID_HexUnique(t *testing.T) {
	t.Parallel()

	seen := make(map[MoneyDealingCapitalID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewMoneyDealingCapitalID()
		if id.IsZero() {
			t.Fatal("NewMoneyDealingCapitalID returned the empty id")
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

// TestMoneyDealingCapitalID_IsZero asserts IsZero returns true for the empty
// string and false for a freshly generated id.
func TestMoneyDealingCapitalID_IsZero(t *testing.T) {
	t.Parallel()

	var empty MoneyDealingCapitalID
	if !empty.IsZero() {
		t.Error("empty MoneyDealingCapitalID.IsZero() = false, want true")
	}
	id := NewMoneyDealingCapitalID()
	if id.IsZero() {
		t.Error("freshly generated MoneyDealingCapitalID.IsZero() = true, want false")
	}
}

// --- MoneyOperationKind.IsValid ---

// TestMoneyOperationKind_IsValid asserts that 1–5 are valid and 0 / 6 are not.
func TestMoneyOperationKind_IsValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		kind  MoneyOperationKind
		valid bool
	}{
		{0, false},
		{KindReceipt, true},
		{KindPayment, true},
		{KindExchange, true},
		{KindSafekeeping, true},
		{KindBookkeeping, true},
		{6, false},
	} {
		tc := tc
		t.Run("", func(t *testing.T) {
			t.Parallel()
			if got := tc.kind.IsValid(); got != tc.valid {
				t.Errorf("MoneyOperationKind(%d).IsValid() = %v, want %v", tc.kind, got, tc.valid)
			}
		})
	}
}

// --- NewMoneyDealingCapital ---

// TestNewMoneyDealingCapital_Seed1901_Illustrative covers the generic-dealer
// seed fixture (seed 1901). Ch. 19 gives no figures: illustrative, not Marx's.
//
//	moneyAdvanced=500000, generalRateBP=1500, operationKinds=[1,2,3]
//	profit = roundHalfUp(500000*1500, 10000) = 75000
//	Invariant: NewValueCreated == 0
func TestNewMoneyDealingCapital_Seed1901_Illustrative(t *testing.T) {
	t.Parallel()

	kinds := []MoneyOperationKind{KindReceipt, KindPayment, KindExchange}
	md, err := NewMoneyDealingCapital(500000, 1500, kinds)
	if err != nil {
		t.Fatalf("NewMoneyDealingCapital: %v", err)
	}
	if md.MoneyDealingProfit != 75000 {
		t.Errorf("MoneyDealingProfit = %d, want 75000", md.MoneyDealingProfit)
	}
	// Invariant 1: money-dealing capital creates no new value.
	if md.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0 (money-dealing creates no value)", md.NewValueCreated)
	}
	if len(md.OperationKinds) != 3 {
		t.Errorf("len(OperationKinds) = %d, want 3", len(md.OperationKinds))
	}
	// Constructor assigns no ID or timestamp — the store does that.
	if !md.ID.IsZero() {
		t.Errorf("ID = %q, want empty (store assigns it)", md.ID)
	}
	if !md.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero (store assigns it)", md.CreatedAt)
	}
}

// TestNewMoneyDealingCapital_Seed1902_Illustrative covers seed 1902 (illustrative; Ch. 19 gives no figures):
//
//	moneyAdvanced=200000, generalRateBP=1500, operationKinds=[4]
//	profit = roundHalfUp(200000*1500, 10000) = 30000
func TestNewMoneyDealingCapital_Seed1902_Illustrative(t *testing.T) {
	t.Parallel()

	md, err := NewMoneyDealingCapital(200000, 1500, []MoneyOperationKind{KindSafekeeping})
	if err != nil {
		t.Fatalf("NewMoneyDealingCapital: %v", err)
	}
	if md.MoneyDealingProfit != 30000 {
		t.Errorf("MoneyDealingProfit = %d, want 30000", md.MoneyDealingProfit)
	}
	if md.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", md.NewValueCreated)
	}
}

// TestNewMoneyDealingCapital_Seed1903_Illustrative covers seed 1903 (illustrative; Ch. 19 gives no figures):
//
//	moneyAdvanced=300000, generalRateBP=1500, operationKinds=[3,5]
//	profit = roundHalfUp(300000*1500, 10000) = 45000
func TestNewMoneyDealingCapital_Seed1903_Illustrative(t *testing.T) {
	t.Parallel()

	md, err := NewMoneyDealingCapital(300000, 1500, []MoneyOperationKind{KindExchange, KindBookkeeping})
	if err != nil {
		t.Fatalf("NewMoneyDealingCapital: %v", err)
	}
	if md.MoneyDealingProfit != 45000 {
		t.Errorf("MoneyDealingProfit = %d, want 45000", md.MoneyDealingProfit)
	}
	if md.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", md.NewValueCreated)
	}
}

// TestNewMoneyDealingCapital_EmptyOperationKinds: Ch. 19 defines the form by a
// capital "performing just these, and only these, operations"; none is not that.
func TestNewMoneyDealingCapital_EmptyOperationKinds(t *testing.T) {
	t.Parallel()

	_, err := NewMoneyDealingCapital(500000, 1500, []MoneyOperationKind{})
	if !errors.Is(err, ErrNoOperationKinds) {
		t.Fatalf("err = %v, want ErrNoOperationKinds", err)
	}
}

// TestNewMoneyDealingCapital_NilOperationKinds: a nil slice is empty too.
func TestNewMoneyDealingCapital_NilOperationKinds(t *testing.T) {
	t.Parallel()

	_, err := NewMoneyDealingCapital(500000, 1500, nil)
	if !errors.Is(err, ErrNoOperationKinds) {
		t.Fatalf("err = %v, want ErrNoOperationKinds", err)
	}
}

// TestMoneyDealingCapital_LabourMinutesBridge: the decimal-pence profit and
// advance carry through to labour-time at the MELT. Illustrative magnitudes:
// £5,000 = 500,000 decimal pence = 1,200,000 canonical pence = 12,000,000
// labour-minutes.
func TestMoneyDealingCapital_LabourMinutesBridge(t *testing.T) {
	t.Parallel()

	md, err := NewMoneyDealingCapital(500000, 1500, []MoneyOperationKind{KindReceipt})
	if err != nil {
		t.Fatal(err)
	}
	if got := int64(md.MoneyAdvanced.Canonical()); got != 1200000 {
		t.Errorf("Canonical() = %d, want 1200000", got)
	}
	if got := int64(md.MoneyAdvanced.LabourMinutes()); got != 12000000 {
		t.Errorf("LabourMinutes() = %d, want 12000000", got)
	}
	if got := int64(md.MoneyDealingProfit.LabourMinutes()); got != 75000*24 {
		t.Errorf("profit LabourMinutes() = %d, want %d", got, 75000*24)
	}
}

// TestNewMoneyDealingCapital_Boundaries checks every sentinel error path.
func TestNewMoneyDealingCapital_Boundaries(t *testing.T) {
	t.Parallel()

	validKinds := []MoneyOperationKind{KindReceipt}

	for _, tc := range []struct {
		name    string
		money   Pence
		rateBP  int64
		kinds   []MoneyOperationKind
		wantErr error
	}{
		{"moneyAdvanced=0", 0, 1500, validKinds, ErrNonPositiveMoney},
		{"moneyAdvanced<0", -1, 1500, validKinds, ErrNonPositiveMoney},
		{"generalRateBP=0", 500000, 0, validKinds, ErrNonPositiveCapital},
		{"generalRateBP<0", 500000, -1, validKinds, ErrNonPositiveCapital},
		{"no kinds", 500000, 1500, nil, ErrNoOperationKinds},
		{"kind=0 invalid", 500000, 1500, []MoneyOperationKind{0}, ErrInvalidOperationKind},
		{"kind=6 invalid", 500000, 1500, []MoneyOperationKind{6}, ErrInvalidOperationKind},
		{"mixed valid+invalid", 500000, 1500, []MoneyOperationKind{KindReceipt, 0}, ErrInvalidOperationKind},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewMoneyDealingCapital(tc.money, tc.rateBP, tc.kinds)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("%s: err = %v, want %v", tc.name, err, tc.wantErr)
			}
		})
	}
}

// --- NewMoneyOperation ---

// TestNewMoneyOperation_Valid asserts all five kinds construct without error.
func TestNewMoneyOperation_Valid(t *testing.T) {
	t.Parallel()

	for _, kind := range []MoneyOperationKind{
		KindReceipt, KindPayment, KindExchange, KindSafekeeping, KindBookkeeping,
	} {
		kind := kind
		t.Run("", func(t *testing.T) {
			t.Parallel()
			op, err := NewMoneyOperation(kind, "description")
			if err != nil {
				t.Fatalf("NewMoneyOperation(kind=%d): %v", kind, err)
			}
			if op.Kind != kind {
				t.Errorf("Kind = %d, want %d", op.Kind, kind)
			}
		})
	}
}

// TestNewMoneyOperation_InvalidKind asserts that kind 0 and kind 6 return
// ErrInvalidOperationKind.
func TestNewMoneyOperation_InvalidKind(t *testing.T) {
	t.Parallel()

	for _, bad := range []MoneyOperationKind{0, 6} {
		bad := bad
		t.Run("", func(t *testing.T) {
			t.Parallel()
			_, err := NewMoneyOperation(bad, "desc")
			if !errors.Is(err, ErrInvalidOperationKind) {
				t.Errorf("kind=%d: err = %v, want ErrInvalidOperationKind", bad, err)
			}
		})
	}
}

// --- NewCashReserve (pooled reserve, Ch. 19) ---

// TestCashReserve_PoolingSavesReserve_Illustrative: three capitalists who would
// each hold 100,000 alone hold 300,000 in all; the money-dealer's pool for the
// class is 120,000, so 180,000 is released to production. Ch. 19 gives no
// figures; the magnitudes are illustrative.
func TestCashReserve_PoolingSavesReserve_Illustrative(t *testing.T) {
	t.Parallel()

	cr, err := NewCashReserve(3000000, 300000, 120000)
	if err != nil {
		t.Fatalf("NewCashReserve: %v", err)
	}
	if cr.Saved() != 180000 {
		t.Errorf("Saved() = %d, want 180000", cr.Saved())
	}
}

// TestCashReserve_PooledCannotExceedIndividual: pooling economises, it does
// not enlarge (Ch. 19: the funds "need not be as large").
func TestCashReserve_PooledCannotExceedIndividual(t *testing.T) {
	t.Parallel()

	_, err := NewCashReserve(3000000, 300000, 300001)
	if !errors.Is(err, ErrPooledReserveExceedsIndividual) {
		t.Errorf("err = %v, want ErrPooledReserveExceedsIndividual", err)
	}
}

// TestCashReserve_RejectsReserveAboveCirculatingCapital: a reserve is a part of
// the capital it is held against, never more than the whole; and the
// capital must be positive, the magnitudes non-negative.
func TestCashReserve_RejectsReserveAboveCirculatingCapital(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name                     string
		circulating, indiv, pool Pence
	}{
		{"individual above capital", 100, 101, 50},
		{"zero capital", 0, 0, 0},
		{"negative pooled", 100, 50, -1},
		{"negative individual", 100, -1, -1},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewCashReserve(tc.circulating, tc.indiv, tc.pool); !errors.Is(err, ErrNegativeMagnitude) {
				t.Errorf("err = %v, want ErrNegativeMagnitude", err)
			}
		})
	}
}

// TestCashReserve_WithdrawnShare: 120,000 of 3,000,000 is 4% (400 bp);
// illustrative magnitudes.
func TestCashReserve_WithdrawnShare(t *testing.T) {
	t.Parallel()

	cr, err := NewCashReserve(3000000, 300000, 120000)
	if err != nil {
		t.Fatal(err)
	}
	if got := cr.WithdrawnShareBP(); got != 400 {
		t.Errorf("WithdrawnShareBP() = %d, want 400", got)
	}
}

// TestCashReserve_WithdrawnShare_SaturatesOnOverflow: a pooled reserve whose
// product with 10000 would overflow saturates at MaxInt64 instead of wrapping.
func TestCashReserve_WithdrawnShare_SaturatesOnOverflow(t *testing.T) {
	t.Parallel()

	cr, err := NewCashReserve(math.MaxInt64, math.MaxInt64, math.MaxInt64)
	if err != nil {
		t.Fatal(err)
	}
	if got := cr.WithdrawnShareBP(); got != math.MaxInt64 {
		t.Errorf("WithdrawnShareBP() = %d, want MaxInt64", got)
	}
}

// --- NewMoneyDealingCircuit ---

// The money-dealer's M—M′ returns the advance with the general rate on it, the
// same figure NewMoneyDealingCapital derives (Ch. 19, spec invariant 2), so
// the circuit's gain is never a free-standing sum (#596, R-400a50).
func TestNewMoneyDealingCircuit_ProfitIsTheGeneralRate(t *testing.T) {
	t.Parallel()

	c, err := NewMoneyDealingCircuit(500000, 1500)
	if err != nil {
		t.Fatalf("NewMoneyDealingCircuit: %v", err)
	}
	capital, err := NewMoneyDealingCapital(500000, 1500, []MoneyOperationKind{1})
	if err != nil {
		t.Fatalf("NewMoneyDealingCapital: %v", err)
	}
	if c.Profit() != capital.MoneyDealingProfit || c.Profit() != 75000 {
		t.Errorf("Profit() = %d, want 75000", c.Profit())
	}
	if c.MoneyAdvanced != 500000 || c.MoneyReturned != 575000 {
		t.Errorf("circuit = %+v", c)
	}
}

func TestNewMoneyDealingCircuit_Errors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		advanced Pence
		rateBP   int64
		want     error
	}{
		{"no advance", 0, 1500, ErrNonPositiveMoney},
		{"negative advance", -1, 1500, ErrNonPositiveMoney},
		{"no rate", 500000, 0, ErrNonPositiveCapital},
		{"profit rounds away", 1, 1, ErrNoProfit},
		{"product overflows", math.MaxInt64, 2, ErrMerchantAmountOverflow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewMoneyDealingCircuit(tc.advanced, tc.rateBP); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// An advance too large for the rate is refused, not wrapped into a garbage profit.
func TestNewMoneyDealingCapital_Overflow(t *testing.T) {
	t.Parallel()
	_, err := NewMoneyDealingCapital(math.MaxInt64, 2, []MoneyOperationKind{1})
	if !errors.Is(err, ErrMerchantAmountOverflow) {
		t.Errorf("err = %v, want ErrMerchantAmountOverflow", err)
	}
}
