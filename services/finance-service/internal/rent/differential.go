// Package rent — Ch. 38 types: Differential Rent, General Remarks.
// Extends the rent package opened in Ch. 37.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/capitalise"
)

// The Ch. 38 surplus-profit ≙ differential-rent identity bridges money and
// LabourMinutes through pkg/money's canonical MELT (£1 = 2,400 LM), so rent stays
// commensurable with avgprofit (#411, #449). The surplus-profit fields are named
// *_bp but are hundredths of a pound (the legacy decimal scale), not canonical
// 1/240-£ pence; hundredthsPerPound is that scale and the identity converts at
// this boundary.
const hundredthsPerPound = 100

// ErrSurplusProfitRentMismatch is returned when a DifferentialRent's recorded
// surplus-profit and its annual rent do not denote the same money-magnitude.
var ErrSurplusProfitRentMismatch = errors.New("rent: surplus-profit does not equal differential rent (the surplus-profit IS the rent)")

// roundHalfUp computes (numer + denom/2) / denom — canonical round-half-up
// division for basis-point arithmetic. Private to this package; the body is
// capitalise.RoundHalfUp, the single definition (R-c27726).
func roundHalfUp(numer, denom int64) int64 {
	return capitalise.RoundHalfUp(numer, denom)
}

// PriceOfProductionSurplusProfitID identifies a persisted PoP surplus-profit record.
type PriceOfProductionSurplusProfitID string

// NewPoPSurplusProfitID returns a fresh random PriceOfProductionSurplusProfitID.
func NewPoPSurplusProfitID() PriceOfProductionSurplusProfitID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return PriceOfProductionSurplusProfitID(hex.EncodeToString(b[:]))
}

// PriceOfProductionSurplusProfit records the gap between the market-regulating
// (general) price of production and the individual (waterfall-aided) price of
// production for one capital; the positive gap is the surplus-profit landed
// property converts into differential rent. Prices are in pence (1/100 £).
// SurplusProfitBP is derived server-side via ComputeSurplusProfit.
type PriceOfProductionSurplusProfit struct {
	ID                            PriceOfProductionSurplusProfitID `json:"id"`
	CapitalID                     string                           `json:"capital_id"`
	GeneralPriceOfProductionBP    int64                            `json:"general_price_of_production_bp"`
	IndividualPriceOfProductionBP int64                            `json:"individual_price_of_production_bp"`
	SurplusProfitBP               int64                            `json:"surplus_profit_bp"`
	CreatedAt                     time.Time                        `json:"created_at"`
}

// ComputeSurplusProfit returns the surplus-profit: the gap between the
// market-regulating (general) price of production and the capital's *individual
// price of production*. Callers must pass the individual PRICE OF PRODUCTION
// (cost-price + average profit — see IndividualPriceOfProduction), not the bare
// individual cost-price, which would overstate the surplus-profit by the average
// profit. May be zero or negative; not clamped. Same unit as its inputs.
func ComputeSurplusProfit(generalBP, individualPriceOfProductionBP int64) int64 {
	return generalBP - individualPriceOfProductionBP
}

// IndividualPriceOfProduction returns a capital's individual price of production:
// its individual cost-price plus the average profit, both given by the caller.
//
// Ch. 38's waterfall gives two figures. With cost-price £90 and the 15% taken on
// that cost-price, "His individual price of production would therefore be only
// 103½ instead of 115 (100:115 = 90:103½)". The chapter's surplus-profit and
// rent are £10, with the manufacturer left "£15, that is, 15% on the £100". That
// £10 is 115 − (90 + 15) = 115 − 105, a sum the text does not itself write. The
// seeded record follows the £10, since that is the surplus-profit that is the
// rent.
func IndividualPriceOfProduction(individualCostPriceBP, averageProfitBP int64) int64 {
	return individualCostPriceBP + averageProfitBP
}

// SurplusProfitMatchesRent reports whether a surplus-profit (in hundredths of a
// pound) and an annual differential rent (in LabourMinutes) denote the same
// money-magnitude.
// Marx's Ch. 38 identity: the surplus-profit the waterfall capital earns above
// the general price of production IS the differential rent landed property
// captures — the same £, only the unit differs. The comparison cross-multiplies
// to the common £-scale to avoid integer-division rounding.
func SurplusProfitMatchesRent(surplusProfitBP, annualRentLabourMinutes int64) bool {
	return surplusProfitBP*money.LabourMinutesPerPound == annualRentLabourMinutes*hundredthsPerPound
}

