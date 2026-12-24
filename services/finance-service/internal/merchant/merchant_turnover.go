// Package merchant implements Capital Vol. III, Part IV.
// This file covers Ch. 18 ("The Turnover of Merchant's Capital; Prices").
//
// The key insight is that the annual profit on merchant's capital depends on
// the total money advanced and the general rate of profit — NOT on the number
// of turnovers or units sold. Turnover affects only the per-unit markup: the
// faster the merchant turns their capital, the smaller the markup on each
// article must be to yield the same annual profit.
//
// Key invariants:
//   - AnnualMerchantProfit = roundHalfUp(moneyAdvanced * generalRateBP, basisPoints).
//   - MarkupPerUnit = AnnualMerchantProfit / (TurnoverCount * UnitsPerTurnover)
//     (integer division — truncation, not round-half-up).
//   - AnnualMerchantProfit is invariant to TurnoverCount and UnitsPerTurnover.
//   - The markup on each turnover is the general rate divided by the number of
//     turnovers (Ch. 18: at 15%, £100 turned once sells at 115; turned five
//     times it sells "at 103 five times a year, hence in a year a
//     commodity-capital of 500 at 515"): MarkupRatePerTurnoverBP = p̄′/n.
//   - MarkupPerUnitExact is the per-unit markup as a reduced fraction, so
//     Marx's sugar at 1s./lb keeps its "1s. 1 4/5d." (3/4 of a decimal penny
//     = 1 4/5d. a lb) where the truncated MarkupPerUnit reads 0.
//   - MerchantPriceOfProduction = CostPrice + AverageProfit (both non-negative).
package merchant

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Sentinel errors for Ch. 18 invariant violations.
var (
	// ErrInvalidTurnoverCount is returned when turnover_count < 1.
	ErrInvalidTurnoverCount = errors.New("merchant: turnover_count must be >= 1")

	// ErrNoUnits is returned when units_per_turnover <= 0.
	ErrNoUnits = errors.New("merchant: units_per_turnover must be positive")

	// ErrTurnoverTooLarge is returned when an input exceeds MaxTurnoverMagnitude.
	ErrTurnoverTooLarge = errors.New("merchant: turnover input exceeds 1,000,000,000")
)

// MaxTurnoverMagnitude bounds each NewMerchantTurnover input so money × rate
// and n × units stay inside int64.
const MaxTurnoverMagnitude int64 = 1_000_000_000

// MaxTurnoverPoints bounds the turnover counts one analysis evaluates.
const MaxTurnoverPoints = 1000

// ── MerchantTurnoverID ───────────────────────────────────────────────────────

// MerchantTurnoverID identifies a persisted merchant-turnover record.
// 96-bit hex from crypto/rand, matching every other domain ID in the simulator.
type MerchantTurnoverID string

// NewMerchantTurnoverID returns a fresh random MerchantTurnoverID.
func NewMerchantTurnoverID() MerchantTurnoverID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("merchant: rand: %w", err))
	}
	return MerchantTurnoverID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty MerchantTurnoverID.
func (id MerchantTurnoverID) IsZero() bool { return id == "" }

// ── MerchantTurnover ─────────────────────────────────────────────────────────

// MerchantTurnover is the persisted entity for a merchant-turnover computation
// (Vol. III Ch. 18). It records the money advanced, the general rate of profit,
// and the turnover count and units, deriving the annual merchant profit and the
// per-unit markup.
//
// AnnualMerchantProfit is invariant to turnover: increasing TurnoverCount or
// UnitsPerTurnover lowers MarkupPerUnit but leaves AnnualMerchantProfit unchanged.
type MerchantTurnover struct {
	ID                   MerchantTurnoverID `json:"id"`
	MoneyAdvanced        Pence              `json:"money_advanced"`         // decimal pence; > 0
	GeneralRateBP        int64              `json:"general_rate_bp"`        // bp; > 0
	TurnoverCount        int64              `json:"turnover_count"`         // count; >= 1
	UnitsPerTurnover     int64              `json:"units_per_turnover"`     // count; > 0
	AnnualMerchantProfit Pence              `json:"annual_merchant_profit"` // decimal pence; derived
	MarkupPerUnit        Pence              `json:"markup_per_unit"`        // decimal pence; derived (integer div)
	// Derived on construction and on read, not stored (see Derive).
	MarkupRatePerTurnoverBP int64     `json:"markup_rate_per_turnover_bp"` // p̄′/n, half-up
	MarkupPerUnitExact      Fraction  `json:"markup_per_unit_exact"`       // annual / (n × units), reduced
	CreatedAt               time.Time `json:"created_at"`
}

// Fraction is an exact non-negative rational Num/Den with Den > 0, in lowest
// terms. It carries magnitudes that integer pence cannot hold, such as Marx's
// markup of 1 4/5d. a lb.
type Fraction struct {
	Num int64 `json:"num"`
	Den int64 `json:"den"`
}

