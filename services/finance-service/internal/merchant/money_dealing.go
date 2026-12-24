// Package merchant implements Capital Vol. III, Part IV.
// This file covers Ch. 19 ("Money-Dealing Capital").
//
// Money-dealing capital is a form of capital specialised in the purely
// technical operations of money circulation — receiving and making payments,
// keeping accounts, exchanging currencies, safekeeping cash — that arise
// necessarily from the circulation of commodity-capital and the payment of
// wages. Like commercial capital, it appropriates a share of the general rate
// of profit; unlike industrial capital, it creates no new value.
//
// Key invariants:
//   - MoneyDealingProfit = roundHalfUp(moneyAdvanced × generalRateBP, basisPoints).
//   - NewValueCreated == 0 on every money-dealing capital record.
//   - The M—M′ circuit (MoneyDealingCircuit) is valid only when
//     MoneyReturned > MoneyAdvanced.
//   - OperationKinds enumerates the five technical functions; each must be 1–5,
//     and a money-dealing capital performs at least one of them (R-a17157).
//   - Magnitudes are Pence (decimal pence); Canonical and LabourMinutes bridge
//     to pkg/money and the value package (R-ae1bc1).
//   - Ch. 19 gives no numerical example: every figure in the seeds and tests is
//     illustrative, never Marx's (R-760f93).
package merchant

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrInvalidOperationKind is returned when a MoneyOperationKind value is not
// in the valid range 1–5.
var ErrInvalidOperationKind = errors.New("merchant: invalid money_operation_kind — must be 1–5")

// ErrNoOperationKinds is returned when a money-dealing capital names no
// technical operation. Ch. 19 defines the form by the capital "performing just
// these, and only these, operations as its specific operations"; without any,
// the capital is not money-dealing capital at all (R-a17157).
var ErrNoOperationKinds = errors.New("merchant: a money-dealing capital performs at least one technical money operation")

// ErrMerchantAmountOverflow is returned when a dealer's amount would leave int64.
var ErrMerchantAmountOverflow = errors.New("merchant: amount overflows int64")

// ErrPooledReserveExceedsIndividual is returned when the class-wide reserve
// exceeds the sum of the reserves the capitalists would hold separately.
// Pooling economises; it does not enlarge (Ch. 19).
var ErrPooledReserveExceedsIndividual = errors.New("merchant: pooled reserve exceeds the sum of individual reserves")

// MoneyOperationKind enumerates the five technical operations performed by
// money-dealing capital (Vol. III Ch. 19). None creates new value.
type MoneyOperationKind int

const (
	// KindReceipt — §1: collecting and registering incoming payments.
	KindReceipt MoneyOperationKind = 1
	// KindPayment — §2: executing outgoing payments on behalf of industrial
	// and commercial capitalists.
	KindPayment MoneyOperationKind = 2
	// KindExchange — §3: converting between currencies or coin denominations;
	// a technical requirement of world-market transactions.
	KindExchange MoneyOperationKind = 3
	// KindSafekeeping — §4: holding cash reserves and other monetary
	// instruments for clients.
	KindSafekeeping MoneyOperationKind = 4
	// KindBookkeeping — §5: account-keeping, ledger entries, and the clerical
	// work of recording monetary flows.
	KindBookkeeping MoneyOperationKind = 5
)

// IsValid reports whether k is a recognised MoneyOperationKind (1–5).
func (k MoneyOperationKind) IsValid() bool {
	return k >= KindReceipt && k <= KindBookkeeping
}

// ── MoneyDealingCapitalID ────────────────────────────────────────────────────

// MoneyDealingCapitalID identifies a persisted money-dealing-capital record.
// 96-bit hex from crypto/rand, matching every other domain ID in the simulator.
type MoneyDealingCapitalID string

// NewMoneyDealingCapitalID returns a fresh random MoneyDealingCapitalID.
func NewMoneyDealingCapitalID() MoneyDealingCapitalID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("merchant: rand: %w", err))
	}
	return MoneyDealingCapitalID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty MoneyDealingCapitalID.
func (id MoneyDealingCapitalID) IsZero() bool { return id == "" }

// ── MoneyDealingCapital ──────────────────────────────────────────────────────

