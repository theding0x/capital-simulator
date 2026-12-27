// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 34 ("The Currency Principle and the Bank Acts of 1844 and 1845").
//
// The Currency School held that the total note issue should always move in step
// with the gold reserve — as gold flows out, notes contract; as gold flows in,
// notes expand. The Bank Act of 1844 institutionalised this doctrine by splitting
// the Bank of England into an Issue Department (notes 100 % backed beyond the
// fixed fiduciary limit) and a Banking Department (commercial lending). During
// crises of 1847 and 1857 the Act was suspended because mechanical contraction
// aggravated the crisis rather than curing it.
//
// Key concepts:
//   - BankActRegime distinguishes Pre-Act-1844, Act-1844-in-force, and Suspended.
//   - NoteIssueConstraint records the statutory limits: gold backing + fiduciary
//     limit = MaxNotes (the fiduciary limit is fixed by statute, the gold
//     backing is the variable metal reserve); NotesBeyondMax > 0 only when the
//     Act is suspended.
//   - CurrencyPrincipleAnalysis captures the empirical refutation: gold drains
//     correlate with high interest, not with high commodity prices.
//   - GoldDrain records a drain from the gold reserve, abroad or into domestic
//     circulation and hoards.
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 34 sentinel errors.
var (
	// ErrInvalidBankActRegime is returned when the regime is not one of the
	// three defined constants.
	ErrInvalidBankActRegime = errors.New("credit: invalid bank act regime")

	// ErrInvalidBankDepartment is returned when the department is not one of
	// the two defined constants.
	ErrInvalidBankDepartment = errors.New("credit: invalid bank department")

	// ErrNegativeGoldDrain is returned when the gold drain amount is negative.
	ErrNegativeGoldDrain = errors.New("credit: gold drain amount must be >= 0")

	// ErrGoldDrainMustNotCorrelate is returned when gold_drain_correlates_with_prices
	// is set to true — the empirical record refutes the Currency Principle claim.
	ErrGoldDrainMustNotCorrelate = errors.New("credit: gold drain must not correlate with commodity prices (empirically refuted)")

	// ErrNegativeNotesBeyondMax is returned when notes_beyond_max < 0.
	ErrNegativeNotesBeyondMax = errors.New("credit: notes_beyond_max must be >= 0")

	// ErrNotesBeyondMaxWithoutSuspension is returned when notes_beyond_max > 0 under
	// a regime other than RegimeSuspended: since 1844 the circulation of notes
	// reached the authorised maximum only under suspension of the Act.
	ErrNotesBeyondMaxWithoutSuspension = errors.New("credit: notes_beyond_max > 0 requires the suspended regime")
)

// ErrNoStatutoryMaximum is returned when a pre-1844 constraint carries a
// fiduciary limit or an excess over a maximum: there was none.
var ErrNoStatutoryMaximum = errors.New("credit: before the Act of 1844 there was no statutory maximum; unbacked_limit and notes_beyond_max must be 0")

// ── BankActRegime ────────────────────────────────────────────────────────────

// BankActRegime classifies the legal framework governing the Bank of England's
// note issue at a given moment.
type BankActRegime int

const (
	// RegimePreAct1844 is the period before the Bank Charter Act 1844.
	RegimePreAct1844 BankActRegime = 1
	// RegimeAct1844 is the normal operation of the Bank Charter Act 1844.
	RegimeAct1844 BankActRegime = 2
	// RegimeSuspended is the period when the Act has been suspended by Treasury
	// letter (crises of 1847 and 1857).
	RegimeSuspended BankActRegime = 3
)

// IsValid reports whether r is a defined BankActRegime constant.
func (r BankActRegime) IsValid() bool { return r >= 1 && r <= 3 }

// ── BankDepartment ───────────────────────────────────────────────────────────

// BankDepartment identifies which half of the Bank of England is being referred
// to after the 1844 Act split the institution.
type BankDepartment int

const (
	// DeptIssue is the Issue Department — responsible for note issue backed by gold.
	DeptIssue BankDepartment = 1
	// DeptBanking is the Banking Department — responsible for commercial lending.
	DeptBanking BankDepartment = 2
)

