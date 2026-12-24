package merchant

import (
	"encoding/hex"
	"errors"
	"testing"
)

// --- MerchantTurnoverID ---

// TestNewMerchantTurnoverID_HexUnique asserts IDs are non-empty, 24 hex chars
// (96-bit), unique, and that IsZero works correctly.
func TestNewMerchantTurnoverID_HexUnique(t *testing.T) {
	t.Parallel()

	seen := make(map[MerchantTurnoverID]struct{}, 256)
	for i := 0; i < 256; i++ {
		id := NewMerchantTurnoverID()
		if id.IsZero() {
			t.Fatal("NewMerchantTurnoverID returned the empty id")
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

// TestMerchantTurnoverID_IsZero asserts IsZero returns true for the empty string
// and false for a freshly generated id.
func TestMerchantTurnoverID_IsZero(t *testing.T) {
	t.Parallel()

	var empty MerchantTurnoverID
	if !empty.IsZero() {
		t.Error("empty MerchantTurnoverID.IsZero() = false, want true")
	}
	id := NewMerchantTurnoverID()
	if id.IsZero() {
		t.Error("freshly generated MerchantTurnoverID.IsZero() = true, want false")
	}
}

// --- NewMerchantTurnover ---

// TestNewMerchantTurnover_1Turnover covers Vol. III Ch. 18's sugar (R-0a27f6):
// "If the price of production of 1 lb. of sugar were £1, the merchant could
// buy 100 lbs. of sugar with £100 … if the average annual rate of profit is
// 15%, he would add £15 to the £100, and 3s. to £1". Decimal pence, £ = 100:
// £100 = 10000, £15 = 1500, 3s. = 15.
func TestNewMerchantTurnover_1Turnover(t *testing.T) {
	t.Parallel()

	mt, err := NewMerchantTurnover(10000, 1500, 1, 100)
	if err != nil {
		t.Fatalf("NewMerchantTurnover: %v", err)
	}
	if mt.AnnualMerchantProfit != 1500 {
		t.Errorf("AnnualMerchantProfit = %d, want 1500 (£15)", mt.AnnualMerchantProfit)
	}
	if mt.MarkupPerUnit != 15 {
		t.Errorf("MarkupPerUnit = %d, want 15 (3s. a lb)", mt.MarkupPerUnit)
	}
	if mt.MarkupPerUnitExact != (Fraction{Num: 15, Den: 1}) {
		t.Errorf("MarkupPerUnitExact = %+v, want 15/1", mt.MarkupPerUnitExact)
	}
	if got := mt.SalePerTurnover(); got != 11500 {
		t.Errorf("SalePerTurnover() = %d, want 11500 (\"he will sell his commodities at 115\")", got)
	}
	// Constructor assigns no ID or timestamp — the store does that.
	if !mt.ID.IsZero() {
		t.Errorf("ID = %q, want empty (store assigns it)", mt.ID)
	}
	if !mt.CreatedAt.IsZero() {
		t.Errorf("CreatedAt = %v, want zero (store assigns it)", mt.CreatedAt)
	}
}

// TestNewMerchantTurnover_5Turnover covers Ch. 18: "If his capital turns over
// five times a year, he will sell a commodity-capital he bought at 100 at 103
// five times a year, hence in a year a commodity-capital of 500 at 515. This
// gives the same annual profit of 15 on his advanced capital of 100." The
// markup on each turnover is p̄′/n = 15%/5 = 3%.
func TestNewMerchantTurnover_5Turnover(t *testing.T) {
	t.Parallel()

	mt1, err := NewMerchantTurnover(10000, 1500, 1, 100)
	if err != nil {
		t.Fatalf("NewMerchantTurnover (1-turn): %v", err)
	}
	mt5, err := NewMerchantTurnover(10000, 1500, 5, 100)
	if err != nil {
		t.Fatalf("NewMerchantTurnover (5-turn): %v", err)
	}
	if mt5.AnnualMerchantProfit != mt1.AnnualMerchantProfit || mt5.AnnualMerchantProfit != 1500 {
		t.Errorf("annual profit 1-turn %d, 5-turn %d; want 1500 both", mt1.AnnualMerchantProfit, mt5.AnnualMerchantProfit)
	}
	if mt1.MarkupRatePerTurnoverBP != 1500 || mt5.MarkupRatePerTurnoverBP != 300 {
		t.Errorf("markup rate per turnover = %d / %d bp, want 1500 / 300 (15%% / 3%%)", mt1.MarkupRatePerTurnoverBP, mt5.MarkupRatePerTurnoverBP)
	}
	if got := mt5.SalePerTurnover(); got != 10300 {
		t.Errorf("SalePerTurnover() = %d, want 10300 (103)", got)
	}
	if bought, sold := 5*mt5.MoneyAdvanced, 5*mt5.SalePerTurnover(); bought != 50000 || sold != 51500 {
		t.Errorf("a year's commodity-capital = %d at %d, want 50000 at 51500 (500 at 515)", bought, sold)
	}
	// Markup per lb is inversely proportional to turnover: 15 against 3.
	if mt5.MarkupPerUnit != 3 || mt1.MarkupPerUnit != 5*mt5.MarkupPerUnit {
		t.Errorf("markup per lb = %d / %d, want 15 / 3", mt1.MarkupPerUnit, mt5.MarkupPerUnit)
	}
}

// TestNewMerchantTurnover_SugarAtOneShilling covers Ch. 18's second price: "if
// the price of production of 1 lb. of sugar should fall to 1s., the merchant
// could buy 2,000 lbs. of sugar with £100, and sell the sugar at 1s. 1 4/5d.
// per lb." £15 over 2,000 lbs is 3/4 of a decimal penny, which is 1 4/5d. in
// £sd (3/4 × 240/100 = 9/5). Integer pence truncate it to 0; the exact
// fraction keeps it.
func TestNewMerchantTurnover_SugarAtOneShilling(t *testing.T) {
	t.Parallel()

	mt, err := NewMerchantTurnover(10000, 1500, 1, 2000)
	if err != nil {
		t.Fatalf("NewMerchantTurnover: %v", err)
	}
	if mt.AnnualMerchantProfit != 1500 {
		t.Errorf("AnnualMerchantProfit = %d, want 1500 (still £15 on £100)", mt.AnnualMerchantProfit)
	}
	if mt.MarkupPerUnitExact != (Fraction{Num: 3, Den: 4}) {
		t.Errorf("MarkupPerUnitExact = %+v, want 3/4 decimal penny", mt.MarkupPerUnitExact)
	}
	// In old pence (240 per £): 3/4 × 240 / 100 = 9/5 = 1 4/5d.
	d := NewFraction(mt.MarkupPerUnitExact.Num*240, mt.MarkupPerUnitExact.Den*PencePerPound)
	if d != (Fraction{Num: 9, Den: 5}) {
		t.Errorf("markup in £sd = %+v d, want 9/5 (1 4/5d.)", d)
	}
	if mt.MarkupPerUnit != 0 {
		t.Errorf("MarkupPerUnit = %d, want 0 (truncated; the exact field carries it)", mt.MarkupPerUnit)
	}
}

// TestMerchantTurnover_DeriveOnRead verifies Derive recomputes the unstored
// fields from the stored columns, as the MySQL store does on read.
func TestMerchantTurnover_DeriveOnRead(t *testing.T) {
	t.Parallel()

	want, err := NewMerchantTurnover(10000, 1500, 5, 100)
	if err != nil {
		t.Fatalf("NewMerchantTurnover: %v", err)
	}
	got := MerchantTurnover{
		MoneyAdvanced: 10000, GeneralRateBP: 1500, TurnoverCount: 5, UnitsPerTurnover: 100,
		AnnualMerchantProfit: 1500, MarkupPerUnit: 3,
	}
	got.Derive()
	if got != want {
		t.Errorf("Derive() = %+v, want %+v", got, want)
	}
	var zero MerchantTurnover
	zero.Derive() // must not divide by zero
}

// TestNewMerchantTurnover_TooLarge refuses inputs whose products overflow.
func TestNewMerchantTurnover_TooLarge(t *testing.T) {
	t.Parallel()

	if _, err := NewMerchantTurnover(Pence(MaxTurnoverMagnitude+1), 1500, 1, 100); !errors.Is(err, ErrTurnoverTooLarge) {
		t.Errorf("err = %v, want ErrTurnoverTooLarge", err)
	}
	if _, err := NewTurnoverEffectAnalysis(10000, 1500, 100, []int64{1, MaxTurnoverMagnitude + 1}); !errors.Is(err, ErrTurnoverTooLarge) {
		t.Errorf("err = %v, want ErrTurnoverTooLarge", err)
	}
}

// TestNewMerchantTurnover_Boundaries checks that every sentinel error is returned
// for its corresponding invalid input.
func TestNewMerchantTurnover_Boundaries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name                 string
		money                Pence
		rateBP, count, units int64
		wantErr              error
	}{
		{"moneyAdvanced=0", 0, 1500, 1, 300, ErrNonPositiveCapital},
		{"generalRateBP=0", 100000, 0, 1, 300, ErrNonPositiveCapital},
		{"turnoverCount=0", 100000, 1500, 0, 300, ErrInvalidTurnoverCount},
		{"unitsPerTurnover=0", 100000, 1500, 1, 0, ErrNoUnits},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewMerchantTurnover(tc.money, tc.rateBP, tc.count, tc.units)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("%s: err = %v, want %v", tc.name, err, tc.wantErr)
			}
		})
	}
}

