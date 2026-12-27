// Package rent — Ch. 42 types: Differential Rent II, Second Case (Falling
// Price of Production). When additional capital in superior soils excludes the
// worst soil (A) from cultivation, a better soil becomes the new regulator and
// the price of production FALLS. The compensation law: doubled grain-rent can
// offset the lower price so total money-rent is preserved.
//
// Units: all money (price, rent, capital) is in hundredths of a pound, the scale
// of Ch. 39–41 and of package decpence: £3 = 60s = 300, 30s = 150. Grain is in
// hundredths of a quarter. Grain-rent has its own field,
// FallingPriceInvestment.GrainRentQtrs; SuccessiveInvestment.SurplusProfitBP
// (Ch. 40) is money and is not used here.
// TotalMoneyRentalBP = roundHalfUp(TotalGrainRentQtrs × NewPriceOfProductionBP, 100).
//
// Variant III may exclude no soil. A takes additional capital too, and "make[s]
// the average price of the total yield for, say, an acre of A, the new regulating
// price": £6 of price of production over 2⅕ qrs, £2 8/11 (Table VI). That price
// is not a whole number of hundredths, so the event keeps the two terms of the
// average and the rental is reckoned from them.
//
// The price falls from 300 (Table I: 6 qrs grain-rent, £18) to 150:
// Table IV:  grain-rent  6 qrs →  600 × 150 / 100 =  900 (£9).
// Table IVc: grain-rent 12 qrs → 1200 × 150 / 100 = 1800 (£18).
// Table IVd: grain-rent 12 qrs → 1200 × 150 / 100 = 1800 (£18).
// Compensation: in IVc and IVd the price is halved and the grain-rent doubled, so
// the money-rent is that of Table I.
//
// Reuses SoilGrade and roundHalfUp from this package.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrInvalidExclusion is returned when NewRegulatingGrade <= ExcludedGrade.
var ErrInvalidExclusion = errors.New("rent: new_regulating_grade must be > excluded_grade")

// ErrPriceNotFallen is returned when the new price of production is not below the
// old one, or the old one is not given.
var ErrPriceNotFallen = errors.New("rent: new_price_of_production_bp must be below old_price_of_production_bp")

var (
	// ErrInvalidAveragedPrice is returned when an event that excludes no soil
	// does not have soil A regulating at the average price of its own yield.
	ErrInvalidAveragedPrice = errors.New("rent: with no soil excluded, soil A must regulate at the average price of its total yield")
	// ErrVariantNeedsExclusion is returned when a price falls without a soil being
	// excluded under a variant other than rising productivity.
	ErrVariantNeedsExclusion = errors.New("rent: the price falls with soil A still cultivated only in variant 3 (rising productivity)")
)

// FallingPriceVariant enumerates the three DR II falling-price sub-cases.
type FallingPriceVariant int

const (
	FallingPriceConstantProductivity   FallingPriceVariant = 1
	FallingPriceDecreasingProductivity FallingPriceVariant = 2
	FallingPriceRisingProductivity     FallingPriceVariant = 3
)

// IsValid reports whether v is a defined FallingPriceVariant.
func (v FallingPriceVariant) IsValid() bool {
	return v >= FallingPriceConstantProductivity && v <= FallingPriceRisingProductivity
}

// SoilExclusionEventID identifies a soil-exclusion event.
type SoilExclusionEventID string

// NewSoilExclusionEventID returns a fresh 96-bit hex ID.
func NewSoilExclusionEventID() SoilExclusionEventID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return SoilExclusionEventID(hex.EncodeToString(b[:]))
}

