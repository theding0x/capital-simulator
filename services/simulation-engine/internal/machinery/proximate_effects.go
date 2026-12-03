package machinery

// This file carries Vol. I Ch. 15 §3, "The Proximate Effects of Machinery on
// the Workman", where earlier work modelled only intensification (§3C) and a
// same-power moral depreciation.
//
//   - §3A, the appropriation of supplementary labour-power: machinery "spreads
//     the value of the man's labour-power over his whole family. It thus
//     depreciates his labour-power", while "four days' labour takes the place
//     of one". SpreadFamilyValue.
//   - §3B, prolongation of the working-day: the longer the day, the sooner the
//     machine's value is reproduced and the less of it is exposed to moral
//     depreciation, hence "this special incentive to the prolongation of the
//     working-day". ValueReproductionDays, MoralDepreciationExposure, and
//     ComputeMoralDepreciation now weighs ProductivePower ("better machines").
//   - §3 on relative surplus-value: machinery "first introduced sporadically"
//     raises "the social value of the article produced above its individual
//     value", and "the profits are therefore exceptional". Factory.ExtraSurplusValue.
//
// The dialectical point runs through all three: the instrument that saves
// labour becomes the means of extracting more of it, by enrolling the family,
// by lengthening the day, and by the temporary monopoly of a lower value.

import (
	"errors"
	"fmt"
)

// basisPoints scales rates: 100% = 10,000 bp.
const basisPoints int64 = 10_000

// ErrFamilyLabourInvalid is returned when a family-labour comparison has no
// earners, no working-day, a negative value, a head's value beyond his day, or
// a family value beyond the family's combined day.
var ErrFamilyLabourInvalid = errors.New("machinery: family labour-power invalid (want earners >= 1, day > 0, 0 <= before <= day, 0 <= after <= earners*day)")

// SupplementaryLabourPower compares the sale of the head of the family's
// labour-power alone (before) with the sale of the whole family's (after).
// Totals are exact; ValuePerEarnerAfter is rounded half-up for display.
// HeadDepreciation is signed: it is negative when each earner is now paid
// more than the head alone was, which Marx's "may, perhaps, cost more" admits
// for the family but not, in his argument, for each member. The rates of
// surplus-value are 0 bp where the value paid is 0 (the rate is undefined).
type SupplementaryLabourPower struct {
	Earners                    int64         `json:"earners"`
	WorkingDay                 LabourMinutes `json:"working_day"`
	ValuePerEarnerBefore       LabourMinutes `json:"value_per_earner_before"`
	FamilyValueAfter           LabourMinutes `json:"family_value_after"`
	ValuePerEarnerAfter        LabourMinutes `json:"value_per_earner_after"`
	HeadDepreciation           LabourMinutes `json:"head_depreciation"`
	LabourBefore               LabourMinutes `json:"labour_before"`
	LabourAfter                LabourMinutes `json:"labour_after"`
	SurplusLabourBefore        LabourMinutes `json:"surplus_labour_before"`
	SurplusLabourAfter         LabourMinutes `json:"surplus_labour_after"`
	RateOfSurplusValueBeforeBP int64         `json:"rate_of_surplus_value_before_bp"`
	RateOfSurplusValueAfterBP  int64         `json:"rate_of_surplus_value_after_bp"`
	FamilyCostsMore            bool          `json:"family_costs_more"`
}