// --- NewTurnoverEffectAnalysis ---

// TestNewTurnoverEffectAnalysis_MarxFixture covers Ch. 18's £100 at 15%,
// turned once and five times, on 100 lbs of sugar at £1 a turnover: £15 a
// year either way; 3s. (15) a lb at one turnover, 3 at five; markup rate per
// turnover 15% and 3%.
func TestNewTurnoverEffectAnalysis_MarxFixture(t *testing.T) {
	t.Parallel()

	a, err := NewTurnoverEffectAnalysis(10000, 1500, 100, []int64{1, 5})
	if err != nil {
		t.Fatalf("NewTurnoverEffectAnalysis: %v", err)
	}
	if a.AnnualMerchantProfit != 1500 {
		t.Errorf("AnnualMerchantProfit = %d, want 1500", a.AnnualMerchantProfit)
	}
	if len(a.Points) != 2 {
		t.Fatalf("len(Points) = %d, want 2", len(a.Points))
	}
	for i, want := range []TurnoverPoint{
		{TurnoverCount: 1, TotalUnits: 100, MarkupPerUnit: 15, MarkupRateBP: 1500, MarkupPerUnitExact: Fraction{Num: 15, Den: 1}},
		{TurnoverCount: 5, TotalUnits: 500, MarkupPerUnit: 3, MarkupRateBP: 300, MarkupPerUnitExact: Fraction{Num: 3, Den: 1}},
	} {
		if a.Points[i] != want {
			t.Errorf("Points[%d] = %+v, want %+v", i, a.Points[i], want)
		}
	}
}