// MonopolisedNaturalForceID identifies a persisted monopolised-natural-force record.
type MonopolisedNaturalForceID string

// NewMonopolisedNaturalForceID returns a fresh random MonopolisedNaturalForceID.
func NewMonopolisedNaturalForceID() MonopolisedNaturalForceID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return MonopolisedNaturalForceID(hex.EncodeToString(b[:]))
}

// MonopolisedNaturalForce is a natural productive force (waterfall, mine,
// fertile soil) whose monopolisation by landed property enables differential
// rent. IsMonopolisable is true when private ownership is legally possible.
type MonopolisedNaturalForce struct {
	ID              MonopolisedNaturalForceID `json:"id"`
	Kind            string                    `json:"kind"`
	IsMonopolisable bool                      `json:"is_monopolisable"`
	ParcelID        string                    `json:"parcel_id"`
	CreatedAt       time.Time                 `json:"created_at"`
}

// DifferentialRentID identifies a persisted differential-rent record.
type DifferentialRentID string

// NewDifferentialRentID returns a fresh random DifferentialRentID.
func NewDifferentialRentID() DifferentialRentID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return DifferentialRentID(hex.EncodeToString(b[:]))
}

// DifferentialRent is ground-rent arising from converting surplus-profit into
// rent. AnnualRentLabourMinutes is the captured magnitude in LabourMinutes
// (£1 = 2,400 LM, pkg/money).
type DifferentialRent struct {
	ID                      DifferentialRentID `json:"id"`
	ParcelID                string             `json:"parcel_id"`
	SurplusProfitBP         int64              `json:"surplus_profit_bp"`
	AnnualRentLabourMinutes int64              `json:"annual_rent_labour_minutes"`
	CreatedAt               time.Time          `json:"created_at"`
}

// Validate checks the Ch. 38 identity surplus_profit ≙ differential_rent: the
// recorded surplus-profit (hundredths of £) and annual rent (LabourMinutes) must denote
// the same money-magnitude. Marx: the surplus-profit converted into rent IS the
// rent — a DifferentialRent whose two fields disagree is internally
// contradictory. Returns ErrSurplusProfitRentMismatch when they diverge.
func (d DifferentialRent) Validate() error {
	if !SurplusProfitMatchesRent(d.SurplusProfitBP, d.AnnualRentLabourMinutes) {
		return ErrSurplusProfitRentMismatch
	}
	return nil
}

// CapitalisedRentPriceID identifies a persisted capitalised-rent-price record.
type CapitalisedRentPriceID string

// NewCapitalisedRentPriceID returns a fresh random CapitalisedRentPriceID.
func NewCapitalisedRentPriceID() CapitalisedRentPriceID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return CapitalisedRentPriceID(hex.EncodeToString(b[:]))
}

// CapitalisedRentPrice is the purchase price of land: annual rent capitalised at
// the interest rate. CapitalisedPriceLabourMinutes is derived via
// ComputeCapitalisedPrice.
type CapitalisedRentPrice struct {
	ID                            CapitalisedRentPriceID `json:"id"`
	ParcelID                      string                 `json:"parcel_id"`
	AnnualRentLabourMinutes       int64                  `json:"annual_rent_labour_minutes"`
	InterestRateBP                int64                  `json:"interest_rate_bp"`
	CapitalisedPriceLabourMinutes int64                  `json:"capitalised_price_labour_minutes"`
	CreatedAt                     time.Time              `json:"created_at"`
}

// ComputeCapitalisedPrice returns the capitalised land price in LabourMinutes:
// annualRent × 10000 ÷ interestRateBP, rounded half up. It is law L-M3 as
// defined once in package capitalise (R-c27726), with the guards that package
// states: a non-positive rate is capitalise.ErrNonPositiveRate (it was
// silently 0), a negative rent capitalise.ErrNegativeIncome, and an income
// whose product with 10,000 overflows int64 capitalise.ErrOverflow. The units
// are the caller's: LabourMinutes here, where rent is carried in value form.
func ComputeCapitalisedPrice(annualRentLabourMinutes, interestRateBP int64) (int64, error) {
	return capitalise.Capitalise(annualRentLabourMinutes, interestRateBP)
}