// IsValid reports whether d is a defined BankDepartment constant.
func (d BankDepartment) IsValid() bool { return d >= 1 && d <= 2 }

// ── NoteIssueConstraintID ────────────────────────────────────────────────────

// NoteIssueConstraintID identifies a persisted NoteIssueConstraint.
// 96-bit hex from crypto/rand.
type NoteIssueConstraintID string

// NewNoteIssueConstraintID returns a fresh random NoteIssueConstraintID.
func NewNoteIssueConstraintID() NoteIssueConstraintID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return NoteIssueConstraintID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty NoteIssueConstraintID.
func (id NoteIssueConstraintID) IsZero() bool { return id == "" }

// ── NoteIssueConstraint ──────────────────────────────────────────────────────

// NoteIssueConstraint is the persisted entity for a note-issue regime (Vol. III
// Ch. 34). Since 1844 MaxNotes is derived as GoldBacking + UnbackedLimit; before
// the Act "there was no limit put upon the issue", so MaxNotes is 0 and means
// none (see StatutoryMaximum). NotesBeyondMax > 0 only when the Act is suspended. GoldBacking
// is the metal reserve in the vaults of the Bank, a variable, not a constant.
//
// Units: every money field (MaxNotes, GoldBacking, UnbackedLimit,
// NotesBeyondMax) is decimal pence, 100 per pound sterling (£14,475,000 =
// 1 447 500 000).
//
// Invariants:
//
//	Regime.IsValid()
//	MaxNotes == GoldBacking + UnbackedLimit, or 0 under RegimePreAct1844
//	RegimePreAct1844 → UnbackedLimit == 0
//	NotesBeyondMax >= 0
//	NotesBeyondMax > 0 → Regime == RegimeSuspended
type NoteIssueConstraint struct {
	ID             NoteIssueConstraintID `json:"id"`
	Name           string                `json:"name"`
	Regime         BankActRegime         `json:"regime"`
	MaxNotes       decpence.Pence        `json:"max_notes"`        // decimal pence
	GoldBacking    decpence.Pence        `json:"gold_backing"`     // decimal pence
	UnbackedLimit  decpence.Pence        `json:"unbacked_limit"`   // decimal pence
	NotesBeyondMax decpence.Pence        `json:"notes_beyond_max"` // decimal pence
	Description    string                `json:"description"`
	CreatedAt      time.Time             `json:"created_at"`
}

// NewNoteIssueConstraint constructs a NoteIssueConstraint, computing MaxNotes
// as GoldBacking + UnbackedLimit. ID and CreatedAt are left zero — the store
// assigns them.
//
//	!regime.IsValid()                                   → ErrInvalidBankActRegime
//	notesBeyondMax < 0                                  → ErrNegativeNotesBeyondMax
//	regime == RegimePreAct1844 with a limit or excess   → ErrNoStatutoryMaximum
//	notesBeyondMax > 0 && regime != RegimeSuspended     → ErrNotesBeyondMaxWithoutSuspension
//
// Fixtures (Marx, Vol. III Ch. 35): in November 1857 the legal maximum was
// £14,475,000 "plus the amount of metal reserve in the vaults of the Bank", and
// from 13 to 30 November a daily average of £488,830 above it was circulating
// (unbackedLimit=1 447 500 000, notesBeyondMax=48 883 000 decimal pence). The
// £14m of the founding Act is the fiduciary limit, not a gold stock; the gold
// backing of the fixtures is illustrative.
func NewNoteIssueConstraint(name string, regime BankActRegime, goldBacking, unbackedLimit, notesBeyondMax decpence.Pence, description string) (NoteIssueConstraint, error) {
	if !regime.IsValid() {
		return NoteIssueConstraint{}, ErrInvalidBankActRegime
	}
	if notesBeyondMax < 0 {
		return NoteIssueConstraint{}, ErrNegativeNotesBeyondMax
	}
	maxNotes := goldBacking + unbackedLimit
	if regime == RegimePreAct1844 {
		if unbackedLimit != 0 || notesBeyondMax != 0 {
			return NoteIssueConstraint{}, ErrNoStatutoryMaximum
		}
		maxNotes = 0
	}
	if notesBeyondMax > 0 && regime != RegimeSuspended {
		return NoteIssueConstraint{}, ErrNotesBeyondMaxWithoutSuspension
	}
	return NoteIssueConstraint{
		Name:           name,
		Regime:         regime,
		MaxNotes:       maxNotes,
		GoldBacking:    goldBacking,
		UnbackedLimit:  unbackedLimit,
		NotesBeyondMax: notesBeyondMax,
		Description:    description,
	}, nil
}

