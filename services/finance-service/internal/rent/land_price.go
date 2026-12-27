// Package rent — Ch. 46 types: Building Site Rent, Rent in Mining, Price of Land.
// Differential rent applies wherever a monopolisable natural force exists.
// Building-site rent is location-driven; mining rent follows agricultural DR;
// monopoly-price rent is the excess of sale price over value. The price of land
// is capitalised rent: annual rent ÷ interest rate.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Ch. 46 sentinel errors for mining rent.
var (
	// ErrMarginalMineRent is returned for a positive differential rent on the
	// poorest mine (ore grade 1).
	ErrMarginalMineRent = errors.New("rent: the poorest mine (ore_grade 1) yields no differential rent; an absolute rent is recorded under absolute-rents")

	// ErrMiningRentWithoutSurplusProfit is returned for a positive differential
	// rent on a mine that yields no surplus-profit.
	ErrMiningRentWithoutSurplusProfit = errors.New("rent: mining rent is surplus-profit turned into rent, and this mine has none; an absolute rent is recorded under absolute-rents")
)

// ErrImprovedRentBelowRent is returned when the rent a site is made to yield is
// below the rent agreed for it.
var ErrImprovedRentBelowRent = errors.New("rent: improved_annual_rent_labour_minutes must not be below annual_rent_labour_minutes")

// ErrLandPriceScenario is returned when what moves is not what the kind names, or
// the price of land does not rise.
var ErrLandPriceScenario = errors.New("rent: the figures do not fit the land-price case")

// LandPriceScenarioKind enumerates the conditions under which the price of land rises.
type LandPriceScenarioKind int

const (
	LandPriceFallingInterestRate  LandPriceScenarioKind = 1 // price rises, rent unchanged
	LandPriceCapitalImprovements  LandPriceScenarioKind = 2 // interest on capital incorporated in the land rises, rent unchanged
	LandPriceRentRisesWithProduct LandPriceScenarioKind = 3 // product price rises → rent rises
	LandPriceRentRisesMoreCapital LandPriceScenarioKind = 4 // more capital → more rent mass
	LandPriceRentRisesPriceFalls  LandPriceScenarioKind = 5 // product price falls but DR rises
)

// IsValid reports whether k is a defined LandPriceScenarioKind.
func (k LandPriceScenarioKind) IsValid() bool {
	return k >= LandPriceFallingInterestRate && k <= LandPriceRentRisesPriceFalls
}

// BuildingSiteRentID identifies a building-site-rent record.
type BuildingSiteRentID string

// NewBuildingSiteRentID returns a fresh 96-bit hex ID.
func NewBuildingSiteRentID() BuildingSiteRentID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return BuildingSiteRentID(hex.EncodeToString(b[:]))
}

// BuildingSiteRent is location-driven differential rent (no fertility component).
type BuildingSiteRent struct {
	ID                      BuildingSiteRentID `json:"id"`
	ParcelID                string             `json:"parcel_id"`
	LocationGrade           int                `json:"location_grade"`
	AnnualRentLabourMinutes int64              `json:"annual_rent_labour_minutes"`
	LeaseTermYears          int                `json:"lease_term_years"`
	// ImprovedAnnualRentLabourMinutes is what the site yields a year once the
	// builder has laid it out; 0 when not recorded.
	ImprovedAnnualRentLabourMinutes int64     `json:"improved_annual_rent_labour_minutes,omitempty"`
	CreatedAt                       time.Time `json:"created_at"`
}

// ImprovedGroundRent is the increase in ground-rent the builder pockets while
// the lease runs ("the increased ground-rent of £100 or £150 a year").
func (r BuildingSiteRent) ImprovedGroundRent() int64 {
	if r.ImprovedAnnualRentLabourMinutes == 0 {
		return 0
	}
	return r.ImprovedAnnualRentLabourMinutes - r.AnnualRentLabourMinutes
}

