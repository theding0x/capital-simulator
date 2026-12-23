package observatory

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

func TestMulDiv(t *testing.T) {
	t.Parallel()
	cases := []struct{ a, b, den, want int64 }{
		{1, 1, 2, 1}, // half rounds up
		{1, 1, 3, 0},
		{10, 10, 0, 0},
		{0, 5, 7, 0},
		{100_000_000_000_000, 100_000_000_000_000, 100_000_000_000_000, 100_000_000_000_000},
	}
	for _, tc := range cases {
		if got := mulDiv(tc.a, tc.b, tc.den); got != tc.want {
			t.Errorf("mulDiv(%d,%d,%d) = %d, want %d", tc.a, tc.b, tc.den, got, tc.want)
		}
	}
}

func TestShareOutIsExact(t *testing.T) {
	t.Parallel()
	got := shareOut(100, []int64{1, 1, 1})
	if got[0] != 34 || got[1] != 33 || got[2] != 33 {
		t.Errorf("shareOut(100, equal) = %v, want [34 33 33]", got)
	}
	// Remainders go first to the largest: 10×(5,3,3)/11 = 4.5, 2.7, 2.7.
	if got = shareOut(10, []int64{5, 3, 3}); got[0] != 4 || got[1] != 3 || got[2] != 3 {
		t.Errorf("shareOut(10, 5:3:3) = %v, want [4 3 3]", got)
	}
	const total = 4_800_000_000_000_007
	var sum int64
	for _, p := range shareOut(total, []int64{33_333_333_333_331, 7, 0, 66_666_666_666_662}) {
		sum += p
	}
	if sum != total {
		t.Errorf("shareOut sums to %d, want %d", sum, int64(total))
	}
	for _, p := range shareOut(100, []int64{0, 0}) {
		if p != 0 {
			t.Error("nothing advanced draws no profit")
		}
	}
}

// The spinning mill of Vol. I Ch. 9 pays £52 in wages and draws £80 of
// surplus-value: a rate of 80/52. Read back through that rate, a surplus of £80
// implies a wages bill of £52.
func TestNewCapitalsSplitsTheMill(t *testing.T) {
	t.Parallel()
	mill := newCapitals([]circulation.FieldCapital{{
		ID: "5eed000000000000000401", TotalPence: 50000, CostPricePence: 43000, SurplusPence: 8000,
	}}, defaultCalibration())[0]
	if mill.VariablePence != 5200 || mill.ConstantPence != 37800 {
		t.Errorf("mill c/v = %d/%d, want 37800/5200", mill.ConstantPence, mill.VariablePence)
	}
}

func TestNewCapitalsOwnRates(t *testing.T) {
	t.Parallel()
	for _, c := range newCapitals(seedField(), defaultCalibration()) {
		if c.ConstantPence+c.VariablePence != int64(c.CostPricePence) {
			t.Errorf("%s: c+v = %d, want cost-price %d", c.ID, c.ConstantPence+c.VariablePence, c.CostPricePence)
		}
	}
	rates := map[circulation.IndustrialCapitalID]int64{
		"5eed000000000000009111": 17000, // lucifer matches
		"5eed000000000000009161": 6000,  // colliery
		"5eed000000000000009001": 10000, // tannery: no figure in the text
		"unknown":                10000,
	}
	for id, want := range rates {
		c := newCapitals([]circulation.FieldCapital{{ID: id, CostPricePence: 100000, SurplusPence: 100}}, defaultCalibration())[0]
		if c.OwnSurplusRateBP != want {
			t.Errorf("%s: s′ = %d, want %d", id, c.OwnSurplusRateBP, want)
		}
	}
}

func TestNewCapitalsSurplusAboveCostPrice(t *testing.T) {
	t.Parallel()
	c := newCapitals([]circulation.FieldCapital{{ID: "x", CostPricePence: 100, SurplusPence: 500}}, defaultCalibration())[0]
	if c.ConstantPence != 0 || c.VariablePence != 100 {
		t.Errorf("c/v = %d/%d, want 0/100", c.ConstantPence, c.VariablePence)
	}
}