// StatutoryMaximum returns the legal maximum of the note issue; ok is false
// before the Act of 1844, when there was none.
func (n NoteIssueConstraint) StatutoryMaximum() (maximum decpence.Pence, ok bool) {
	if n.Regime == RegimePreAct1844 {
		return 0, false
	}
	return n.MaxNotes, true
}

// ── IssueAccount ─────────────────────────────────────────────────────────────

var (
	// ErrInvalidIssueAccount is returned for negative amounts or more notes in
	// circulation than may be issued.
	ErrInvalidIssueAccount = errors.New("credit: issue account needs non-negative amounts and notes_in_circulation <= unbacked_limit + metal_reserve")

	// ErrDrainExceedsMetal is returned when a drain is larger than the metal.
	ErrDrainExceedsMetal = errors.New("credit: gold drain exceeds the metal reserve")

	// ErrBankingReserveExhausted is returned when a drain destroys more notes
	// than the banking department holds, though metal remains in the issue
	// department.
	ErrBankingReserveExhausted = errors.New("credit: banking department reserve exhausted while the issue department still holds metal")
)

// IssueAccount is the Bank of England under the Act of 1844 as Ch. 29 and Ch. 34
// describe it: the issue department may issue UnbackedLimit plus MetalReserve in
// notes, and the banking department's reserve is what is not in circulation. A
// value type, never persisted.
type IssueAccount struct {
	UnbackedLimit      decpence.Pence `json:"unbacked_limit"`
	MetalReserve       decpence.Pence `json:"metal_reserve"`
	NotesInCirculation decpence.Pence `json:"notes_in_circulation"`
}

// NewIssueAccount builds and validates an IssueAccount.
func NewIssueAccount(unbackedLimit, metalReserve, notesInCirculation decpence.Pence) (IssueAccount, error) {
	a := IssueAccount{UnbackedLimit: unbackedLimit, MetalReserve: metalReserve, NotesInCirculation: notesInCirculation}
	if unbackedLimit < 0 || metalReserve < 0 || notesInCirculation < 0 || notesInCirculation > a.NotesIssuable() {
		return IssueAccount{}, ErrInvalidIssueAccount
	}
	return a, nil
}

// NotesIssuable is the legal maximum: UnbackedLimit + MetalReserve.
func (a IssueAccount) NotesIssuable() decpence.Pence { return a.UnbackedLimit + a.MetalReserve }

// BankingReserve is the notes issuable over and above those in circulation.
func (a IssueAccount) BankingReserve() decpence.Pence {
	return a.NotesIssuable() - a.NotesInCirculation
}

// Drain takes gold out of the Bank. "for every five pounds in gold which leave
// the bank treasury, a five-pound note returns to the issue department and is
// destroyed" (Ch. 34), so the maximum falls pound for pound and, as in Marx's
// Ch. 29 example, the fall comes out of the banking department's reserve.
func (a IssueAccount) Drain(d GoldDrain) (IssueAccount, error) {
	switch {
	case d.Amount < 0:
		return IssueAccount{}, ErrNegativeGoldDrain
	case d.Amount > a.MetalReserve:
		return IssueAccount{}, ErrDrainExceedsMetal
	case d.Amount > a.BankingReserve():
		return IssueAccount{}, ErrBankingReserveExhausted
	}
	a.MetalReserve -= d.Amount
	return a, nil
}

// ── CurrencyPrincipleAnalysisID ──────────────────────────────────────────────

