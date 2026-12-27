// Package rent — Ch. 45 types: Absolute Ground-Rent. Even the worst soil yields
// rent because agriculture has a LOWER organic composition of capital than the
// social average, so its products sell above the price of production (near value),
// generating surplus-value above average profit; landed property captures it.
// Units: composition shares and rates in bp (10000=100%); value, price and rent,
// including the limit on rent, in LabourMinutes.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Ch. 45 sentinel errors.
var (
	// ErrAbsoluteRentAboveGap is returned when an absolute rent exceeds the
	// excess of value over price of production that it is taken from.
	ErrAbsoluteRentAboveGap = errors.New("rent: absolute rent exceeds the excess of value over price of production (beyond it only a monopoly price could pay it)")

	// ErrAbsoluteRentAboveExcess is returned when an absolute rent exceeds the
	// surplus-value above the average profit, which is zero for a capital at or
	// above the social-average composition.
	ErrAbsoluteRentAboveExcess = errors.New("rent: absolute rent exceeds the surplus-value above the average profit (none at or above the social-average composition)")

	// ErrAbsoluteRentAboveLimit is returned when a limit record's actual rent is
	// above its maximum.
	ErrAbsoluteRentAboveLimit = errors.New("rent: actual_rent_labour_minutes must not exceed max_rent_labour_minutes")
)

type AgriculturalCompositionID string

func NewAgriculturalCompositionID() AgriculturalCompositionID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return AgriculturalCompositionID(hex.EncodeToString(b[:]))
}

// AgriculturalComposition records agricultural vs social-average organic composition.
type AgriculturalComposition struct {
	ID                   AgriculturalCompositionID `json:"id"`
	ConstantCapitalBP    int64                     `json:"constant_capital_bp"`
	VariableCapitalBP    int64                     `json:"variable_capital_bp"`
	CompositionRatioBP   int64                     `json:"composition_ratio_bp"`
	SocialAverageRatioBP int64                     `json:"social_average_ratio_bp"`
	IsBelowAverage       bool                      `json:"is_below_average"`
	CreatedAt            time.Time                 `json:"created_at"`
}

type ValuePriceGapID string

func NewValuePriceGapID() ValuePriceGapID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return ValuePriceGapID(hex.EncodeToString(b[:]))
}

// ValuePriceGap records value minus price of production. Gap not clamped.
type ValuePriceGap struct {
	ID                             ValuePriceGapID `json:"id"`
	ProductID                      string          `json:"product_id"`
	ValueLabourMinutes             int64           `json:"value_labour_minutes"`
	PriceOfProductionLabourMinutes int64           `json:"price_of_production_labour_minutes"`
	GapLabourMinutes               int64           `json:"gap_labour_minutes"`
	CreatedAt                      time.Time       `json:"created_at"`
}

type AbsoluteRentID string

func NewAbsoluteRentID() AbsoluteRentID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return AbsoluteRentID(hex.EncodeToString(b[:]))
}

// AbsoluteRent records the absolute rent on a parcel, in LabourMinutes.
// AbsoluteRentLabourMinutes is the excess of surplus-value over the average
// profit, "or a part of it", and never more than the referenced value–price gap.
// AgriculturalCompositionID is empty on records from before it was kept.
type AbsoluteRent struct {
	ID                         AbsoluteRentID `json:"id"`
	ParcelID                   string         `json:"parcel_id"`
	ValuePriceGapID            string         `json:"value_price_gap_id"`
	AgriculturalCompositionID  string         `json:"agricultural_composition_id"`
	SurplusValueLabourMinutes  int64          `json:"surplus_value_labour_minutes"`
	AverageProfitLabourMinutes int64          `json:"average_profit_labour_minutes"`
	AbsoluteRentLabourMinutes  int64          `json:"absolute_rent_labour_minutes"`
	CreatedAt                  time.Time      `json:"created_at"`
}

type AbsoluteRentLimitID string

func NewAbsoluteRentLimitID() AbsoluteRentLimitID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return AbsoluteRentLimitID(hex.EncodeToString(b[:]))
}

// AbsoluteRentLimit bounds absolute rent by the value–price gap: actual <= max,
// and IsAtLimit = (actual == max). Both are in LabourMinutes, the unit of the gap.
type AbsoluteRentLimit struct {
	ID                      AbsoluteRentLimitID `json:"id"`
	MaxRentLabourMinutes    int64               `json:"max_rent_labour_minutes"`
	ActualRentLabourMinutes int64               `json:"actual_rent_labour_minutes"`
	IsAtLimit               bool                `json:"is_at_limit"`
	CreatedAt               time.Time           `json:"created_at"`
}

