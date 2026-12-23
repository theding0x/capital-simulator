package merchant

import (
	"encoding/hex"
	"errors"
	"testing"
)

// --- CommercialProfitID ---

// TestNewCommercialProfitID_HexUnique asserts IDs are non-empty, 24 hex chars
// (96-bit), unique, and that IsZero works correctly.
func TestNewCommercialProfitID_HexUnique(t *testing.T) {
	t.Parallel()

	seen := make(map[CommercialProfitID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewCommercialProfitID()
		if id.IsZero() {
			t.Fatal("NewCommercialProfitID returned the empty id")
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

// TestCommercialProfitID_IsZero asserts IsZero returns true for the empty string
// and false for a freshly generated id.
func TestCommercialProfitID_IsZero(t *testing.T) {
	t.Parallel()

	var empty CommercialProfitID
	if !empty.IsZero() {
		t.Error("empty CommercialProfitID.IsZero() = false, want true")
	}
	id := NewCommercialProfitID()
	if id.IsZero() {
		t.Error("freshly generated CommercialProfitID.IsZero() = true, want false")
	}
}

// --- NewCommercialProfit ---

// TestNewCommercialProfit_MarxFixture covers Vol. III Ch. 17 (R-3d5999,
// R-6d8078): industrial capital 720c + 180v = 900 with s = 180, plus "£100 of
// merchant's capital": "the average rate of profit = 180/900 = 20%" becomes
// "180/1,000 = 18%". In decimal pence: productive=90000, commercial=10000,
// surplus=18000. (The old fixture read 720c and 180v as productive and
// commercial capital.)
// unadjusted = round_half_up(18000*10000, 90000)  = 2000 bp (20%)
// adjusted   = round_half_up(18000*10000, 100000) = 1800 bp (18%)
// Invariant 2: AdjustedRateBP < UnadjustedRateBP.
// NewValueCreated must be 0.
func TestNewCommercialProfit_MarxFixture(t *testing.T) {
	t.Parallel()

	cp, err := NewCommercialProfit(90000, 10000, 18000)
	if err != nil {
		t.Fatalf("NewCommercialProfit: %v", err)
	}
	if cp.UnadjustedRateBP != 2000 {
		t.Errorf("UnadjustedRateBP = %d, want 2000 (20%%)", cp.UnadjustedRateBP)
	}
	if cp.AdjustedRateBP != 1800 {
		t.Errorf("AdjustedRateBP = %d, want 1800 (18%%)", cp.AdjustedRateBP)
	}
	// Invariant 2: commercial capital dilutes the general rate.
	if cp.AdjustedRateBP >= cp.UnadjustedRateBP {
		t.Errorf("invariant 2 violated: AdjustedRateBP %d >= UnadjustedRateBP %d",
			cp.AdjustedRateBP, cp.UnadjustedRateBP)
	}
	if cp.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0 (commercial activity creates no new value)", cp.NewValueCreated)
	}
	if cp.ProductiveCapital != 90000 {
		t.Errorf("ProductiveCapital = %d, want 90000", cp.ProductiveCapital)
	}
	if cp.CommercialCapital != 10000 {
		t.Errorf("CommercialCapital = %d, want 10000", cp.CommercialCapital)
	}
	if cp.SurplusValue != 18000 {
		t.Errorf("SurplusValue = %d, want 18000", cp.SurplusValue)
	}
	// Constructor assigns no ID or timestamp — the store does that.
	if !cp.ID.IsZero() {
		t.Errorf("ID = %q, want empty (store assigns it)", cp.ID)
	}
	if !cp.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero (store assigns it)", cp.CreatedAt)
	}
}

// TestNewCommercialProfit_RoundHalfUp covers Ch. 17's second case: "an
// additional capital of 50 is advanced besides the merchant's capital of 100
// … the total surplus-value of 180 is distributed with respect to a productive
// capital of 900 plus a merchant's capital of 150, together = 1,050. The
// average rate of profit, therefore, sinks to 17 1/7%".
// adjusted = round_half_up(18000*10000, 105000) = 1714 bp (17.142857…%)
func TestNewCommercialProfit_RoundHalfUp(t *testing.T) {
	t.Parallel()

	cp, err := NewCommercialProfit(90000, 15000, 18000)
	if err != nil {
		t.Fatalf("NewCommercialProfit: %v", err)
	}
	if cp.AdjustedRateBP != 1714 {
		t.Errorf("AdjustedRateBP = %d, want 1714 (17 1/7%%, round-half-up)", cp.AdjustedRateBP)
	}
	if cp.UnadjustedRateBP != 2000 {
		t.Errorf("UnadjustedRateBP = %d, want 2000", cp.UnadjustedRateBP)
	}
}

// TestNewCommercialProfit_ZeroSurplus verifies that surplus_value == 0 is valid:
// both rates are 0, no error.
func TestNewCommercialProfit_ZeroSurplus(t *testing.T) {
	t.Parallel()

	cp, err := NewCommercialProfit(90000, 10000, 0)
	if err != nil {
		t.Fatalf("NewCommercialProfit(surplus=0): %v", err)
	}
	if cp.UnadjustedRateBP != 0 {
		t.Errorf("UnadjustedRateBP = %d, want 0", cp.UnadjustedRateBP)
	}
	if cp.AdjustedRateBP != 0 {
		t.Errorf("AdjustedRateBP = %d, want 0", cp.AdjustedRateBP)
	}
}

// TestNewCommercialProfit_ErrNonPositiveCapital verifies that productiveCapital == 0
// and commercialCapital == 0 both return ErrNonPositiveCapital.
func TestNewCommercialProfit_ErrNonPositiveCapital(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		prod, com int64
	}{
		{"productiveCapital=0", 0, 10000},
		{"commercialCapital=0", 90000, 0},
		{"both zero", 0, 0},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewCommercialProfit(tc.prod, tc.com, 18000); !errors.Is(err, ErrNonPositiveCapital) {
				t.Errorf("%s: err = %v, want ErrNonPositiveCapital", tc.name, err)
			}
		})
	}
}

