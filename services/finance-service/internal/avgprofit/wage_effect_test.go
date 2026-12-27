package avgprofit

// Tests for Ch. 11 — Effects of General Wage Fluctuations on Prices of Production.
// Fixtures are Marx's own figures from the chapter.
// Prices are centi-units (×100); composition inputs c,v are whole units.

import (
	"math/big"
	"testing"
)

// --- helpers: generalRate and sphereWagePrice ---

// Marx's figures: 14 2/7% after a rise of 25%, 26 6/19% after a fall of 25%.
func TestGeneralRate_MarxFixtures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		factor int64
		want   *big.Rat
	}{
		{100, big.NewRat(1, 5)},
		{125, big.NewRat(1, 7)},
		{75, big.NewRat(5, 19)},
	} {
		if got := generalRate(80, 20, 10000, tc.factor); got.Cmp(tc.want) != 0 {
			t.Errorf("generalRate(factor %d) = %s, want %s", tc.factor, got, tc.want)
		}
	}
}

// Marx's prices: 128 8/14, 116 4/7, 110 10/19 and 123 15/19.
func TestSphereWagePrice_MarxFixtures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		c      ConstantCapital
		v      VariableCapital
		factor int64
		want   ProductionPrice
	}{
		{50, 50, 125, 12857},
		{92, 8, 125, 11657},
		{50, 50, 75, 11053},
		{92, 8, 75, 12379},
	} {
		got := sphereWagePrice(tc.c, tc.v, tc.factor, generalRate(80, 20, 10000, tc.factor))
		if got != tc.want {
			t.Errorf("sphereWagePrice(%dc+%dv at %d) = %d, want %d", tc.c, tc.v, tc.factor, got, tc.want)
		}
	}
}

// The average price does not move under any wage factor, and the general rate
// moves against the wage (#617).
func TestComputeWageEffectAnalysis_AverageUnchangedForEveryFactor(t *testing.T) {
	t.Parallel()
	for _, base := range []struct {
		c     ConstantCapital
		v     VariableCapital
		sRate RateOfSurplusValue
		price ProductionPrice
	}{
		{80, 20, 10000, 12000},
		{67, 33, 3333, 11100}, // s = 10.9989, not a whole unit
	} {
		for factor := int64(50); factor <= 150; factor++ {
			a := ComputeWageEffectAnalysis(base.c, base.v, base.sRate, factor, nil)
			o := a.AverageOutcome
			if o.OldPrice != base.price || o.NewPrice != base.price || o.PriceChange != 0 || o.Direction != KindPriceUnchanged {
				t.Errorf("%dc+%dv factor %d: average %d -> %d (%s), want %d unchanged",
					base.c, base.v, factor, o.OldPrice, o.NewPrice, o.Direction, base.price)
			}
			if (factor > 100 && a.NewGeneralRate >= a.OldGeneralRate) || (factor < 100 && a.NewGeneralRate <= a.OldGeneralRate) {
				t.Errorf("%dc+%dv factor %d: general rate %d -> %d", base.c, base.v, factor, a.OldGeneralRate, a.NewGeneralRate)
			}
		}
	}
}

// A composition a fraction of a percent off the average is not the average.
func TestCompositionClassification_NearAverage(t *testing.T) {
	t.Parallel()
	a := ComputeWageEffectAnalysis(80, 20, 10000, 125, []SphereInput{{Name: "near", C: 799, V: 201}})
	if got := a.Outcomes[0].Composition; got != KindLower {
		t.Errorf("Composition = %q, want KindLower", got)
	}
}

// --- ComputeWageFluctuation ---

func TestComputeWageFluctuation_Rise(t *testing.T) {
	t.Parallel()
	f := ComputeWageFluctuation(125)
	if f.Kind != KindWageRise {
		t.Errorf("Kind = %q, want %q", f.Kind, KindWageRise)
	}
	if f.Factor != 125 {
		t.Errorf("Factor = %d, want 125", f.Factor)
	}
}

func TestComputeWageFluctuation_Fall(t *testing.T) {
	t.Parallel()
	f := ComputeWageFluctuation(75)
	if f.Kind != KindWageFall {
		t.Errorf("Kind = %q, want %q", f.Kind, KindWageFall)
	}
}

func TestComputeWageFluctuation_NoChange(t *testing.T) {
	t.Parallel()
	f := ComputeWageFluctuation(100)
	if f.Kind != "" {
		t.Errorf("Kind = %q, want empty string for factor==100", f.Kind)
	}
}

