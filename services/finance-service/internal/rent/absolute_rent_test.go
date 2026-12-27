// Package rent — unit tests for Vol. III Ch. 45 (Absolute Ground-Rent) pure
// functions and ID constructors.
//
// Fixture: the chapter's own. Social capital 85c + 15v, agricultural 75c + 25v,
// s′ = 100%: price of production 115, value 125, and the excess of 10 is what
// landed property can take as absolute rent.
// Source: Marx, Capital Vol. III Ch. 45.
package rent

import (
	"errors"
	"testing"
)

// ch45Composition returns C:V against the chapter's social average of 85:15.
func ch45Composition(c, v int64) AgriculturalComposition {
	return AgriculturalComposition{
		ConstantCapitalBP:    c,
		VariableCapitalBP:    v,
		CompositionRatioBP:   ComputeCompositionRatioBP(c, v),
		SocialAverageRatioBP: ComputeCompositionRatioBP(85, 15),
	}
}

// TestComputeAbsoluteRent verifies max(0, S−P) below the social-average
// composition and zero at or above it, whatever S and P are said to be.
func TestComputeAbsoluteRent(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		c, v          int64
		surplusValue  int64
		averageProfit int64
		want          int64
	}{
		{"75:25, surplus exceeds average: rent = difference", 75, 25, 25, 15, 10},
		{"75:25, surplus equals average: rent = zero", 75, 25, 15, 15, 0},
		{"75:25, surplus below average: clamped to zero", 75, 25, 10, 15, 0},
		{"85:15, at the social average: absolute rent disappears", 85, 15, 25, 15, 0},
		{"90:10, above the social average: absolute rent disappears", 90, 10, 25, 15, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ComputeAbsoluteRent(ch45Composition(tc.c, tc.v), tc.surplusValue, tc.averageProfit)
			if got != tc.want {
				t.Errorf("ComputeAbsoluteRent(%d:%d, %d, %d) = %d, want %d",
					tc.c, tc.v, tc.surplusValue, tc.averageProfit, got, tc.want)
			}
		})
	}
}

// TestNewAbsoluteRent_Bounds: the rent "forms the excess of value over the price
// of production, or a part of it", here value 125, price of production 115.
func TestNewAbsoluteRent_Bounds(t *testing.T) {
	t.Parallel()
	part := func(n int64) *int64 { return &n }
	gap := ValuePriceGap{ID: "gap", GapLabourMinutes: ComputeValuePriceGap(125, 115)}
	below, average := ch45Composition(75, 25), ch45Composition(85, 15)

	cases := []struct {
		name        string
		composition AgriculturalComposition
		gap         ValuePriceGap
		surplus     int64
		taken       *int64
		want        int64
		wantEqual   int64
		wantErr     error
	}{
		{"whole excess by default", below, gap, 25, nil, 10, 0, nil},
		{"whole excess stated", below, gap, 25, part(10), 10, 0, nil},
		{"a part of it", below, gap, 25, part(6), 6, 4, nil},
		{"none of it", below, gap, 25, part(0), 0, 10, nil},
		{"above the gap", below, gap, 25, part(11), 0, 0, ErrAbsoluteRentAboveGap},
		{"excess above the gap", below, gap, 30, nil, 0, 0, ErrAbsoluteRentAboveGap},
		{"above surplus-value less profit", below, gap, 20, part(8), 0, 0, ErrAbsoluteRentAboveExcess},
		{"at the average composition", average, gap, 25, nil, 0, 0, nil},
		{"at the average composition, rent claimed", average, gap, 25, part(5), 0, 0, ErrAbsoluteRentAboveExcess},
		{"value below price of production", average, ValuePriceGap{GapLabourMinutes: -40}, 10, nil, 0, 0, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewAbsoluteRent("P1", tc.composition, tc.gap, tc.surplus, 15, tc.taken)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got.AbsoluteRentLabourMinutes != tc.want {
				t.Errorf("rent = %d, want %d", got.AbsoluteRentLabourMinutes, tc.want)
			}
			if tc.composition.IsBelowAverage || tc.wantEqual != 0 {
				if tc.wantErr == nil && got.ToEqualisation() != tc.wantEqual {
					t.Errorf("to equalisation = %d, want %d", got.ToEqualisation(), tc.wantEqual)
				}
			}
		})
	}
}