// TestNewCommercialProfit_ErrNegativeSurplusValue verifies that surplus_value < 0
// returns ErrNegativeSurplusValue.
func TestNewCommercialProfit_ErrNegativeSurplusValue(t *testing.T) {
	t.Parallel()

	if _, err := NewCommercialProfit(90000, 10000, -1); !errors.Is(err, ErrNegativeSurplusValue) {
		t.Errorf("surplus=-1: err = %v, want ErrNegativeSurplusValue", err)
	}
}

// --- NewAdjustedGeneralRate ---

// TestNewAdjustedGeneralRate_MarxFixture mirrors Ch. 17 (900 + 100, 20% → 18%) and
// asserts invariant 2: AdjustedRateBP < UnadjustedRateBP.
func TestNewAdjustedGeneralRate_MarxFixture(t *testing.T) {
	t.Parallel()

	agr, err := NewAdjustedGeneralRate(90000, 10000, 18000)
	if err != nil {
		t.Fatalf("NewAdjustedGeneralRate: %v", err)
	}
	if agr.UnadjustedRateBP != 2000 {
		t.Errorf("UnadjustedRateBP = %d, want 2000", agr.UnadjustedRateBP)
	}
	if agr.AdjustedRateBP != 1800 {
		t.Errorf("AdjustedRateBP = %d, want 1800", agr.AdjustedRateBP)
	}
	// Invariant 2.
	if agr.AdjustedRateBP >= agr.UnadjustedRateBP {
		t.Errorf("invariant 2 violated: AdjustedRateBP %d >= UnadjustedRateBP %d",
			agr.AdjustedRateBP, agr.UnadjustedRateBP)
	}
}

// TestNewAdjustedGeneralRate_ErrNonPositiveCapital verifies sentinel errors.
func TestNewAdjustedGeneralRate_ErrNonPositiveCapital(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		prod, com int64
	}{
		{"productiveCapital=0", 0, 10000},
		{"commercialCapital=0", 90000, 0},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewAdjustedGeneralRate(tc.prod, tc.com, 18000); !errors.Is(err, ErrNonPositiveCapital) {
				t.Errorf("%s: err = %v, want ErrNonPositiveCapital", tc.name, err)
			}
		})
	}
}

