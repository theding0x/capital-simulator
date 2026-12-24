// Package rent — Ch. 42 types: Differential Rent II, Second Case (Falling
// Price of Production). When additional capital in superior soils excludes the
// worst soil (A) from cultivation, a better soil becomes the new regulator and
// the price of production FALLS. The compensation law: doubled grain-rent can
// offset the lower price so total money-rent is preserved.
//
// Units: all money (price, rent, capital) is in hundredths of a pound, the scale
// of Ch. 39–41 and of package decpence: £3 = 60s = 300, 30s = 150. Grain is in
// hundredths of a quarter. For THIS chapter SuccessiveInvestment.SurplusProfitBP
// carries grain-rent, not money.
// TotalMoneyRentalBP = roundHalfUp(TotalGrainRentQtrs × NewPriceOfProductionBP, 100).
//
// The price falls from 300 (Table I: 6 qrs grain-rent, £18) to 150:
// Table IV:  grain-rent  6 qrs →  600 × 150 / 100 =  900 (£9).
// Table IVc: grain-rent 12 qrs → 1200 × 150 / 100 = 1800 (£18).
// Table IVd: grain-rent 12 qrs → 1200 × 150 / 100 = 1800 (£18).
// Compensation: in IVc and IVd the price is halved and the grain-rent doubled, so
// the money-rent is that of Table I.
//
// Reuses SoilGrade, SuccessiveInvestment, roundHalfUp from this package.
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

// SoilExclusionEvent records a soil grade driven from cultivation; the
// NewRegulatingGrade becomes the new worst-cultivated soil, and the price of
// production falls from OldPriceOfProductionBP to NewPriceOfProductionBP
// (hundredths of a pound per quarter). The old price is 0 on events recorded
// before it was kept.
type SoilExclusionEvent struct {
	ID                     SoilExclusionEventID `json:"id"`
	ExcludedGrade          SoilGrade            `json:"excluded_grade"`
	NewRegulatingGrade     SoilGrade            `json:"new_regulating_grade"`
	OldPriceOfProductionBP int64                `json:"old_price_of_production_bp"`
	NewPriceOfProductionBP int64                `json:"new_price_of_production_bp"`
	CreatedAt              time.Time            `json:"created_at"`
}

// Validate enforces the Ch. 42 invariants: the new regulating grade must be
// strictly superior (higher number) to the excluded grade, and the price of
// production must have fallen.
func (e SoilExclusionEvent) Validate() error {
	if e.NewRegulatingGrade <= e.ExcludedGrade {
		return ErrInvalidExclusion
	}
	if e.NewPriceOfProductionBP >= e.OldPriceOfProductionBP {
		return ErrPriceNotFallen
	}
	return nil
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
// rental valued at the new (lower) regulating price.
type FallingPriceDR2Outcome struct {
	ID                  FallingPriceDR2OutcomeID `json:"id"`
	Variant             FallingPriceVariant      `json:"variant"`
	ExclusionEventID    string                   `json:"exclusion_event_id"`
	TotalMoneyRentalBP  int64                    `json:"total_money_rental_bp"`
	TotalGrainRentQtrs  int64                    `json:"total_grain_rent_qtrs"`
	TotalOutputQuarters int64                    `json:"total_output_quarters"`
	TotalCapitalBP      int64                    `json:"total_capital_bp"`
	CreatedAt           time.Time                `json:"created_at"`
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

// ComputeFallingPriceDR2 aggregates successive investments after a soil-exclusion
// event, valuing grain-rent at the new (fallen) regulating price.
// TotalGrainRentQtrs = Σ SurplusProfitBP (1/100-qtr units);
// TotalMoneyRentalBP = roundHalfUp(TotalGrainRentQtrs × exclusion.NewPriceOfProductionBP, 100).
// Empty investments → zero outcome with Variant + ExclusionEventID set.
func ComputeFallingPriceDR2(variant FallingPriceVariant, exclusion SoilExclusionEvent, investments []SuccessiveInvestment) FallingPriceDR2Outcome {
	out := FallingPriceDR2Outcome{
		Variant:          variant,
		ExclusionEventID: string(exclusion.ID),
	}
	for _, inv := range investments {
		out.TotalCapitalBP += inv.CapitalBP
		out.TotalOutputQuarters += inv.OutputQuarters
		out.TotalGrainRentQtrs += inv.SurplusProfitBP
	}
	if exclusion.NewPriceOfProductionBP > 0 {
		out.TotalMoneyRentalBP = roundHalfUp(out.TotalGrainRentQtrs*exclusion.NewPriceOfProductionBP, 100)
	}
	return out
}
