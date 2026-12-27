// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 28 ("Medium of Circulation and Capital — Views of
// Tooke and Fullarton").
//
// Tooke and Fullarton conflate three distinct categories:
//  1. Money functioning as the money-form of revenue (Department I) —
//     expenditure of revenue by consumers with retailers.
//  2. Money functioning as the money-form of capital (Department II) —
//     transfers of capital between capitalists; the movement of money-capital
//     in the circuit M—C…P…C′—M′.
//  3. Interest-bearing capital proper — the distinct M—M′ circuit.
//
// Marx's correction: the distinction between (1) and (2) is one between the
// money-form of revenue and the money-form of capital, NOT between currency
// and capital — the same money is "equally currency in both functions".
// Tooke's reduction of it to currency versus capital is "altogether wrong",
// the standpoint of a banker issuing his own notes.  In either department
// the mass of circulating money obeys the laws of simple circulation (Vol. I
// Ch. 3): velocity, the mass of purchases and payments, the sum of prices
// and the balances to be settled; whether it represents capital or revenue
// is immaterial.  Department II leans more on money as means of payment and
// on credit, but that is a distinction within money, not between money and
// capital; its need for circulating medium contracts relatively in
// prosperity and expands in crisis, when credit contracts.  The Bank of
// England's reserve is the setting in Marx's quotations (witnesses speak of
// "the £8 million lying in the coffers of the Bank" in 1847, and Fullarton's
// returns of 1833 and 1837 show advances moving independently of issues); the
// chapter gives no currency/capital split of any amount, and the seeds and tests
// that carry one are illustrative. (The £20m in circulation and £8m
// banking-department reserve used beside such a split are the Ch. 29 example.)
//
// Key invariants:
//   - CurrencyObservation.TotalCurrencyOutstanding > 0.
//   - CoinFunctionAmount + CapitalTransferAmount <= TotalCurrencyOutstanding.
//   - ReserveFund.Amount >= 0.
//   - CurrencyFunction ∈ {1, 2} (FunctionCoin, FunctionCapitalTransfer).
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 28 sentinel errors.
var (
	// ErrNonPositiveCurrency is returned when total_currency_outstanding <= 0.
	ErrNonPositiveCurrency = errors.New("credit: total_currency_outstanding must be > 0")

	// ErrFunctionSplitExceedsTotal is returned when coin + capital-transfer
	// amounts exceed total_currency_outstanding.
	ErrFunctionSplitExceedsTotal = errors.New("credit: coin_function_amount + capital_transfer_amount must be <= total_currency_outstanding")

	// ErrNegativeReserve is returned when reserve_fund.amount < 0.
	ErrNegativeReserve = errors.New("credit: reserve_fund.amount must be >= 0")

	// ErrInvalidCurrencyFunction is returned when a CurrencyFunction value is
	// outside the valid set {1, 2}.
	ErrInvalidCurrencyFunction = errors.New("credit: currency_function must be 1 (coin) or 2 (capital-transfer)")
)

// ── CurrencyFunction ──────────────────────────────────────────────────────────

// CurrencyFunction distinguishes the two roles that money plays in circulation.
type CurrencyFunction int

const (
	// FunctionCoin (1) — the money-form of revenue: currency expended as
	// revenue between consumers and retailers (Department I).  Serves more as
	// means of purchase owing to the dispersion of purchases and sales.
	FunctionCoin CurrencyFunction = 1

	// FunctionCapitalTransfer (2) — the money-form of capital: currency
	// transferring capital between capitalists (Department II); part of the
	// circuit M—C…P…C′—M′.  Serves mainly as means of payment.  Both functions
	// are equally currency, and the same laws govern the mass of each.
	FunctionCapitalTransfer CurrencyFunction = 2
)

// IsValid reports whether f is a recognised CurrencyFunction.
func (f CurrencyFunction) IsValid() bool {
	return f == FunctionCoin || f == FunctionCapitalTransfer
}

// ── Value objects ─────────────────────────────────────────────────────────────

// ReserveFund is the cash reserve held against convertibility demands
// (e.g. the Banking Department's reserve at the Bank of England 1844).
type ReserveFund struct {
	Amount      decpence.Pence `json:"amount"`      // decimal pence; >= 0
	Description string         `json:"description"` // e.g. "Banking Department reserve"
}

// TookeFullartonAnalysis documents the three categories Tooke/Fullarton
// conflated, together with the correct Marxian distinction.
type TookeFullartonAnalysis struct {
	ConflatedCategories []string `json:"conflated_categories"` // what Tooke/Fullarton merged
	CorrectDistinction  string   `json:"correct_distinction"`  // Marx's correction
}

// RevenueExpenditureCircuit describes the coin-function circuit:
// consumers receive wages/revenue → spend in retail → coin returns to banks.
type RevenueExpenditureCircuit struct {
	Description  string `json:"description"`
	CoinAmountBP int64  `json:"coin_amount_bp"` // coin function as share of total (bp)
}

// CapitalTransferCircuit describes the capital-function circuit:
// capitalists transfer productive capital via bills of exchange or bank balances.
type CapitalTransferCircuit struct {
	Description     string `json:"description"`
	CapitalAmountBP int64  `json:"capital_amount_bp"` // capital-transfer as share (bp)
}

// ── CurrencyObservationID ─────────────────────────────────────────────────────

// CurrencyObservationID identifies a persisted CurrencyObservation.
type CurrencyObservationID string