// CurrencyPrincipleAnalysisID identifies a CurrencyPrincipleAnalysis.
type CurrencyPrincipleAnalysisID string

// NewCurrencyPrincipleAnalysisID returns a fresh random CurrencyPrincipleAnalysisID.
func NewCurrencyPrincipleAnalysisID() CurrencyPrincipleAnalysisID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return CurrencyPrincipleAnalysisID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CurrencyPrincipleAnalysisID.
func (id CurrencyPrincipleAnalysisID) IsZero() bool { return id == "" }

// ── CurrencyPrincipleAnalysis ────────────────────────────────────────────────

// CurrencyPrincipleAnalysis is a value type (not persisted independently) that
// captures the empirical test of the Currency Principle. Marx's evidence shows
// gold drains correlate with high interest, not with high commodity prices —
// refuting the Currency School's mechanical quantity-theory claim.
//
// Invariant: GoldDrainCorrelatesWithPrices is always false (forced by constructor).
type CurrencyPrincipleAnalysis struct {
	ID                            CurrencyPrincipleAnalysisID `json:"id"`
	GoldReserveChange             decpence.Pence              `json:"gold_reserve_change"` // decimal pence
	CommodityPriceChange          int64                       `json:"commodity_price_change"`
	InterestRateChange            int64                       `json:"interest_rate_change"`
	GoldDrainCorrelatesWithPrices bool                        `json:"gold_drain_correlates_with_prices"`
	Description                   string                      `json:"description"`
}

// NewCurrencyPrincipleAnalysis builds a CurrencyPrincipleAnalysis. The
// goldDrainCorrelatesWithPrices flag must be false — the empirical record
// refutes the Currency Principle's claim.
//
//	goldDrainCorrelatesWithPrices == true → ErrGoldDrainMustNotCorrelate
func NewCurrencyPrincipleAnalysis(goldReserveChange decpence.Pence, commodityPriceChange, interestRateChange int64, goldDrainCorrelatesWithPrices bool, description string) (CurrencyPrincipleAnalysis, error) {
	if goldDrainCorrelatesWithPrices {
		return CurrencyPrincipleAnalysis{}, ErrGoldDrainMustNotCorrelate
	}
	return CurrencyPrincipleAnalysis{
		GoldReserveChange:             goldReserveChange,
		CommodityPriceChange:          commodityPriceChange,
		InterestRateChange:            interestRateChange,
		GoldDrainCorrelatesWithPrices: false,
		Description:                   description,
	}, nil
}

// InterestRunsCounterToGold reports whether the record shows the positive law
// Ch. 34 draws from Hubbard: "a decrease in the quantity of gold raises only
// the interest rate, whereas an increase in the quantity of gold lowers the
// interest rate". A record with no movement in either shows nothing.
func (a CurrencyPrincipleAnalysis) InterestRunsCounterToGold() bool {
	return (a.GoldReserveChange < 0 && a.InterestRateChange > 0) ||
		(a.GoldReserveChange > 0 && a.InterestRateChange < 0)
}

// ── GoldDrain ────────────────────────────────────────────────────────────────

// GoldDrain is a value type (not persisted independently) recording an outflow
// from the gold reserve: abroad (IsExport == true) or for domestic purposes
// (IsExport == false). Ch. 34 faults the 1844 legislation for making no
// "distinction between a drain of gold abroad or for domestic purposes,
// although it goes without saying that their effects are quite different". An
// inflow is not a drain and is not recorded here.
//
// Invariant: Amount >= 0.
type GoldDrain struct {
	Amount      decpence.Pence `json:"amount"` // decimal pence
	IsExport    bool           `json:"is_export"`
	Description string         `json:"description"`
}

// NewGoldDrain builds and validates a GoldDrain.
//
//	amount < 0 → ErrNegativeGoldDrain
func NewGoldDrain(amount decpence.Pence, isExport bool, description string) (GoldDrain, error) {
	if amount < 0 {
		return GoldDrain{}, ErrNegativeGoldDrain
	}
	return GoldDrain{
		Amount:      amount,
		IsExport:    isExport,
		Description: description,
	}, nil
}