// SoilExclusionEvent records the fall of the regulating price of production. In
// the usual case a soil grade is driven from cultivation and NewRegulatingGrade
// becomes the worst cultivated soil. In Variant III soil A may stay
// (ExcludedGrade 0, NewRegulatingGrade A) and regulate at the average price of
// its whole yield, RegulatorPriceOfProductionBP / RegulatorOutputQuarters.
// Prices are hundredths of a pound per quarter. The old price is 0 on events
// recorded before it was kept.
type SoilExclusionEvent struct {
	ID                     SoilExclusionEventID `json:"id"`
	ExcludedGrade          SoilGrade            `json:"excluded_grade"`
	NewRegulatingGrade     SoilGrade            `json:"new_regulating_grade"`
	OldPriceOfProductionBP int64                `json:"old_price_of_production_bp"`
	NewPriceOfProductionBP int64                `json:"new_price_of_production_bp"`
	// The acre of A whose average regulates: its whole price of production and
	// its whole output (1/100 qr). Both 0 when a soil is excluded.
	RegulatorPriceOfProductionBP int64     `json:"regulator_price_of_production_bp,omitempty"`
	RegulatorOutputQuarters      int64     `json:"regulator_output_quarters,omitempty"`
	CreatedAt                    time.Time `json:"created_at"`
}

// RegulatorTranche is one investment on the regulating acre: the price of
// production of that capital (capital plus average profit) and its output.
type RegulatorTranche struct {
	PriceOfProductionBP int64 `json:"price_of_production_bp"`
	OutputQuarters      int64 `json:"output_quarters"`
}

// AveragedPriceEvent returns the Variant III event in which soil A, worked with
// successive investments, regulates at the average price of their total yield.
// The result is to be checked with Validate.
func AveragedPriceEvent(oldPriceBP int64, tranches []RegulatorTranche) SoilExclusionEvent {
	e := SoilExclusionEvent{NewRegulatingGrade: SoilGradeA, OldPriceOfProductionBP: oldPriceBP}
	for _, t := range tranches {
		e.RegulatorPriceOfProductionBP += t.PriceOfProductionBP
		e.RegulatorOutputQuarters += t.OutputQuarters
	}
	if e.RegulatorOutputQuarters > 0 {
		e.NewPriceOfProductionBP = roundHalfUp(e.RegulatorPriceOfProductionBP*100, e.RegulatorOutputQuarters)
	}
	return e
}

// Validate enforces the Ch. 42 invariants: the price of production must have
// fallen; and either a soil is excluded, with the new regulator strictly superior
// to it, or none is, and soil A regulates at its average price.
func (e SoilExclusionEvent) Validate() error {
	if e.ExcludedGrade == 0 {
		if e.NewRegulatingGrade != SoilGradeA || e.RegulatorPriceOfProductionBP <= 0 || e.RegulatorOutputQuarters <= 0 ||
			e.NewPriceOfProductionBP != roundHalfUp(e.RegulatorPriceOfProductionBP*100, e.RegulatorOutputQuarters) {
			return ErrInvalidAveragedPrice
		}
	} else if e.NewRegulatingGrade <= e.ExcludedGrade {
		return ErrInvalidExclusion
	}
	if e.NewPriceOfProductionBP >= e.OldPriceOfProductionBP {
		return ErrPriceNotFallen
	}
	return nil
}

// MoneyRent values a grain-rent (1/100 qr) at the new regulating price.
func (e SoilExclusionEvent) MoneyRent(grainRentQtrs int64) int64 {
	if e.RegulatorOutputQuarters > 0 {
		return roundHalfUp(grainRentQtrs*e.RegulatorPriceOfProductionBP, e.RegulatorOutputQuarters)
	}
	if e.NewPriceOfProductionBP <= 0 {
		return 0
	}
	return roundHalfUp(grainRentQtrs*e.NewPriceOfProductionBP, 100)
}

// FallingPriceInvestment is the capital on one acre after the fall: its output
// and the grain-rent it yields, both in 1/100 qr.
type FallingPriceInvestment struct {
	ParcelID       string `json:"parcel_id"`
	CapitalBP      int64  `json:"capital_bp"`
	OutputQuarters int64  `json:"output_quarters"`
	GrainRentQtrs  int64  `json:"grain_rent_qtrs"`
}