// MoneyDealingCapital is the persisted entity for a money-dealing-capital
// computation (Vol. III Ch. 19). The money-dealer advances capital to cover
// the costs of purely technical monetary operations (receipt, payment,
// exchange, safekeeping, bookkeeping). Like all merchant capital, it
// participates in the formation of the general rate of profit and earns
// MoneyDealingProfit from that rate — but creates no new value.
//
//	MoneyDealingProfit = roundHalfUp(moneyAdvanced × generalRateBP, basisPoints)
//	NewValueCreated    = 0 always
type MoneyDealingCapital struct {
	ID                 MoneyDealingCapitalID `json:"id"`
	MoneyAdvanced      Pence                 `json:"money_advanced"`       // decimal pence; > 0
	GeneralRateBP      int64                 `json:"general_rate_bp"`      // bp; > 0
	OperationKinds     []MoneyOperationKind  `json:"operation_kinds"`      // each validated 1–5; at least one
	MoneyDealingProfit Pence                 `json:"money_dealing_profit"` // decimal pence; derived
	NewValueCreated    int64                 `json:"new_value_created"`    // always 0
	// Provenance (R-4a1fcc, R-f00b07), optional: the circuit whose P-node
	// surplus bounds MoneyDealingProfit, and the stored general rate that
	// GeneralRateBP was read from. The handler checks them; the entity carries them.
	MoneyCircuitID string    `json:"money_circuit_id,omitempty"`
	GeneralRateID  string    `json:"general_rate_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// NewMoneyDealingCapital constructs a MoneyDealingCapital from the money
// advanced, the general rate of profit in basis points, and a slice of
// operation kinds. No ID or timestamp is assigned — the store does that on
// persistence.
//
//	moneyAdvanced ≤ 0   → ErrNonPositiveMoney   (from commercial_capital.go)
//	generalRateBP ≤ 0   → ErrNonPositiveCapital (from commercial_profit.go)
//	no operation kind   → ErrNoOperationKinds
//	any kind !IsValid() → ErrInvalidOperationKind
//
// Fixture verification (seed 1901; the magnitudes are illustrative, Ch. 19
// gives no figures):
//
//	moneyAdvanced=500000, generalRateBP=1500
//	profit = roundHalfUp(500000*1500, 10000) = roundHalfUp(750000000, 10000) = 75000
func NewMoneyDealingCapital(moneyAdvanced Pence, generalRateBP int64, operationKinds []MoneyOperationKind) (MoneyDealingCapital, error) {
	if moneyAdvanced <= 0 {
		return MoneyDealingCapital{}, ErrNonPositiveMoney
	}
	if generalRateBP <= 0 {
		return MoneyDealingCapital{}, ErrNonPositiveCapital
	}
	if len(operationKinds) == 0 {
		return MoneyDealingCapital{}, ErrNoOperationKinds
	}
	for _, k := range operationKinds {
		if !k.IsValid() {
			return MoneyDealingCapital{}, ErrInvalidOperationKind
		}
	}
	if int64(moneyAdvanced) > (math.MaxInt64-basisPoints/2)/generalRateBP {
		return MoneyDealingCapital{}, ErrMerchantAmountOverflow
	}
	profit := Pence(roundHalfUp(int64(moneyAdvanced)*generalRateBP, basisPoints))
	kinds := make([]MoneyOperationKind, len(operationKinds))
	copy(kinds, operationKinds)
	return MoneyDealingCapital{
		MoneyAdvanced:      moneyAdvanced,
		GeneralRateBP:      generalRateBP,
		OperationKinds:     kinds,
		MoneyDealingProfit: profit,
		NewValueCreated:    0,
	}, nil
}

// ── CashReserve ──────────────────────────────────────────────────────────────

// CashReserve is the pooled-reserve value object of Ch. 19. A reserve of means
// of purchase and payment is capital withdrawn from production. Money-dealing
// concentrates it: managed "for the capitalist class as a whole", the reserve
// funds "need not be as large" as if each capitalist managed his own, so the
// hoard is "reduced to its economic minimum". Pooling therefore shrinks the
// withdrawal and enlarges the capital effectively at work in production;
// the money-dealer creates no value by it, he economises a dead expense.
//
// Marx gives no figures: every magnitude built on this type in the tests is
// illustrative. Computed on demand, not persisted.
//
//	0 <= PooledReserve <= IndividualReserve <= CirculatingCapital, CirculatingCapital > 0
type CashReserve struct {
	CirculatingCapital Pence `json:"circulating_capital"` // capital the reserves are held against
	IndividualReserve  Pence `json:"individual_reserve"`  // sum of the reserves each capitalist would hold alone
	PooledReserve      Pence `json:"pooled_reserve"`      // the money-dealer's reserve for the class as a whole
}

// NewCashReserve builds and validates a CashReserve.
//
//	circulating <= 0 or any magnitude < 0       → ErrNegativeMagnitude
//	individual > circulating                    → ErrNegativeMagnitude (a reserve is part of the capital)
//	pooled > individual                         → ErrPooledReserveExceedsIndividual
func NewCashReserve(circulating, individual, pooled Pence) (CashReserve, error) {
	if circulating <= 0 || individual < 0 || pooled < 0 || individual > circulating {
		return CashReserve{}, ErrNegativeMagnitude
	}
	if pooled > individual {
		return CashReserve{}, ErrPooledReserveExceedsIndividual
	}
	return CashReserve{CirculatingCapital: circulating, IndividualReserve: individual, PooledReserve: pooled}, nil
}

// Saved is the reserve capital released to production by pooling:
// IndividualReserve − PooledReserve.
func (c CashReserve) Saved() Pence { return c.IndividualReserve - c.PooledReserve }

// WithdrawnShareBP is the share of the circulating capital still withdrawn from
// production as the pooled reserve, in basis points, rounded half up.
func (c CashReserve) WithdrawnShareBP() int64 {
	if int64(c.PooledReserve) > math.MaxInt64/basisPoints {
		return math.MaxInt64 // saturate rather than overflow the product
	}
	return roundHalfUp(int64(c.PooledReserve)*basisPoints, int64(c.CirculatingCapital))
}

// ── MoneyDealingCircuit ───────────────────────────────────────────────────────

// MoneyDealingCircuit is the value object for the money-dealer's M—M′ circuit.
// The money-dealer advances MoneyAdvanced and recovers MoneyReturned (which
// includes the money-dealing profit drawn from the general rate). The circuit
// is distinct from MerchantCircuit (M—C—M′): no commodity changes hands; the
// movement is purely monetary — M advances, M′ returns.
//
//	Profit() = MoneyReturned − MoneyAdvanced
//
// The circuit is valid only when MoneyReturned > MoneyAdvanced — i.e. the
// money-dealer extracts profit from the general pool of surplus-value.
// Computed on demand, not persisted.
type MoneyDealingCircuit struct {
	MoneyAdvanced Pence `json:"money_advanced"` // decimal pence; > 0
	MoneyReturned Pence `json:"money_returned"` // decimal pence; > MoneyAdvanced
}

// Profit is the money-dealer's gain: MoneyReturned − MoneyAdvanced.
func (c MoneyDealingCircuit) Profit() Pence { return c.MoneyReturned - c.MoneyAdvanced }

// NewMoneyDealingCircuit builds the money-dealer's M—M′ from the money
// advanced and the general rate of profit. M′ is the advance plus that rate on
// it: "the money-dealers' profit is nothing but a deduction from the
// surplus-value" (Ch. 19), apportioned by the general rate like any merchant's,
// so the circuit cannot state a gain of its own.
//
//	moneyAdvanced ≤ 0         → ErrNonPositiveMoney
//	generalRateBP ≤ 0         → ErrNonPositiveCapital
//	the sum leaves int64      → ErrMerchantAmountOverflow
//	the profit rounds to zero → ErrNoProfit
func NewMoneyDealingCircuit(moneyAdvanced Pence, generalRateBP int64) (MoneyDealingCircuit, error) {
	if moneyAdvanced <= 0 {
		return MoneyDealingCircuit{}, ErrNonPositiveMoney
	}
	if generalRateBP <= 0 {
		return MoneyDealingCircuit{}, ErrNonPositiveCapital
	}
	if int64(moneyAdvanced) > (math.MaxInt64-basisPoints/2)/generalRateBP {
		return MoneyDealingCircuit{}, ErrMerchantAmountOverflow
	}
	profit := Pence(roundHalfUp(int64(moneyAdvanced)*generalRateBP, basisPoints))
	if profit <= 0 {
		return MoneyDealingCircuit{}, ErrNoProfit
	}
	if profit > math.MaxInt64-moneyAdvanced {
		return MoneyDealingCircuit{}, ErrMerchantAmountOverflow
	}
	return MoneyDealingCircuit{
		MoneyAdvanced: moneyAdvanced,
		MoneyReturned: moneyAdvanced + profit,
	}, nil
}

// ── MoneyOperation ───────────────────────────────────────────────────────────

// MoneyOperation is a value object describing a single technical money
// operation performed by a money-dealer. It is used in API responses and
// tests to annotate the five kinds with human-readable descriptions; it is
// NOT persisted separately — operation kinds are stored as a JSON array
// in MoneyDealingCapital.OperationKinds.
type MoneyOperation struct {
	Kind        MoneyOperationKind `json:"kind"`        // 1–5
	Description string             `json:"description"` // human-readable
}

// NewMoneyOperation builds and validates a MoneyOperation.
// kind must satisfy IsValid() — otherwise ErrInvalidOperationKind is returned.
func NewMoneyOperation(kind MoneyOperationKind, description string) (MoneyOperation, error) {
	if !kind.IsValid() {
		return MoneyOperation{}, ErrInvalidOperationKind
	}
	return MoneyOperation{Kind: kind, Description: description}, nil
}
