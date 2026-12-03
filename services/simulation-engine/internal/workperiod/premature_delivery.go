package workperiod

import (
	"errors"
	"fmt"
)

// This file carries the spec's resolution of premature delivery (Vol. II
// Ch. 12). A natural constraint sets a floor on the working period, and a
// period below it "returns ErrPrematureDelivery". Yet the floor is not a
// physical impossibility of sale: the calves "sacrificed at times at a week and
// ten days old, in the shambles of Birmingham, Manchester, Liverpool" were sold.
// The spec reconciles the two determinations: "Premature delivery is admissible
// but the produced commodity carries a PrematureDeliveryDiscountBasisPoints
// adjustment to its realised price." The error names the violation of the
// natural period; the discount is the price of passing through it anyway.
//
// A period below its floor is therefore refused unless it states a discount,
// and admitted when it does. A discount on a period that is not premature is
// itself an error, so the field never carries a meaning it cannot have.

// prematureBasisPoints is 100% in basis points.
const prematureBasisPoints int64 = 10000

// ErrPrematureDiscountInvalid is returned when a premature-delivery discount is
// outside [0, 10000) or is stated for a period that is not below a natural floor.
var ErrPrematureDiscountInvalid = errors.New("working_period: premature_delivery_discount_basis_points must be in [0, 10000) and only set when working_day_count is below the natural minimum")

// PrematureDeliveryError reports a working period below its commodity's natural
// floor that states no discount. It wraps ErrPrematureDelivery.
type PrematureDeliveryError struct {
	CommodityID     string `json:"commodity_id"`
	WorkingDayCount int64  `json:"working_day_count"`
	MinWorkingDays  int64  `json:"min_working_days"`
}

func (e *PrematureDeliveryError) Error() string {
	return fmt.Sprintf("working_period: working_day_count %d is below the natural minimum of %d days for %q; premature delivery is admitted only with premature_delivery_discount_basis_points",
		e.WorkingDayCount, e.MinWorkingDays, e.CommodityID)
}

// Unwrap lets errors.Is match ErrPrematureDelivery.
func (e *PrematureDeliveryError) Unwrap() error { return ErrPrematureDelivery }

// ShortfallDays is how many days the period falls short of the floor.
func (e *PrematureDeliveryError) ShortfallDays() int64 {
	return e.MinWorkingDays - e.WorkingDayCount
}

// CheckNaturalFloor applies a natural constraint's floor to a working period.
// minWorkingDays <= 0 means the commodity has no floor. A period below the
// floor with no discount returns *PrematureDeliveryError; one below it with a
// discount is admitted; a discount on a period at or above the floor (or with
// no floor) returns ErrPrematureDiscountInvalid.
func CheckNaturalFloor(w WorkingPeriod, minWorkingDays int64) error {
	premature := minWorkingDays > 0 && w.WorkingDayCount < minWorkingDays
	if !premature {
		if w.PrematureDeliveryDiscountBasisPoints != 0 {
			return fmt.Errorf("%w: working_day_count %d is not below the natural minimum %d",
				ErrPrematureDiscountInvalid, w.WorkingDayCount, minWorkingDays)
		}
		return nil
	}
	if w.PrematureDeliveryDiscountBasisPoints == 0 {
		return &PrematureDeliveryError{
			CommodityID:     w.CommodityID,
			WorkingDayCount: w.WorkingDayCount,
			MinWorkingDays:  minWorkingDays,
		}
	}
	return nil
}

// IsPremature reports whether the period was admitted below its natural floor,
// i.e. carries a premature-delivery discount.
func (wp WorkingPeriod) IsPremature() bool {
	return wp.PrematureDeliveryDiscountBasisPoints > 0
}

// RealisedPricePence applies the premature-delivery discount to the price the
// commodity would realise had it completed its natural period:
// price × (10000 − discount) / 10000, rounded half up. A negative price gives 0.
func (wp WorkingPeriod) RealisedPricePence(pricePence int64) int64 {
	if pricePence <= 0 {
		return 0
	}
	keep := prematureBasisPoints - wp.PrematureDeliveryDiscountBasisPoints
	return (pricePence*keep + prematureBasisPoints/2) / prematureBasisPoints
}

// ProportionalPrematureDiscountBP is an illustrative default discount: the
// share of the natural period the commodity did not go through,
// (floor − days) / floor in basis points, rounded half up. Marx gives no figure
// for what a premature calf fetches; this prices the product by the fraction of
// its natural maturation it completed. Corn at 100 of 280 days gives 6429; a
// calf at 10 of 1095 days gives 9909. It is 0 when the period is not premature.
func ProportionalPrematureDiscountBP(workingDayCount, minWorkingDays int64) int64 {
	if minWorkingDays <= 0 || workingDayCount <= 0 || workingDayCount >= minWorkingDays {
		return 0
	}
	short := minWorkingDays - workingDayCount
	return (short*prematureBasisPoints + minWorkingDays/2) / minWorkingDays
}
