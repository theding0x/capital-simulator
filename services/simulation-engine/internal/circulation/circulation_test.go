package circulation

import (
	"errors"
	"testing"
)

// Vol. II Ch. 3 — The Circuit of Commodity-Capital tests.
// Fixture: Spinning Mill 1871 — 10,000 lbs cotton yarn, C′ = £500
//   (c=£372, v=£50, s=£78). Three successive partial sales exhaust the output.

// TestVol2Ch03_CommodityCircuit_SpinningMill1871_SimpleReproduction verifies that
// a valid C′ circuit (SurplusPence > 0) passes validation and computes its Total.
func TestVol2Ch03_CommodityCircuit_SpinningMill1871_SimpleReproduction(t *testing.T) {
	t.Parallel()
	cc := CommodityCircuit{
		Initial: OpeningCommodityCapital{
			ConstantPence: 37200,
			VariablePence: 5000,
			SurplusPence:  7800, LivingLabourMinutes: 307200,
			PoundsTotal: 10000,
		},
		Mode: ReproductionSimple,
	}
	if err := cc.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	if got := cc.Initial.Total(); got != 50000 {
		t.Errorf("Total() = %d pence, want 50000 (£500)", got)
	}
	if got := cc.Initial.ValueOriginalPence(); got != 42200 {
		t.Errorf("ValueOriginalPence() = %d pence, want 42200 (£422 capital)", got)
	}
}

// TestVol2Ch03_CommodityCircuit_NotCommodityCapital verifies ErrNotCommodityCapital
// is returned when SurplusPence == 0 and IsFirstInvestment is false.
func TestVol2Ch03_CommodityCircuit_NotCommodityCapital(t *testing.T) {
	t.Parallel()
	cc := CommodityCircuit{
		Initial: OpeningCommodityCapital{
			ConstantPence: 37200,
			VariablePence: 5000,
			SurplusPence:  0,
			PoundsTotal:   10000,
		},
		Mode: ReproductionSimple,
	}
	if err := cc.Validate(); !errors.Is(err, ErrNotCommodityCapital) {
		t.Errorf("Validate() = %v, want ErrNotCommodityCapital", err)
	}
}

// TestVol2Ch03_CommodityAugmented_SimpleReproduction checks that a closing circuit
// with the same total as the opening is not extended.
func TestVol2Ch03_CommodityAugmented_SimpleReproduction(t *testing.T) {
	t.Parallel()
	opening := OpeningCommodityCapital{
		ConstantPence: 37200,
		VariablePence: 5000,
		SurplusPence:  7800, LivingLabourMinutes: 307200,
		PoundsTotal: 10000,
	}
	terminal := CommodityAugmented{
		ConstantPence: 37200,
		VariablePence: 5000,
		SurplusPence:  7800, LivingLabourMinutes: 307200,
		PoundsTotal: 10000,
	}
	if terminal.IsExtended(opening.Total()) {
		t.Error("IsExtended() = true for simple reproduction, want false")
	}
}

// TestVol2Ch03_CommodityAugmented_ExtendedReproduction checks that a closing circuit
// with a higher total is marked extended.
func TestVol2Ch03_CommodityAugmented_ExtendedReproduction(t *testing.T) {
	t.Parallel()
	opening := OpeningCommodityCapital{
		ConstantPence: 37200,
		VariablePence: 5000,
		SurplusPence:  7800, LivingLabourMinutes: 307200,
		PoundsTotal: 10000,
	}
	// All £78 capitalised at the opening composition (372:50) and s′ = 156%,
	// "productivity remaining otherwise constant": c″ = £440.76, v″ = £59.24,
	// s″ = £92.41, at 5d per lb (#580, R-a7d79d).
	terminal := CommodityAugmented{
		ConstantPence: 44076,
		VariablePence: 5924,
		SurplusPence:  9241, LivingLabourMinutes: 363960,
		CapitalisedPence: 7800,
		PoundsTotal:      11848,
	}
	if !terminal.IsExtended(opening.Total()) {
		t.Error("IsExtended() = false for extended reproduction, want true")
	}
}

