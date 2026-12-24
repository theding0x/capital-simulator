package circulation

import (
	"errors"
	"math"
	"testing"
)

// Vol. II Ch. 3, law L-CM1: realised money ≙ W(C′) under equivalent exchange.
// These tests derive realisation from the recorded sales rather than from
// hand-chosen totals, and compare it to W(C′) = Initial.Total().

// sellMarxTranches sells the Spinning Mill 1871 C′ in Marx's three tranches
// (7,440 / 1,000 / 1,560 lbs) at the given prices.
func sellMarxTranches(t *testing.T, cc *CommodityCircuit, prices [3]Pence) {
	t.Helper()
	for i, qty := range []int64{7440, 1000, 1560} {
		sellAt(t, cc, qty, prices[i])
	}
}

// TestVol2Ch03_Realisation_EquivalentExchange sells the whole C′ at value:
// the money realised, computed from the sales, equals W(C′) = £500 (L-CM1).
func TestVol2Ch03_Realisation_EquivalentExchange(t *testing.T) {
	t.Parallel()
	cc := spinningMill1871()
	sellMarxTranches(t, &cc, [3]Pence{37200, 5000, 7800})

	r := cc.Realisation()
	if r.CommodityValuePence != 50000 {
		t.Fatalf("W(C′) = %d, want 50000", r.CommodityValuePence)
	}
	if r.RealisedMoneyPence != r.CommodityValuePence {
		t.Errorf("realised money = %d, want W(C′) = %d under equivalent exchange", r.RealisedMoneyPence, r.CommodityValuePence)
	}
	if r.ValueRealisedPence != r.CommodityValuePence {
		t.Errorf("value realised = %d, want W(C′) = %d", r.ValueRealisedPence, r.CommodityValuePence)
	}
	if !r.IsEquivalentExchange() || r.PriceValueDivergencePence != 0 {
		t.Errorf("divergence = %d, want 0 at value", r.PriceValueDivergencePence)
	}
	if !r.WhollyRealised || r.QuantitySold != 10000 {
		t.Errorf("wholly realised = %v (sold %d), want true (10000)", r.WhollyRealised, r.QuantitySold)
	}
	if err := cc.EnsureRealised(); err != nil {
		t.Errorf("EnsureRealised: %v", err)
	}
}

// TestVol2Ch03_Realisation_PriceDivergenceIsTransfer sells the first tranche
// £8 above value and the last £3 below. The value realised is still W(C′);
// the money realised departs from it by exactly the summed divergence, which
// is a transfer between buyer and seller (L-CM2), not new value.
func TestVol2Ch03_Realisation_PriceDivergenceIsTransfer(t *testing.T) {
	t.Parallel()
	cc := spinningMill1871()
	sellMarxTranches(t, &cc, [3]Pence{38000, 5000, 7500})

	r := cc.Realisation()
	if r.ValueRealisedPence != 50000 {
		t.Errorf("value realised = %d, want W(C′) = 50000 whatever the prices", r.ValueRealisedPence)
	}
	if r.RealisedMoneyPence != 50500 {
		t.Errorf("realised money = %d, want 50500", r.RealisedMoneyPence)
	}
	if r.PriceValueDivergencePence != 500 {
		t.Errorf("divergence = %d, want +500", r.PriceValueDivergencePence)
	}
	if r.RealisedMoneyPence != r.ValueRealisedPence+r.PriceValueDivergencePence {
		t.Error("identity broken: realised money != value realised + divergence")
	}
	var perSale Pence
	for _, s := range cc.PartialSales {
		perSale += s.PriceValueDivergence()
	}
	if perSale != r.PriceValueDivergencePence {
		t.Errorf("Σ per-sale divergence = %d, want %d", perSale, r.PriceValueDivergencePence)
	}
	if r.IsEquivalentExchange() {
		t.Error("IsEquivalentExchange = true, want false")
	}
	if !r.WhollyRealised {
		t.Error("WhollyRealised = false, want true: every pound of C′ is sold")
	}
}

