// Package rent — unit tests for Vol. III Ch. 46 types: Building Site Rent,
// Rent in Mining, Price of Land.
//
// Fixtures from Marx, Capital Vol. III Ch. 46 and, for the falling rate, the
// £200 rent of Ch. 37:
//   - land price: a rent of £200 is £4,000 at 5% and £5,000 at 4%.
//   - building site: £300 a year, made to yield £400 or £450.
//   - monopoly price: the extraordinary wine names no figures; 400 against a
//     value of 200 is illustrative.
//   - Zero interest rate → an error (the price is indeterminate; formerly a silent 0).
package rent

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/capitalise"
)

// TestLandPriceScenarioKindIsValid covers the full valid range (1–5) and the
// two invalid sentinels (0 and 6).
func TestLandPriceScenarioKindIsValid(t *testing.T) {
	t.Parallel()

	valid := []LandPriceScenarioKind{
		LandPriceFallingInterestRate,
		LandPriceCapitalImprovements,
		LandPriceRentRisesWithProduct,
		LandPriceRentRisesMoreCapital,
		LandPriceRentRisesPriceFalls,
	}
	for _, k := range valid {
		if !k.IsValid() {
			t.Errorf("kind %d: IsValid() = false, want true", k)
		}
	}

	invalid := []LandPriceScenarioKind{0, 6}
	for _, k := range invalid {
		if k.IsValid() {
			t.Errorf("kind %d: IsValid() = true, want false", k)
		}
	}
}

// TestComputeMonopolyRent verifies max(0, sale−value).
// Illustrative: sale price 400 against a value of 200 → rent 200.
func TestComputeMonopolyRent(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		salePrice int64
		value     int64
		want      int64
	}{
		{"extraordinary wine sale>value", 400, 200, 200},
		{"sale==value no rent", 200, 200, 0},
		{"sale<value floors at zero", 100, 200, 0},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ComputeMonopolyRent(tc.salePrice, tc.value)
			if got != tc.want {
				t.Errorf("ComputeMonopolyRent(%d, %d) = %d, want %d",
					tc.salePrice, tc.value, got, tc.want)
			}
		})
	}
}

// TestCapitalisedLandPrice verifies annualRent × 10000 ÷ interestRateBP, money
// in hundredths of a pound.
func TestCapitalisedLandPrice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ rent, rateBP, want int64 }{
		{20000, 500, 400000},
		{20000, 400, 500000},
	} {
		got, err := CapitalisedLandPrice(tc.rent, tc.rateBP)
		if err != nil || got != tc.want {
			t.Errorf("CapitalisedLandPrice(%d, %d) = %d, %v, want %d", tc.rent, tc.rateBP, got, err, tc.want)
		}
	}
}

func TestNewLandPriceScenario(t *testing.T) {
	t.Parallel()
	// £200 of rent at 5% throughout; each case moves what it names.
	still := func(k LandPriceScenarioKind) LandPriceScenario {
		return LandPriceScenario{Kind: k, OldAnnualRentBP: 20000, NewAnnualRentBP: 20000, OldInterestRateBP: 500, NewInterestRateBP: 500}
	}
	rate := still(LandPriceFallingInterestRate)
	rate.NewInterestRateBP = 400
	improved := still(LandPriceCapitalImprovements)
	improved.NewIncorporatedInterestBP = 5000
	dearer := still(LandPriceRentRisesWithProduct)
	dearer.NewAnnualRentBP, dearer.OldProductPriceBP, dearer.NewProductPriceBP = 25000, 300, 350
	capital := still(LandPriceRentRisesMoreCapital)
	capital.NewAnnualRentBP, capital.OldCapitalBP, capital.NewCapitalBP = 25000, 500, 1000
	cheaper := still(LandPriceRentRisesPriceFalls)
	cheaper.NewAnnualRentBP, cheaper.OldProductPriceBP, cheaper.NewProductPriceBP = 25000, 300, 250

	for name, tc := range map[string]struct {
		s    LandPriceScenario
		want int64
	}{
		"1 rate falls": {rate, 500000}, "2 incorporated capital": {improved, 500000},
		"3 product dearer": {dearer, 500000}, "4 more capital": {capital, 500000}, "5 product cheaper": {cheaper, 500000},
	} {
		got, err := NewLandPriceScenario(tc.s)
		if err != nil || got.OldLandPriceBP != 400000 || got.NewLandPriceBP != tc.want {
			t.Errorf("%s: %d -> %d, %v; want 400000 -> %d", name, got.OldLandPriceBP, got.NewLandPriceBP, err, tc.want)
		}
	}

	rose := rate
	rose.NewInterestRateBP = 600
	both := rate
	both.NewAnnualRentBP = 25000
	wrongWay := dearer
	wrongWay.NewProductPriceBP = 250
	for name, s := range map[string]LandPriceScenario{
		"nothing moves": still(LandPriceFallingInterestRate), "rate rises": rose,
		"rent moves in case 1": both, "price falls in case 3": wrongWay, "no such kind": still(9),
	} {
		if _, err := NewLandPriceScenario(s); !errors.Is(err, ErrLandPriceScenario) {
			t.Errorf("%s: err = %v, want ErrLandPriceScenario", name, err)
		}
	}
}

