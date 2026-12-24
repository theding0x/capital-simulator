package merchant

import (
	"encoding/hex"
	"errors"
	"testing"
)

// --- CommercialCapitalFunction constants ---

// TestCommercialCapitalFunction_Values asserts the four function consts are 0/1/2/3
// exactly as the chapter spec requires.
func TestCommercialCapitalFunction_Values(t *testing.T) {
	t.Parallel()

	if FunctionRealisation != 0 {
		t.Errorf("FunctionRealisation = %d, want 0", FunctionRealisation)
	}
	if FunctionStorage != 1 {
		t.Errorf("FunctionStorage = %d, want 1", FunctionStorage)
	}
	if FunctionTransport != 2 {
		t.Errorf("FunctionTransport = %d, want 2", FunctionTransport)
	}
	if FunctionDistribution != 3 {
		t.Errorf("FunctionDistribution = %d, want 3", FunctionDistribution)
	}
}

// --- CommercialCapitalID ---

// TestNewCommercialCapitalID_HexUnique asserts IDs are non-empty, 24 hex chars
// (96-bit), unique, and that IsZero works correctly.
func TestNewCommercialCapitalID_HexUnique(t *testing.T) {
	t.Parallel()

	seen := make(map[CommercialCapitalID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewCommercialCapitalID()
		if id.IsZero() {
			t.Fatal("NewCommercialCapitalID returned the empty id")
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

// TestCommercialCapitalID_IsZero asserts IsZero returns true for the empty string
// and false for a freshly generated id.
func TestCommercialCapitalID_IsZero(t *testing.T) {
	t.Parallel()

	var empty CommercialCapitalID
	if !empty.IsZero() {
		t.Error("empty CommercialCapitalID.IsZero() = false, want true")
	}
	id := NewCommercialCapitalID()
	if id.IsZero() {
		t.Error("freshly generated CommercialCapitalID.IsZero() = true, want false")
	}
}

// --- NewCommercialCapital ---

// TestNewCommercialCapital_LinenMerchant covers §1: Marx's linen merchant advances
// £3,000 (300,000 pence). The entity must carry SurplusValueProduced == 0 (the
// central invariant of commercial capital). The constructor must NOT assign an ID
// or timestamp — the store does that.
func TestNewCommercialCapital_LinenMerchant(t *testing.T) {
	t.Parallel()

	lm := LinenMerchant()
	cc, err := NewCommercialCapital(lm.MoneyAdvanced, lm.Description, FunctionRealisation)
	if err != nil {
		t.Fatalf("NewCommercialCapital: %v", err)
	}
	if cc.MoneyAdvanced != 300000 {
		t.Errorf("MoneyAdvanced = %d, want 300000 (£3,000)", cc.MoneyAdvanced)
	}
	// Invariant: commercial capital creates no surplus-value of its own.
	if cc.SurplusValueProduced != 0 {
		t.Errorf("SurplusValueProduced = %d, want 0 (commercial capital creates no new value)", cc.SurplusValueProduced)
	}
	if cc.Function != FunctionRealisation {
		t.Errorf("Function = %d, want FunctionRealisation (0)", cc.Function)
	}
	// Constructor assigns no ID or timestamp — the store does that.
	if !cc.ID.IsZero() {
		t.Errorf("ID = %q, want empty (store assigns it)", cc.ID)
	}
	if !cc.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero (store assigns it)", cc.CreatedAt)
	}
}

// TestNewCommercialCapital_AllFunctions verifies that all four CommercialCapitalFunction
// values produce SurplusValueProduced == 0, since none of the four functions
// creates new value (§1–§4 invariant).
func TestNewCommercialCapital_AllFunctions(t *testing.T) {
	t.Parallel()

	for _, fn := range []CommercialCapitalFunction{
		FunctionRealisation,
		FunctionStorage,
		FunctionTransport,
		FunctionDistribution,
	} {
		fn := fn
		t.Run("", func(t *testing.T) {
			t.Parallel()
			cc, err := NewCommercialCapital(300000, "linen", fn)
			if err != nil {
				t.Fatalf("NewCommercialCapital(fn=%d): %v", fn, err)
			}
			if cc.SurplusValueProduced != 0 {
				t.Errorf("fn=%d: SurplusValueProduced = %d, want 0", fn, cc.SurplusValueProduced)
			}
		})
	}
}

// TestNewCommercialCapital_NonPositiveMoney verifies that moneyAdvanced == 0 and
// moneyAdvanced < 0 both return ErrNonPositiveMoney.
func TestNewCommercialCapital_NonPositiveMoney(t *testing.T) {
	t.Parallel()

	for _, bad := range []Pence{0, -1, -300000} {
		bad := bad
		t.Run("", func(t *testing.T) {
			t.Parallel()
			if _, err := NewCommercialCapital(bad, "linen", FunctionRealisation); !errors.Is(err, ErrNonPositiveMoney) {
				t.Errorf("moneyAdvanced=%d: err = %v, want ErrNonPositiveMoney", bad, err)
			}
		})
	}
}

// --- NewMerchantCircuit ---

// ch17Commodity is the produced commodity-capital of Vol. III Ch. 17: "the
// total industrial capital advanced … = 720c + 180v = 900 … s' = 100%. The
// product therefore = 720c + 180v + 180s" = 1,080. Marx's unit is "say million
// £"; the fixture keeps his figures as £, at 100 decimal pence per £.
func ch17Commodity(t *testing.T) CommodityCapitalForm {
	t.Helper()
	f, err := NewCommodityCapitalForm(72000, 18000, 18000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm(720c+180v+180s): %v", err)
	}
	return f
}

// TestNewMerchantCircuit_Ch17BuysBelowValue covers R-4981da and R-35b53a: the
// merchant buys C at 720c + 180v + 162s = 1,062 and "sells the commodities at
// 1,062 + 18 = 1,080, i.e., at their price of production … Yet he does not sell
// the commodities above their value … precisely because he has bought them from
// the industrial capitalist below their value." His 18 plus the industrial
// capitalist's 162 is the whole s of 180.
func TestNewMerchantCircuit_Ch17BuysBelowValue(t *testing.T) {
	t.Parallel()

	f := ch17Commodity(t)
	mc, err := NewMerchantCircuit(f, 106200, 108000)
	if err != nil {
		t.Fatalf("NewMerchantCircuit: %v", err)
	}
	if mc.CommodityValue != 108000 {
		t.Errorf("CommodityValue = %d, want 108000 (1,080)", mc.CommodityValue)
	}
	if mc.Profit() != 1800 {
		t.Errorf("Profit() = %d, want 1800 (the merchant's 18)", mc.Profit())
	}
	if mc.IndustrialProfit() != 16200 {
		t.Errorf("IndustrialProfit() = %d, want 16200 (the industrialists' 162)", mc.IndustrialProfit())
	}
	if !mc.SoldAtValue() {
		t.Error("SoldAtValue() = false, want true: 1,080 is the value of C")
	}
	if mc.Profit()+mc.IndustrialProfit() != f.SurplusValue {
		t.Errorf("merchant + industrial profit = %d, want s = %d", mc.Profit()+mc.IndustrialProfit(), f.SurplusValue)
	}
	if mc.MoneyAdvanced >= mc.CommodityValue {
		t.Errorf("purchase price %d must be below the value %d", mc.MoneyAdvanced, mc.CommodityValue)
	}
}

// TestNewMerchantCircuit_RefusesProfitUponAlienation covers R-4981da: the
// old canonical circuit (commodity worth £3,000 bought at £3,000 and sold at
// £3,300) sells 10% above value, which is the view Marx refutes. Ch. 16's
// linen dealer turns £3,000 into £3,300 only because, by Ch. 17, the linen he
// bought for £3,000 is worth £3,300.
func TestNewMerchantCircuit_RefusesProfitUponAlienation(t *testing.T) {
	t.Parallel()

	worth3000, err := NewCommodityCapitalForm(240000, 30000, 30000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	if _, err := NewMerchantCircuit(worth3000, 300000, 330000); !errors.Is(err, ErrSoldAboveValue) {
		t.Errorf("selling £3,000 of value at £3,300: err = %v, want ErrSoldAboveValue", err)
	}

	// The same advance and return are a valid circuit once the linen is worth
	// £3,300: the dealer's £300 (10% on £3,000) comes out of its s.
	worth3300, err := NewCommodityCapitalForm(240000, 30000, 60000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	mc, err := NewMerchantCircuit(worth3300, Pence(LinenMerchant().MoneyAdvanced), 330000)
	if err != nil {
		t.Fatalf("NewMerchantCircuit(linen worth £3,300): %v", err)
	}
	if mc.Profit() != 30000 {
		t.Errorf("Profit() = %d, want 30000 (10%% of £3,000)", mc.Profit())
	}
}

// TestNewMerchantCircuit_ProfitBoundedBySurplusValue covers R-35b53a: the
// merchant's profit can never exceed the producers' s, because he cannot sell
// above c+v+s and the industrial capitalist cannot sell below c+v.
func TestNewMerchantCircuit_ProfitBoundedBySurplusValue(t *testing.T) {
	t.Parallel()

	f := ch17Commodity(t)
	for _, tc := range []struct {
		name               string
		advanced, returned Pence
		want               error
	}{
		{"sold one penny above value", 106200, 108001, ErrSoldAboveValue},
		{"bought one penny below c+v", 89999, 108000, ErrBoughtBelowCostPrice},
		{"bought at c+v, sold at value: profit == s", 90000, 108000, nil},
		{"sold below value", 106200, 107000, nil},
		{"no profit", 106200, 106200, ErrNoProfit},
		{"nothing advanced", 0, 108000, ErrNonPositiveMoney},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mc, err := NewMerchantCircuit(f, tc.advanced, tc.returned)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if err == nil && mc.Profit() > f.SurplusValue {
				t.Errorf("Profit() = %d exceeds s = %d", mc.Profit(), f.SurplusValue)
			}
		})
	}
}

// TestMerchantCircuit_ValidateValueMismatch verifies that a hand-built circuit
// whose commodity_value is not the form's c+v+s is refused.
func TestMerchantCircuit_ValidateValueMismatch(t *testing.T) {
	t.Parallel()

	mc := MerchantCircuit{Commodity: ch17Commodity(t), MoneyAdvanced: 106200, CommodityValue: 120000, MoneyReturned: 110000}
	if err := mc.Validate(); !errors.Is(err, ErrValueMismatch) {
		t.Errorf("Validate() = %v, want ErrValueMismatch", err)
	}
}

// --- NewCommodityCapitalForm ---

// TestNewCommodityCapitalForm_Ch17Product covers the handoff from industrial
// to commercial capital with Marx's own product, 720c + 180v + 180s = 1,080
// (Ch. 17). The earlier 400c + 100v + 100s figure (R-3c4789) occurs nowhere in
// Ch. 16. SourceCapital == "industrial": commercial capital can only handle
// what industrial capital has already produced.
func TestNewCommodityCapitalForm_Ch17Product(t *testing.T) {
	t.Parallel()

	f := ch17Commodity(t)
	if f.TotalValue() != 108000 {
		t.Errorf("TotalValue() = %d, want 108000 (720c+180v+180s = 1,080)", f.TotalValue())
	}
	if f.SourceCapital != "industrial" {
		t.Errorf("SourceCapital = %q, want %q", f.SourceCapital, "industrial")
	}
}

// TestCommodityCapitalForm_ValueAtMELT covers the path from the merchant's
// decimal pence to labour-time (#526, R-c850e1): Ch. 17's £720 c + £180 v +
// £180 s at 100 per £ is 172,800 + 43,200 + 43,200 canonical pence, and at the
// MELT (£1 = 2,400 labour-minutes) 1,728,000 + 432,000 + 432,000 minutes.
func TestCommodityCapitalForm_ValueAtMELT(t *testing.T) {
	t.Parallel()

	f := ch17Commodity(t)
	if got := f.ConstantCapital.Canonical(); got != 172_800 {
		t.Errorf("c canonical = %d pence, want 172800", got)
	}
	c, v, s := f.Value()
	if c != 1_728_000 || v != 432_000 || s != 432_000 {
		t.Errorf("Value() = %d, %d, %d; want 1728000, 432000, 432000", c, v, s)
	}

	// An odd decimal penny is 24 labour-minutes exactly, and the parts add up
	// to the labour-time of the total.
	odd, err := NewCommodityCapitalForm(1, 3, 5)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	oc, ov, os := odd.Value()
	if oc != 24 || ov != 72 || os != 120 {
		t.Errorf("Value() = %d, %d, %d; want 24, 72, 120", oc, ov, os)
	}
	if sum := int64(oc) + int64(ov) + int64(os); sum != int64(odd.TotalValue().LabourMinutes()) {
		t.Errorf("parts %d != total %d", sum, odd.TotalValue().LabourMinutes())
	}
}

// TestNewCommodityCapitalForm_ZeroFields verifies that all-zero fields are valid
// (commercial capital may handle commodity-capital where surplus has been
// temporarily zero in an accounting period).
func TestNewCommodityCapitalForm_ZeroFields(t *testing.T) {
	t.Parallel()

	f, err := NewCommodityCapitalForm(0, 0, 0)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm(0,0,0): %v", err)
	}
	if f.TotalValue() != 0 {
		t.Errorf("TotalValue() = %d, want 0", f.TotalValue())
	}
	if f.SourceCapital != "industrial" {
		t.Errorf("SourceCapital = %q, want %q", f.SourceCapital, "industrial")
	}
}

// TestNewCommodityCapitalForm_NegativeMagnitude verifies that a negative c, v, or s
// returns ErrNegativeMagnitude.
func TestNewCommodityCapitalForm_NegativeMagnitude(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		c, v, s Pence
	}{
		{"negative c", -1, 10000, 10000},
		{"negative v", 40000, -1, 10000},
		{"negative s", 40000, 10000, -1},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewCommodityCapitalForm(tc.c, tc.v, tc.s); !errors.Is(err, ErrNegativeMagnitude) {
				t.Errorf("%s: err = %v, want ErrNegativeMagnitude", tc.name, err)
			}
		})
	}
}

