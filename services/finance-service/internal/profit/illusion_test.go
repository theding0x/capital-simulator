package profit

import (
	"errors"
	"testing"
)

// Vol. III Ch. 7 opens with two reasons why "the bourgeois will not consider
// his profit as identical with surplus-value": (1) in circulation he forgets
// production; (2) the same surplus-value shows different rates of profit, which
// he puts down to his own business acumen.
func TestBourgeoisProfitIllusionGrounds(t *testing.T) {
	t.Parallel()
	got := BourgeoisProfitIllusionGrounds()
	want := []ProfitIllusionGround{GroundCirculation, GroundBusinessAcumen}
	if len(got) != len(want) {
		t.Fatalf("grounds = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("grounds[%d] = %q, want %q", i, got[i], want[i])
		}
		if !got[i].Valid() {
			t.Errorf("grounds[%d] = %q not Valid()", i, got[i])
		}
	}
	if ProfitIllusionGround("cleverness").Valid() {
		t.Error("unknown ground reported Valid()")
	}
}

// Point 1: "He thinks that surplus-value is made when he realises the value of
// commodities." At value, realisation only converts the s produced in P into
// money: the whole of it appears to arise in circulation, none of it does.
func TestCirculationIllusion_RealisedAtValue(t *testing.T) {
	t.Parallel()
	got, err := ComputeCirculationIllusion(1000, 1000)
	if err != nil {
		t.Fatalf("ComputeCirculationIllusion: %v", err)
	}
	if got.ApparentlyArisingInCirculation != 1000 {
		t.Errorf("apparent = %d, want 1000 (the whole realised s)", got.ApparentlyArisingInCirculation)
	}
	if got.CreatedInCirculation != 0 {
		t.Errorf("created in circulation = %d, want 0", got.CreatedInCirculation)
	}
	if got.TransferredInCirculation != 0 {
		t.Errorf("transferred = %d, want 0 at value", got.TransferredInCirculation)
	}
	if got.Ground != GroundCirculation {
		t.Errorf("ground = %q, want %q", got.Ground, GroundCirculation)
	}
	if got.ApparentSource == "" || got.RealSource == "" || got.ApparentSource == got.RealSource {
		t.Errorf("apparent/real source must both be set and differ: %q / %q", got.ApparentSource, got.RealSource)
	}
}

// Selling above or below value redistributes surplus-value between buyer and
// seller but creates none (cf. Vol. I Ch. 5; Vol. III Ch. 1): the signed
// transfer carries the whole difference, and circulation creates 0.
func TestCirculationIllusion_AboveAndBelowValue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name               string
		produced, realised SurplusValue
		wantTransfer       SurplusValue
	}{
		{"above value", 1000, 1200, 200},
		{"below value", 1000, 800, -200},
		{"nothing realised", 1000, 0, -1000},
		{"nothing produced, cheat", 0, 50, 50},
		{"zero", 0, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := ComputeCirculationIllusion(tc.produced, tc.realised)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got.TransferredInCirculation != tc.wantTransfer {
				t.Errorf("transfer = %d, want %d", got.TransferredInCirculation, tc.wantTransfer)
			}
			if got.CreatedInCirculation != 0 {
				t.Errorf("created = %d, want 0", got.CreatedInCirculation)
			}
			// What appears to arise in circulation is what is realised there, not what was produced.
			if got.ApparentlyArisingInCirculation != tc.realised {
				t.Errorf("apparent = %d, want realised %d", got.ApparentlyArisingInCirculation, tc.realised)
			}
			// Conservation: what is realised = what was produced + what was transferred.
			if got.RealisedSurplusValue != got.ProducedSurplusValue+got.TransferredInCirculation {
				t.Errorf("realised %d != produced %d + transferred %d", got.RealisedSurplusValue, got.ProducedSurplusValue, got.TransferredInCirculation)
			}
		})
	}
}

func TestCirculationIllusion_RejectsNegative(t *testing.T) {
	t.Parallel()
	for _, in := range [][2]SurplusValue{{-1, 0}, {0, -1}} {
		if _, err := ComputeCirculationIllusion(in[0], in[1]); !errors.Is(err, ErrNegativeMagnitude) {
			t.Errorf("ComputeCirculationIllusion(%d, %d): err = %v, want ErrNegativeMagnitude", in[0], in[1], err)
		}
	}
}