// --- composition classification ---

func TestCompositionClassification_Lower(t *testing.T) {
	t.Parallel()
	// base v share = 20/(80+20); sphere 50c+50v var% = 50 > 20 → KindLower
	out := ComputeSphereWageOutcome("lower", 50, 50, 100, big.NewRat(1, 5), big.NewRat(1, 5), 80, 20)
	if out.Composition != KindLower {
		t.Errorf("Composition = %q, want KindLower", out.Composition)
	}
}

func TestCompositionClassification_Higher(t *testing.T) {
	t.Parallel()
	// sphere 92c+8v var% = 8/(92+8)*100 = 8 < 20 → KindHigher
	out := ComputeSphereWageOutcome("higher", 92, 8, 100, big.NewRat(1, 5), big.NewRat(1, 5), 80, 20)
	if out.Composition != KindHigher {
		t.Errorf("Composition = %q, want KindHigher", out.Composition)
	}
}

func TestCompositionClassification_Average(t *testing.T) {
	t.Parallel()
	// sphere 80c+20v var% = 20 == 20 → KindAverage
	out := ComputeSphereWageOutcome("average", 80, 20, 100, big.NewRat(1, 5), big.NewRat(1, 5), 80, 20)
	if out.Composition != KindAverage {
		t.Errorf("Composition = %q, want KindAverage", out.Composition)
	}
}

// --- §main: ComputeWageEffectAnalysis factor 125 (wage rise) ---

func TestComputeWageEffectAnalysis_MainFixture(t *testing.T) {
	t.Parallel()
	// Base 80c+20v, s'=100% (sRate 10000), factor 125.
	// OldGeneralRate=2000, NewGeneralRate=1429.
	// AverageOutcome: KindPriceUnchanged (80c+20v new price = 10500*11429/10000 = 12000 trunc).
	// Lower 50c+50v: new price 12857 → KindPriceRises.
	// Higher 92c+8v: new price 11657 → KindPriceFalls.
	spheres := []SphereInput{
		{Name: "lower", C: 50, V: 50},
		{Name: "higher", C: 92, V: 8},
	}
	a := ComputeWageEffectAnalysis(80, 20, 10000, 125, spheres)

	if a.OldGeneralRate != 2000 {
		t.Errorf("OldGeneralRate = %d, want 2000", a.OldGeneralRate)
	}
	if a.NewGeneralRate != 1429 {
		t.Errorf("NewGeneralRate = %d, want 1429", a.NewGeneralRate)
	}
	if a.NewGeneralRate >= a.OldGeneralRate {
		t.Errorf("wage rise must lower general rate: new=%d old=%d", a.NewGeneralRate, a.OldGeneralRate)
	}
	if a.Kind != KindWageRise {
		t.Errorf("Kind = %q, want KindWageRise", a.Kind)
	}
	// AverageOutcome
	if a.AverageOutcome.Direction != KindPriceUnchanged {
		t.Errorf("AverageOutcome.Direction = %q, want KindPriceUnchanged", a.AverageOutcome.Direction)
	}
	if a.AverageOutcome.OldPrice != 12000 {
		t.Errorf("AverageOutcome.OldPrice = %d, want 12000", a.AverageOutcome.OldPrice)
	}
	if a.AverageOutcome.NewPrice != 12000 {
		t.Errorf("AverageOutcome.NewPrice = %d, want 12000", a.AverageOutcome.NewPrice)
	}
	// Lower sphere (index 0)
	if a.Outcomes[0].NewPrice != 12857 {
		t.Errorf("lower NewPrice = %d, want 12857", a.Outcomes[0].NewPrice)
	}
	if a.Outcomes[0].Direction != KindPriceRises {
		t.Errorf("lower Direction = %q, want KindPriceRises", a.Outcomes[0].Direction)
	}
	// Higher sphere (index 1)
	if a.Outcomes[1].NewPrice != 11657 {
		t.Errorf("higher NewPrice = %d, want 11657", a.Outcomes[1].NewPrice)
	}
	if a.Outcomes[1].Direction != KindPriceFalls {
		t.Errorf("higher Direction = %q, want KindPriceFalls", a.Outcomes[1].Direction)
	}
}

// --- §reverse: factor 75 (wage fall) ---