func TestNewAbsoluteRentLimit(t *testing.T) {
	t.Parallel()
	if l, err := NewAbsoluteRentLimit(10, 10); err != nil || !l.IsAtLimit {
		t.Errorf("10 of 10 = %+v, %v; want at limit", l, err)
	}
	if l, err := NewAbsoluteRentLimit(10, 6); err != nil || l.IsAtLimit {
		t.Errorf("6 of 10 = %+v, %v; want below limit", l, err)
	}
	if _, err := NewAbsoluteRentLimit(10, 11); !errors.Is(err, ErrAbsoluteRentAboveLimit) {
		t.Errorf("11 of 10: err = %v, want ErrAbsoluteRentAboveLimit", err)
	}
}

// TestComputeCompositionRatioBP verifies C/V×10000 (round-half-up); 0 when V=0.
// Fixture: agricultural C=75,V=25 → 30000;
//
//	social C=85,V=15 → 56667;
//	V=0 → 0 (guard).
func TestComputeCompositionRatioBP(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name              string
		constantCapitalBP int64
		variableCapitalBP int64
		want              int64
	}{
		{"agriculture 75:25 → 30000", 75, 25, 30000},
		{"social 85:15 → 56667", 85, 15, 56667},
		{"variable capital zero → guard 0", 50, 0, 0},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ComputeCompositionRatioBP(tc.constantCapitalBP, tc.variableCapitalBP)
			if got != tc.want {
				t.Errorf("ComputeCompositionRatioBP(%d, %d) = %d, want %d",
					tc.constantCapitalBP, tc.variableCapitalBP, got, tc.want)
			}
		})
	}
}

// TestComputeValuePriceGap verifies value − price-of-production (unclamped).
// Fixture: agricultural product value=125, price-of-production=115 → gap=10;
//
//	at parity → 0; inverted (below average composition) → negative gap.
func TestComputeValuePriceGap(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name                           string
		valueLabourMinutes             int64
		priceOfProductionLabourMinutes int64
		want                           int64
	}{
		{"value above price: positive gap 10", 125, 115, 10},
		{"value equals price: gap zero", 120, 120, 0},
		{"value below price: negative gap", 100, 140, -40},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ComputeValuePriceGap(tc.valueLabourMinutes, tc.priceOfProductionLabourMinutes)
			if got != tc.want {
				t.Errorf("ComputeValuePriceGap(%d, %d) = %d, want %d",
					tc.valueLabourMinutes, tc.priceOfProductionLabourMinutes, got, tc.want)
			}
		})
	}
}

// TestComputeIsBelowAverage pins the precondition for absolute rent: agriculture's
// organic composition must be strictly below the social average.
func TestComputeIsBelowAverage(t *testing.T) {
	t.Parallel()
	if !ComputeIsBelowAverage(5000, 7000) {
		t.Error("5000 < 7000 should be below average")
	}
	if ComputeIsBelowAverage(7000, 7000) {
		t.Error("composition == social average is not below average")
	}
	if ComputeIsBelowAverage(8000, 7000) {
		t.Error("composition above the average is not below average")
	}
}

// TestCh45NewIDsDistinct verifies that each ID constructor produces 24-char hex
// strings and that two consecutive calls differ (no repeated values).
func TestCh45NewIDsDistinct(t *testing.T) {
	t.Parallel()

	t.Run("AgriculturalCompositionID", func(t *testing.T) {
		t.Parallel()
		a := NewAgriculturalCompositionID()
		b := NewAgriculturalCompositionID()
		if len(string(a)) != 24 {
			t.Errorf("len(AgriculturalCompositionID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two consecutive AgriculturalCompositionIDs must differ")
		}
	})

	t.Run("ValuePriceGapID", func(t *testing.T) {
		t.Parallel()
		a := NewValuePriceGapID()
		b := NewValuePriceGapID()
		if len(string(a)) != 24 {
			t.Errorf("len(ValuePriceGapID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two consecutive ValuePriceGapIDs must differ")
		}
	})

	t.Run("AbsoluteRentID", func(t *testing.T) {
		t.Parallel()
		a := NewAbsoluteRentID()
		b := NewAbsoluteRentID()
		if len(string(a)) != 24 {
			t.Errorf("len(AbsoluteRentID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two consecutive AbsoluteRentIDs must differ")
		}
	})

	t.Run("AbsoluteRentLimitID", func(t *testing.T) {
		t.Parallel()
		a := NewAbsoluteRentLimitID()
		b := NewAbsoluteRentLimitID()
		if len(string(a)) != 24 {
			t.Errorf("len(AbsoluteRentLimitID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two consecutive AbsoluteRentLimitIDs must differ")
		}
	})
}
