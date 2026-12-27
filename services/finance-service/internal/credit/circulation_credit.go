// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 33 ("The Medium of Circulation in the Credit System").
//
// In a developed credit system the bulk of commercial transactions are settled
// by the mere crossing-out of claims — bills cancel against bills in the
// clearing house, and only the net balance requires actual money: money
// functions "as a means of payment for merely settling balances". The same
// banknote circulates many times in a day, so the effective money supply is
// actual notes × velocity. Currency is needed in full only when credit
// collapses into crisis, at which point the payment system seizes.
//
// Key invariants:
//   - ClearingHouseSettlement.MoneyUsed <= TotalClaims (clearing always saves money).
//   - ClearingHouseSettlement.NetBalance == MoneyUsed (the balance settled in
//     money); CancelledClaims() == TotalClaims - MoneyUsed (R-e5fa4d).
//   - CurrencyVelocity.Velocity >= 1 (notes circulate at least once).
//   - CreditContraction.Phase.IsValid().
//   - If Phase == PhaseCrisis, CausesPaymentCrisis is forced true.
//   - If Phase != PhaseCrisis, CausesPaymentCrisis must be false.
//   - EffectiveMoneySupply.Amount == ActualNotesAmount * Velocity.
//   - EffectiveMoneySupply.Velocity >= 1.
//
// IndustrialCyclePhase, PhaseCrisis, and ErrInvalidCyclePhase are reused from
// rate_of_interest.go (Ch. 22) — they are not redeclared here.
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 33 sentinel errors.
var (
	// ErrMoneyUsedExceedsClaims is returned when money_used > total_claims.
	ErrMoneyUsedExceedsClaims = errors.New("credit: money_used must be <= total_claims")

	// ErrVelocityTooLow is returned when velocity < 1.
	ErrVelocityTooLow = errors.New("credit: velocity must be >= 1")

	// ErrCrisisMustCausePaymentCrisis is returned when a non-crisis phase is
	// submitted with causes_payment_crisis == true.
	ErrCrisisMustCausePaymentCrisis = errors.New("credit: phase crisis must cause payment crisis")
)

// ── The law of note circulation ──────────────────────────────────────────────
//
// "the mass of actual circulating money, assuming the velocity of circulation
// and economy of payments as given, is determined by the prices of commodities
// and the quantity of transactions. The same law governs the circulation of
// notes." Convertible notes cannot be increased at will: "every superfluous note
// wends its way back immediately to the issuer". Nor do they follow the gold
// reserve: Kinnear (quoted in the chapter) gives notes of £20,900,000 and
// bullion of £16,273,000 on 18 September 1846, and £20,815,000 and £10,246,000
// on 5 April 1847.

// ErrNegativeSumOfPrices is returned when the sum of prices is negative.
var ErrNegativeSumOfPrices = errors.New("credit: sum_of_prices must be >= 0")

// RequiredCirculation is the money that the transactions call for: the sum of
// the prices to be paid in it divided by its velocity, rounded half up.
func RequiredCirculation(sumOfPrices decpence.Pence, velocity int64) (decpence.Pence, error) {
	if velocity < 1 {
		return 0, ErrVelocityTooLow
	}
	if sumOfPrices < 0 {
		return 0, ErrNegativeSumOfPrices
	}
	v := decpence.Pence(velocity)
	q, r := sumOfPrices/v, sumOfPrices%v
	if r >= v-r {
		q++
	}
	return q, nil
}

// Reflux splits an issue of convertible notes into what stays in circulation and
// what returns to the issuer.
func Reflux(issued, required decpence.Pence) (inCirculation, returned decpence.Pence) {
	if issued <= required {
		return issued, 0
	}
	return required, issued - required
}

// ── ClearingHouseSettlementID ────────────────────────────────────────────────

// ClearingHouseSettlementID identifies a persisted ClearingHouseSettlement.
// 96-bit hex from crypto/rand, matching every other domain ID in the simulator.
type ClearingHouseSettlementID string

// NewClearingHouseSettlementID returns a fresh random ClearingHouseSettlementID.
func NewClearingHouseSettlementID() ClearingHouseSettlementID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return ClearingHouseSettlementID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty ClearingHouseSettlementID.
func (id ClearingHouseSettlementID) IsZero() bool { return id == "" }

