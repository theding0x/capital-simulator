// Package rent — Ch. 44 types: Differential Rent on the Worst Cultivated Soil
// (hitherto rentless soil A acquires rent by three mechanisms). Also models
// soil-improvement capital and regulating-price shifts.
//
// Price fields use basis-point pence (£1 = 10000 bp): £3.00=30000, £3.50=35000.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// RentEmergenceMechanism enumerates the three routes by which differential rent
// first appears on the hitherto rentless worst soil.
type RentEmergenceMechanism int

const (
	MechanismBetterSoilRegulates    RentEmergenceMechanism = 1 // better soil's under-productive investment sets new higher price
	MechanismIncreasingProductivity RentEmergenceMechanism = 2 // A's average price falls → new lower regulating price
	MechanismDecreasingProductivity RentEmergenceMechanism = 3 // A's average price rises → rent emerges on A
)

// IsValid reports whether m is a defined RentEmergenceMechanism.
func (m RentEmergenceMechanism) IsValid() bool {
	return m >= MechanismBetterSoilRegulates && m <= MechanismDecreasingProductivity
}

// RentOnWorstSoilID identifies a rent-on-worst-soil record.
type RentOnWorstSoilID string

// NewRentOnWorstSoilID returns a fresh 96-bit hex ID.
func NewRentOnWorstSoilID() RentOnWorstSoilID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return RentOnWorstSoilID(hex.EncodeToString(b[:]))
}

// RentOnWorstSoil records differential rent emerging on the rentless worst soil A.
// RentPerAcreBP is computed server-side via ComputeWorstSoilRent (never negative).
// Mechanism 2 also records A's whole output (1/100 qr) and price of production,
// since there the rent arises without any rise in the regulating price.
type RentOnWorstSoil struct {
	ID                     RentOnWorstSoilID      `json:"id"`
	ParcelID               string                 `json:"parcel_id"`
	Mechanism              RentEmergenceMechanism `json:"mechanism"`
	OldPriceOfProductionBP int64                  `json:"old_price_of_production_bp"`
	NewPriceOfProductionBP int64                  `json:"new_price_of_production_bp"`
	RentPerAcreBP          int64                  `json:"rent_per_acre_bp"`
	TotalOutputQuarters    int64                  `json:"total_output_quarters,omitempty"`
	TotalPriceOfProduction int64                  `json:"total_price_of_production_bp,omitempty"`
	CreatedAt              time.Time              `json:"created_at"`
}

// SoilImprovementCapitalID identifies a soil-improvement-capital record.
type SoilImprovementCapitalID string

// NewSoilImprovementCapitalID returns a fresh 96-bit hex ID.
func NewSoilImprovementCapitalID() SoilImprovementCapitalID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return SoilImprovementCapitalID(hex.EncodeToString(b[:]))
}

// SoilImprovementCapital records a permanent soil improvement (drainage, levelling)
// that yields a rent component until amortised, then dissolves into pure DR.
type SoilImprovementCapital struct {
	ID                 SoilImprovementCapitalID `json:"id"`
	ParcelID           string                   `json:"parcel_id"`
	CapitalInvestedBP  int64                    `json:"capital_invested_bp"`
	ProductivityGainBP int64                    `json:"productivity_gain_bp"`
	AmortisationYears  int                      `json:"amortisation_years"`
	AmortisedYears     int                      `json:"amortised_years"`
	CreatedAt          time.Time                `json:"created_at"`
}

// IsAmortised reports whether the improvement has been fully amortised.
func (s SoilImprovementCapital) IsAmortised() bool {
	return s.AmortisedYears >= s.AmortisationYears
}

// RegulatingPriceShiftID identifies a regulating-price-shift record.
type RegulatingPriceShiftID string

// NewRegulatingPriceShiftID returns a fresh 96-bit hex ID.
func NewRegulatingPriceShiftID() RegulatingPriceShiftID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return RegulatingPriceShiftID(hex.EncodeToString(b[:]))
}

// RegulatingPriceShift records a movement in which soil grade regulates the
// market price of production (old/new prices in bp).
type RegulatingPriceShift struct {
	ID         RegulatingPriceShiftID `json:"id"`
	FromGrade  SoilGrade              `json:"from_grade"`
	ToGrade    SoilGrade              `json:"to_grade"`
	OldPriceBP int64                  `json:"old_price_bp"`
	NewPriceBP int64                  `json:"new_price_bp"`
	CreatedAt  time.Time              `json:"created_at"`
}

// Ch. 44 errors.
var (
	ErrPriceRoseInMechanism2 = errors.New("rent: mechanism 2 (rising productivity on A) works with the price unchanged or lower, so new_price_of_production_bp must not exceed old_price_of_production_bp")
	ErrMechanism2NeedsYield  = errors.New("rent: mechanism 2 needs A's total_output_quarters and total_price_of_production_bp")
)

// ComputeWorstSoilRentPerAcre returns the rent per acre opened by a rise from
// oldPriceBP to newPriceBP (mechanisms 1 and 3, on an acre yielding one quarter):
// the positive gap, or 0.
//
//	ComputeWorstSoilRentPerAcre(30000, 35000) == 5000 ; (35000, 30000) == 0.
func ComputeWorstSoilRentPerAcre(oldPriceBP, newPriceBP int64) int64 {
	if newPriceBP > oldPriceBP {
		return newPriceBP - oldPriceBP
	}
	return 0
}

// ComputeWorstSoilRent returns the rent per acre on soil A by the mechanism
// named. Under mechanism 2 the price does not rise: "when the additional
// investment of capital results in surplus-productiveness", A's whole output sold
// at the regulating price yields a surplus over its whole price of production.
// Two quarters at £1½ beside one at £3 sell for £9 against £6, a rent of £3.
// When the price falls to A's average, the surplus and the rent are nil.
func ComputeWorstSoilRent(m RentEmergenceMechanism, oldPriceBP, newPriceBP, totalOutputQtrs, totalPriceOfProductionBP int64) (int64, error) {
	if m != MechanismIncreasingProductivity {
		return ComputeWorstSoilRentPerAcre(oldPriceBP, newPriceBP), nil
	}
	if newPriceBP > oldPriceBP {
		return 0, ErrPriceRoseInMechanism2
	}
	if totalOutputQtrs <= 0 || totalPriceOfProductionBP <= 0 {
		return 0, ErrMechanism2NeedsYield
	}
	return max(0, totalOutputQtrs*newPriceBP/100-totalPriceOfProductionBP), nil
}
