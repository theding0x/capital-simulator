// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 29 ("Component Parts of Bank Capital").
//
// Bank capital splits into two material parts:
//
//	(1) cash — gold coin and bank-notes actually held in the till;
//	(2) securities — commercial paper (bills of exchange) and public
//	    securities (government bonds, stocks, mortgages).
//
// The greater part of bank capital is FICTITIOUS. Deposits are mere book
// entries; bonds and stocks are titles to a future stream of surplus-value,
// not the underlying real capital. Their market value is set by capitalising
// the income they yield at the prevailing rate of interest:
//
//	MarketValue = AnnualIncome × 10000 / InterestRateBP.
//
// This is law L-M3, the same capitalisation as FictitiousCapital (Ch. 25):
// package capitalise defines it once (see capitalise.Capitalise). Magnitudes
// here are decpence.Pence, finance-service's decimal-pence unit, bridged to
// pkg/money by decpence.Pence.Canonical and LabourMinutes (R-ae1bc1).
//
// Because the interest rate sits in the denominator, the market value of every
// security moves INVERSELY with the rate of interest: a fall in the rate
// inflates paper values, a rise deflates them, while the real capital (where it
// exists at all) is untouched.
//
// Key invariants:
//   - BankCapital.TotalCapital == CashAmount + SecuritiesAmount.
//   - Components, when given, add up to CashAmount and SecuritiesAmount.
//   - FictitiousCapitalValuation.MarketValue == capitalise.Capitalise(AnnualIncome, InterestRateBP).
//   - InterestRateBP > 0.
//   - DepositEntry.Amount >= 0 (a book entry can be zero but never negative).
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/capitalise"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 29 sentinel errors.
var (
	// ErrNegativeBankAmount is returned when a cash, securities or component
	// amount is negative.
	ErrNegativeBankAmount = errors.New("credit: bank capital amounts must be >= 0")

	// ErrBankCapitalMismatch is returned when the components do not add up to
	// CashAmount (cash) and SecuritiesAmount (all other kinds).
	ErrBankCapitalMismatch = errors.New("credit: components must sum to cash_amount (cash) and securities_amount (all other kinds)")

	// ErrInvalidComponentKind is returned when a BankCapitalComponent carries a kind outside 1..5.
	ErrInvalidComponentKind = errors.New("credit: bank_capital_component kind must be 1..5")

	// ErrNonPositiveInterestRate is returned when interest_rate_bp <= 0.
	ErrNonPositiveInterestRate = errors.New("credit: interest_rate_bp must be positive")

	// ErrNegativeValuationIncome is returned when a valuation's annual_income is < 0.
	ErrNegativeValuationIncome = errors.New("credit: annual_income must be >= 0")

	// ErrNegativeDeposit is returned when a DepositEntry amount is < 0.
	ErrNegativeDeposit = errors.New("credit: deposit amount must be >= 0")
)

// BankCapitalComponentKind classifies a single component of bank capital
// (Vol. III Ch. 29).
type BankCapitalComponentKind int

const (
	// KindCash is gold coin or bank-notes held in the till.
	KindCash BankCapitalComponentKind = 1
	// KindBillOfExchange is commercial paper — a discounted bill.
	KindBillOfExchange BankCapitalComponentKind = 2
	// KindGovernmentBond is a public security — a title to future tax revenue.
	KindGovernmentBond BankCapitalComponentKind = 3
	// KindStock is a share — a title to future surplus-value.
	KindStock BankCapitalComponentKind = 4
	// KindMortgage is a mortgage — a title secured on land or buildings.
	KindMortgage BankCapitalComponentKind = 5
)

// IsValid reports whether k is a defined BankCapitalComponentKind (1..5).
func (k BankCapitalComponentKind) IsValid() bool {
	return k >= KindCash && k <= KindMortgage
}

// BankCapitalComponent is one constituent of a bank's capital — an amount of a
// particular kind (cash, bill, bond, stock, mortgage). Value type only.
type BankCapitalComponent struct {
	Amount      decpence.Pence           `json:"amount"` // decimal pence
	Kind        BankCapitalComponentKind `json:"kind"`   // 1=cash,2=bill,3=bond,4=stock,5=mortgage
	Description string                   `json:"description"`
}

// ── BankCapitalID ─────────────────────────────────────────────────────────────

// BankCapitalID identifies a persisted BankCapital.
type BankCapitalID string

// NewBankCapitalID returns a fresh random BankCapitalID.
func NewBankCapitalID() BankCapitalID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return BankCapitalID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty BankCapitalID.
func (id BankCapitalID) IsZero() bool { return id == "" }

// ── BankCapital ───────────────────────────────────────────────────────────────