// TestVol2Ch03_EnsureRealised_Incomplete refuses a circuit whose C′ has not
// been wholly turned into money: none sold, or only two of Marx's tranches.
func TestVol2Ch03_EnsureRealised_Incomplete(t *testing.T) {
	t.Parallel()

	unsold := spinningMill1871()
	if err := unsold.EnsureRealised(); !errors.Is(err, ErrCommodityCapitalUnrealised) {
		t.Errorf("no sales: err = %v, want ErrCommodityCapitalUnrealised", err)
	}

	partly := spinningMill1871()
	sellAt(t, &partly, 7440, 37200)
	sellAt(t, &partly, 1000, 5000)
	r := partly.Realisation()
	if r.WhollyRealised || r.ValueRealisedPence != 42200 {
		t.Errorf("two tranches: wholly=%v value=%d, want false 42200", r.WhollyRealised, r.ValueRealisedPence)
	}
	if err := partly.EnsureRealised(); !errors.Is(err, ErrCommodityCapitalUnrealised) {
		t.Errorf("two tranches: err = %v, want ErrCommodityCapitalUnrealised", err)
	}

	indivisible := spinningMill1871()
	indivisible.Initial.PoundsTotal = 0
	if err := indivisible.EnsureRealised(); !errors.Is(err, ErrCommodityCapitalUnrealised) {
		t.Errorf("indivisible: err = %v, want ErrCommodityCapitalUnrealised", err)
	}
}

// TestVol2Ch03_ValidateTerminal checks the closing C′ against the mode:
// simple keeps C′ = £500, extended yields C″ > C′ with capitalised surplus.
func TestVol2Ch03_ValidateTerminal(t *testing.T) {
	t.Parallel()
	simpleC := CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200}
	// Seed 5eed…030b: all £78 of surplus capitalised, C″ = £592.41.
	enlarged := CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960, CapitalisedPence: 7800}
	cases := []struct {
		name string
		mode ReproductionMode
		aug  CommodityAugmented
		want error
	}{
		{"simple at C′", ReproductionSimple, simpleC, nil},
		{"simple enlarged", ReproductionSimple, enlarged, ErrTerminalModeMismatch},
		{"simple capitalising", ReproductionSimple, CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, CapitalisedPence: 1}, ErrTerminalModeMismatch},
		{"simple shrunk", ReproductionSimple, CommodityAugmented{ConstantPence: 37200, VariablePence: 5000}, ErrTerminalModeMismatch},
		{"extended C″", ReproductionExtended, enlarged, nil},
		{"extended not enlarged", ReproductionExtended, simpleC, ErrTerminalModeMismatch},
		{"extended nothing capitalised", ReproductionExtended, CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960}, ErrTerminalModeMismatch},
		{"capitalised beyond surplus", ReproductionExtended, CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960, CapitalisedPence: 7801}, ErrCapitalisedExceedsSurplus},
		{"negative capitalised", ReproductionMixed, CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, CapitalisedPence: -1}, ErrCapitalisedExceedsSurplus},
		{"mixed at C′", ReproductionMixed, simpleC, nil},
		{"mixed enlarged", ReproductionMixed, enlarged, nil},
		{"terminal overflow", ReproductionExtended, CommodityAugmented{ConstantPence: math.MaxInt64, VariablePence: math.MaxInt64, SurplusPence: math.MaxInt64, CapitalisedPence: 7800}, ErrTerminalOverflow},
		{"negative terminal", ReproductionMixed, CommodityAugmented{ConstantPence: 60000, VariablePence: -1}, ErrTerminalModeMismatch},
		{"mixed shrunk", ReproductionMixed, CommodityAugmented{ConstantPence: 37200}, ErrTerminalModeMismatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cc := spinningMill1871()
			cc.Mode = tc.mode
			if err := cc.ValidateTerminal(tc.aug); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestVol2Ch03_Close gates the terminal record on realisation, then on mode.
func TestVol2Ch03_Close(t *testing.T) {
	t.Parallel()
	terminal := CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200}

	cc := spinningMill1871()
	cc.ID = "5eed000000000000030a"
	if _, err := cc.Close(terminal); !errors.Is(err, ErrCommodityCapitalUnrealised) {
		t.Fatalf("unsold close: err = %v, want ErrCommodityCapitalUnrealised", err)
	}
	if cc.Terminal != nil {
		t.Fatal("refused close mutated the receiver")
	}

	sellMarxTranches(t, &cc, [3]Pence{37200, 5000, 7800})
	closed, err := cc.Close(terminal)
	if err != nil {
		t.Fatalf("Close: %v", err)
	}
	if closed.Terminal == nil || closed.Terminal.Total() != cc.Initial.Total() {
		t.Fatalf("terminal = %+v, want Total == W(C′)", closed.Terminal)
	}
	if closed.Terminal.CommodityCircuitID != cc.ID {
		t.Errorf("terminal circuit id = %q, want %q", closed.Terminal.CommodityCircuitID, cc.ID)
	}
	if _, err := cc.Close(CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960}); !errors.Is(err, ErrTerminalModeMismatch) {
		t.Errorf("enlarged simple close: err = %v, want ErrTerminalModeMismatch", err)
	}
	if _, err := closed.Close(terminal); !errors.Is(err, ErrCommodityCircuitClosed) {
		t.Errorf("second close: err = %v, want ErrCommodityCircuitClosed", err)
	}
}