// Validate rejects an improved rent below the rent agreed.
func (r BuildingSiteRent) Validate() error {
	if r.ImprovedAnnualRentLabourMinutes != 0 && r.ImprovedAnnualRentLabourMinutes < r.AnnualRentLabourMinutes {
		return ErrImprovedRentBelowRent
	}
	return nil
}

// MiningRentID identifies a mining-rent record.
type MiningRentID string

// NewMiningRentID returns a fresh 96-bit hex ID.
func NewMiningRentID() MiningRentID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return MiningRentID(hex.EncodeToString(b[:]))
}

// MiningRent is differential rent from a mine's quality/richness gradient.
// The worst (marginal) mine yields zero rent — the same law as worst soil. An
// absolute rent (Ch. 45), which a poorest mine may also pay, is an AbsoluteRent.
type MiningRent struct {
	ID                      MiningRentID `json:"id"`
	ParcelID                string       `json:"parcel_id"`
	OreGrade                int          `json:"ore_grade"`
	AnnualRentLabourMinutes int64        `json:"annual_rent_labour_minutes"`
	SurplusProfitBP         int64        `json:"surplus_profit_bp"`
	CreatedAt               time.Time    `json:"created_at"`
}

// Validate checks that the rent is surplus-profit turned into rent: none on ore
// grade 1, and none without a surplus-profit. The two magnitudes are not
// compared, since the rent is in labour-minutes and the surplus-profit in bp.
func (r MiningRent) Validate() error {
	if r.AnnualRentLabourMinutes <= 0 {
		return nil
	}
	if r.OreGrade <= 1 {
		return ErrMarginalMineRent
	}
	if r.SurplusProfitBP <= 0 {
		return ErrMiningRentWithoutSurplusProfit
	}
	return nil
}

// MonopolyPriceRentID identifies a monopoly-price-rent record.
type MonopolyPriceRentID string

// NewMonopolyPriceRentID returns a fresh 96-bit hex ID.
func NewMonopolyPriceRentID() MonopolyPriceRentID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return MonopolyPriceRentID(hex.EncodeToString(b[:]))
}

// MonopolyPriceRent is the excess of monopoly sale price over value
// (buyer willingness to pay determines price). MonopolyRent = sale − value (>=0).
type MonopolyPriceRent struct {
	ID                             MonopolyPriceRentID `json:"id"`
	ParcelID                       string              `json:"parcel_id"`
	ProductKind                    string              `json:"product_kind"`
	ValueLabourMinutes             int64               `json:"value_labour_minutes"`
	MonopolySalePriceLabourMinutes int64               `json:"monopoly_sale_price_labour_minutes"`
	MonopolyRentLabourMinutes      int64               `json:"monopoly_rent_labour_minutes"`
	CreatedAt                      time.Time           `json:"created_at"`
}

// LandPriceScenarioID identifies a land-price-scenario record.
type LandPriceScenarioID string

// NewLandPriceScenarioID returns a fresh 96-bit hex ID.
func NewLandPriceScenarioID() LandPriceScenarioID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return LandPriceScenarioID(hex.EncodeToString(b[:]))
}

// LandPriceScenario records conditions under which the price of land rises. The
// price is the ground-rent, together with any interest on capital incorporated in
// the land, capitalised at the rate of interest. Money is in hundredths of a pound.
type LandPriceScenario struct {
	ID                        LandPriceScenarioID   `json:"id"`
	Kind                      LandPriceScenarioKind `json:"kind"`
	ParcelID                  string                `json:"parcel_id"`
	OldAnnualRentBP           int64                 `json:"old_annual_rent_bp"`
	NewAnnualRentBP           int64                 `json:"new_annual_rent_bp"`
	OldInterestRateBP         int64                 `json:"old_interest_rate_bp"`
	NewInterestRateBP         int64                 `json:"new_interest_rate_bp"`
	OldIncorporatedInterestBP int64                 `json:"old_incorporated_interest_bp"`
	NewIncorporatedInterestBP int64                 `json:"new_incorporated_interest_bp"`
	OldProductPriceBP         int64                 `json:"old_product_price_bp"`
	NewProductPriceBP         int64                 `json:"new_product_price_bp"`
	OldCapitalBP              int64                 `json:"old_capital_bp"`
	NewCapitalBP              int64                 `json:"new_capital_bp"`
	OldLandPriceBP            int64                 `json:"old_land_price_bp"`
	NewLandPriceBP            int64                 `json:"new_land_price_bp"`
	CreatedAt                 time.Time             `json:"created_at"`
}

