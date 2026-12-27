package avgprofit

import (
	"errors"
	"testing"
)

// R-4260a6: s = s′·v rounds half up: 66.67% of 100 is 67, not 66.
func TestSphereSurplusValue_RoundsHalfUp(t *testing.T) {
	t.Parallel()
	if got := ComputeProductionSphere("s", 200, 100, 6667).SurplusValue; got != 67 {
		t.Errorf("SurplusValue = %d, want 67", got)
	}
}

// R-13114b: a slight imbalance beside a dominant bulk leaves the market-value,
// and so the regulating conditions, those of the bulk.
func TestComputeMarketValue_DominantBulkRegulates(t *testing.T) {
	t.Parallel()
	mv, err := ComputeMarketValue("cotton", MarketLot{100, 1000}, MarketLot{80, 1}, MarketLot{130, 0})
	if err != nil {
		t.Fatal(err)
	}
	if mv.Value != 100 || mv.Case != CaseAverageRegulates {
		t.Errorf("value %d case %q, want 100 average", mv.Value, mv.Case)
	}
}

// R-3923cf: what one sphere loses in capital another gains, and the profits
// still sum to the surplus-value. Capitals are illustrative.
func TestComputeSocialEqualisation_ConservesCapitalAndProfit(t *testing.T) {
	t.Parallel()
	e, err := ComputeSocialEqualisation([]SocialSphere{
		{SphereName: "cotton", SphereCapital: 100000, InitialRate: 3000},
		{SphereName: "iron", SphereCapital: 100000, InitialRate: 1500},
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.GeneralRate != 2250 || e.TotalCapital != 200000 || e.TotalProfit != 45000 {
		t.Fatalf("rate %d capital %d profit %d, want 2250/200000/45000", e.GeneralRate, e.TotalCapital, e.TotalProfit)
	}
	var capital, moved, before, after int64
	for _, s := range e.Spheres {
		capital += int64(s.FinalCapital)
		moved += s.CapitalMoved
		before += int64(s.InitialProfit)
		after += int64(s.FinalProfit)
		if s.FinalRate != 2250 {
			t.Errorf("%s: final rate %d, want 2250", s.SphereName, s.FinalRate)
		}
	}
	if capital != 200000 || moved != 0 || before != 45000 || after != 45000 {
		t.Errorf("capital %d moved %d profit %d->%d", capital, moved, before, after)
	}
	if e.Spheres[0].Direction != KindInflow || e.Spheres[1].Direction != KindOutflow {
		t.Errorf("directions %q/%q, want inflow/outflow", e.Spheres[0].Direction, e.Spheres[1].Direction)
	}
}

func TestComputeSocialEqualisation_Refusals(t *testing.T) {
	t.Parallel()
	ok := SocialSphere{SphereCapital: 100, InitialRate: 1000}
	cases := []struct {
		in   []SocialSphere
		want error
	}{
		{[]SocialSphere{ok}, ErrTooFewSpheres},
		{[]SocialSphere{ok, {SphereCapital: 0}}, ErrNonPositiveSphereCapital},
		{[]SocialSphere{ok, {SphereCapital: 1, InitialRate: -1}}, ErrNegativeMagnitude},
		{[]SocialSphere{ok, {SphereCapital: MaxSocialCapital}}, ErrSocialCapitalTooLarge},
	}
	for _, tc := range cases {
		if _, err := ComputeSocialEqualisation(tc.in); !errors.Is(err, tc.want) {
			t.Errorf("%+v: err %v, want %v", tc.in, err, tc.want)
		}
	}
}

// R-88a518: wages may take the whole of v+s but no more.
func TestWageEffect_WagesBoundedByNewValue(t *testing.T) {
	t.Parallel()
	if err := CheckWageFactor(10000, 200); err != nil {
		t.Errorf("factor 200 (s = 0): %v", err)
	}
	w := WageEffectAnalysis{BaseConstant: 80, BaseVariable: 20, SRate: 10000, WageFactor: 250}
	if err := w.Validate(); !errors.Is(err, ErrWageExceedsNewValue) {
		t.Errorf("factor 250: err = %v, want ErrWageExceedsNewValue", err)
	}
}

// R-73e38c, R-b2ed80: Marx's figure, k = 200 and p′ = 20% give 240, and a
// change of value need not change that price.
func TestPriceChange_PriceMayStayDespiteValueChange(t *testing.T) {
	t.Parallel()
	price := ComputePriceOfProduction("cotton yarn", 200, 200, 2000, 0).Price
	if price != 240 {
		t.Fatalf("price = %d, want 240", price)
	}
	c := ComputePriceOfProductionChange("cotton yarn", CauseIndividualValueChange, price, price)
	if c.PriceChanged || !c.ValueChanged {
		t.Errorf("PriceChanged %v ValueChanged %v, want false/true", c.PriceChanged, c.ValueChanged)
	}
}

// R-f2555e: there are just two causes.
func TestPriceChange_RefusesThirdCause(t *testing.T) {
	t.Parallel()
	for _, cause := range []PriceChangeCause{"monopoly", ""} {
		err := ComputePriceOfProductionChange("x", cause, 240, 250).Validate()
		if !errors.Is(err, ErrUnknownPriceChangeCause) {
			t.Errorf("cause %q: err = %v", cause, err)
		}
	}
}

// R-5fdb6f: p̄′ = ΣS/ΣC of the records, whatever rate each record was given.
func TestPartIISummary_GeneralRateFromTotals(t *testing.T) {
	t.Parallel()
	prices := []PriceOfProduction{
		ComputePriceOfProduction("a", 100, 100, 9000, 120),
		ComputePriceOfProduction("b", 100, 300, 100, 150),
	}
	if got := ComputePartIISummary(prices, nil).GeneralRate; got != 1750 {
		t.Errorf("GeneralRate = %d, want 70/400 = 1750", got)
	}
}