// TestVol2Ch03_ValidateTerminal_CapitalValueTraces: the enlargement of C″ is
// caused by capitalised surplus-value, so c″ + v″ == c + v + capitalised in
// every mode, and a mixed circuit that capitalises nothing closes on C′
// again (#580, R-a1d1c7).
func TestVol2Ch03_ValidateTerminal_CapitalValueTraces(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		mode ReproductionMode
		aug  CommodityAugmented
		want error
	}{
		{"extended, 1p capitalised admits only 1p more capital", ReproductionExtended,
			CommodityAugmented{ConstantPence: 1_000_000, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, CapitalisedPence: 1}, ErrTerminalCapitalUntraced},
		{"extended, capital short of c + v + capitalised", ReproductionExtended,
			CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 20000, LivingLabourMinutes: 600000, CapitalisedPence: 7800}, ErrTerminalCapitalUntraced},
		{"extended, constant composition", ReproductionExtended,
			CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960, CapitalisedPence: 7800}, nil},
		{"mixed, enlarged with nothing capitalised", ReproductionMixed,
			CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 9000, LivingLabourMinutes: 336000}, ErrTerminalModeMismatch},
		{"mixed, nothing capitalised, C′ again", ReproductionMixed,
			CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200}, nil},
		{"mixed, £30 capitalised", ReproductionMixed,
			CommodityAugmented{ConstantPence: 39845, VariablePence: 5355, SurplusPence: 8353, LivingLabourMinutes: 328992, CapitalisedPence: 3000}, nil},
		{"mixed, £30 capitalised but capital not enlarged", ReproductionMixed,
			CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 12000, LivingLabourMinutes: 408000, CapitalisedPence: 3000}, ErrTerminalCapitalUntraced},
		{"simple, capital reshuffled into s", ReproductionSimple,
			CommodityAugmented{ConstantPence: 37000, VariablePence: 5000, SurplusPence: 8000, LivingLabourMinutes: 312000}, ErrTerminalCapitalUntraced},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cc := spinningMill1871()
			cc.Mode = tt.mode
			if err := cc.ValidateTerminal(tt.aug); !errors.Is(err, tt.want) {
				t.Errorf("ValidateTerminal = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestVol2Ch03_Validate_OpeningIsANonNegativeSum: W(C′) = c + v + s is a sum
// of labour-value magnitudes, so no component may be negative, a first
// investment included, and the sum must be representable (#580, R-5a3543,
// R-b407ed).
func TestVol2Ch03_Validate_OpeningIsANonNegativeSum(t *testing.T) {
	t.Parallel()
	open := func(c, v, s Pence, first bool) CommodityCircuit {
		var minutes int64
		if v == 5000 && s == 7800 {
			minutes = 307200
		}
		return CommodityCircuit{
			Initial:           OpeningCommodityCapital{ConstantPence: c, VariablePence: v, SurplusPence: s, PoundsTotal: 10000, LivingLabourMinutes: minutes},
			Mode:              ReproductionSimple,
			IsFirstInvestment: first,
		}
	}
	cases := []struct {
		name string
		cc   CommodityCircuit
		want error
	}{
		{"Spinning Mill C′", open(37200, 5000, 7800, false), nil},
		{"first investment opens on C, s = 0", open(37200, 5000, 0, true), nil},
		{"C′ without surplus-value", open(37200, 5000, 0, false), ErrNotCommodityCapital},
		{"first investment, negative s", open(37200, 5000, -1, true), ErrNegativeCommodityComponent},
		{"negative s", open(37200, 5000, -7800, false), ErrNegativeCommodityComponent},
		{"negative c", open(-1, 5000, 7800, false), ErrNegativeCommodityComponent},
		{"negative v", open(37200, -1, 7800, false), ErrNegativeCommodityComponent},
		{"c + v overflows", open(math.MaxInt64, 1, 7800, false), ErrOpeningOverflow},
		{"c + v + s overflows", open(math.MaxInt64-5000, 5000, 1, false), ErrOpeningOverflow},
		{"first investment, c + v + s overflows", open(math.MaxInt64, 0, 1, true), ErrOpeningOverflow},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.cc.Validate(); !errors.Is(err, tt.want) {
				t.Errorf("Validate = %v, want %v", err, tt.want)
			}
		})
	}
}
