package avgprofit

// This file carries Ch. 10's argument: within a branch of production the
// market value is the average value of the whole mass, weighted by the
// masses produced under different conditions (Marx's three cases). A firm that produces below the
// market value (higher individual productivity) sells at the market value
// and pockets the difference as surplus-profit. The amount is signed:
// positive when individual value < market value (extra profit); negative
// when individual value > market value (below-average firm loses out).

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"time"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
)

// MarketPriceAmount is a price in circulation (labour-minutes denomination).
type MarketPriceAmount LabourMinutes

// IndividualValue is one firm's own production cost (labour-minutes).
type IndividualValue LabourMinutes

// MarketValueID identifies a persisted market-value record.
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type MarketValueID string

// NewMarketValueID returns a fresh random MarketValueID.
func NewMarketValueID() MarketValueID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return MarketValueID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty MarketValueID.
func (id MarketValueID) IsZero() bool { return id == "" }

// MarketValueCase names which of Ch. 10's three determinations of
// market-value a sphere's masses fall under.
type MarketValueCase string

const (
	// CaseAverageRegulates is case I: the extremes balance, and the
	// market-value is the value of the commodities produced under average
	// conditions.
	CaseAverageRegulates MarketValueCase = "average"
	// CaseWorseRegulates is case II: the mass produced under less favourable
	// conditions "forms a relatively weighty quantity" and pulls the
	// market-value above the average lot's value.
	CaseWorseRegulates MarketValueCase = "worse"
	// CaseBetterRegulates is case III: the favourable extreme "occupies
	// greater place", and the market-value falls below the average value.
	CaseBetterRegulates MarketValueCase = "better"
)

// MarketLot is one portion of a sphere's mass of commodities: Qty units, each
// of individual value UnitValue (labour-minutes).
type MarketLot struct {
	UnitValue CommodityValue `json:"unit_value"`
	Qty       int64          `json:"qty"`
}

// Sentinel errors for market-value construction.
var (
	ErrEmptyMarketMass     = errors.New("avgprofit: market-value needs a mass of at least one commodity")
	ErrMarketValueOverflow = errors.New("avgprofit: magnitude overflows int64")
	ErrMarketValueMismatch = errors.New("avgprofit: market-value disagrees with the masses that determine it")
	ErrLotsOutOfOrder      = errors.New("avgprofit: lot values must run best ≤ average ≤ worst")
)

// MarketValue is the market-value of one sphere's whole mass of commodities,
// produced in three lots: under average (bulk), most favourable (best) and
// least favourable (worst) conditions.
//
// Ch. 10: market-value is "the average value of commodities produced in a
// single sphere", determined "by the total value of the mass as obtained by
// adding up the values of the commodities produced under different
// conditions, and in accordance with the aliquot part of this total value
// falling to the share of each individual commodity". So
//
//	TotalValue = Σ lot.UnitValue × lot.Qty     (the sum of individual values)
//	Value      = TotalValue / TotalQty          (rounded half-up)
//
// and Case records whether the extremes balance (I), the worse lot regulates
// (II), or the better lot regulates (III). Marx describes II and III by which
// extreme is "weighty" and says the market-value approaches that extreme
// "depending on the relative place" it occupies, while otherwise the value of
// the bulk determines it. Marx gives no numerical threshold for "weighty":
// Case is therefore read from the direction in which the rounded market-value
// leaves the average lot's value, and the magnitude of Value carries how far. Market prices that deviate from
// market-value (MarketPrice) are a separate question.
type MarketValue struct {
	ID                  MarketValueID   `json:"id"`
	SphereName          string          `json:"sphere_name"`
	BulkConditionValue  CommodityValue  `json:"bulk_condition_value"`
	BulkQty             int64           `json:"bulk_qty"`
	BestConditionValue  CommodityValue  `json:"best_condition_value"`
	BestQty             int64           `json:"best_qty"`
	WorstConditionValue CommodityValue  `json:"worst_condition_value"`
	WorstQty            int64           `json:"worst_qty"`
	TotalQty            int64           `json:"total_qty"`
	TotalValue          CommodityValue  `json:"total_value"` // Σ individual values of the mass
	Value               CommodityValue  `json:"value"`       // per unit: TotalValue / TotalQty, half-up
	Case                MarketValueCase `json:"case"`
	CreatedAt           time.Time       `json:"created_at"`
}

// Lots returns the record's three lots in the order bulk, best, worst.
func (m MarketValue) Lots() (bulk, best, worst MarketLot) {
	return MarketLot{m.BulkConditionValue, m.BulkQty},
		MarketLot{m.BestConditionValue, m.BestQty},
		MarketLot{m.WorstConditionValue, m.WorstQty}
}

// Validate refuses negative magnitudes, an empty mass, and any derived field
// (TotalQty, TotalValue, Value, Case) that the lots do not produce.
func (m MarketValue) Validate() error {
	bulk, best, worst := m.Lots()
	want, err := ComputeMarketValue(m.SphereName, bulk, best, worst)
	if err != nil {
		return err
	}
	if m.TotalQty != want.TotalQty || m.TotalValue != want.TotalValue || m.Value != want.Value || m.Case != want.Case {
		return ErrMarketValueMismatch
	}
	return nil
}