// spinningMill1871 is Marx's C′ of Vol. II Ch. 3: 10,000 lbs of yarn worth
// £500, of which c = £372, v = £50, s = £78.
func spinningMill1871() CommodityCircuit {
	return CommodityCircuit{
		Initial: OpeningCommodityCapital{
			ConstantPence: 37200,
			VariablePence: 5000,
			SurplusPence:  7800, LivingLabourMinutes: 307200,
			PoundsTotal: 10000,
		},
		Mode: ReproductionSimple,
	}
}

// sellAt decomposes quantity of cc, records the sale at realised, and returns it.
func sellAt(t *testing.T, cc *CommodityCircuit, quantity int64, realised Pence) SuccessivePartialSale {
	t.Helper()
	d, err := cc.ComputeDecomposition(quantity)
	if err != nil {
		t.Fatalf("ComputeDecomposition(%d): %v", quantity, err)
	}
	sale := SuccessivePartialSale{Quantity: quantity, RealisedPence: realised, Decomposition: d}
	cc.PartialSales = append(cc.PartialSales, sale)
	return sale
}

// TestVol2Ch03_AliquotDecomposition sells the Spinning Mill 1871 C′ at value in
// Marx's three tranches (7,440 / 1,000 / 1,560 lbs). Each tranche carries c, v
// and s in the ratio fixed in P, its shares sum to the value it contains, and
// the three tranches sum exactly to the opening c, v and s: the surplus-value
// realised is the surplus-value produced, not a penny more (L-CM2).
func TestVol2Ch03_AliquotDecomposition(t *testing.T) {
	t.Parallel()
	cc := spinningMill1871()

	tranches := []struct {
		qty      int64
		realised Pence
		want     ValueComposition
	}{
		{7440, 37200, ValueComposition{ConstantShare: 27676, VariableShare: 3720, SurplusShare: 5804}},
		{1000, 5000, ValueComposition{ConstantShare: 3720, VariableShare: 500, SurplusShare: 780}},
		{1560, 7800, ValueComposition{ConstantShare: 5804, VariableShare: 780, SurplusShare: 1216}},
	}

	var sum ValueComposition
	var realised Pence
	for _, tr := range tranches {
		sale := sellAt(t, &cc, tr.qty, tr.realised)
		if sale.Decomposition != tr.want {
			t.Errorf("tranche %d lbs: decomposition = %+v, want %+v", tr.qty, sale.Decomposition, tr.want)
		}
		if got := sale.PriceValueDivergence(); got != 0 {
			t.Errorf("tranche %d lbs sold at value: divergence = %d, want 0", tr.qty, got)
		}
		sum.ConstantShare += sale.Decomposition.ConstantShare
		sum.VariableShare += sale.Decomposition.VariableShare
		sum.SurplusShare += sale.Decomposition.SurplusShare
		realised += sale.RealisedPence
	}

	want := ValueComposition{ConstantShare: 37200, VariableShare: 5000, SurplusShare: 7800}
	if sum != want {
		t.Errorf("Σ shares = %+v, want the opening C′ %+v", sum, want)
	}
	if sum.SurplusShare != cc.Initial.SurplusPence {
		t.Errorf("Σ s-share = %d, want s produced in P = %d", sum.SurplusShare, cc.Initial.SurplusPence)
	}
	if realised != cc.Initial.Total() {
		t.Errorf("Σ realised = %d, want W(C′) = %d", realised, cc.Initial.Total())
	}
}