// ── ClearingHouseSettlement ──────────────────────────────────────────────────

// ClearingHouseSettlement is the persisted entity for a clearing-house
// settlement operation (Vol. III Ch. 33). Bills of exchange cancel against one
// another; only the net balance requires actual money. TotalClaims is the gross
// sum of mutual claims; MoneyUsed is the coin or notes actually transferred;
// NetBalance is the balance that remains after the mutual claims have been set
// off, and is settled in money, so NetBalance == MoneyUsed. What was crossed out
// is CancelledClaims() == TotalClaims - MoneyUsed, derived and never stored.
// The text adds that on 8 June 1854 the private bankers of London admitted the
// joint-stock banks to the clearing house, the final clearing being adjusted at
// the Bank of England; the figures below are illustrative, none occurs in Ch. 33.
//
// Invariants:
//
//	MoneyUsed <= TotalClaims
//	NetBalance == MoneyUsed
type ClearingHouseSettlement struct {
	ID          ClearingHouseSettlementID `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	TotalClaims decpence.Pence            `json:"total_claims"` // decimal pence; gross mutual claims
	MoneyUsed   decpence.Pence            `json:"money_used"`   // decimal pence; actual money transferred
	NetBalance  decpence.Pence            `json:"net_balance"`  // decimal pence; the balance settled in money == MoneyUsed
	CreatedAt   time.Time                 `json:"created_at"`
}

// NewClearingHouseSettlement constructs a ClearingHouseSettlement, enforcing
// invariants. ID and CreatedAt are left zero — the store assigns them.
//
//	moneyUsed > totalClaims → ErrMoneyUsedExceedsClaims
//
// Illustrative fixture (no figures occur in Ch. 33): claims of £150m cancel
// against one another and only £10m, the balance, is settled in money.
func NewClearingHouseSettlement(name, description string, totalClaims, moneyUsed decpence.Pence) (ClearingHouseSettlement, error) {
	if moneyUsed > totalClaims {
		return ClearingHouseSettlement{}, ErrMoneyUsedExceedsClaims
	}
	return ClearingHouseSettlement{
		Name:        name,
		Description: description,
		TotalClaims: totalClaims,
		MoneyUsed:   moneyUsed,
		NetBalance:  moneyUsed,
	}, nil
}

// CancelledClaims is the part of TotalClaims that was crossed out against
// counter-claims and needed no money: TotalClaims - MoneyUsed.
func (s ClearingHouseSettlement) CancelledClaims() decpence.Pence {
	return s.TotalClaims - s.MoneyUsed
}

// ── CurrencyVelocityID ───────────────────────────────────────────────────────

// CurrencyVelocityID identifies a CurrencyVelocity. It is a value type — not
// persisted — but carries an ID for referencing.
type CurrencyVelocityID string

// NewCurrencyVelocityID returns a fresh random CurrencyVelocityID.
func NewCurrencyVelocityID() CurrencyVelocityID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return CurrencyVelocityID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CurrencyVelocityID.
func (id CurrencyVelocityID) IsZero() bool { return id == "" }

// ── CurrencyVelocity ─────────────────────────────────────────────────────────

// CurrencyVelocity is the value type for the number of times a banknote
// circulates in a given period. A value type — not persisted independently.
//
// Invariant: Velocity >= 1.
type CurrencyVelocity struct {
	ID          CurrencyVelocityID `json:"id"`
	Velocity    int64              `json:"velocity"` // times per period; >= 1
	Description string             `json:"description"`
}

// NewCurrencyVelocity builds and validates a CurrencyVelocity. The ID is left
// zero; callers may assign one with NewCurrencyVelocityID.
//
//	velocity < 1 → ErrVelocityTooLow
//
// Fixtures (Marx, Vol. III Ch. 33): a single piece of money can effect only five
// moves by actual purchases and sales; through four credit operations among
// A..F (deposit, discounting, deposit, discounting) it performs "five purchases
// successively in the given period". A £500 note passes from A to B, to B's
// banker, to C, to C's bank and to the bill-broker within one day.
func NewCurrencyVelocity(velocity int64, description string) (CurrencyVelocity, error) {
	if velocity < 1 {
		return CurrencyVelocity{}, ErrVelocityTooLow
	}
	return CurrencyVelocity{
		Velocity:    velocity,
		Description: description,
	}, nil
}

// ── CreditContractionID ──────────────────────────────────────────────────────

// CreditContractionID identifies a CreditContraction. It is a value type — not
// persisted — but carries an ID for referencing.
type CreditContractionID string

// NewCreditContractionID returns a fresh random CreditContractionID.
func NewCreditContractionID() CreditContractionID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return CreditContractionID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CreditContractionID.
func (id CreditContractionID) IsZero() bool { return id == "" }

// ── CreditContraction ────────────────────────────────────────────────────────

// CreditContraction records a phase of the industrial cycle and whether that
// phase causes a payment crisis — a seizure of the payment system when credit
// collapses. In a crisis (PhaseCrisis) a payment crisis is inevitable and
// CausesPaymentCrisis is forced to true. A value type — not persisted.
//
// Invariants:
//
//	Phase.IsValid()
//	Phase == PhaseCrisis → CausesPaymentCrisis == true (forced)
//	Phase != PhaseCrisis → CausesPaymentCrisis must be false
type CreditContraction struct {
	ID                  CreditContractionID  `json:"id"`
	Phase               IndustrialCyclePhase `json:"phase"`
	CausesPaymentCrisis bool                 `json:"causes_payment_crisis"`
}

// NewCreditContraction builds and validates a CreditContraction. The ID is left
// zero; callers may assign one with NewCreditContractionID.
//
//	!phase.IsValid()                          → ErrInvalidCyclePhase
//	phase == PhaseCrisis                      → forces CausesPaymentCrisis = true
//	phase != PhaseCrisis && causesPaymentCrisis → ErrCrisisMustCausePaymentCrisis
//
// Fixture (Marx, Vol. III Ch. 33): crisis phase — the payment system seizes;
// bills of exchange are dishonoured; everyone demands actual coin.
func NewCreditContraction(phase IndustrialCyclePhase, causesPaymentCrisis bool) (CreditContraction, error) {
	if !phase.IsValid() {
		return CreditContraction{}, ErrInvalidCyclePhase
	}
	if phase == PhaseCrisis {
		causesPaymentCrisis = true
	} else if causesPaymentCrisis {
		return CreditContraction{}, ErrCrisisMustCausePaymentCrisis
	}
	return CreditContraction{
		Phase:               phase,
		CausesPaymentCrisis: causesPaymentCrisis,
	}, nil
}

// ── EffectiveMoneySupply ─────────────────────────────────────────────────────

// EffectiveMoneySupply is the compute-only (not persisted) value type for the
// payments a given stock of notes performs at a given velocity. It is not a
// supply the banks can set: the notes held in circulation are fixed by
// RequiredCirculation.
//
//	Amount = ActualNotesAmount * Velocity
//
// Invariant: Velocity >= 1.
type EffectiveMoneySupply struct {
	ActualNotesAmount decpence.Pence `json:"actual_notes_amount"` // decimal pence
	Velocity          int64          `json:"velocity"`            // >= 1
	Amount            decpence.Pence `json:"amount"`              // decimal pence; == ActualNotesAmount * Velocity
}

// NewEffectiveMoneySupply computes the effective money supply. Not persisted —
// stateless compute only.
//
//	velocity < 1 → ErrVelocityTooLow
//
// Fixture (Marx, Vol. III Ch. 33): a 500-pound note passes on the same day from
// A to B, to B's banker, to C, to C's bank and to the bill-broker, and the text
// breaks off at "etc." Five transfers are listed in that one day; the £2 500
// (velocity 5 x £500) is this model's derived figure, not one Marx states.
func NewEffectiveMoneySupply(actualNotesAmount decpence.Pence, velocity int64) (EffectiveMoneySupply, error) {
	if velocity < 1 {
		return EffectiveMoneySupply{}, ErrVelocityTooLow
	}
	return EffectiveMoneySupply{
		ActualNotesAmount: actualNotesAmount,
		Velocity:          velocity,
		Amount:            actualNotesAmount * decpence.Pence(velocity),
	}, nil
}