// NewFraction returns num/den in lowest terms with a positive denominator.
// A non-positive den yields 0/1: there is no such fraction.
func NewFraction(num, den int64) Fraction {
	if den <= 0 {
		return Fraction{Num: 0, Den: 1}
	}
	g := gcd(num, den)
	return Fraction{Num: num / g, Den: den / g}
}

// gcd returns the non-negative greatest common divisor; gcd(0, d) = |d|.
func gcd(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Derive fills the fields computed from the stored columns: the markup rate
// per turnover and the exact per-unit markup. Stores call it on read.
func (mt *MerchantTurnover) Derive() {
	if mt.TurnoverCount < 1 || mt.UnitsPerTurnover <= 0 ||
		mt.TurnoverCount > MaxTurnoverMagnitude || mt.UnitsPerTurnover > MaxTurnoverMagnitude ||
		mt.AnnualMerchantProfit < 0 {
		return
	}
	mt.MarkupRatePerTurnoverBP = roundHalfUp(mt.GeneralRateBP, mt.TurnoverCount)
	mt.MarkupPerUnitExact = NewFraction(int64(mt.AnnualMerchantProfit), mt.TurnoverCount*mt.UnitsPerTurnover)
}

// SalePerTurnover is what the merchant's capital sells for on each turnover:
// the advance plus 1/n of the annual profit, half-up (Ch. 18: 100 → 103 at
// 15% and five turnovers).
func (mt MerchantTurnover) SalePerTurnover() Pence {
	if mt.TurnoverCount < 1 {
		return mt.MoneyAdvanced
	}
	return mt.MoneyAdvanced + Pence(roundHalfUp(int64(mt.AnnualMerchantProfit), mt.TurnoverCount))
}

// NewMerchantTurnover constructs a MerchantTurnover from the money advanced,
// general rate of profit, turnover count, and units per turnover.
//
//	AnnualMerchantProfit = roundHalfUp(moneyAdvanced * generalRateBP, basisPoints)
//	MarkupPerUnit        = AnnualMerchantProfit / (turnoverCount * unitsPerTurnover)
//	                       (integer division — truncation)
//
// Fixture verification (Ch. 18; decimal pence, £ = 100):
//
//	£100 at 15%, turned once, 100 lbs of sugar at £1:
//	annual = roundHalfUp(10000*1500, 10000) = 1500 (£15); markup = 1500/100 = 15 (3s. a lb)
//	turned five times: markup rate per turnover = 1500/5 = 300 bp, sale per turnover 10300 (103)
func NewMerchantTurnover(moneyAdvanced Pence, generalRateBP, turnoverCount, unitsPerTurnover int64) (MerchantTurnover, error) {
	if moneyAdvanced <= 0 || generalRateBP <= 0 {
		return MerchantTurnover{}, ErrNonPositiveCapital
	}
	if turnoverCount < 1 {
		return MerchantTurnover{}, ErrInvalidTurnoverCount
	}
	if unitsPerTurnover <= 0 {
		return MerchantTurnover{}, ErrNoUnits
	}
	if int64(moneyAdvanced) > MaxTurnoverMagnitude || generalRateBP > MaxTurnoverMagnitude ||
		turnoverCount > MaxTurnoverMagnitude || unitsPerTurnover > MaxTurnoverMagnitude {
		return MerchantTurnover{}, ErrTurnoverTooLarge
	}
	annual := Pence(roundHalfUp(int64(moneyAdvanced)*generalRateBP, basisPoints))
	markup := annual / Pence(turnoverCount*unitsPerTurnover)
	mt := MerchantTurnover{
		MoneyAdvanced:        moneyAdvanced,
		GeneralRateBP:        generalRateBP,
		TurnoverCount:        turnoverCount,
		UnitsPerTurnover:     unitsPerTurnover,
		AnnualMerchantProfit: annual,
		MarkupPerUnit:        markup,
	}
	mt.Derive()
	return mt, nil
}

// ── TurnoverPoint ────────────────────────────────────────────────────────────

// TurnoverPoint is a single data point in a TurnoverEffectAnalysis — the
// per-unit markup at a given turnover count and unit volume. As TurnoverCount
// rises, MarkupPerUnit falls (AnnualMerchantProfit remains constant).
type TurnoverPoint struct {
	TurnoverCount int64 `json:"turnover_count"`
	TotalUnits    int64 `json:"total_units"`     // = TurnoverCount * UnitsPerTurnover
	MarkupPerUnit Pence `json:"markup_per_unit"` // decimal pence; AnnualMerchantProfit / TotalUnits (integer div)
	// MarkupRateBP is p̄′/n, half-up; MarkupPerUnitExact is the exact markup.
	MarkupRateBP       int64    `json:"markup_rate_bp"`
	MarkupPerUnitExact Fraction `json:"markup_per_unit_exact"`
}

// ── TurnoverEffectAnalysis ───────────────────────────────────────────────────

// TurnoverEffectAnalysis is a value object (NOT persisted) that shows how
// MarkupPerUnit shrinks as TurnoverCount rises, while AnnualMerchantProfit
// remains constant. It is computed on demand and returned directly from the
// POST /v1/merchant/turnover-effect endpoint.
type TurnoverEffectAnalysis struct {
	MoneyAdvanced        Pence           `json:"money_advanced"` // decimal pence
	GeneralRateBP        int64           `json:"general_rate_bp"`
	AnnualMerchantProfit Pence           `json:"annual_merchant_profit"` // decimal pence
	Points               []TurnoverPoint `json:"points"`
}

// NewTurnoverEffectAnalysis builds a TurnoverEffectAnalysis from the given
// money advanced, general rate, units per turnover, and a slice of turnover
// counts to evaluate. At least one count must be supplied; each must be >= 1.
//
//	AnnualMerchantProfit = roundHalfUp(moneyAdvanced * generalRateBP, basisPoints)
//	for each count: TotalUnits = count * unitsPerTurnover
//	                MarkupPerUnit = AnnualMerchantProfit / TotalUnits (integer div)
func NewTurnoverEffectAnalysis(moneyAdvanced Pence, generalRateBP, unitsPerTurnover int64, turnoverCounts []int64) (TurnoverEffectAnalysis, error) {
	if moneyAdvanced <= 0 || generalRateBP <= 0 {
		return TurnoverEffectAnalysis{}, ErrNonPositiveCapital
	}
	if unitsPerTurnover <= 0 {
		return TurnoverEffectAnalysis{}, ErrNoUnits
	}
	if len(turnoverCounts) < 1 {
		return TurnoverEffectAnalysis{}, ErrInvalidTurnoverCount
	}
	if int64(moneyAdvanced) > MaxTurnoverMagnitude || generalRateBP > MaxTurnoverMagnitude || unitsPerTurnover > MaxTurnoverMagnitude {
		return TurnoverEffectAnalysis{}, ErrTurnoverTooLarge
	}
	if len(turnoverCounts) > MaxTurnoverPoints {
		return TurnoverEffectAnalysis{}, ErrTurnoverTooLarge
	}
	for _, c := range turnoverCounts {
		if c < 1 {
			return TurnoverEffectAnalysis{}, ErrInvalidTurnoverCount
		}
		if c > MaxTurnoverMagnitude {
			return TurnoverEffectAnalysis{}, ErrTurnoverTooLarge
		}
	}
	annual := Pence(roundHalfUp(int64(moneyAdvanced)*generalRateBP, basisPoints))
	points := make([]TurnoverPoint, len(turnoverCounts))
	for i, count := range turnoverCounts {
		total := count * unitsPerTurnover
		points[i] = TurnoverPoint{
			TurnoverCount:      count,
			TotalUnits:         total,
			MarkupPerUnit:      annual / Pence(total),
			MarkupRateBP:       roundHalfUp(generalRateBP, count),
			MarkupPerUnitExact: NewFraction(int64(annual), total),
		}
	}
	return TurnoverEffectAnalysis{
		MoneyAdvanced:        moneyAdvanced,
		GeneralRateBP:        generalRateBP,
		AnnualMerchantProfit: annual,
		Points:               points,
	}, nil
}

// ── MerchantPriceOfProduction ────────────────────────────────────────────────

// MerchantPriceOfProduction is the value object for the price of production
// as seen from the merchant's standpoint: the cost-price paid to the producer
// plus the average profit that the merchant's capital must earn at the general
// rate (Vol. III Ch. 18). This is not new value — it is a claim on the
// surplus-value already produced in the industrial circuit.
//
//	PriceOfProduction = CostPrice + AverageProfit
type MerchantPriceOfProduction struct {
	CostPrice         Pence `json:"cost_price"`          // decimal pence; >= 0
	AverageProfit     Pence `json:"average_profit"`      // decimal pence; >= 0
	PriceOfProduction Pence `json:"price_of_production"` // decimal pence; = CostPrice + AverageProfit
}

// NewMerchantPriceOfProduction builds and validates a MerchantPriceOfProduction.
// costPrice and averageProfit must both be >= 0.
func NewMerchantPriceOfProduction(costPrice, averageProfit Pence) (MerchantPriceOfProduction, error) {
	if costPrice < 0 || averageProfit < 0 {
		return MerchantPriceOfProduction{}, ErrNonPositiveCapital
	}
	return MerchantPriceOfProduction{
		CostPrice:         costPrice,
		AverageProfit:     averageProfit,
		PriceOfProduction: costPrice + averageProfit,
	}, nil
}