// FallingPriceDR2OutcomeID identifies a falling-price DR II outcome.
type FallingPriceDR2OutcomeID string

// NewFallingPriceDR2OutcomeID returns a fresh 96-bit hex ID.
func NewFallingPriceDR2OutcomeID() FallingPriceDR2OutcomeID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return FallingPriceDR2OutcomeID(hex.EncodeToString(b[:]))
}

// FallingPriceDR2Outcome is the computed falling-price result: total money
// rental valued at the new (lower) regulating price, beside the baseline it is
// compared with.
type FallingPriceDR2Outcome struct {
	ID                  FallingPriceDR2OutcomeID `json:"id"`
	Variant             FallingPriceVariant      `json:"variant"`
	ExclusionEventID    string                   `json:"exclusion_event_id"`
	TotalMoneyRentalBP  int64                    `json:"total_money_rental_bp"`
	TotalGrainRentQtrs  int64                    `json:"total_grain_rent_qtrs"`
	TotalOutputQuarters int64                    `json:"total_output_quarters"`
	TotalCapitalBP      int64                    `json:"total_capital_bp"`
	// The rent before the price fell (Table I): grain-rent, and its money at the
	// old price. Both 0 when no baseline was given.
	BaselineGrainRentQtrs int64     `json:"baseline_grain_rent_qtrs"`
	BaselineMoneyRentalBP int64     `json:"baseline_money_rental_bp"`
	CreatedAt             time.Time `json:"created_at"`
}

// NormalCapitalPerAcreID identifies a normal-capital-per-acre record.
type NormalCapitalPerAcreID string

// NewNormalCapitalPerAcreID returns a fresh 96-bit hex ID.
func NewNormalCapitalPerAcreID() NormalCapitalPerAcreID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return NormalCapitalPerAcreID(hex.EncodeToString(b[:]))
}

// NormalCapitalPerAcre records the minimum capital required per acre in a
// historical period (Marx: pre-1848 England £8/acre = 800; post-1848 £12 = 1200).
type NormalCapitalPerAcre struct {
	ID               NormalCapitalPerAcreID `json:"id"`
	PeriodLabel      string                 `json:"period_label"`
	CapitalPerAcreBP int64                  `json:"capital_per_acre_bp"`
	CreatedAt        time.Time              `json:"created_at"`
}

// ComputeFallingPriceDR2 aggregates the investments after a fall in price,
// valuing grain-rent at the new regulating price. baselineGrainRentQtrs is the
// grain-rent before the fall, or 0 if not given; it is valued at the old price.
// The money-rental is unchanged exactly when grain-rent has risen in the ratio in
// which price has fallen. Returns ErrVariantNeedsExclusion when no soil is
// excluded and the variant is not rising productivity.
func ComputeFallingPriceDR2(variant FallingPriceVariant, exclusion SoilExclusionEvent, investments []FallingPriceInvestment, baselineGrainRentQtrs int64) (FallingPriceDR2Outcome, error) {
	if exclusion.ExcludedGrade == 0 && exclusion.RegulatorOutputQuarters > 0 && variant != FallingPriceRisingProductivity {
		return FallingPriceDR2Outcome{}, ErrVariantNeedsExclusion
	}
	out := FallingPriceDR2Outcome{
		Variant:          variant,
		ExclusionEventID: string(exclusion.ID),
	}
	for _, inv := range investments {
		out.TotalCapitalBP += inv.CapitalBP
		out.TotalOutputQuarters += inv.OutputQuarters
		out.TotalGrainRentQtrs += inv.GrainRentQtrs
	}
	out.TotalMoneyRentalBP = exclusion.MoneyRent(out.TotalGrainRentQtrs)
	if baselineGrainRentQtrs > 0 {
		out.BaselineGrainRentQtrs = baselineGrainRentQtrs
		out.BaselineMoneyRentalBP = roundHalfUp(baselineGrainRentQtrs*exclusion.OldPriceOfProductionBP, 100)
	}
	return out, nil
}