// TestNewAdjustedGeneralRate_ErrNegativeSurplusValue verifies the surplus_value sentinel.
func TestNewAdjustedGeneralRate_ErrNegativeSurplusValue(t *testing.T) {
	t.Parallel()

	if _, err := NewAdjustedGeneralRate(90000, 10000, -1); !errors.Is(err, ErrNegativeSurplusValue) {
		t.Errorf("surplus=-1: err = %v, want ErrNegativeSurplusValue", err)
	}
}

// --- NewSurplusValueDeduction ---

// TestNewSurplusValueDeduction_MarxFixture covers Ch. 17's split: the merchant's
// capital of 100 is "1/10 of the total capital of 1,000. Therefore, it
// participates to the extent of 1/10 in the total surplus-value of 180" = 18;
// "the profit to be distributed among the other 9/10 … is only = 162".
// total=18000, productive=90000, commercial=10000 (decimal pence, £ = 100).
// Invariant 1: conservation (sum == total).
func TestNewSurplusValueDeduction_MarxFixture(t *testing.T) {
	t.Parallel()

	d, err := NewSurplusValueDeduction(18000, 90000, 10000)
	if err != nil {
		t.Fatalf("NewSurplusValueDeduction: %v", err)
	}
	if d.MerchantShare != 1800 {
		t.Errorf("MerchantShare = %d, want 1800 (18)", d.MerchantShare)
	}
	if d.ProductiveCapitalistShare != 16200 {
		t.Errorf("ProductiveCapitalistShare = %d, want 16200", d.ProductiveCapitalistShare)
	}
	// Invariant 1: conservation.
	if d.MerchantShare+d.ProductiveCapitalistShare != d.TotalSurplusValue {
		t.Errorf("invariant 1 violated: %d + %d = %d != TotalSurplusValue %d",
			d.MerchantShare, d.ProductiveCapitalistShare,
			d.MerchantShare+d.ProductiveCapitalistShare, d.TotalSurplusValue)
	}
}

// TestNewSurplusValueDeduction_ErrNonPositiveCapital verifies sentinel errors.
func TestNewSurplusValueDeduction_ErrNonPositiveCapital(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		prod, com int64
	}{
		{"productiveCapital=0", 0, 10000},
		{"commercialCapital=0", 90000, 0},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewSurplusValueDeduction(18000, tc.prod, tc.com); !errors.Is(err, ErrNonPositiveCapital) {
				t.Errorf("%s: err = %v, want ErrNonPositiveCapital", tc.name, err)
			}
		})
	}
}

// TestNewSurplusValueDeduction_ErrNegativeSurplusValue verifies the surplus_value sentinel.
func TestNewSurplusValueDeduction_ErrNegativeSurplusValue(t *testing.T) {
	t.Parallel()

	if _, err := NewSurplusValueDeduction(-1, 90000, 10000); !errors.Is(err, ErrNegativeSurplusValue) {
		t.Errorf("total=-1: err = %v, want ErrNegativeSurplusValue", err)
	}
}

// --- NewCommercialWorker ---

// TestNewCommercialWorker_ClerkFixture covers the commercial clerk of Vol. III
// Ch. 17, whose unpaid labour "while it does not create surplus-value, enables
// him to appropriate surplus-value" (R-ef2a2b). The chapter gives no hours, so
// the fixture is illustrative, not Marx's: it borrows Vol. I Ch. 9's working
// day of 12 hours with 6 necessary (720 and 360 labour-minutes). The earlier
// 14400/28800 claimed to be from Ch. 17 and was 240/480 hours, not 4/8.
func TestNewCommercialWorker_ClerkFixture(t *testing.T) {
	t.Parallel()

	w, err := NewCommercialWorker(360, 720)
	if err != nil {
		t.Fatalf("NewCommercialWorker: %v", err)
	}
	if w.UnpaidLabourMinutes != 360 {
		t.Errorf("UnpaidLabourMinutes = %d, want 360", w.UnpaidLabourMinutes)
	}
	// Invariant: commercial worker creates no new value.
	if w.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", w.NewValueCreated)
	}
	if w.NecessaryLabourMinutes != 360 {
		t.Errorf("NecessaryLabourMinutes = %d, want 360", w.NecessaryLabourMinutes)
	}
	if w.WorkdayMinutes != 720 {
		t.Errorf("WorkdayMinutes = %d, want 720", w.WorkdayMinutes)
	}
}