// BankCapital is the decomposition of a bank's capital into cash and securities
// (Vol. III Ch. 29). The greater part is fictitious — deposits are book entries
// and securities are capitalised income titles, not real capital.
//
// Invariant: TotalCapital == CashAmount + SecuritiesAmount (computed by the
// constructor, so it always holds).
type BankCapital struct {
	ID               BankCapitalID          `json:"id"`
	Name             string                 `json:"name"`
	CashAmount       decpence.Pence         `json:"cash_amount"`       // decimal pence; gold + notes
	SecuritiesAmount decpence.Pence         `json:"securities_amount"` // decimal pence; bills + public securities
	TotalCapital     decpence.Pence         `json:"total_capital"`     // decimal pence; DERIVED: cash + securities
	Components       []BankCapitalComponent `json:"components"`
	Description      string                 `json:"description"`
	CreatedAt        time.Time              `json:"created_at"`
}

// NewBankCapital constructs a BankCapital, computing TotalCapital so the
// invariant TotalCapital == CashAmount + SecuritiesAmount always holds. Every
// component's kind is validated.
//
//	any component kind outside 1..5            → ErrInvalidComponentKind
//	a negative amount                          → ErrNegativeBankAmount
//	components given that do not add up to the
//	cash and securities amounts, or a total
//	beyond int64                               → ErrBankCapitalMismatch
//
// Components may be omitted altogether. The amounts used in tests and seeds are
// illustrative: Ch. 29 gives no balance of an individual bank.
func NewBankCapital(
	name string,
	cashAmount, securitiesAmount decpence.Pence,
	components []BankCapitalComponent,
	description string,
) (BankCapital, error) {
	if cashAmount < 0 || securitiesAmount < 0 {
		return BankCapital{}, ErrNegativeBankAmount
	}
	if securitiesAmount > math.MaxInt64-cashAmount {
		return BankCapital{}, ErrBankCapitalMismatch
	}
	var cash, securities decpence.Pence
	for _, c := range components {
		if !c.Kind.IsValid() {
			return BankCapital{}, ErrInvalidComponentKind
		}
		if c.Amount < 0 {
			return BankCapital{}, ErrNegativeBankAmount
		}
		sum := &securities
		if c.Kind == KindCash {
			sum = &cash
		}
		if c.Amount > math.MaxInt64-*sum {
			return BankCapital{}, ErrBankCapitalMismatch
		}
		*sum += c.Amount
	}
	if len(components) > 0 && (cash != cashAmount || securities != securitiesAmount) {
		return BankCapital{}, ErrBankCapitalMismatch
	}
	return BankCapital{
		Name:             name,
		CashAmount:       cashAmount,
		SecuritiesAmount: securitiesAmount,
		TotalCapital:     cashAmount + securitiesAmount,
		Components:       components,
		Description:      description,
	}, nil
}

// ── DepositBase ───────────────────────────────────────────────────────────────

// DepositBase sets the currency of a country against the deposits in its banks.
// Ch. 29 quotes The Currency Theory Reviewed: "in Scotland, for instance,
// currency has never exceeded £3 million, the deposits in the banks are
// estimated at £27 million". Deposits are claims on the bankers, not assets of
// theirs. A value type, never persisted.
type DepositBase struct {
	Currency decpence.Pence `json:"currency"` // decimal pence; >= 0
	Deposits decpence.Pence `json:"deposits"` // decimal pence; > 0
}

// ErrInvalidDepositBase is returned when Currency < 0 or Deposits <= 0.
var ErrInvalidDepositBase = errors.New("credit: deposit base requires currency >= 0 and deposits > 0")

// NewDepositBase builds and validates a DepositBase.
func NewDepositBase(currency, deposits decpence.Pence) (DepositBase, error) {
	if currency < 0 || deposits <= 0 {
		return DepositBase{}, ErrInvalidDepositBase
	}
	return DepositBase{Currency: currency, Deposits: deposits}, nil
}

// ExceedingCurrency is the part of deposits beyond all the currency there is.
func (d DepositBase) ExceedingCurrency() decpence.Pence {
	if d.Currency >= d.Deposits {
		return 0
	}
	return d.Deposits - d.Currency
}

// ExceedingShareBP is that part in basis points of deposits, rounded half up
// (Scotland: 8889, near the "nine-tenths" the quotation speaks of).
func (d DepositBase) ExceedingShareBP() int64 {
	if d.Deposits <= 0 {
		return 0
	}
	n := big.NewInt(int64(d.ExceedingCurrency()))
	n.Mul(n, big.NewInt(10000))
	n.Add(n, big.NewInt(int64(d.Deposits)/2))
	return n.Quo(n, big.NewInt(int64(d.Deposits))).Int64()
}

// ── FictitiousCapitalValuationID ──────────────────────────────────────────────

// FictitiousCapitalValuationID identifies a persisted FictitiousCapitalValuation.
type FictitiousCapitalValuationID string

