package profit

import (
	"errors"
	"fmt"
)

// This file carries the parts of Vol. III Ch. 5 that show the economy of
// constant capital as a contradiction rather than as a mere technical saving.
//
//   - §I, the working-day: the same fixed capital serving 18 hours instead of 12
//     is reproduced "in ⅔ of the usually required time", a speed-up of 50%, and
//     if the overtime is unpaid "the labourers give away gratis a week out of
//     every three and a year out of every three".
//   - §II, economy in the conditions of labour at the labourers' expense:
//     capitalist production "is very economical with the materialised labour
//     incorporated in commodities. Yet, more than any other mode of production,
//     it squanders human lives, or living-labour". The saving in c that raises
//     p' is the same act as the waste of life and health.
//   - §V, economy through inventions: the distinction between universal labour
//     (science, discovery, invention) and co-operative labour, the gap between
//     the cost of a first model and of its reproduction, and the pioneer who
//     goes bankrupt while the later buyer profits.

// ErrInventionCostInverted is returned when an invention's reproduction or a
// later establishment is dearer than the first model or the pioneer: Marx's
// observation runs the other way.
var ErrInventionCostInverted = errors.New("profit: invention costs inverted (want first model >= reproduction and pioneer >= later establishment)")

// roundHalfAwayBP forms numer*basisPoints/denom rounded half away from zero,
// so a shortened day mirrors a lengthened one. It returns 0 when denom <= 0.
func roundHalfAwayBP(numer, denom int64) int64 {
	if denom <= 0 {
		return 0
	}
	n := numer * basisPoints
	if n < 0 {
		return -roundHalfUp(-n, denom)
	}
	return roundHalfUp(n, denom)
}

// ReproductionTimeBP is the time in which the fixed capital's value is now
// reproduced, as a fraction of the time it took at OriginalHours, in basis
// points: OriginalHours / ExtendedHours. 12 to 18 hours gives 6667 (⅔).
// It is 0 when either day is not positive.
func (e WorkdayExtensionEffect) ReproductionTimeBP() int64 {
	if e.OriginalHours <= 0 {
		return 0
	}
	return roundHalfAwayBP(e.OriginalHours, e.ExtendedHours)
}

// ReproductionSpeedUpBP is how much faster the fixed capital's value is
// reproduced, in basis points: (Extended − Original) / Original. 12 to 18
// hours gives 5000 ("speeded up 50%"); a shortened day gives a negative figure.
// It is 0 when either day is not positive.
func (e WorkdayExtensionEffect) ReproductionSpeedUpBP() int64 {
	if e.ExtendedHours <= 0 {
		return 0
	}
	return roundHalfAwayBP(e.ExtendedHours-e.OriginalHours, e.OriginalHours)
}

// GratisShareBP is the share of the extended time that, if the overtime is
// unpaid, the labourers "give away gratis", in basis points:
// (Extended − Original) / Extended. 12 to 18 hours gives 3333, "a week out of
// every three and a year out of every three". It is 0 when either day is not
// positive.
func (e WorkdayExtensionEffect) GratisShareBP() int64 {
	if e.OriginalHours <= 0 {
		return 0
	}
	return roundHalfAwayBP(e.ExtendedHours-e.OriginalHours, e.ExtendedHours)
}

// StretchedPeriods is how many periods of the original working-day the given
// number of periods at the extended day amounts to: periods × Extended /
// Original, truncated. "One week is stretched into one and a half, and two
// years into three": 6 days become 9, 2 years become 3. It is 0 when either
// day or the number of periods is not positive.
func (e WorkdayExtensionEffect) StretchedPeriods(periods int64) int64 {
	if e.OriginalHours <= 0 || e.ExtendedHours <= 0 || periods <= 0 {
		return 0
	}
	return periods * e.ExtendedHours / e.OriginalHours
}

// KindLabourConditions is §II's economy in the conditions of labour (space,
// ventilation, safety devices) at the labourers' expense. As an economy in c it
// raises p' like any other; what distinguishes it is who bears it.
const KindLabourConditions EconomyKind = "labour_conditions"

// AtLabourersExpense reports whether the kind is, as such, an economy paid for
// in the labourers' life and health: §II's labour-conditions economy. A
// workday extension can also be borne by them (unpaid overtime is given
// "gratis", see GratisShareBP), but only when the overtime goes unpaid, which
// the kind alone does not tell; Marx notes it pays "even if overtime is paid".
func (k EconomyKind) AtLabourersExpense() bool {
	return k == KindLabourConditions
}