// NewCurrencyObservationID returns a fresh random CurrencyObservationID.
func NewCurrencyObservationID() CurrencyObservationID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return CurrencyObservationID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CurrencyObservationID.
func (id CurrencyObservationID) IsZero() bool { return id == "" }

// ── CurrencyObservation ───────────────────────────────────────────────────────

// CurrencyObservation is the persisted entity for an observation of currency
// in circulation, split between its coin function (revenue expenditure) and its
// capital-transfer function (productive-capital movement), with a reserve fund
// held against convertibility demands.
//
// Invariants:
//
//	TotalCurrencyOutstanding > 0
//	CoinFunctionAmount + CapitalTransferAmount <= TotalCurrencyOutstanding
//	ReserveFund.Amount >= 0
type CurrencyObservation struct {
	ID                       CurrencyObservationID `json:"id"`
	Name                     string                `json:"name"`
	TotalCurrencyOutstanding decpence.Pence        `json:"total_currency_outstanding"` // decimal pence; > 0
	CoinFunctionAmount       decpence.Pence        `json:"coin_function_amount"`       // decimal pence; revenue expenditure
	CapitalTransferAmount    decpence.Pence        `json:"capital_transfer_amount"`    // decimal pence; productive-capital transfers
	ReserveFund              ReserveFund           `json:"reserve_fund"`
	Description              string                `json:"description"`
	CreatedAt                time.Time             `json:"created_at"`
}

// NewCurrencyObservation constructs a CurrencyObservation, enforcing invariants.
// ID and CreatedAt are left zero — the store assigns them.
//
//	total <= 0                             → ErrNonPositiveCurrency
//	coin + capitalTransfer > total         → ErrFunctionSplitExceedsTotal
//	reserveFund.Amount < 0                 → ErrNegativeReserve
func NewCurrencyObservation(
	name string,
	total decpence.Pence,
	coinAmount decpence.Pence,
	capitalTransferAmount decpence.Pence,
	reserveFund ReserveFund,
	description string,
) (CurrencyObservation, error) {
	if total <= 0 {
		return CurrencyObservation{}, ErrNonPositiveCurrency
	}
	if coinAmount+capitalTransferAmount > total {
		return CurrencyObservation{}, ErrFunctionSplitExceedsTotal
	}
	if reserveFund.Amount < 0 {
		return CurrencyObservation{}, ErrNegativeReserve
	}
	return CurrencyObservation{
		Name:                     name,
		TotalCurrencyOutstanding: total,
		CoinFunctionAmount:       coinAmount,
		CapitalTransferAmount:    capitalTransferAmount,
		ReserveFund:              reserveFund,
		Description:              description,
	}, nil
}

// CoinShareBP returns the coin-function share of total currency outstanding
// in basis points (rounded down).
//
//	CoinShareBP = (CoinFunctionAmount * 10000) / TotalCurrencyOutstanding
//
// Returns 0 when TotalCurrencyOutstanding == 0 to prevent division by zero.
func (obs CurrencyObservation) CoinShareBP() int64 {
	if obs.TotalCurrencyOutstanding == 0 {
		return 0
	}
	return int64((obs.CoinFunctionAmount * 10000) / obs.TotalCurrencyOutstanding)
}

// ClassifyCurrency says which of the two kinds of demand is the larger in the
// observation: currency spent as revenue, or currency transferring capital.
// Both are equally currency; the chapter fixes no threshold between them.
func ClassifyCurrency(obs CurrencyObservation) string {
	switch {
	case obs.CoinFunctionAmount > obs.CapitalTransferAmount:
		return "revenue expenditure predominates: demand between consumers and dealers"
	case obs.CapitalTransferAmount > obs.CoinFunctionAmount:
		return "capital transfer predominates: demand between capitalists"
	default:
		return "neither revenue expenditure nor capital transfer predominates"
	}
}

// PredominantCurrencyDemand is Ch. 28's law of the cycle: "the demand for
// currency between consumers and dealers predominates in periods of
// prosperity, and the demand for currency between capitalists predominates in
// periods of depression" (read here as crisis and the stagnation after it).
// ok is false for the phases the passage does not rule on.
func PredominantCurrencyDemand(phase IndustrialCyclePhase) (f CurrencyFunction, ok bool) {
	switch phase {
	case PhaseProsperity:
		return FunctionCoin, true
	case PhaseCrisis, PhaseInactivity:
		return FunctionCapitalTransfer, true
	}
	return 0, false
}

// NewTookeFullartonAnalysis returns the standard analysis of what Tooke and
// Fullarton conflated and Marx's correction.
func NewTookeFullartonAnalysis() TookeFullartonAnalysis {
	return TookeFullartonAnalysis{
		ConflatedCategories: []string{
			"money as medium of circulation (coin — retail/consumer revenue expenditure)",
			"money as capital (transfer of productive capital between capitalists)",
			"interest-bearing capital (the M—M′ circuit proper)",
		},
		CorrectDistinction: "The difference is between the money-form of revenue and the money-form of capital, " +
			"not between currency and capital: the same money is equally currency in both functions. " +
			"In either sphere the mass of circulating money is set by its velocity, the mass of purchases " +
			"and payments, the sum of prices and the balances to be settled; whether it represents capital " +
			"or revenue is immaterial. Capital transfers rely more on money as means of payment and on " +
			"credit, a distinction within money, not between money and capital — so their need for " +
			"currency contracts relatively in prosperity and expands in crisis.",
	}
}