// ComputeMarketValue derives a sphere's market-value from its three lots:
// the mass-weighted average of their individual values, rounded half-up, with
// the case read off by comparing that market-value with the average lot's
// value. An imbalance of the extremes too slight to move the market-value off
// the bulk's value leaves the average conditions regulating (case I).
func ComputeMarketValue(name string, bulk, best, worst MarketLot) (MarketValue, error) {
	lots := [3]MarketLot{bulk, best, worst}
	var totalQty, totalValue int64
	for _, l := range lots {
		if l.UnitValue < 0 || l.Qty < 0 {
			return MarketValue{}, ErrNegativeMagnitude
		}
		lotValue, ok := mulNonNeg(int64(l.UnitValue), l.Qty)
		if !ok {
			return MarketValue{}, ErrMarketValueOverflow
		}
		if totalValue, ok = addNonNeg(totalValue, lotValue); !ok {
			return MarketValue{}, ErrMarketValueOverflow
		}
		if totalQty, ok = addNonNeg(totalQty, l.Qty); !ok {
			return MarketValue{}, ErrMarketValueOverflow
		}
	}
	if totalQty == 0 {
		return MarketValue{}, ErrEmptyMarketMass
	}
	if best.UnitValue > bulk.UnitValue || bulk.UnitValue > worst.UnitValue {
		return MarketValue{}, ErrLotsOutOfOrder
	}
	value := CommodityValue(surplusrate.RoundHalfUpDiv(totalValue, totalQty))
	c := CaseAverageRegulates
	switch {
	case value > bulk.UnitValue:
		c = CaseWorseRegulates
	case value < bulk.UnitValue:
		c = CaseBetterRegulates
	}
	return MarketValue{
		SphereName:          name,
		BulkConditionValue:  bulk.UnitValue,
		BulkQty:             bulk.Qty,
		BestConditionValue:  best.UnitValue,
		BestQty:             best.Qty,
		WorstConditionValue: worst.UnitValue,
		WorstQty:            worst.Qty,
		TotalQty:            totalQty,
		TotalValue:          CommodityValue(totalValue),
		Value:               value,
		Case:                c,
	}, nil
}

// mulNonNeg returns a×b for non-negative a, b, and false on int64 overflow.
func mulNonNeg(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	if hi != 0 || lo > math.MaxInt64 {
		return 0, false
	}
	return int64(lo), true
}

// addNonNeg returns a+b for non-negative a, b, and false on int64 overflow.
func addNonNeg(a, b int64) (int64, bool) {
	if a > math.MaxInt64-b {
		return 0, false
	}
	return a + b, true
}

// mulDivHalfUp returns a×b/d rounded half-up for non-negative a, b and
// positive d, computing a×b in 128 bits. It returns false when the quotient
// does not fit in int64.
func mulDivHalfUp(a, b, d int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	if hi >= uint64(d) {
		return 0, false
	}
	q, r := bits.Div64(hi, lo, uint64(d))
	if r >= uint64(d)-r {
		q++
	}
	if q > math.MaxInt64 {
		return 0, false
	}
	return int64(q), true
}

// MarketPrice is the actual circulation price versus the market value.
// It is a value object and is not persisted separately.
type MarketPrice struct {
	Amount      MarketPriceAmount `json:"amount"`
	MarketValue CommodityValue    `json:"market_value"`
	Deviation   ValueDeviation    `json:"deviation"` // amount − market value
}

// ComputeMarketPrice derives the signed deviation of a circulation price
// from the branch market value: Deviation = amount − marketValue.
func ComputeMarketPrice(amount MarketPriceAmount, marketValue CommodityValue) MarketPrice {
	return MarketPrice{
		Amount:      amount,
		MarketValue: marketValue,
		Deviation:   ValueDeviation(int64(amount) - int64(marketValue)),
	}
}

// SurplusProfitID identifies a persisted surplus-profit record.
// 96-bit hex from crypto/rand.
type SurplusProfitID string

// NewSurplusProfitID returns a fresh random SurplusProfitID.
func NewSurplusProfitID() SurplusProfitID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return SurplusProfitID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty SurplusProfitID.
func (id SurplusProfitID) IsZero() bool { return id == "" }

// SurplusProfit is the excess a below-market-value firm earns when it sells
// at the market value. Amount is signed: positive when individual value <
// market value (firm pockets extra); negative when individual value > market
// value (firm earns less than the average).
//
//	Amount = (MarketValue − IndividualValue) × OutputQty
type SurplusProfit struct {
	ID              SurplusProfitID  `json:"id"`
	FirmName        string           `json:"firm_name"`
	IndividualValue IndividualValue  `json:"individual_value"`
	MarketValue     CommodityValue   `json:"market_value"`
	OutputQty       int64            `json:"output_qty"`
	GeneralRate     SphereProfitRate `json:"general_rate"`
	Amount          Profit           `json:"amount"` // signed
	CreatedAt       time.Time        `json:"created_at"`
}

// Validate returns ErrNegativeMagnitude if any input magnitude is negative.
func (s SurplusProfit) Validate() error {
	if s.IndividualValue < 0 || s.MarketValue < 0 || s.OutputQty < 0 || s.GeneralRate < 0 {
		return ErrNegativeMagnitude
	}
	return nil
}

// ComputeSurplusProfit computes the signed surplus-profit for a firm:
//
//	Amount = (marketVal − indVal) × outputQty
func ComputeSurplusProfit(firm string, indVal IndividualValue, marketVal CommodityValue, outputQty int64, generalRate SphereProfitRate) SurplusProfit {
	amount := Profit((int64(marketVal) - int64(indVal)) * outputQty)
	return SurplusProfit{
		FirmName:        firm,
		IndividualValue: indVal,
		MarketValue:     marketVal,
		OutputQty:       outputQty,
		GeneralRate:     generalRate,
		Amount:          amount,
	}
}