// TestNewTurnoverEffectAnalysis_EmptyCounts verifies that an empty turnoverCounts
// slice returns ErrInvalidTurnoverCount.
func TestNewTurnoverEffectAnalysis_EmptyCounts(t *testing.T) {
	t.Parallel()

	_, err := NewTurnoverEffectAnalysis(100000, 1500, 300, []int64{})
	if !errors.Is(err, ErrInvalidTurnoverCount) {
		t.Errorf("empty counts: err = %v, want ErrInvalidTurnoverCount", err)
	}
}

// TestNewTurnoverEffectAnalysis_ZeroCountInSlice verifies that a count of 0 in
// the slice returns ErrInvalidTurnoverCount.
func TestNewTurnoverEffectAnalysis_ZeroCountInSlice(t *testing.T) {
	t.Parallel()

	_, err := NewTurnoverEffectAnalysis(100000, 1500, 300, []int64{1, 0, 3})
	if !errors.Is(err, ErrInvalidTurnoverCount) {
		t.Errorf("zero count in slice: err = %v, want ErrInvalidTurnoverCount", err)
	}
}

// --- NewMerchantPriceOfProduction ---

// TestNewMerchantPriceOfProduction_Valid uses Ch. 18's turned-once case: the
// sugar bought at £100 plus the average profit of 15 sells "at 115".
func TestNewMerchantPriceOfProduction_Valid(t *testing.T) {
	t.Parallel()

	p, err := NewMerchantPriceOfProduction(10000, 1500)
	if err != nil {
		t.Fatalf("NewMerchantPriceOfProduction: %v", err)
	}
	if p.PriceOfProduction != 11500 {
		t.Errorf("PriceOfProduction = %d, want 11500", p.PriceOfProduction)
	}
	if p.CostPrice != 10000 || p.AverageProfit != 1500 {
		t.Errorf("CostPrice, AverageProfit = %d, %d; want 10000, 1500", p.CostPrice, p.AverageProfit)
	}
}