// TestNewCommercialWorker_EqualWorkday verifies that workday == necessary is
// valid (zero unpaid labour).
func TestNewCommercialWorker_EqualWorkday(t *testing.T) {
	t.Parallel()

	w, err := NewCommercialWorker(360, 360)
	if err != nil {
		t.Fatalf("NewCommercialWorker(equal): %v", err)
	}
	if w.UnpaidLabourMinutes != 0 {
		t.Errorf("UnpaidLabourMinutes = %d, want 0", w.UnpaidLabourMinutes)
	}
}

// TestNewCommercialWorker_ErrNegativeLabourMinutes verifies boundary errors:
// workday < necessary returns ErrNegativeLabourMinutes; necessary == 0 also errors.
func TestNewCommercialWorker_ErrNegativeLabourMinutes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name            string
		necessary, work int64
	}{
		{"workday < necessary", 360, 359},
		{"necessary=0", 0, 720},
		{"necessary<0", -1, 720},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewCommercialWorker(tc.necessary, tc.work); !errors.Is(err, ErrNegativeLabourMinutes) {
				t.Errorf("%s: err = %v, want ErrNegativeLabourMinutes", tc.name, err)
			}
		})
	}
}

// --- NewUnpaidCommercialLabour ---

// TestNewUnpaidCommercialLabour_Valid verifies minutes=360 is accepted and
// NewValueCreated==0 (invariant 3).
func TestNewUnpaidCommercialLabour_Valid(t *testing.T) {
	t.Parallel()

	u, err := NewUnpaidCommercialLabour(360)
	if err != nil {
		t.Fatalf("NewUnpaidCommercialLabour: %v", err)
	}
	if u.Minutes != 360 {
		t.Errorf("Minutes = %d, want 360", u.Minutes)
	}
	if u.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", u.NewValueCreated)
	}
}

// TestNewUnpaidCommercialLabour_ZeroMinutes verifies minutes=0 is valid
// (invariant 3: minutes >= 0).
func TestNewUnpaidCommercialLabour_ZeroMinutes(t *testing.T) {
	t.Parallel()

	u, err := NewUnpaidCommercialLabour(0)
	if err != nil {
		t.Fatalf("NewUnpaidCommercialLabour(0): %v", err)
	}
	if u.Minutes != 0 {
		t.Errorf("Minutes = %d, want 0", u.Minutes)
	}
}

// TestNewUnpaidCommercialLabour_ErrNegativeLabourMinutes verifies minutes < 0
// returns ErrNegativeLabourMinutes.
func TestNewUnpaidCommercialLabour_ErrNegativeLabourMinutes(t *testing.T) {
	t.Parallel()

	if _, err := NewUnpaidCommercialLabour(-1); !errors.Is(err, ErrNegativeLabourMinutes) {
		t.Errorf("minutes=-1: err = %v, want ErrNegativeLabourMinutes", err)
	}
}

// --- NewWholesaleRetailSpread ---

// TestNewWholesaleRetailSpread_Valid uses Ch. 17's prices: the industrial
// capitalists sell to the merchant at 1,062 and he sells at 1,080, a spread of
// 18 (decimal pence at £ = 100: 106200 → 108000, spread 1800).
func TestNewWholesaleRetailSpread_Valid(t *testing.T) {
	t.Parallel()

	s, err := NewWholesaleRetailSpread(106200, 108000)
	if err != nil {
		t.Fatalf("NewWholesaleRetailSpread: %v", err)
	}
	if s.SpreadPence != 1800 {
		t.Errorf("SpreadPence = %d, want 1800", s.SpreadPence)
	}
	if s.WholesalePrice != 106200 {
		t.Errorf("WholesalePrice = %d, want 106200", s.WholesalePrice)
	}
	if s.RetailPrice != 108000 {
		t.Errorf("RetailPrice = %d, want 108000", s.RetailPrice)
	}
}