// NewAbsoluteRentLimit builds a limit record, or returns
// ErrAbsoluteRentAboveLimit when the actual rent is above the maximum.
func NewAbsoluteRentLimit(maxRent, actualRent int64) (AbsoluteRentLimit, error) {
	if actualRent > maxRent {
		return AbsoluteRentLimit{}, ErrAbsoluteRentAboveLimit
	}
	return AbsoluteRentLimit{MaxRentLabourMinutes: maxRent, ActualRentLabourMinutes: actualRent, IsAtLimit: actualRent == maxRent}, nil
}

// ToEqualisation is the part of the excess surplus-value landed property does not
// take, which "will always enter into the general equalisation".
func (a AbsoluteRent) ToEqualisation() int64 {
	return max(0, a.SurplusValueLabourMinutes-a.AverageProfitLabourMinutes-a.AbsoluteRentLabourMinutes)
}

// ComputeAbsoluteRent returns the largest absolute rent a capital of the given
// composition can yield, in LabourMinutes: max(0, surplusValue − averageProfit)
// below the social-average composition, and zero at or above it, where "absolute
// rent ... would disappear".
func ComputeAbsoluteRent(composition AgriculturalComposition, surplusValueLabourMinutes, averageProfitLabourMinutes int64) int64 {
	if !ComputeIsBelowAverage(composition.CompositionRatioBP, composition.SocialAverageRatioBP) {
		return 0
	}
	return max(0, surplusValueLabourMinutes-averageProfitLabourMinutes)
}

// NewAbsoluteRent builds the absolute rent on a parcel. taken is the part of the
// excess that landed property takes; nil means the whole of it. Returns
// ErrAbsoluteRentAboveGap or ErrAbsoluteRentAboveExcess when the rent is above
// either bound. The two bounds are equal for one and the same product; the caller's
// figures are not checked against each other, and the lower one holds.
func NewAbsoluteRent(parcelID string, composition AgriculturalComposition, gap ValuePriceGap, surplusValueLabourMinutes, averageProfitLabourMinutes int64, taken *int64) (AbsoluteRent, error) {
	excess := ComputeAbsoluteRent(composition, surplusValueLabourMinutes, averageProfitLabourMinutes)
	absoluteRent := excess
	if taken != nil {
		absoluteRent = *taken
	}
	if absoluteRent > max(0, gap.GapLabourMinutes) {
		return AbsoluteRent{}, ErrAbsoluteRentAboveGap
	}
	if absoluteRent > excess {
		return AbsoluteRent{}, ErrAbsoluteRentAboveExcess
	}
	return AbsoluteRent{
		ParcelID:                   parcelID,
		ValuePriceGapID:            string(gap.ID),
		AgriculturalCompositionID:  string(composition.ID),
		SurplusValueLabourMinutes:  surplusValueLabourMinutes,
		AverageProfitLabourMinutes: averageProfitLabourMinutes,
		AbsoluteRentLabourMinutes:  absoluteRent,
	}, nil
}

// ComputeCompositionRatioBP returns C/V × 10000 (round-half-up); 0 when V==0.
func ComputeCompositionRatioBP(constantCapitalBP, variableCapitalBP int64) int64 {
	if variableCapitalBP == 0 {
		return 0
	}
	return roundHalfUp(constantCapitalBP*10000, variableCapitalBP)
}

// ComputeValuePriceGap returns valueLabourMinutes − priceOfProductionLabourMinutes.
func ComputeValuePriceGap(valueLabourMinutes, priceOfProductionLabourMinutes int64) int64 {
	return valueLabourMinutes - priceOfProductionLabourMinutes
}

// ComputeIsBelowAverage reports whether agriculture's organic composition is below
// the social average — the precondition for absolute rent. Agriculture's lower
// composition (more living labour per unit of capital) makes its products embody
// more surplus-value than the average, so they sell above the price of production
// and landed property can levy a rent above average profit. When the composition
// equals or exceeds the social average there is no such excess, and absolute rent
// is zero.
func ComputeIsBelowAverage(compositionRatioBP, socialAverageRatioBP int64) bool {
	return compositionRatioBP < socialAverageRatioBP
}