// SafeguardResistance records §II's Glasgow case from factory inspector
// Sir John Kincaid: a firm's protective shields for all its machinery cost
// £9 1s., while joining the manufacturers' union formed to resist the law on
// safeguards would have cost 2s. per horse-power, £11 for its 110
// horse-power. Money is held in pence, because Marx's figures are in £ s. d.
// The association is the National Association for the Amendment of the
// Factory Laws, which Marx calls the manufacturers' union.
type SafeguardResistance struct {
	SafeguardCostPence           int64 `json:"safeguard_cost_pence"`
	HorsePower                   int64 `json:"horse_power"`
	AssessmentPerHorsePowerPence int64 `json:"assessment_per_horse_power_pence"`
}

// Validate rejects negative magnitudes.
func (r SafeguardResistance) Validate() error {
	if r.SafeguardCostPence < 0 || r.HorsePower < 0 || r.AssessmentPerHorsePowerPence < 0 {
		return fmt.Errorf("%w: safeguard resistance", ErrNegativeMagnitude)
	}
	return nil
}

// AssessmentPence is the association's levy: HorsePower × the rate per
// horse-power. Kincaid's firm: 110 × 2s. = £11.
func (r SafeguardResistance) AssessmentPence() int64 {
	return r.HorsePower * r.AssessmentPerHorsePowerPence
}

// ExcessOfResistancePence is the assessment less the cost of the safeguards
// (signed). For Kincaid's firm it is £1 19s.
func (r SafeguardResistance) ExcessOfResistancePence() int64 {
	return r.AssessmentPence() - r.SafeguardCostPence
}

// ResistanceExceedsSafeguards reports whether resisting the law cost more than
// obeying it: "more than the cost of all its protective appliances". Where it
// does, the resistance defends "the freedom of capital", not the saving.
func (r SafeguardResistance) ResistanceExceedsSafeguards() bool {
	return r.ExcessOfResistancePence() > 0
}

// SocialLabourKind is §V's distinction between universal and co-operative labour.
type SocialLabourKind string

const (
	// UniversalLabour is "all scientific labour, all discovery and all
	// invention", depending partly on the living and partly on "the labours of
	// those who have gone before".
	UniversalLabour SocialLabourKind = "universal"
	// CooperativeLabour is "the direct co-operation of individuals".
	CooperativeLabour SocialLabourKind = "cooperative"
)

// Valid reports whether k is universal or co-operative labour.
func (k SocialLabourKind) Valid() bool {
	return k == UniversalLabour || k == CooperativeLabour
}

// InventionEconomy holds §V's two observations on the cost of a new
// invention: the first model against its reproduction, and the pioneer
// establishment against later ones "arising ex suis ossibus". Marx gives no
// figures. Magnitudes are LabourMinutes-typed constant capital.
type InventionEconomy struct {
	FirstModelCost           ConstantCapital `json:"first_model_cost"`
	ReproductionCost         ConstantCapital `json:"reproduction_cost"`
	PioneerEstablishmentCost ConstantCapital `json:"pioneer_establishment_cost"`
	LaterEstablishmentCost   ConstantCapital `json:"later_establishment_cost"`
}

// Validate rejects negative magnitudes and costs that run against Marx's
// observation (reproduction dearer than the first model, or a later
// establishment dearer than the pioneer). Equal costs are admissible.
func (i InventionEconomy) Validate() error {
	if i.FirstModelCost < 0 || i.ReproductionCost < 0 || i.PioneerEstablishmentCost < 0 || i.LaterEstablishmentCost < 0 {
		return fmt.Errorf("%w: invention economy", ErrNegativeMagnitude)
	}
	if i.ReproductionCost > i.FirstModelCost || i.LaterEstablishmentCost > i.PioneerEstablishmentCost {
		return ErrInventionCostInverted
	}
	return nil
}

// ModelReproductionSaving is the first model's cost less its reproduction's.
func (i InventionEconomy) ModelReproductionSaving() ConstantCapital {
	return i.FirstModelCost - i.ReproductionCost
}

// PioneerDisadvantage is the pioneer establishment's cost less a later one's.
func (i InventionEconomy) PioneerDisadvantage() ConstantCapital {
	return i.PioneerEstablishmentCost - i.LaterEstablishmentCost
}

// LaterComersGain reports whether later establishments are cheaper than the
// pioneer: "the trail-blazers generally go bankrupt, and only those who later
// buy the buildings, machinery, etc., at a cheaper price, make money out of it".
func (i InventionEconomy) LaterComersGain() bool {
	return i.PioneerDisadvantage() > 0
}
