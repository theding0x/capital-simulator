package circulation

import (
	"errors"
	"testing"
)

// #599, R-6311b8: Form III's opening C′ carries only the s that P's living
// labour yields over v. £128 of new value is 307,200 labour-minutes; less
// v = £50 it leaves s = £78.
func TestOpeningSurplusFollowsFromLivingLabour(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		surplus Pence
		minutes int64
		first   bool
		want    error
	}{
		"spinning mill":                  {7800, 307200, false, nil},
		"surplus from no labour":         {7800, 0, false, ErrSurplusNotFromLabour},
		"surplus beyond the labour":      {1_000_000, 307200, false, ErrSurplusNotFromLabour},
		"first investment, no P yet":     {0, 0, true, nil},
		"first investment claiming an s": {7800, 0, true, ErrSurplusNotFromLabour},
	} {
		cc := spinningMill1871()
		cc.Initial.SurplusPence, cc.Initial.LivingLabourMinutes, cc.IsFirstInvestment = tc.surplus, tc.minutes, tc.first
		if err := cc.Validate(); !errors.Is(err, tc.want) {
			t.Errorf("%s: Validate = %v, want %v", name, err, tc.want)
		}
	}
}

// #599, R-0ed288: the terminal s″ is traced to the P that produced C″.
func TestTerminalSurplusFollowsFromLivingLabour(t *testing.T) {
	t.Parallel()
	cc := spinningMill1871()
	cc.Mode = ReproductionExtended
	aug := CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, CapitalisedPence: 7800, LivingLabourMinutes: 363960}
	if err := cc.ValidateTerminal(aug); err != nil {
		t.Fatalf("seeded C″: %v", err)
	}
	aug.SurplusPence = 1_000_000
	if err := cc.ValidateTerminal(aug); !errors.Is(err, ErrSurplusNotFromLabour) {
		t.Errorf("arbitrary s″ = %v, want ErrSurplusNotFromLabour", err)
	}
}

// #599, R-ea5ea2: one C′ is seen in three circuits.
func TestCheckOneCommodityCapital(t *testing.T) {
	t.Parallel()
	mill := CommodityCapitalView{CapitalValuePence: 42200, SurplusPence: 7800}
	if err := CheckOneCommodityCapital(mill, mill, mill); err != nil {
		t.Errorf("agreeing views: %v", err)
	}
	// The same W = £500 split differently is a different C′.
	for _, other := range []CommodityCapitalView{{43600, 6400}, {42200, 9000}} {
		if err := CheckOneCommodityCapital(mill, other); !errors.Is(err, ErrDivergentCommodityCapital) {
			t.Errorf("CheckOneCommodityCapital(%+v) = %v, want ErrDivergentCommodityCapital", other, err)
		}
	}
}