// TestVol2Ch03_SaleOffValueCreatesNoSurplusValue sells Marx's second tranche
// (1,000 lbs, value £50) above and below its value. "These proportions have
// nothing to do with the sale as such": the s-share stays the £7 16s (780p)
// produced in P, and the gap between price and value is reported as a
// divergence, a transfer between buyer and seller, never as surplus-value
// arising in C′—M′ (L-CM2, issue #557).
func TestVol2Ch03_SaleOffValueCreatesNoSurplusValue(t *testing.T) {
	t.Parallel()
	want := ValueComposition{ConstantShare: 3720, VariableShare: 500, SurplusShare: 780}

	tests := []struct {
		name           string
		realised       Pence
		wantDivergence Pence
	}{
		{"at value", 5000, 0},
		{"twice value", 10000, 5000},
		{"half value", 2500, -2500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cc := spinningMill1871()
			sellAt(t, &cc, 7440, 37200)
			sale := sellAt(t, &cc, 1000, tt.realised)

			if sale.Decomposition != want {
				t.Errorf("decomposition = %+v, want %+v whatever the price", sale.Decomposition, want)
			}
			if got := sale.Decomposition.Total(); got != cc.ValueOf(1000) {
				t.Errorf("decomposition total = %d, want the value of 1,000 lbs = %d", got, cc.ValueOf(1000))
			}
			if got := sale.PriceValueDivergence(); got != tt.wantDivergence {
				t.Errorf("divergence = %d, want %d", got, tt.wantDivergence)
			}
			if got := sale.Decomposition.Total() + sale.PriceValueDivergence(); got != sale.RealisedPence {
				t.Errorf("value + divergence = %d, want realised %d", got, sale.RealisedPence)
			}
		})
	}
}

// TestVol2Ch03_TranchesSumToOpeningWhateverThePrices sells the whole C′ in
// uneven tranches, one of them far above value and one below. Rounding is
// exercised by 3,333 / 3,333 / 3,334 lbs, which divide none of c, v or s evenly.
// However the prices fall, the s-shares sum to the s produced in P and the
// divergences sum to Σ realised − W(C′).
func TestVol2Ch03_TranchesSumToOpeningWhateverThePrices(t *testing.T) {
	t.Parallel()
	cc := spinningMill1871()
	sales := []struct {
		qty      int64
		realised Pence
	}{
		{3333, 16665},
		{3333, 40000},
		{3334, 9000},
	}

	var sum ValueComposition
	var realised, divergence Pence
	for _, s := range sales {
		sale := sellAt(t, &cc, s.qty, s.realised)
		sum.ConstantShare += sale.Decomposition.ConstantShare
		sum.VariableShare += sale.Decomposition.VariableShare
		sum.SurplusShare += sale.Decomposition.SurplusShare
		realised += sale.RealisedPence
		divergence += sale.PriceValueDivergence()
	}

	want := ValueComposition{ConstantShare: 37200, VariableShare: 5000, SurplusShare: 7800}
	if sum != want {
		t.Errorf("Σ shares = %+v, want the opening C′ %+v", sum, want)
	}
	if divergence != realised-cc.Initial.Total() {
		t.Errorf("Σ divergence = %d, want Σ realised − W(C′) = %d", divergence, realised-cc.Initial.Total())
	}
}

// TestVol2Ch03_ValueOfLargeMagnitudes checks the aliquot arithmetic does not
// overflow when Total() × quantity exceeds the range of int64.
func TestVol2Ch03_ValueOfLargeMagnitudes(t *testing.T) {
	t.Parallel()
	cc := CommodityCircuit{Initial: OpeningCommodityCapital{
		ConstantPence: 3_000_000_000_000,
		VariablePence: 1_000_000_000_000,
		SurplusPence:  1_000_000_000_000, LivingLabourMinutes: 48000000000000,
		PoundsTotal: 10_000_000,
	}}
	if got, want := cc.ValueOf(5_000_000), Pence(2_500_000_000_000); got != want {
		t.Errorf("ValueOf(half) = %d, want %d", got, want)
	}
	d, err := cc.ComputeDecomposition(10_000_000)
	if err != nil {
		t.Fatalf("ComputeDecomposition: %v", err)
	}
	if d.Total() != cc.Initial.Total() || d.SurplusShare != cc.Initial.SurplusPence {
		t.Errorf("decomposition of the whole C′ = %+v, want the opening c, v, s", d)
	}
	if got := cc.ValueOf(-1); got != 0 {
		t.Errorf("ValueOf(-1) = %d, want 0", got)
	}
}