// TestNewMerchantPriceOfProduction_ZeroCostPrice verifies that costPrice=0 with
// averageProfit>0 is valid (zero cost is non-negative).
func TestNewMerchantPriceOfProduction_ZeroCostPrice(t *testing.T) {
	t.Parallel()

	p, err := NewMerchantPriceOfProduction(0, 15000)
	if err != nil {
		t.Fatalf("NewMerchantPriceOfProduction(costPrice=0): %v", err)
	}
	if p.PriceOfProduction != 15000 {
		t.Errorf("PriceOfProduction = %d, want 15000", p.PriceOfProduction)
	}
}

// TestNewMerchantPriceOfProduction_NegativeInputs verifies that negative costPrice
// or negative averageProfit returns ErrNonPositiveCapital.
func TestNewMerchantPriceOfProduction_NegativeInputs(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name            string
		cost, avgProfit Pence
	}{
		{"negative costPrice", -1, 15000},
		{"negative averageProfit", 100000, -1},
		{"both negative", -1, -1},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewMerchantPriceOfProduction(tc.cost, tc.avgProfit)
			if !errors.Is(err, ErrNonPositiveCapital) {
				t.Errorf("%s: err = %v, want ErrNonPositiveCapital", tc.name, err)
			}
		})
	}
}

// TestNewFraction_Guards covers a zero or negative denominator, signs, an
// out-of-range stored row, zero turnovers and too many points.
func TestNewFraction_Guards(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		num, den int64
		want     Fraction
	}{
		{3, 0, Fraction{0, 1}},
		{3, -4, Fraction{0, 1}},
		{0, 5, Fraction{0, 1}},
		{-4, 6, Fraction{-2, 3}},
		{1500, 2000, Fraction{3, 4}},
	} {
		if got := NewFraction(tc.num, tc.den); got != tc.want {
			t.Errorf("NewFraction(%d, %d) = %+v, want %+v", tc.num, tc.den, got, tc.want)
		}
	}
	var huge MerchantTurnover
	huge.TurnoverCount, huge.UnitsPerTurnover, huge.AnnualMerchantProfit = 1<<32, 1<<32, 1500
	huge.Derive()
	if huge.MarkupPerUnitExact != (Fraction{}) {
		t.Errorf("Derive on out-of-range stored row = %+v, want untouched", huge.MarkupPerUnitExact)
	}
	if got := (MerchantTurnover{MoneyAdvanced: 10000}).SalePerTurnover(); got != 10000 {
		t.Errorf("SalePerTurnover on zero turnovers = %d, want 10000", got)
	}
	if _, err := NewTurnoverEffectAnalysis(10000, 1500, 100, make([]int64, MaxTurnoverPoints+1)); !errors.Is(err, ErrTurnoverTooLarge) {
		t.Errorf("too many points: err = %v, want ErrTurnoverTooLarge", err)
	}
}
