package workperiod_test

import (
	"errors"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/workperiod"
)

// Corn: "one return only can be made per annum". The spec fixture puts the
// floor at 280 days and delivers at 100.
func cornPeriod(days, discountBP int64) workperiod.WorkingPeriod {
	return workperiod.WorkingPeriod{
		IndustrialCapitalID:                  "corn-farm-ic",
		CommodityID:                          "corn",
		WorkingDayCount:                      days,
		Mode:                                 workperiod.ModeConnected,
		WorkingDayLengthMinutes:              600,
		PrematureDeliveryDiscountBasisPoints: discountBP,
	}
}

func TestCheckNaturalFloor_CornBelowFloorWithoutDiscount(t *testing.T) {
	t.Parallel()
	err := workperiod.CheckNaturalFloor(cornPeriod(100, 0), 280)
	if !errors.Is(err, workperiod.ErrPrematureDelivery) {
		t.Fatalf("err = %v, want ErrPrematureDelivery", err)
	}
	var pd *workperiod.PrematureDeliveryError
	if !errors.As(err, &pd) {
		t.Fatalf("err = %T, want *PrematureDeliveryError", err)
	}
	if pd.CommodityID != "corn" || pd.WorkingDayCount != 100 || pd.MinWorkingDays != 280 {
		t.Errorf("error fields = %+v, want corn 100/280", *pd)
	}
	if pd.ShortfallDays() != 180 {
		t.Errorf("shortfall = %d, want 180", pd.ShortfallDays())
	}
}

// The spec's invariant: "Premature delivery is admissible but the produced
// commodity carries a PrematureDeliveryDiscountBasisPoints adjustment to its
// realised price." A stated discount admits the period.
func TestCheckNaturalFloor_CornAdmittedWithDiscount(t *testing.T) {
	t.Parallel()
	w := cornPeriod(100, 6429)
	if err := w.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := workperiod.CheckNaturalFloor(w, 280); err != nil {
		t.Fatalf("CheckNaturalFloor: %v, want nil (admitted with discount)", err)
	}
	if !w.IsPremature() {
		t.Error("IsPremature() = false, want true")
	}
}