// Point 2, Marx's A/B example: the same s = £1,000 on the same v = £1,000, so
// "the same degree of exploitation of the same number of labourers", yet A
// (c = £9,000) shows 10% and B (c = £11,000) 8⅓%. The difference "may also be
// due wholly to a difference in the business acumen", and so "misleads the
// capitalist, convinces him that his profits are not due to exploiting labour".
func TestAcumenMystification_MarxAB(t *testing.T) {
	t.Parallel()
	e := OrganicCompositionEffect{SA: 1000, VA: 1000, CA: 9000, SB: 1000, VB: 1000, CB: 11000}
	got, err := ComputeAcumenMystification(e)
	if err != nil {
		t.Fatalf("ComputeAcumenMystification: %v", err)
	}
	if got.SurplusValueRate != 10000 {
		t.Errorf("s' = %d bp, want 10000 (100%%, the same in A and B)", got.SurplusValueRate)
	}
	if got.ProfitRateA != 1000 || got.ProfitRateB != 833 || got.RateDifference != 167 {
		t.Errorf("p'A/p'B/gap = %d/%d/%d, want 1000/833/167", got.ProfitRateA, got.ProfitRateB, got.RateDifference)
	}
	// The mass of profit is identical; only its presentation on the total capital differs.
	if got.ProfitMassA != 1000 || got.ProfitMassB != 1000 {
		t.Errorf("profit masses = %d/%d, want 1000/1000", got.ProfitMassA, got.ProfitMassB)
	}
	if got.ConstantCapitalGap != 2000 {
		t.Errorf("constant-capital gap = %d, want 2000", got.ConstantCapitalGap)
	}
	if !got.Mystifies {
		t.Error("Mystifies = false, want true (same exploitation, different p')")
	}
	if got.Ground != GroundBusinessAcumen {
		t.Errorf("ground = %q, want %q", got.Ground, GroundBusinessAcumen)
	}
	if got.ApparentCause == "" || got.RealCause == "" || got.ApparentCause == got.RealCause {
		t.Errorf("apparent/real cause must both be set and differ: %q / %q", got.ApparentCause, got.RealCause)
	}
}

// Marx's fixture has s = v, which would hide an inverted s' or a mass taken
// from v. Half the surplus-value on the same capitals: s' = 50%, masses 500,
// p' 500 against 417 bp, a gap of 83 bp.
func TestAcumenMystification_SurplusUnequalToWages(t *testing.T) {
	t.Parallel()
	got, err := ComputeAcumenMystification(OrganicCompositionEffect{SA: 500, VA: 1000, CA: 9000, SB: 500, VB: 1000, CB: 11000})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.SurplusValueRate != 5000 {
		t.Errorf("s' = %d bp, want 5000", got.SurplusValueRate)
	}
	if got.ProfitMassA != 500 || got.ProfitMassB != 500 {
		t.Errorf("profit masses = %d/%d, want 500/500", got.ProfitMassA, got.ProfitMassB)
	}
	if got.ProfitRateA != 500 || got.ProfitRateB != 417 || got.RateDifference != 83 {
		t.Errorf("p'A/p'B/gap = %d/%d/%d, want 500/417/83", got.ProfitRateA, got.ProfitRateB, got.RateDifference)
	}
}

// With equal constant capital the rates coincide, so there is nothing for the
// capitalist to attribute to his acumen.
func TestAcumenMystification_EqualCapitalsDoNotMystify(t *testing.T) {
	t.Parallel()
	got, err := ComputeAcumenMystification(OrganicCompositionEffect{SA: 1000, VA: 1000, CA: 9000, SB: 1000, VB: 1000, CB: 9000})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.Mystifies || got.RateDifference != 0 || got.ConstantCapitalGap != 0 {
		t.Errorf("equal capitals: mystifies=%v gap=%d cgap=%d, want false/0/0", got.Mystifies, got.RateDifference, got.ConstantCapitalGap)
	}
}

// The point holds only where exploitation is the same: unequal s or v means the
// rates differ for a reason that is not the illusion Marx names.
func TestAcumenMystification_RejectsUnequalExploitation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		e    OrganicCompositionEffect
		want error
	}{
		{"unequal s", OrganicCompositionEffect{SA: 1000, VA: 1000, CA: 9000, SB: 900, VB: 1000, CB: 11000}, ErrUnequalExploitation},
		{"unequal v", OrganicCompositionEffect{SA: 1000, VA: 1000, CA: 9000, SB: 1000, VB: 1100, CB: 11000}, ErrUnequalExploitation},
		{"zero v", OrganicCompositionEffect{SA: 0, VA: 0, CA: 9000, SB: 0, VB: 0, CB: 11000}, ErrUnequalExploitation},
		{"negative", OrganicCompositionEffect{SA: 1000, VA: 1000, CA: -1, SB: 1000, VB: 1000, CB: 11000}, ErrNegativeMagnitude},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := ComputeAcumenMystification(tc.e); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