// TestVol2Ch03_ComputeDecompositionGuards rejects sales that are not aliquot
// parts of C′: a C′ with no pounds to divide, a non-positive quantity, and
// sales that would realise more of C′ than exists.
func TestVol2Ch03_ComputeDecompositionGuards(t *testing.T) {
	t.Parallel()

	indivisible := spinningMill1871()
	indivisible.Initial.PoundsTotal = 0
	if _, err := indivisible.ComputeDecomposition(100); !errors.Is(err, ErrIndivisibleCommodityCapital) {
		t.Errorf("pounds_total 0: err = %v, want ErrIndivisibleCommodityCapital", err)
	}

	cc := spinningMill1871()
	if _, err := cc.ComputeDecomposition(0); !errors.Is(err, ErrSaleExceedsCommodityCapital) {
		t.Errorf("quantity 0: err = %v, want ErrSaleExceedsCommodityCapital", err)
	}
	if _, err := cc.ComputeDecomposition(10001); !errors.Is(err, ErrSaleExceedsCommodityCapital) {
		t.Errorf("quantity 10001 of 10000: err = %v, want ErrSaleExceedsCommodityCapital", err)
	}

	sellAt(t, &cc, 9000, 45000)
	if _, err := cc.ComputeDecomposition(1001); !errors.Is(err, ErrSaleExceedsCommodityCapital) {
		t.Errorf("1001 lbs after 9000 of 10000 sold: err = %v, want ErrSaleExceedsCommodityCapital", err)
	}
	if _, err := cc.ComputeDecomposition(1000); err != nil {
		t.Errorf("last 1000 lbs: err = %v, want nil", err)
	}
}

// TestVol2Ch03_EnsureMaterialAdequacy is the spec fixture (#559, R-39f5a6):
// "EnsureMaterialAdequacy(7800) on the Spinning Mill 1871 circuit returns
// ErrInsufficientMaterialBase unless the corresponding mp_sources already
// produce enough additional MP to absorb £78". Marx: extended reproduction
// "can take place only when the part of the surplus-product to be capitalised
// already contains the material elements of the additional productive
// capital". A linked source with no additional means is not enough.
func TestVol2Ch03_EnsureMaterialAdequacy(t *testing.T) {
	t.Parallel()
	mill := func(sources ...MeansOfProductionSource) CommodityCircuit {
		return CommodityCircuit{
			Initial:   OpeningCommodityCapital{SurplusPence: 7800, PoundsTotal: 10000},
			Mode:      ReproductionExtended,
			MPSources: sources,
		}
	}
	tests := []struct {
		name    string
		cc      CommodityCircuit
		amount  Pence
		wantErr error
	}{
		{"no sources", mill(), 7800, ErrInsufficientMaterialBase},
		{"source linked but no additional means", mill(MeansOfProductionSource{SourceKind: SourceImport}), 7800, ErrInsufficientMaterialBase},
		{"additional means a penny short", mill(MeansOfProductionSource{SourceKind: SourceImport, AdditionalMeansPence: 7799}), 7800, ErrInsufficientMaterialBase},
		{"one source furnishes £78", mill(MeansOfProductionSource{SourceKind: SourceProducerCircuit, SourceCommodityCircuitID: "colliery", AdditionalMeansPence: 7800}), 7800, nil},
		{"two sources together furnish £78", mill(
			MeansOfProductionSource{SourceKind: SourceProducerCircuit, SourceCommodityCircuitID: "colliery", AdditionalMeansPence: 5000},
			MeansOfProductionSource{SourceKind: SourceImport, AdditionalMeansPence: 2800},
		), 7800, nil},
		{"zero capitalisation needs nothing", mill(), 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.cc.EnsureMaterialAdequacy(tt.amount); !errors.Is(err, tt.wantErr) {
				t.Errorf("EnsureMaterialAdequacy(%d) = %v, want %v", tt.amount, err, tt.wantErr)
			}
		})
	}
}