func TestCheckNaturalFloor_Boundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		days     int64
		discount int64
		floor    int64
		want     error
	}{
		{"at the floor", 280, 0, 280, nil},
		{"above the floor", 365, 0, 280, nil},
		{"one day short", 279, 0, 280, workperiod.ErrPrematureDelivery},
		{"one day short, discounted", 279, 1, 280, nil},
		{"discount at the floor", 280, 100, 280, workperiod.ErrPrematureDiscountInvalid},
		{"discount with no floor", 100, 100, 0, workperiod.ErrPrematureDiscountInvalid},
		{"no floor, no discount", 100, 0, 0, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := workperiod.CheckNaturalFloor(cornPeriod(tc.days, tc.discount), tc.floor)
			if tc.want == nil {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestWorkingPeriod_ValidateRejectsDiscountOutOfRange(t *testing.T) {
	t.Parallel()
	for _, d := range []int64{-1, 10000, 12000} {
		if err := cornPeriod(100, d).Validate(); !errors.Is(err, workperiod.ErrPrematureDiscountInvalid) {
			t.Errorf("discount %d: err = %v, want ErrPrematureDiscountInvalid", d, err)
		}
	}
	if err := cornPeriod(100, 9999).Validate(); err != nil {
		t.Errorf("discount 9999: err = %v, want nil", err)
	}
}

// Marx gives no figure for the discount. The proportional default prices
// the commodity by the share of the natural period it actually went through.
func TestProportionalPrematureDiscountBP(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		days, floor int64
		want        int64
	}{
		{"corn 100 of 280", 100, 280, 6429},
		{"calf 10 of 1095", 10, 1095, 9909},
		{"half the period", 140, 280, 5000},
		{"at the floor", 280, 280, 0},
		{"above the floor", 300, 280, 0},
		{"no floor", 100, 0, 0},
		{"non-positive days", 0, 280, 0},
		{"1 day of 100-year timber, capped", 1, 36500, 9999},
		{"1 of 20000 days, capped", 1, 20000, 9999},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := workperiod.ProportionalPrematureDiscountBP(tc.days, tc.floor); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestWorkingPeriod_RealisedPricePence(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name            string
		discount, price int64
		want            int64
	}{
		{"no discount", 0, 2400, 2400},
		{"corn 6429 bp off £10", 6429, 2400, 857}, // 2400 × 3571 / 10000 = 857.04
		{"half off", 5000, 2400, 1200},
		{"rounds half up", 5000, 3, 2}, // 1.5 → 2
		{"negative price", 5000, -10, 0},
		{"zero price", 5000, 0, 0},
		{"largest admissible discount", 9999, 2400, 0}, // 0.24 → 0
		{"unvalidated discount above 100%", 12000, 2400, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := cornPeriod(100, tc.discount).RealisedPricePence(tc.price); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

// "the calves which used to come south from the dairying counties for rearing,
// are now largely sacrificed at times at a week and ten days old, in the
// shambles of Birmingham, Manchester, Liverpool". The spec records this as a
// connected cattle period cut off for cash: admitted with a discount, and an
// interruption that never resumes, its deterioration the capital sacrificed.
func TestPrematureDelivery_DairyCalves(t *testing.T) {
	t.Parallel()
	const cattleFloor = 1095 // three years, pre-Bakewell (seed 00045)
	discount := workperiod.ProportionalPrematureDiscountBP(10, cattleFloor)
	calf := workperiod.WorkingPeriod{
		IndustrialCapitalID:                  "dairying-county-breeder-ic",
		CommodityID:                          "cattle",
		WorkingDayCount:                      10,
		Mode:                                 workperiod.ModeConnected,
		WorkingDayLengthMinutes:              600,
		PrematureDeliveryDiscountBasisPoints: discount,
	}
	if err := calf.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := workperiod.CheckNaturalFloor(calf, cattleFloor); err != nil {
		t.Fatalf("CheckNaturalFloor: %v, want admitted", err)
	}
	sacrificed := workperiod.WorkingPeriodInterruption{
		InterruptedAt:      time.Date(1871, 3, 11, 0, 0, 0, 0, time.UTC),
		ResumedAt:          nil,
		DeteriorationPence: 240,
	}
	if err := sacrificed.Validate(calf.Mode); err != nil {
		t.Errorf("interruption Validate: %v", err)
	}
	// Without the discount the same calf is refused at the floor.
	calf.PrematureDeliveryDiscountBasisPoints = 0
	if err := workperiod.CheckNaturalFloor(calf, cattleFloor); !errors.Is(err, workperiod.ErrPrematureDelivery) {
		t.Errorf("undiscounted calf: err = %v, want ErrPrematureDelivery", err)
	}
}

// The arithmetic must not wrap for very large prices or floors.
func TestPrematureDiscount_NoOverflow(t *testing.T) {
	t.Parallel()
	const maxI = int64(1<<63 - 1)
	if got := cornPeriod(100, 5000).RealisedPricePence(maxI); got != maxI/2+1 {
		t.Errorf("half of MaxInt64 = %d, want %d", got, maxI/2+1)
	}
	if got := cornPeriod(100, 0).RealisedPricePence(maxI); got != maxI {
		t.Errorf("undiscounted MaxInt64 = %d, want %d", got, maxI)
	}
	if got := workperiod.ProportionalPrematureDiscountBP(maxI/2, maxI); got != 5000 {
		t.Errorf("half of a MaxInt64 floor = %d bp, want 5000", got)
	}
	// Rounds to 10000 but is capped at 9999, the largest admissible discount.
	if got := workperiod.ProportionalPrematureDiscountBP(1, maxI); got != 9999 {
		t.Errorf("1 day of a MaxInt64 floor = %d bp, want 9999", got)
	}
	if got := workperiod.ProportionalPrematureDiscountBP(1, 30000); got != 9999 {
		t.Errorf("1 of 30000 days = %d bp, want 9999 (capped)", got)
	}
}
