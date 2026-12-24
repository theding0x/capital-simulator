package profit

import (
	"errors"
	"testing"
)

// §I is algebraic: "Should the price of raw material fall by an amount = d,
// then s/C, or s/(c + v) becomes s/(C - d), or s/((c - d) + v). Thus, the rate
// of profit rises. Conversely, if the price of raw material rises …" The
// chapter's only figures are §II's capital, 2,000c + 400v + 600s, p' =
// 600/2,400 = 25%, and the fixtures start from it (#526, R-b8d68d). The
// raw-material share of c (£800) and d (£400) are illustrative, not Marx's.
//
// Rising branch: d = +£400 (factor 150), c = 2,400, C' = 2,800, p' = 600/2,800
// = 21.43% (2143 bp, rounded half-up).
func TestConstantCapitalPriceEffect_MarxCapital_Rise(t *testing.T) {
	t.Parallel()

	e := ConstantCapitalPriceEffect{
		FixedCapital:            1200,
		OriginalMaterialCapital: 800,
		PriceFactor:             150,
		VariableCapital:         400,
		SurplusValue:            600,
	}
	if got := e.OriginalConstantCapital(); got != 2000 {
		t.Errorf("original c: got %d, want 2000", got)
	}
	if got := e.NewConstantCapital(); got != 2400 {
		t.Errorf("new c: got %d, want 2400 (c + d)", got)
	}
	if got := e.OldProfitRate(); got != 2500 {
		t.Errorf("old p': got %d bp, want 2500 (600/2,400)", got)
	}
	if got := e.NewProfitRate(); got != 2143 {
		t.Errorf("new p': got %d bp, want 2143", got)
	}
	// Invariant [§I]: a price rise lowers the rate of profit (s, v unchanged).
	if e.Kind() != KindRise {
		t.Errorf("kind: got %q, want rise", e.Kind())
	}
	if e.NewProfitRate() >= e.OldProfitRate() {
		t.Errorf("price rise must lower p': new %d >= old %d", e.NewProfitRate(), e.OldProfitRate())
	}
}

// Falling branch: d = £400 (factor 50), c = 1,600, C' = 2,000, p' = s/((c -
// d) + v) = 600/2,000 = 30%.
func TestConstantCapitalPriceEffect_MarxCapital_Fall(t *testing.T) {
	t.Parallel()

	e := ConstantCapitalPriceEffect{
		FixedCapital:            1200,
		OriginalMaterialCapital: 800,
		PriceFactor:             50,
		VariableCapital:         400,
		SurplusValue:            600,
	}
	if got := e.NewConstantCapital(); got != 1600 {
		t.Errorf("new c: got %d, want 1600 (c - d)", got)
	}
	if got := e.OldProfitRate(); got != 2500 {
		t.Errorf("old p': got %d bp, want 2500", got)
	}
	if got := e.NewProfitRate(); got != 3000 {
		t.Errorf("new p': got %d bp, want 3000", got)
	}
	// Invariant [§I]: a price fall raises the rate of profit (s, v unchanged).
	if e.Kind() != KindFall {
		t.Errorf("kind: got %q, want fall", e.Kind())
	}
	if e.NewProfitRate() <= e.OldProfitRate() {
		t.Errorf("price fall must raise p': new %d <= old %d", e.NewProfitRate(), e.OldProfitRate())
	}
}

// A price factor of 100 is no fluctuation at all: c, and hence the rate of
// profit, is unchanged. With no fixed or material capital there is no rate.
func TestConstantCapitalPriceEffectBoundaries(t *testing.T) {
	t.Parallel()

	noChange := ConstantCapitalPriceEffect{FixedCapital: 1200, OriginalMaterialCapital: 800, PriceFactor: 100, VariableCapital: 400, SurplusValue: 600}
	if noChange.NewProfitRate() != noChange.OldProfitRate() {
		t.Errorf("factor 100: new %d != old %d", noChange.NewProfitRate(), noChange.OldProfitRate())
	}

	empty := ConstantCapitalPriceEffect{PriceFactor: 200}
	if got := empty.OldProfitRate(); got != 0 {
		t.Errorf("zero capital: old p' got %d, want 0", got)
	}
	if got := empty.NewProfitRate(); got != 0 {
		t.Errorf("zero capital: new p' got %d, want 0", got)
	}
}

// ComputePriceFluctuationAnalysis derives the rates and direction but assigns no
// ID or timestamp — the store does that on persistence.
func TestComputePriceFluctuationAnalysis(t *testing.T) {
	t.Parallel()

	a := ComputePriceFluctuationAnalysis(ConstantCapitalPriceEffect{
		FixedCapital:            1200,
		OriginalMaterialCapital: 800,
		PriceFactor:             150,
		VariableCapital:         400,
		SurplusValue:            600,
	})
	if a.OldProfitRate != 2500 || a.NewProfitRate != 2143 {
		t.Errorf("got old=%d new=%d, want 2500/2143", a.OldProfitRate, a.NewProfitRate)
	}
	if a.Kind != KindRise {
		t.Errorf("kind: got %q, want rise", a.Kind)
	}
	if a.ID != "" || !a.CreatedAt.IsZero() {
		t.Errorf("Compute must not assign ID/timestamp: id=%q createdAt=%v", a.ID, a.CreatedAt)
	}
}

func TestConstantCapitalPriceEffectValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		e    ConstantCapitalPriceEffect
		want error
	}{
		{
			name: "valid",
			e:    ConstantCapitalPriceEffect{FixedCapital: 320, OriginalMaterialCapital: 80, PriceFactor: 200, VariableCapital: 100, SurplusValue: 100},
			want: nil,
		},
		{
			name: "negative magnitude",
			e:    ConstantCapitalPriceEffect{OriginalMaterialCapital: -1, PriceFactor: 200},
			want: ErrNegativeMagnitude,
		},
		{
			name: "zero price factor",
			e:    ConstantCapitalPriceEffect{FixedCapital: 320, OriginalMaterialCapital: 80, PriceFactor: 0},
			want: ErrNonPositivePriceFactor,
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.e.Validate(); !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

// §II — illustrative, not Marx's: Ch. 6 §II gives no stock of months or units
// and no price of £10 or £7 (#597, R-a1243c; its only release and tie-up figures
// are the variable-capital ones). A 3-month stock of 1,000 units a month. When the price falls from £10 to
// £7, the capital advanced to hold the stock is released: 3 × 1,000 × (10 − 7) =
// £9,000. When it rises from £7 to £10, the same magnitude must be tied up.
func TestStockCapitalReleaseAndTieUp(t *testing.T) {
	t.Parallel()

	rel := StockCapitalRelease{StockMonths: 3, StockUnits: 1000, OriginalPricePerUnit: 10, NewPricePerUnit: 7}
	if got := rel.Released(); got != 9000 {
		t.Errorf("released: got %d, want 9000", got)
	}

	tie := CapitalTieUp{StockMonths: 3, StockUnits: 1000, OriginalPricePerUnit: 7, NewPricePerUnit: 10}
	if got := tie.TiedUp(); got != 9000 {
		t.Errorf("tied up: got %d, want 9000", got)
	}

	// Invariant [§II]: for one and the same price movement, release and tie-up
	// are the same magnitude with opposite sign — they sum to zero.
	mvRelease := StockCapitalRelease{StockMonths: 3, StockUnits: 1000, OriginalPricePerUnit: 10, NewPricePerUnit: 7}
	mvTieUp := CapitalTieUp{StockMonths: 3, StockUnits: 1000, OriginalPricePerUnit: 10, NewPricePerUnit: 7}
	if mvRelease.Released()+mvTieUp.TiedUp() != 0 {
		t.Errorf("release %d + tie-up %d should be 0", mvRelease.Released(), mvTieUp.TiedUp())
	}
}

// The £10 and £7 prices are illustrative, not Marx's (#597, R-a1243c).
func TestRawMaterialPriceFluctuation(t *testing.T) {
	t.Parallel()

	rise := RawMaterialPriceFluctuation{OriginalPricePerUnit: 7, NewPricePerUnit: 10}
	if rise.Kind() != KindRise {
		t.Errorf("7→10 kind: got %q, want rise", rise.Kind())
	}
	if got := rise.Factor(); got != 142 { // 10 × 100 / 7 = 142 (truncated)
		t.Errorf("7→10 factor: got %d, want 142", got)
	}

	fall := RawMaterialPriceFluctuation{OriginalPricePerUnit: 10, NewPricePerUnit: 7}
	if fall.Kind() != KindFall {
		t.Errorf("10→7 kind: got %q, want fall", fall.Kind())
	}
	if got := fall.Factor(); got != 70 { // 7 × 100 / 10 = 70
		t.Errorf("10→7 factor: got %d, want 70", got)
	}

	if got := (RawMaterialPriceFluctuation{}).Factor(); got != 0 {
		t.Errorf("zero original price: factor got %d, want 0", got)
	}
}

// The £10 and £7 prices are illustrative, not Marx's (#597, R-a1243c).
func TestSupplyRegulationAction(t *testing.T) {
	t.Parallel()

	fall := SupplyRegulation{Fluctuation: RawMaterialPriceFluctuation{OriginalPricePerUnit: 10, NewPricePerUnit: 7}}
	if fall.Action() != ActionExpandOutput {
		t.Errorf("price fall: got %q, want expand_output", fall.Action())
	}

	rise := SupplyRegulation{Fluctuation: RawMaterialPriceFluctuation{OriginalPricePerUnit: 7, NewPricePerUnit: 10}}
	if rise.Action() != ActionContractOutput {
		t.Errorf("price rise: got %q, want contract_output", rise.Action())
	}
}

func TestPriceFluctuationKindValid(t *testing.T) {
	t.Parallel()

	for _, k := range []PriceFluctuationKind{KindRise, KindFall} {
		if !k.Valid() {
			t.Errorf("kind %q should be valid", k)
		}
	}
	if PriceFluctuationKind("sideways").Valid() {
		t.Error(`"sideways" should be invalid`)
	}
}