// TestNewWholesaleRetailSpread_ErrRetailNotGreater verifies that retail <= wholesale
// returns an error.
func TestNewWholesaleRetailSpread_ErrRetailNotGreater(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name              string
		wholesale, retail int64
	}{
		{"retail == wholesale", 106200, 106200},
		{"retail < wholesale", 106200, 106199},
		{"wholesale=0", 0, 108000},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewWholesaleRetailSpread(tc.wholesale, tc.retail); err == nil {
				t.Errorf("%s: expected error, got nil", tc.name)
			}
		})
	}
}

// --- NewCommercialPriceFormation ---

// TestNewCommercialPriceFormation_Ch17 covers R-ff2741: the industrial
// capitalists sell 720c + 180v + 180s to the merchant at 900 + 162 = 1,062,
// below its value; he adds 18% on his 100 and sells at 1,062 + 18 = 1,080,
// its value. Decimal pence, £ = 100.
func TestNewCommercialPriceFormation_Ch17(t *testing.T) {
	t.Parallel()

	f, err := NewCommodityCapitalForm(72000, 18000, 18000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	pf, err := NewCommercialPriceFormation(f, 10000, 0)
	if err != nil {
		t.Fatalf("NewCommercialPriceFormation: %v", err)
	}
	if pf.Rates.UnadjustedRateBP != 2000 || pf.Rates.AdjustedRateBP != 1800 {
		t.Errorf("rates = %d → %d bp, want 2000 → 1800 (20%% → 18%%)", pf.Rates.UnadjustedRateBP, pf.Rates.AdjustedRateBP)
	}
	if pf.Deduction.ProductiveCapitalistShare != 16200 || pf.Deduction.MerchantShare != 1800 {
		t.Errorf("split = %d + %d, want 16200 + 1800 (162 + 18)", pf.Deduction.ProductiveCapitalistShare, pf.Deduction.MerchantShare)
	}
	if pf.IndustrialPrice != 106200 {
		t.Errorf("IndustrialPrice = %d, want 106200 (1,062)", pf.IndustrialPrice)
	}
	if pf.MerchantPrice != 108000 {
		t.Errorf("MerchantPrice = %d, want 108000 (1,080)", pf.MerchantPrice)
	}
	if pf.MerchantPrice != f.TotalValue() {
		t.Errorf("merchant sells at %d, want the value %d", pf.MerchantPrice, f.TotalValue())
	}
	if pf.IndustrialPrice >= f.TotalValue() {
		t.Errorf("industrial price %d must be below the value %d", pf.IndustrialPrice, f.TotalValue())
	}
	if pf.Circuit.Profit() != 1800 || !pf.Circuit.SoldAtValue() {
		t.Errorf("circuit profit = %d, sold at value = %v; want 1800, true", pf.Circuit.Profit(), pf.Circuit.SoldAtValue())
	}
	// The merchant's 18 on 100 is the adjusted general rate.
	if got := int64(pf.Circuit.Profit()) * basisPoints / int64(pf.MerchantCapital); got != pf.Rates.AdjustedRateBP {
		t.Errorf("merchant's rate = %d bp, want the general rate %d", got, pf.Rates.AdjustedRateBP)
	}
	if pf.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", pf.NewValueCreated)
	}
}

