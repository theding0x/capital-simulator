package workperiod

import (
	"errors"
	"fmt"
	"math/bits"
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
	// Clamped so an unvalidated discount cannot give a negative price.
	keep := min(max(prematureBasisPoints-wp.PrematureDeliveryDiscountBasisPoints, 0), prematureBasisPoints)
	return scaleBPHalfUp(pricePence, keep)
}

// scaleBPHalfUp returns n × bp / 10000 rounded half up, for n >= 0 and
// 0 <= bp <= 10000, splitting n so the product cannot overflow int64.
func scaleBPHalfUp(n, bp int64) int64 {
	q, r := n/prematureBasisPoints, n%prematureBasisPoints
	return q*bp + (r*bp+prematureBasisPoints/2)/prematureBasisPoints
}

// ProportionalPrematureDiscountBP is an illustrative default discount: the
// share of the natural period the commodity did not go through,
// (floor − days) / floor in basis points, rounded half up. Marx gives no figure
// for what a premature calf fetches; this prices the product by the fraction of
// its natural maturation it completed. Corn at 100 of 280 days gives 6429; a
// calf at 10 of 1095 days gives 9909. It is 0 when the period is not premature
// and at most 9999, so the default is always an admissible discount.
func ProportionalPrematureDiscountBP(workingDayCount, minWorkingDays int64) int64 {
	if minWorkingDays <= 0 || workingDayCount <= 0 || workingDayCount >= minWorkingDays {
		return 0
	}
	short := minWorkingDays - workingDayCount
	// Capped at 9999: a delivered commodity realises something, and Validate
	// admits only discounts below 10000.
	return min(ratioBPHalfUp(short, minWorkingDays), prematureBasisPoints-1)
}

// ratioBPHalfUp returns num × 10000 / den rounded half up, for
// 0 <= num < den, exactly: the product is formed in 128 bits, so a floor past
// ~9.2e14 days cannot overflow it.
func ratioBPHalfUp(num, den int64) int64 {
	hi, lo := bits.Mul64(uint64(num), uint64(prematureBasisPoints))
	lo, carry := bits.Add64(lo, uint64(den)/2, 0)
	hi += carry
	q, _ := bits.Div64(hi, lo, uint64(den)) // hi < den since num < den
	return int64(q)
}