func TestComputeWageEffectAnalysis_ReverseFactor75(t *testing.T) {
	t.Parallel()
	// Base 80c+20v, s'=100%, factor 75.
	// NewGeneralRate=2632 > OldGeneralRate=2000 (wage fall raises rate).
	// Lower 50c+50v: NewPrice=8750*12632/10000=11053 < 12000 → KindPriceFalls.
	// Higher 92c+8v: NewPrice=9800*12632/10000=12379 > 12000 → KindPriceRises.
	spheres := []SphereInput{
		{Name: "lower", C: 50, V: 50},
		{Name: "higher", C: 92, V: 8},
	}
	a := ComputeWageEffectAnalysis(80, 20, 10000, 75, spheres)

	if a.NewGeneralRate != 2632 {
		t.Errorf("NewGeneralRate = %d, want 2632", a.NewGeneralRate)
	}
	if a.NewGeneralRate <= a.OldGeneralRate {
		t.Errorf("wage fall must raise general rate: new=%d old=%d", a.NewGeneralRate, a.OldGeneralRate)
	}
	if a.Kind != KindWageFall {
		t.Errorf("Kind = %q, want KindWageFall", a.Kind)
	}
	// Lower 50c+50v direction reverses: falls under wage fall
	if a.Outcomes[0].Direction != KindPriceFalls {
		t.Errorf("lower Direction = %q, want KindPriceFalls", a.Outcomes[0].Direction)
	}
	// Higher 92c+8v direction reverses: rises under wage fall
	if a.Outcomes[1].Direction != KindPriceRises {
		t.Errorf("higher Direction = %q, want KindPriceRises", a.Outcomes[1].Direction)
	}
}

// --- §zero-sum: balanced sphere set, Σ PriceChange == 0 ---

func TestComputeWageEffectAnalysis_ZeroSum(t *testing.T) {
	t.Parallel()
	// Balanced: higher 90c+10v and lower 70c+30v (mean var% = 20 = base), factor 125.
	// PriceChange higher = 11714-12000 = -286; lower = 12286-12000 = +286; sum = 0.
	spheres := []SphereInput{
		{Name: "higher", C: 90, V: 10},
		{Name: "lower", C: 70, V: 30},
	}
	a := ComputeWageEffectAnalysis(80, 20, 10000, 125, spheres)

	var sum int64
	for _, o := range a.Outcomes {
		sum += int64(o.PriceChange)
	}
	if sum != 0 {
		t.Errorf("Σ PriceChange = %d, want 0 (value conservation)", sum)
	}
	// Verify individual values from design contract
	if a.Outcomes[0].PriceChange != -286 {
		t.Errorf("higher PriceChange = %d, want -286", a.Outcomes[0].PriceChange)
	}
	if a.Outcomes[1].PriceChange != 286 {
		t.Errorf("lower PriceChange = %d, want +286", a.Outcomes[1].PriceChange)
	}
}

// --- invariant: average composition always unchanged under any factor ---

func TestInvariant_AverageCompositionUnchanged_Rise(t *testing.T) {
	t.Parallel()
	a := ComputeWageEffectAnalysis(80, 20, 10000, 125, nil)
	if a.AverageOutcome.Direction != KindPriceUnchanged {
		t.Errorf("average composition under wage rise: Direction = %q, want unchanged", a.AverageOutcome.Direction)
	}
}

func TestInvariant_AverageCompositionUnchanged_Fall(t *testing.T) {
	t.Parallel()
	a := ComputeWageEffectAnalysis(80, 20, 10000, 75, nil)
	if a.AverageOutcome.Direction != KindPriceUnchanged {
		t.Errorf("average composition under wage fall: Direction = %q, want unchanged", a.AverageOutcome.Direction)
	}
}

// --- invariant: Kind == KindWageRise iff factor > 100 ---

func TestInvariant_KindRise_iff_FactorAbove100(t *testing.T) {
	t.Parallel()
	a := ComputeWageEffectAnalysis(80, 20, 10000, 125, nil)
	if a.Kind != KindWageRise {
		t.Errorf("factor 125: Kind = %q, want KindWageRise", a.Kind)
	}
}

func TestInvariant_KindFall_iff_FactorBelow100(t *testing.T) {
	t.Parallel()
	a := ComputeWageEffectAnalysis(80, 20, 10000, 75, nil)
	if a.Kind != KindWageFall {
		t.Errorf("factor 75: Kind = %q, want KindWageFall", a.Kind)
	}
}