// SpreadFamilyValue sets the family's maintenance before machinery, paid as
// the head's wage alone, against its maintenance after, paid across all the
// earners machinery throws onto the labour-market, each working the same day.
// The family may cost more; the surplus-labour still rises, "in proportion to
// the excess of the surplus-labour of four over the surplus-labour of one".
func SpreadFamilyValue(familyValueBefore, familyValueAfter LabourMinutes, earners int64, workingDay LabourMinutes) (SupplementaryLabourPower, error) {
	if earners < 1 || workingDay <= 0 || familyValueBefore < 0 || familyValueAfter < 0 ||
		familyValueBefore > workingDay || familyValueAfter > LabourMinutes(earners)*workingDay {
		return SupplementaryLabourPower{}, fmt.Errorf("%w: before %d, after %d, earners %d, day %d",
			ErrFamilyLabourInvalid, familyValueBefore, familyValueAfter, earners, workingDay)
	}
	perEarner := LabourMinutes((int64(familyValueAfter) + earners/2) / earners)
	labourAfter := LabourMinutes(earners) * workingDay
	sBefore := workingDay - familyValueBefore
	sAfter := labourAfter - familyValueAfter
	return SupplementaryLabourPower{
		Earners:                    earners,
		WorkingDay:                 workingDay,
		ValuePerEarnerBefore:       familyValueBefore,
		FamilyValueAfter:           familyValueAfter,
		ValuePerEarnerAfter:        perEarner,
		HeadDepreciation:           familyValueBefore - perEarner,
		LabourBefore:               workingDay,
		LabourAfter:                labourAfter,
		SurplusLabourBefore:        sBefore,
		SurplusLabourAfter:         sAfter,
		RateOfSurplusValueBeforeBP: rateBP(int64(sBefore), int64(familyValueBefore)),
		RateOfSurplusValueAfterBP:  rateBP(int64(sAfter), int64(familyValueAfter)),
		FamilyCostsMore:            familyValueAfter > familyValueBefore,
	}, nil
}

// rateBP is numer/denom in basis points, rounded half-up; 0 when denom <= 0.
func rateBP(numer, denom int64) int64 {
	if denom <= 0 {
		return 0
	}
	return (numer*basisPoints + denom/2) / denom
}

// ValueReproductionHours is the working time over which the machine transfers
// its whole value: LifespanDays at the StandardWorkingDayHours calibration.
// It does not depend on how long each day is.
func (m Machine) ValueReproductionHours() int64 {
	return int64(m.LifespanDays) * StandardWorkingDayHours
}

// ValueReproductionDays is the number of calendar working-days in which the
// machine's value is reproduced at hoursPerDay, rounded up: on the day
// returned the value is fully reproduced. The 5,475 days (15 years) at 8
// hours become 2,738 (7½ years) at 16. It is 0 when hoursPerDay is not
// positive.
func (m Machine) ValueReproductionDays(hoursPerDay int64) int64 {
	if hoursPerDay <= 0 {
		return 0
	}
	return (m.ValueReproductionHours() + hoursPerDay - 1) / hoursPerDay
}

// MoralDepreciationExposure is the moral depreciation actually suffered when
// the rival arrives after daysWorked days at hoursPerDay: only the part of the
// machine's value not yet reproduced is revalued, so the loss is
// ComputeMoralDepreciation(existing, rival) × (unreproduced hours / total
// hours). A longer day leaves less exposed. It is 0 when hoursPerDay is not
// positive or the value is already reproduced.
func MoralDepreciationExposure(existing, rival Machine, hoursPerDay, daysWorked int64) MoralDepreciation {
	total := existing.ValueReproductionHours()
	if hoursPerDay <= 0 || total <= 0 || daysWorked < 0 {
		return MoralDepreciation{Value: 0}
	}
	unreproduced := total - daysWorked*hoursPerDay
	if unreproduced <= 0 {
		return MoralDepreciation{Value: 0}
	}
	full := ComputeMoralDepreciation(existing, rival)
	return MoralDepreciation{Value: LabourMinutes(int64(full.Value) * unreproduced / total)}
}

// IndividualValueOfProduct is the value of one tick's product in this
// factory: the value the machines transfer plus the attendants' living labour
// (v + s), excluding raw materials, which the Factory does not model. The
// social value passed to ExtraSurplusValue must be on the same basis.
func (f Factory) IndividualValueOfProduct() LabourMinutes {
	return f.DailyValueTransfer() + f.LivingLabour()
}

// ExtraSurplusValue is the extra surplus-value the factory captures in one
// tick when its product sells at socialValuePerUnit while its own value is
// lower: socialValuePerUnit × units − IndividualValueOfProduct, never
// negative. It is production.ExtraSurplusValue computed on totals, so that an
// individual value per unit that is not a whole number of minutes is not
// rounded away. It vanishes as machinery becomes general and "the social
// value of the product sinks down to its individual value".
func (f Factory) ExtraSurplusValue(socialValuePerUnit LabourMinutes) LabourMinutes {
	social := socialValuePerUnit * LabourMinutes(f.TotalProductivePower())
	if extra := social - f.IndividualValueOfProduct(); extra > 0 {
		return extra
	}
	return 0
}