// TestNewCommercialPriceFormation_Ch17CirculationCosts50 covers Ch. 17's second
// case: "an additional capital of 50 is advanced besides the merchant's capital
// of 100"; the rate "sinks to 17 1/7%", "the industrial capitalist sells his
// commodities to the merchant at 900 + 154 2/7" and "the merchant sells them at
// 1,130 (1,080 + 50 for costs which he must recover)". 154 2/7 is 15428.57
// decimal pence: half-up gives the merchant 2571 and leaves the industrialists
// 15429.
func TestNewCommercialPriceFormation_Ch17CirculationCosts50(t *testing.T) {
	t.Parallel()

	f, err := NewCommodityCapitalForm(72000, 18000, 18000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	pf, err := NewCommercialPriceFormation(f, 10000, 5000)
	if err != nil {
		t.Fatalf("NewCommercialPriceFormation: %v", err)
	}
	if pf.MerchantCapital != 10000 || pf.CirculationCosts != 5000 || pf.Rates.CommercialCapital != 15000 {
		t.Errorf("B, K, B+K = %d, %d, %d; want 10000, 5000, 15000", pf.MerchantCapital, pf.CirculationCosts, pf.Rates.CommercialCapital)
	}
	if pf.Rates.AdjustedRateBP != 1714 {
		t.Errorf("AdjustedRateBP = %d, want 1714 (17 1/7%%)", pf.Rates.AdjustedRateBP)
	}
	if pf.Deduction.ProductiveCapitalistShare != 15429 || pf.Deduction.MerchantShare != 2571 {
		t.Errorf("split = %d + %d, want 15429 + 2571", pf.Deduction.ProductiveCapitalistShare, pf.Deduction.MerchantShare)
	}
	if pf.IndustrialPrice != 105429 {
		t.Errorf("IndustrialPrice = %d, want 105429 (900 + 154 2/7)", pf.IndustrialPrice)
	}
	if pf.MerchantPrice != 113000 {
		t.Errorf("MerchantPrice = %d, want 113000 (1,080 + 50)", pf.MerchantPrice)
	}
	// The costs raise the price, not the value or the profit.
	if pf.Circuit.CommodityValue != 108000 || pf.Circuit.MoneyReturned != 113000 || pf.Circuit.SoldAtValue() {
		t.Errorf("circuit = %+v, want value 108000 sold at 113000", pf.Circuit)
	}
	if pf.Circuit.Profit() != 2571 || pf.Circuit.IndustrialProfit()+pf.Circuit.Profit() != f.SurplusValue {
		t.Errorf("profits = %d + %d, want 15429 + 2571 = s", pf.Circuit.IndustrialProfit(), pf.Circuit.Profit())
	}
	if pf.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", pf.NewValueCreated)
	}
}

// TestNewCommercialPriceFormation_CostsAddToPriceOnly sweeps magnitudes that do
// not divide evenly: the shares always sum to s and the merchant's price is
// always the value plus the costs, to the penny.
func TestNewCommercialPriceFormation_CostsAddToPriceOnly(t *testing.T) {
	t.Parallel()

	f, err := NewCommodityCapitalForm(72001, 17999, 18007)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	for _, b := range []Pence{7, 9999, 10000, MaxPriceFormationPence} {
		for _, k := range []Pence{0, 1, 4999, 5000, MaxPriceFormationPence} {
			pf, err := NewCommercialPriceFormation(f, b, k)
			if err != nil {
				t.Fatalf("B=%d K=%d: %v", b, k, err)
			}
			if pf.Deduction.ProductiveCapitalistShare+pf.Deduction.MerchantShare != 18007 {
				t.Errorf("B=%d K=%d: shares %+v do not sum to s", b, k, pf.Deduction)
			}
			if pf.MerchantPrice != f.TotalValue()+k {
				t.Errorf("B=%d K=%d: merchant price %d, want %d", b, k, pf.MerchantPrice, f.TotalValue()+k)
			}
		}
	}
}

// TestNewCommercialPriceFormation_MerchantCapital150NoCosts is not a case of
// Marx's: if all 150 bought commodities and nothing went on circulation costs,
// the rate and the industrial price would be those of his second case, and the
// merchant would sell at the value, 1,080, not at 1,130.
func TestNewCommercialPriceFormation_MerchantCapital150NoCosts(t *testing.T) {
	t.Parallel()

	f, err := NewCommodityCapitalForm(72000, 18000, 18000)
	if err != nil {
		t.Fatalf("NewCommodityCapitalForm: %v", err)
	}
	pf, err := NewCommercialPriceFormation(f, 15000, 0)
	if err != nil {
		t.Fatalf("NewCommercialPriceFormation: %v", err)
	}
	if pf.Rates.AdjustedRateBP != 1714 {
		t.Errorf("AdjustedRateBP = %d, want 1714 (17 1/7%%)", pf.Rates.AdjustedRateBP)
	}
	if pf.IndustrialPrice != 105429 {
		t.Errorf("IndustrialPrice = %d, want 105429 (900 + 154 2/7)", pf.IndustrialPrice)
	}
	if pf.MerchantPrice != 108000 {
		t.Errorf("MerchantPrice = %d, want 108000", pf.MerchantPrice)
	}
}