// TestCommodityCapitalForm_Validate_NonIndustrialSource verifies that
// Validate() returns ErrNonIndustrialSource when SourceCapital is not "industrial".
// (NewCommodityCapitalForm always sets "industrial", but Validate() is the
// contract-enforcing gate.)
func TestCommodityCapitalForm_Validate_NonIndustrialSource(t *testing.T) {
	t.Parallel()

	bad := CommodityCapitalForm{
		ConstantCapital: 40000,
		VariableCapital: 10000,
		SurplusValue:    10000,
		SourceCapital:   "commercial", // wrong — must be industrial
	}
	if err := bad.Validate(); !errors.Is(err, ErrNonIndustrialSource) {
		t.Errorf("Validate() = %v, want ErrNonIndustrialSource", err)
	}
}

// TestLinenMerchant_Fixture cross-checks the LinenMerchant() helper so that
// MoneyAdvanced == YardsBought × PricePerYardPence.
func TestLinenMerchant_Fixture(t *testing.T) {
	t.Parallel()

	lm := LinenMerchant()
	if lm.MoneyAdvanced != Pence(lm.YardsBought)*lm.PricePerYardPence {
		t.Errorf("MoneyAdvanced %d != YardsBought %d × PricePerYardPence %d = %d",
			lm.MoneyAdvanced, lm.YardsBought, lm.PricePerYardPence,
			Pence(lm.YardsBought)*lm.PricePerYardPence)
	}
	if lm.MoneyAdvanced != 300000 {
		t.Errorf("MoneyAdvanced = %d, want 300000 (£3,000)", lm.MoneyAdvanced)
	}
}