// TestVol2Ch03_MeansOfProductionSource_Validate: every source has a known
// kind; a producer source names the circuit whose C′ supplies it ("coal,
// machinery, etc., represent the commodity-capital of the mine-owner, of the
// capitalist machine-manufacturer"); additional means are never negative.
func TestVol2Ch03_MeansOfProductionSource_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		src     MeansOfProductionSource
		wantErr bool
	}{
		{"producer naming its circuit", MeansOfProductionSource{SourceKind: SourceProducerCircuit, SourceCommodityCircuitID: "colliery"}, false},
		{"merchant holding", MeansOfProductionSource{SourceKind: SourceMerchantHolding}, false},
		{"import", MeansOfProductionSource{SourceKind: SourceImport, AdditionalMeansPence: 7800}, false},
		{"producer with no circuit", MeansOfProductionSource{SourceKind: SourceProducerCircuit}, true},
		{"unknown kind", MeansOfProductionSource{SourceKind: "fantasy_source"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.src.Validate()
			if tt.wantErr && !errors.Is(err, ErrUnsourcedMeansOfProduction) {
				t.Errorf("Validate() = %v, want ErrUnsourcedMeansOfProduction", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

// TestVol2Ch03_CheckMPSource: a producer source must reference an existing
// circuit other than this one ("C is presupposed twice outside the
// circuit"), and the additional means it furnishes are part of that
// circuit's surplus-product, so they cannot exceed its s.
func TestVol2Ch03_CheckMPSource(t *testing.T) {
	t.Parallel()
	mill := CommodityCircuit{ID: "mill", Initial: OpeningCommodityCapital{SurplusPence: 7800, PoundsTotal: 10000}}
	colliery := &CommodityCircuit{ID: "colliery", Initial: OpeningCommodityCapital{ConstantPence: 10000, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 1000}}
	producer := func(id CommodityCircuitID, extra Pence) MeansOfProductionSource {
		return MeansOfProductionSource{SourceKind: SourceProducerCircuit, SourceCommodityCircuitID: string(id), AdditionalMeansPence: extra}
	}
	tests := []struct {
		name     string
		src      MeansOfProductionSource
		supplier *CommodityCircuit
		wantErr  error
	}{
		{"colliery furnishes £78 of its surplus-product", producer("colliery", 7800), colliery, nil},
		{"colliery furnishes no additional means", producer("colliery", 0), colliery, nil},
		{"more than the colliery's surplus-product", producer("colliery", 7801), colliery, ErrMaterialExceedsSurplusProduct},
		{"dangling supplier", producer("nowhere", 0), nil, ErrUnsourcedMeansOfProduction},
		{"circuit supplying itself", producer("mill", 0), &mill, ErrUnsourcedMeansOfProduction},
		{"import needs no supplier circuit", MeansOfProductionSource{SourceKind: SourceImport, AdditionalMeansPence: 7800}, nil, nil},
		{"producer with empty id", MeansOfProductionSource{SourceKind: SourceProducerCircuit}, nil, ErrUnsourcedMeansOfProduction},
	}
	// A second link to the same supplier cannot claim its surplus-product twice.
	linked := mill
	linked.MPSources = []MeansOfProductionSource{producer("colliery", 5000)}
	if err := linked.CheckMPSource(producer("colliery", 2800), colliery); err != nil {
		t.Errorf("£50 + £28 of the colliery's £78: %v", err)
	}
	if err := linked.CheckMPSource(producer("colliery", 2801), colliery); !errors.Is(err, ErrMaterialExceedsSurplusProduct) {
		t.Errorf("£50 + £28.01 of the colliery's £78: got %v, want ErrMaterialExceedsSurplusProduct", err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := mill.CheckMPSource(tt.src, tt.supplier); !errors.Is(err, tt.wantErr) {
				t.Errorf("CheckMPSource = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// TestVol2Ch03_CloseExtendedRequiresMaterialAdequacy: closing on C″ with £78
// capitalised first invokes EnsureMaterialAdequacy, even though the money
// surplus is present ("Increased productivity can increase only the
// substance of capital but not its value").
func TestVol2Ch03_CloseExtendedRequiresMaterialAdequacy(t *testing.T) {
	t.Parallel()
	open := func() CommodityCircuit {
		cc := spinningMill1871()
		cc.Mode = ReproductionExtended
		sellAt(t, &cc, 7440, 37200)
		sellAt(t, &cc, 1000, 5000)
		sellAt(t, &cc, 1560, 7800)
		return cc
	}
	cDoublePrime := CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960, CapitalisedPence: 7800, PoundsTotal: 11848}

	if _, err := open().Close(cDoublePrime); !errors.Is(err, ErrInsufficientMaterialBase) {
		t.Errorf("Close without additional means = %v, want ErrInsufficientMaterialBase", err)
	}
	cc := open()
	cc.MPSources = []MeansOfProductionSource{{SourceKind: SourceProducerCircuit, SourceCommodityCircuitID: "colliery", AdditionalMeansPence: 7800}}
	if _, err := cc.Close(cDoublePrime); err != nil {
		t.Errorf("Close with £78 of additional means = %v, want nil", err)
	}
	// Simple reproduction capitalises nothing and needs no additional means.
	simple := spinningMill1871()
	sellAt(t, &simple, 10000, 50000)
	if _, err := simple.Close(CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 10000}); err != nil {
		t.Errorf("simple Close = %v, want nil", err)
	}
}

// TestVol2Ch03_NewCommodityCircuitID_Unique checks that two successive calls
// produce distinct 24-char hex identifiers.
func TestVol2Ch03_NewCommodityCircuitID_Unique(t *testing.T) {
	t.Parallel()
	a := NewCommodityCircuitID()
	b := NewCommodityCircuitID()
	if a == b {
		t.Errorf("NewCommodityCircuitID() collision: %s == %s", a, b)
	}
	if len(string(a)) != 24 {
		t.Errorf("ID length = %d, want 24 hex chars (96-bit)", len(string(a)))
	}
}

// TestVol2Ch01_TheCircuitOfMoneyCapital is the textual anchor for Capital
// Vol. II, Ch. 1 — The Circuit of Money-Capital.
//
// Replace t.Skip with the chapter's first textual example as a fixture.
// The canonical anchor for this chapter is the Spinning Mill 1871 example
// from §I: 50 labourers, £50 weekly wages, £372 means of production,
// 3,000 weekly labour-hours, yielding 10,000 lbs cotton yarn at £500.
// The circuit M — C(Lp+Mp) … P … C′ — M′ should round-trip these values
// with surplus realised = £78 (rate of surplus-value = 156%).
//
// Spec: marx-engels/1885/capital-volume-ii/specs/01-the-circuit-of-money-capital.spec.md
func TestVol2Ch01_TheCircuitOfMoneyCapital(t *testing.T) {
	t.Parallel()
	t.Skip("TODO: implement Vol. II Ch. 1 — The Circuit of Money-Capital")
}

// TestVol2Ch02_ProductiveCircuit_SpinningMillSimpleReproduction tests the §I
// fixture: Spinning Mill 1871 simple reproduction. The productive capital of
// £422 (constant=£372, variable=£50) produces C' of £500; the £78 surplus exits
// as revenue. The next circuit opens at the same £422.
func TestVol2Ch02_ProductiveCircuit_SpinningMillSimpleReproduction(t *testing.T) {
	t.Parallel()
	pc := ProductiveCircuit{
		ConstantPence:              37200,
		VariablePence:              5000,
		Mode:                       ReproductionSimple,
		MinCapitalisationIncrement: 100,
	}
	if err := pc.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	if got := pc.TotalAdvance(); got != 42200 {
		t.Errorf("TotalAdvance() = %d, want 42200 (£422)", got)
	}
}

// TestVol2Ch02_ProductiveCircuit_SpinningMillExtendedReproduction tests §II:
// the £78 surplus is capitalised. P(n+1).Constant + P(n+1).Variable ==
// P(n).Constant + P(n).Variable + CapitalisationStep.AmountInjected.
func TestVol2Ch02_ProductiveCircuit_SpinningMillExtendedReproduction(t *testing.T) {
	t.Parallel()
	initial := ProductiveCircuit{
		ConstantPence:              37200,
		VariablePence:              5000,
		Mode:                       ReproductionExtended,
		MinCapitalisationIncrement: 100,
	}
	hoard := Pence(7800)
	initial.LatentMoneyCapital = LatentMoneyCapital{Accumulated: hoard, Threshold: 100}
	injected := Pence(7800)
	dc := injected
	dv := Pence(0)

	// The domain decides whether the £78 may be capitalised.
	if err := initial.ValidateCapitalisation(injected, dc, dv); err != nil {
		t.Fatalf("ValidateCapitalisation(£78 from £78 hoard) = %v, want nil", err)
	}
	// ... and refuses anything beyond the hoard, or a breach of conservation.
	if err := initial.ValidateCapitalisation(injected+1, dc+1, dv); !errors.Is(err, ErrCapitalisationExceedsHoard) {
		t.Errorf("injecting beyond hoard = %v, want ErrCapitalisationExceedsHoard", err)
	}
	if err := initial.ValidateCapitalisation(injected, dc, dv+1); !errors.Is(err, ErrCapitalisationNotConserved) {
		t.Errorf("Δc+Δv != amount = %v, want ErrCapitalisationNotConserved", err)
	}

	step := CapitalisationStep{
		AmountInjected:     injected,
		DeltaConstantPence: dc,
		DeltaVariablePence: dv,
	}
	newConstant := initial.ConstantPence + step.DeltaConstantPence
	newVariable := initial.VariablePence + step.DeltaVariablePence
	wantTotal := initial.TotalAdvance() + injected
	if newConstant+newVariable != wantTotal {
		t.Errorf("extended reproduction magnitude: got %d, want %d", newConstant+newVariable, wantTotal)
	}
	// £422 + £78 = £500.
	if wantTotal != 50000 {
		t.Errorf("P'(n+1) total = %d pence, want 50000 (£500)", wantTotal)
	}
}

// TestVol2Ch02_LatentMoneyCapital_IsArmed tests the £1-per-spindle threshold.
// m below 100 pence stays latent; at 100 pence IsArmed flips true.
func TestVol2Ch02_LatentMoneyCapital_IsArmed(t *testing.T) {
	t.Parallel()
	lmc := LatentMoneyCapital{Threshold: 100}

	lmc.Accumulated = 99
	if lmc.IsArmed() {
		t.Error("IsArmed() = true with Accumulated=99 < Threshold=100, want false")
	}

	lmc.Accumulated = 100
	if !lmc.IsArmed() {
		t.Error("IsArmed() = false with Accumulated=100 == Threshold=100, want true")
	}

	lmc.Accumulated = 200
	if !lmc.IsArmed() {
		t.Error("IsArmed() = false with Accumulated=200 > Threshold=100, want true")
	}
}

// TestVol2Ch02_ProductiveCircuit_Validate_InvalidMode confirms validation
// rejects unrecognised mode strings.
func TestVol2Ch02_ProductiveCircuit_Validate_InvalidMode(t *testing.T) {
	t.Parallel()
	pc := ProductiveCircuit{
		ConstantPence:              37200,
		VariablePence:              5000,
		Mode:                       "unknown",
		MinCapitalisationIncrement: 100,
	}
	if err := pc.Validate(); err == nil {
		t.Error("Validate() = nil, want error for invalid mode")
	}
}

// TestVol2Ch02_NewProductiveCircuitID_Unique checks that two successive calls
// produce distinct identifiers.
func TestVol2Ch02_NewProductiveCircuitID_Unique(t *testing.T) {
	t.Parallel()
	a := NewProductiveCircuitID()
	b := NewProductiveCircuitID()
	if a == b {
		t.Errorf("NewProductiveCircuitID() collision: %s == %s", a, b)
	}
	if len(string(a)) != 24 {
		t.Errorf("ID length = %d, want 24 hex chars (96-bit)", len(string(a)))
	}
}