// NewFictitiousCapitalValuationID returns a fresh random FictitiousCapitalValuationID.
func NewFictitiousCapitalValuationID() FictitiousCapitalValuationID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return FictitiousCapitalValuationID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty FictitiousCapitalValuationID.
func (id FictitiousCapitalValuationID) IsZero() bool { return id == "" }

// ── FictitiousCapitalValuation ────────────────────────────────────────────────

// FictitiousCapitalValuation capitalises a security's income stream at the
// prevailing rate of interest (Vol. III Ch. 29). MarketValue is derived by
// capitalise.Capitalise(AnnualIncome, InterestRateBP), i.e. AnnualIncome*10000/
// InterestRateBP rounded half up (law L-M3, shared with FictitiousCapital).
// Because InterestRateBP is the denominator, MarketValue moves inversely with
// the rate of interest.
//
// For a stock, AnnualIncome is typically NominalValue × DividendRateBP / 10000;
// DividendRateBP is recorded for reference but does not alter MarketValue, which
// is set purely by the income and the prevailing rate.
//
// Invariants:
//
//	InterestRateBP > 0
//	MarketValue == capitalise.Capitalise(AnnualIncome, InterestRateBP)
type FictitiousCapitalValuation struct {
	ID             FictitiousCapitalValuationID `json:"id"`
	Name           string                       `json:"name"`
	NominalValue   decpence.Pence               `json:"nominal_value"`    // decimal pence; face / par value
	AnnualIncome   decpence.Pence               `json:"annual_income"`    // decimal pence; yearly yield
	InterestRateBP int64                        `json:"interest_rate_bp"` // > 0; prevailing rate in bp
	DividendRateBP int64                        `json:"dividend_rate_bp"` // optional; for stocks, in bp
	MarketValue    decpence.Pence               `json:"market_value"`     // DERIVED: capitalise.Capitalise(income, rate_bp)
	Description    string                       `json:"description"`
	// RateOfInterestID is the stored RateOfInterest that InterestRateBP was read from (R-f00b07); optional.
	RateOfInterestID string    `json:"rate_of_interest_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// NewFictitiousCapitalValuation constructs a FictitiousCapitalValuation,
// deriving MarketValue so the invariant always holds.
//
//	interestRateBP <= 0 → ErrNonPositiveInterestRate
//	annualIncome < 0    → ErrNegativeValuationIncome
//	income x 10,000 beyond int64 → ErrCapitalisedOverflow
//
// Fixture (Marx, Vol. III Ch. 29 — government bond):
//
//	AnnualIncome=500 p (£5), InterestRateBP=500 (5%) → MarketValue=10000 p (£100).
//	The same income at 250 bp → 20000; at 1000 bp → 5000 (inverse relation).
func NewFictitiousCapitalValuation(
	name string,
	nominalValue, annualIncome decpence.Pence,
	interestRateBP, dividendRateBP int64,
	description string,
) (FictitiousCapitalValuation, error) {
	market, err := capitalise.Capitalise(int64(annualIncome), interestRateBP)
	switch {
	case errors.Is(err, capitalise.ErrNonPositiveRate):
		return FictitiousCapitalValuation{}, ErrNonPositiveInterestRate
	case errors.Is(err, capitalise.ErrNegativeIncome):
		return FictitiousCapitalValuation{}, ErrNegativeValuationIncome
	case err != nil:
		return FictitiousCapitalValuation{}, ErrCapitalisedOverflow
	}
	return FictitiousCapitalValuation{
		Name:           name,
		NominalValue:   nominalValue,
		AnnualIncome:   annualIncome,
		InterestRateBP: interestRateBP,
		DividendRateBP: dividendRateBP,
		MarketValue:    decpence.Pence(market),
		Description:    description,
	}, nil
}

// ── DepositEntry ──────────────────────────────────────────────────────────────

// DepositEntryID identifies a DepositEntry value.
type DepositEntryID string

// NewDepositEntryID returns a fresh random DepositEntryID.
func NewDepositEntryID() DepositEntryID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return DepositEntryID(hex.EncodeToString(b[:]))
}

// DepositEntry is a book-entry deposit — the purest form of fictitious bank
// capital (Vol. III Ch. 29). It is a value type only; it is never persisted, as
// a deposit is an accounting entry rather than a thing the bank owns.
//
// Invariant: Amount >= 0.
type DepositEntry struct {
	ID          DepositEntryID `json:"id"`
	Amount      decpence.Pence `json:"amount"` // decimal pence; >= 0
	Description string         `json:"description"`
}

// NewDepositEntry constructs a DepositEntry, enforcing Amount >= 0.
//
//	amount < 0 → ErrNegativeDeposit
func NewDepositEntry(amount decpence.Pence, description string) (DepositEntry, error) {
	if amount < 0 {
		return DepositEntry{}, ErrNegativeDeposit
	}
	return DepositEntry{
		ID:          NewDepositEntryID(),
		Amount:      amount,
		Description: description,
	}, nil
}