// movement reports whether what the kind names is what moves.
func (s LandPriceScenario) movement() bool {
	sameRate := s.NewInterestRateBP == s.OldInterestRateBP
	sameRent := s.NewAnnualRentBP == s.OldAnnualRentBP
	sameIncorporated := s.NewIncorporatedInterestBP == s.OldIncorporatedInterestBP
	rentRises := sameRate && sameIncorporated && s.NewAnnualRentBP > s.OldAnnualRentBP
	switch s.Kind {
	case LandPriceFallingInterestRate:
		return s.NewInterestRateBP < s.OldInterestRateBP && sameRent && sameIncorporated
	case LandPriceCapitalImprovements:
		return sameRate && sameRent && s.NewIncorporatedInterestBP > s.OldIncorporatedInterestBP
	case LandPriceRentRisesWithProduct:
		return rentRises && s.OldProductPriceBP > 0 && s.NewProductPriceBP > s.OldProductPriceBP
	case LandPriceRentRisesMoreCapital:
		return rentRises && s.OldCapitalBP > 0 && s.NewCapitalBP > s.OldCapitalBP
	case LandPriceRentRisesPriceFalls:
		return rentRises && s.NewProductPriceBP > 0 && s.NewProductPriceBP < s.OldProductPriceBP
	default:
		return false
	}
}

// NewLandPriceScenario checks that the figures fit the kind and fills in both
// land prices. Returns ErrLandPriceScenario when they do not or the price does not
// rise, and package capitalise's errors when a price cannot be reckoned.
func NewLandPriceScenario(s LandPriceScenario) (LandPriceScenario, error) {
	if !s.movement() {
		return LandPriceScenario{}, ErrLandPriceScenario
	}
	oldPrice, err := CapitalisedLandPrice(s.OldAnnualRentBP+s.OldIncorporatedInterestBP, s.OldInterestRateBP)
	if err != nil {
		return LandPriceScenario{}, err
	}
	newPrice, err := CapitalisedLandPrice(s.NewAnnualRentBP+s.NewIncorporatedInterestBP, s.NewInterestRateBP)
	if err != nil {
		return LandPriceScenario{}, err
	}
	if newPrice <= oldPrice {
		return LandPriceScenario{}, ErrLandPriceScenario
	}
	s.OldLandPriceBP, s.NewLandPriceBP = oldPrice, newPrice
	return s, nil
}

// ComputeMonopolyRent returns max(0, salePriceLM − valueLM).
func ComputeMonopolyRent(salePriceLM, valueLM int64) int64 {
	if salePriceLM > valueLM {
		return salePriceLM - valueLM
	}
	return 0
}

// CapitalisedLandPrice returns annualRent × 10000 ÷ interestRateBP (round-half-up),
// e.g. rent 10, 250 bp (2.5%) → 400. It is ComputeCapitalisedPrice, so one
// capitalisation (law L-M3, package capitalise) serves both seams and its guards
// are shared: a non-positive rate is capitalise.ErrNonPositiveRate (formerly a
// silent 0), a negative rent capitalise.ErrNegativeIncome, and overflow of
// rent × 10,000 capitalise.ErrOverflow. The units are the caller's.
func CapitalisedLandPrice(annualRent, interestRateBP int64) (int64, error) {
	return ComputeCapitalisedPrice(annualRent, interestRateBP)
}