// TestNewCommercialPriceFormation_Errors covers the refusals.
func TestNewCommercialPriceFormation_Errors(t *testing.T) {
	t.Parallel()

	ok, _ := NewCommodityCapitalForm(72000, 18000, 18000)
	noS, _ := NewCommodityCapitalForm(72000, 18000, 0)
	noK, _ := NewCommodityCapitalForm(0, 0, 18000)
	huge, _ := NewCommodityCapitalForm(MaxPriceFormationPence+1, 0, 18000)
	for _, tc := range []struct {
		name string
		f    CommodityCapitalForm
		b, k Pence
		want error
	}{
		{"no merchant capital", ok, 0, 0, ErrNonPositiveMerchantCapital},
		{"negative merchant capital", ok, -1, 0, ErrNonPositiveMerchantCapital},
		{"no industrial capital", noK, 10000, 0, ErrNonPositiveMerchantCapital},
		{"no surplus-value: no merchant's profit", noS, 10000, 0, ErrNoProfit},
		{"not industrial", CommodityCapitalForm{ConstantCapital: 1, SourceCapital: "merchant"}, 10000, 0, ErrNonIndustrialSource},
		{"too large", huge, 10000, 0, ErrMagnitudeTooLarge},
		{"merchant capital too large", ok, MaxPriceFormationPence + 1, 0, ErrMagnitudeTooLarge},
		{"negative circulation costs", ok, 10000, -1, ErrNegativeCirculationCosts},
		{"circulation costs too large", ok, 10000, MaxPriceFormationPence + 1, ErrMagnitudeTooLarge},
		{"costs alone, no merchant capital", ok, 0, 5000, ErrNonPositiveMerchantCapital},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewCommercialPriceFormation(tc.f, tc.b, tc.k); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestCommercialProfit_AdjustedNeverAboveUnadjusted covers R-6d8078: on the
// rounded basis points the adjusted rate is never above the unadjusted one,
// and the exact rate is strictly lower whenever s > 0 (s·C < s·(C+B)). At
// s == 0 both are 0; a tiny merchant capital can round to the same bp.
func TestCommercialProfit_AdjustedNeverAboveUnadjusted(t *testing.T) {
	t.Parallel()

	for _, c := range []int64{1, 7, 900, 90000, 1_000_000} {
		for _, b := range []int64{1, 3, 100, 10000, 1_000_000} {
			for _, sv := range []int64{0, 1, 180, 18000, 999_999} {
				cp, err := NewCommercialProfit(c, b, sv)
				if err != nil {
					t.Fatalf("NewCommercialProfit(%d, %d, %d): %v", c, b, sv, err)
				}
				if cp.AdjustedRateBP > cp.UnadjustedRateBP {
					t.Errorf("C=%d B=%d s=%d: adjusted %d > unadjusted %d", c, b, sv, cp.AdjustedRateBP, cp.UnadjustedRateBP)
				}
				if sv > 0 && !(sv*c < sv*(c+b)) {
					t.Errorf("C=%d B=%d s=%d: exact rate not strictly lower", c, b, sv)
				}
			}
		}
	}
	// The rounding case the issue names: B tiny against C, both 2000 bp.
	cp, _ := NewCommercialProfit(90000, 1, 18000)
	if cp.AdjustedRateBP != cp.UnadjustedRateBP {
		t.Errorf("tiny B: adjusted %d, unadjusted %d; expected equal after rounding", cp.AdjustedRateBP, cp.UnadjustedRateBP)
	}
}
