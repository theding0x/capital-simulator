// Package rent — Ch. 40 types: Differential Rent II (Second Form).
// Successive capital investments on the SAME plot (intensive cultivation).
// DR II presupposes DR I: the worst soil still regulates the market price.
// With more capital concentrated on better soil, rent per acre RISES even
// when the rate of surplus-profit per tranche is unchanged.
//
// Marx doubled-investment arithmetic (Soil D, Ch. 40):
//
//	Tranche 1: capital £2.50 (250), output 4 qtr (400), surplus-profit £9 (900)
//	Tranche 2: capital £2.50 (250), output 4 qtr (400), surplus-profit £9 (900)
//	TotalCapital=500, TotalOutput=800, TotalRent=1800 (£18), RentPerAcre=1800 (1 acre)
//
// Units mirror differential_rent_i.go: *BP in pence; OutputQuarters in 1/100 qtr.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// DR II "presupposes DR I": a tranche's surplus-profit is reckoned against the
// regulating soil of a DR I table.
var (
	ErrBelowRegulatingProductivity = errors.New("rent: the tranche yields less per unit of capital than the regulating soil; at an unchanged price it would not repay average profit (a rising price is Ch. 43)")
	ErrNoRegulatingEntry           = errors.New("rent: the DR I table has no usable regulating soil")
)

// SuccessiveInvestmentID identifies one capital tranche on a parcel.
type SuccessiveInvestmentID string

// NewSuccessiveInvestmentID returns a fresh 96-bit hex ID.
func NewSuccessiveInvestmentID() SuccessiveInvestmentID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return SuccessiveInvestmentID(hex.EncodeToString(b[:]))
}

// SuccessiveInvestment is one capital tranche applied to a parcel for intensive
// cultivation. SurplusProfitBP is the surplus-profit this tranche generates
// above the regulating (worst-soil) price of production.
type SuccessiveInvestment struct {
	ID              SuccessiveInvestmentID `json:"id"`
	ParcelID        string                 `json:"parcel_id"`
	TrancheNumber   int                    `json:"tranche_number"`
	CapitalBP       int64                  `json:"capital_bp"`
	OutputQuarters  int64                  `json:"output_quarters"`
	SurplusProfitBP int64                  `json:"surplus_profit_bp"`
	CreatedAt       time.Time              `json:"created_at"`
}

// DifferentialRentIITableID identifies a computed DR II aggregate result.
type DifferentialRentIITableID string

// NewDifferentialRentIITableID returns a fresh 96-bit hex ID. The DR II table
// is NOT persisted; this stamps the computed result for response identity.
func NewDifferentialRentIITableID() DifferentialRentIITableID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return DifferentialRentIITableID(hex.EncodeToString(b[:]))
}

// DifferentialRentIITable is the computed aggregate for all successive
// investments on one parcel. NOT persisted; built on demand by
// ComputeDifferentialRentII and returned in the GET dr2-tables response.
//
// Surplus-profit and rent are one magnitude only when no lease intervenes. While
// a lease runs, the landlord's TotalRentBP is the rent fixed in it and the tenant
// keeps the rest, TenantSurplusProfitBP (negative when the surplus-profit falls
// short of the fixed rent, which then comes out of the tenant's profit).
type DifferentialRentIITable struct {
	ID                    DifferentialRentIITableID `json:"id"`
	ParcelID              string                    `json:"parcel_id"`
	TotalCapitalBP        int64                     `json:"total_capital_bp"`
	TotalOutputQuarters   int64                     `json:"total_output_quarters"`
	TotalSurplusProfitBP  int64                     `json:"total_surplus_profit_bp"`
	TotalRentBP           int64                     `json:"total_rent_bp"`
	TenantSurplusProfitBP int64                     `json:"tenant_surplus_profit_bp"`
	RentPerAcreBP         int64                     `json:"rent_per_acre_bp"`
	// LeaseTermID names the lease fixing the rent; empty when none is running.
	LeaseTermID string `json:"lease_term_id,omitempty"`
}

// LeaseTermID identifies a lease-term record.
type LeaseTermID string

// NewLeaseTermID returns a fresh 96-bit hex ID.
func NewLeaseTermID() LeaseTermID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return LeaseTermID(hex.EncodeToString(b[:]))
}

// LeaseTerm records the lease under which a capitalist farms a parcel.
// FixedRentBP is locked for the duration; improvements made during the term
// accrue to the capitalist, not the landowner — the central DR II observation.
type LeaseTerm struct {
	ID            LeaseTermID `json:"id"`
	ParcelID      string      `json:"parcel_id"`
	StartYear     int         `json:"start_year"`
	DurationYears int         `json:"duration_years"`
	FixedRentBP   int64       `json:"fixed_rent_bp"`
	CreatedAt     time.Time   `json:"created_at"`
}

// InForce reports whether the lease runs in the given year.
func (l LeaseTerm) InForce(year int) bool {
	return year >= l.StartYear && year < l.StartYear+l.DurationYears
}

// LeaseInForce returns the parcel's lease running in year, the latest-begun
// if several cover it, or nil. Year 0 means no year was asked for, and the
// parcel's latest-begun lease is taken to be running.
func LeaseInForce(leases []LeaseTerm, parcelID string, year int) *LeaseTerm {
	var found *LeaseTerm
	for i := range leases {
		l := leases[i]
		if l.ParcelID != parcelID || (year != 0 && !l.InForce(year)) {
			continue
		}
		if found == nil || l.StartYear > found.StartYear {
			found = &l
		}
	}
	return found
}

// TrancheSurplusProfit returns the surplus-profit of a tranche of capital: its
// output above what the same capital yields on the regulating soil, at that
// soil's price of production. Returns ErrBelowRegulatingProductivity when the
// tranche yields less.
func TrancheSurplusProfit(capitalBP, outputQuarters int64, regulating DifferentialRentIEntry) (int64, error) {
	if regulating.CapitalAdvancedBP <= 0 {
		return 0, ErrNoRegulatingEntry
	}
	// (output − regOutput × capital/regCapital) × price / 100, in one division.
	excess := outputQuarters*regulating.CapitalAdvancedBP - regulating.OutputQuarters*capitalBP
	if excess < 0 {
		return 0, ErrBelowRegulatingProductivity
	}
	return roundHalfUp(excess*regulating.PriceOfProductionBP, regulating.CapitalAdvancedBP*100), nil
}

// ComputeDifferentialRentII aggregates successive investments on one parcel
// into a DifferentialRentIITable. lease is the lease running on the parcel, or
// nil. acres is the parcel size for rent-per-acre; acres <= 0 is treated as 1
// (divide-by-zero guard). The caller sets the result ID
// (NewDifferentialRentIITableID()). The input slice is not mutated.
func ComputeDifferentialRentII(parcelID string, investments []SuccessiveInvestment, lease *LeaseTerm, acres int64) DifferentialRentIITable {
	if acres <= 0 {
		acres = 1
	}
	out := DifferentialRentIITable{ParcelID: parcelID}
	for _, inv := range investments {
		out.TotalCapitalBP += inv.CapitalBP
		out.TotalOutputQuarters += inv.OutputQuarters
		out.TotalSurplusProfitBP += inv.SurplusProfitBP
	}
	out.TotalRentBP = out.TotalSurplusProfitBP
	if lease != nil {
		out.TotalRentBP = lease.FixedRentBP
		out.LeaseTermID = string(lease.ID)
	}
	out.TenantSurplusProfitBP = out.TotalSurplusProfitBP - out.TotalRentBP
	out.RentPerAcreBP = out.TotalRentBP / acres
	return out
}