// Capps: a site at £300 a year made to yield £400 gives the builder £100 more.
func TestBuildingSiteRentImprovement(t *testing.T) {
	t.Parallel()
	r := BuildingSiteRent{AnnualRentLabourMinutes: 720000, ImprovedAnnualRentLabourMinutes: 960000}
	if err := r.Validate(); err != nil || r.ImprovedGroundRent() != 240000 {
		t.Errorf("improved ground-rent = %d, %v; want 240000", r.ImprovedGroundRent(), err)
	}
	r.ImprovedAnnualRentLabourMinutes = 0
	if err := r.Validate(); err != nil || r.ImprovedGroundRent() != 0 {
		t.Errorf("unrecorded: %d, %v", r.ImprovedGroundRent(), err)
	}
	r.ImprovedAnnualRentLabourMinutes = 1
	if err := r.Validate(); !errors.Is(err, ErrImprovedRentBelowRent) {
		t.Errorf("below the rent agreed: err = %v", err)
	}
}

// TestCapitalisedLandPrice_NonPositiveRateIsAnError: a zero or negative rate was
// formerly a silent 0 (R-c27726); it now shares the guard of package capitalise.
func TestCapitalisedLandPrice_NonPositiveRateIsAnError(t *testing.T) {
	t.Parallel()
	for _, rate := range []int64{0, -5} {
		if _, err := CapitalisedLandPrice(10, rate); !errors.Is(err, capitalise.ErrNonPositiveRate) {
			t.Errorf("CapitalisedLandPrice(10, %d) err = %v, want capitalise.ErrNonPositiveRate", rate, err)
		}
	}
}

// TestCapitalisedLandPrice_Overflow: rent x 10,000 beyond int64 is reported,
// not wrapped.
func TestCapitalisedLandPrice_Overflow(t *testing.T) {
	t.Parallel()
	if _, err := CapitalisedLandPrice(math.MaxInt64/10000+1, 250); !errors.Is(err, capitalise.ErrOverflow) {
		t.Errorf("err = %v, want capitalise.ErrOverflow", err)
	}
}

// TestCapitalisedLandPrice_HalfwayTieRoundsUp: rent 1 at 800 bp is 12.5 and
// rounds to 13; a floor division gives 12 (R-47e7a5).
func TestCapitalisedLandPrice_HalfwayTieRoundsUp(t *testing.T) {
	t.Parallel()
	got, err := CapitalisedLandPrice(1, 800)
	if err != nil || got != 13 {
		t.Errorf("CapitalisedLandPrice(1, 800) = %d, %v, want 13 (floor would give 12)", got, err)
	}
}

// TestCh46NewIDsDistinct verifies that each New*ID constructor returns a
// 24-character hex string and that two successive calls differ.
func TestCh46NewIDsDistinct(t *testing.T) {
	t.Parallel()

	t.Run("BuildingSiteRentID", func(t *testing.T) {
		t.Parallel()
		a, b := NewBuildingSiteRentID(), NewBuildingSiteRentID()
		if len(string(a)) != 24 {
			t.Errorf("len(BuildingSiteRentID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two NewBuildingSiteRentID() calls must differ")
		}
	})

	t.Run("MiningRentID", func(t *testing.T) {
		t.Parallel()
		a, b := NewMiningRentID(), NewMiningRentID()
		if len(string(a)) != 24 {
			t.Errorf("len(MiningRentID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two NewMiningRentID() calls must differ")
		}
	})

	t.Run("MonopolyPriceRentID", func(t *testing.T) {
		t.Parallel()
		a, b := NewMonopolyPriceRentID(), NewMonopolyPriceRentID()
		if len(string(a)) != 24 {
			t.Errorf("len(MonopolyPriceRentID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two NewMonopolyPriceRentID() calls must differ")
		}
	})

	t.Run("LandPriceScenarioID", func(t *testing.T) {
		t.Parallel()
		a, b := NewLandPriceScenarioID(), NewLandPriceScenarioID()
		if len(string(a)) != 24 {
			t.Errorf("len(LandPriceScenarioID) = %d, want 24", len(string(a)))
		}
		if a == b {
			t.Error("two NewLandPriceScenarioID() calls must differ")
		}
	})
}
