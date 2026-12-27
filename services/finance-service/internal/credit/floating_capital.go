// Package credit implements Capital Vol. III, Part V.
// This file covers Ch. 31 ("Money-Capital and Real Capital. II (Continuation)").
//
// Marx treats two transformations: of money into loan capital (section 1), and
// of capital or revenue into money that becomes loan capital (section 2). The
// first has two cases, since section 2 sets aside both "a stoppage in the flow
// of commercial credit" and "an economy" in the circulating medium or reserve.
// That gives four sources here, each with its own relation to real accumulation
// (case 1 is split between the stagnation and the improvement):
//
//  1. Industrial capital that has fallen idle: money lying fallow after a crisis.
//     This source is INVERSELY related to real accumulation: it swells precisely
//     when production stagnates and capital cannot find productive employment.
//
//  3. The technique of banking: its expansion and concentration, and the saving
//     in the circulation reserve and in private reserves of means of payment.
//     Loan capital grows "without any actual accumulation" (Ch. 31); it "does not
//     indicate a growth in productive capital" (Ch. 30, of the Ipswich deposits).
//     It is neither inverse to real accumulation nor a sign of it. (Numbered 3
//     because 1 and 2 are stored values.)
//
//  4. The surplus in the improvement after a crisis, when idle loan capital is
//     already being drawn into use at a very low rate: it "accompanies" the
//     renewed expansion "but is not its cause".
//
//  2. The transformation of capital or revenue into money that then becomes loan
//     capital. This ACCOMPANIES real accumulation: as the reproduction process
//     expands, a growing stream of surplus-value and revenue is momentarily
//     converted into money on its way to fresh investment, and a part is lent.
//
// Bill-brokers (Lombard Street) redistribute the surplus deposits of agricultural
// districts — money that sits idle in country banks — to the manufacturing
// centres by rediscounting bills. The mass of loanable capital is NOT the same as
// the quantity of currency: the same £20 lent five times over performs £100 of
// loan-capital service. Velocity multiplies a fixed mass of money into a far
// larger mass of loan capital. Lending alone does not create that mass: the
// money must also have served, between the loans, as a means of purchase or
// payment, otherwise the repeated lendings are "only five claims of £20 each".
//
// Key invariants:
//   - FloatingCapital.Amount >= 0 (decimal pence).
//   - FloatingCapital.Source ∈ {1,2,3,4} (FloatingCapitalSource.IsValid()).
//   - LoanCapitalVelocity.TimesLent >= 1.
//   - LoanCapitalVelocity.InterveningPurchases >= TimesLent - 1 (lending alone
//     creates no loan capital; R-5cddf5).
//   - LoanCapitalVelocity.LoanCapitalCreated == MoneyAmount × TimesLent (the
//     constructor computes it so the invariant always holds).
//   - CirculationReserveSaving.Amount >= 0 (decimal pence).
package credit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Ch. 31 sentinel errors.
var (
	// ErrNegativeFloatingAmount is returned when floating_capital.amount < 0.
	ErrNegativeFloatingAmount = errors.New("credit: floating-capital amount must be >= 0")

	// ErrInvalidFloatingSource is returned when floating_capital.source is not a
	// valid FloatingCapitalSource.
	ErrInvalidFloatingSource = errors.New("credit: invalid floating-capital source")

	// ErrTimesLentTooLow is returned when loan_capital_velocity.times_lent < 1.
	ErrTimesLentTooLow = errors.New("credit: times_lent must be >= 1")

	// ErrNegativeMoneyAmount is returned when loan_capital_velocity.money_amount < 0.
	ErrNegativeMoneyAmount = errors.New("credit: velocity money_amount must be >= 0")

	// ErrLendingWithoutPurchases is returned when the repeated lendings are not
	// interleaved with enough purchases or payments: intervening_purchases <
	// times_lent - 1. Such lendings are only claims, not loan capital.
	ErrLendingWithoutPurchases = errors.New("credit: lending alone creates no loan capital; the money must also serve as a means of purchase or payment between the loans (intervening_purchases >= times_lent - 1)")

	// ErrLoanCapitalOverflow is returned when money_amount x times_lent overflows int64.
	ErrLoanCapitalOverflow = errors.New("credit: money_amount x times_lent overflows int64")

	// ErrNegativeReserveSaving is returned when circulation_reserve_saving.amount < 0.
	ErrNegativeReserveSaving = errors.New("credit: reserve-saving amount must be >= 0")
)

// ── FloatingCapitalSource ──────────────────────────────────────────────────────

// FloatingCapitalSource names which of the chapter's channels a parcel of
// loanable money-capital flows through.
type FloatingCapitalSource int

const (
	// SourceSimpleTransformation is the simple transformation of money into loan
	// capital where industrial capital has fallen idle in the stagnation after a
	// crisis.
	// INVERSELY related to real accumulation.
	SourceSimpleTransformation FloatingCapitalSource = 1
	// SourceCapitalRevenueConversion is the transformation of capital or revenue
	// into money that becomes loan capital. ACCOMPANIES real accumulation.
	SourceCapitalRevenueConversion FloatingCapitalSource = 2
	// SourceBankingTechnique is the transformation of money into loan capital "by
	// mere technical means such as an expansion and concentration of the banking
	// system" and a saving in reserves: former hoards become deposits. Growth
	// WITHOUT real accumulation.
	SourceBankingTechnique FloatingCapitalSource = 3
	// SourceImprovementSurplus is the surplus of loan capital when the
	// improvement begins: it coincides with renewed expansion and accompanies
	// it without being its cause.
	SourceImprovementSurplus FloatingCapitalSource = 4
)

// IsValid reports whether s is one of the recognised sources.
func (s FloatingCapitalSource) IsValid() bool {
	switch s {
	case SourceSimpleTransformation, SourceCapitalRevenueConversion, SourceBankingTechnique,
		SourceImprovementSurplus:
		return true
	default:
		return false
	}
}

// ── LoanCapitalVelocityID ──────────────────────────────────────────────────────

// LoanCapitalVelocityID identifies a LoanCapitalVelocity. The velocity is a value
// type embedded in FloatingCapital and is never persisted independently, but it
// carries an ID so it can be referenced like the other domain types.
type LoanCapitalVelocityID string

// NewLoanCapitalVelocityID returns a fresh random LoanCapitalVelocityID.
func NewLoanCapitalVelocityID() LoanCapitalVelocityID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return LoanCapitalVelocityID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty LoanCapitalVelocityID.
func (id LoanCapitalVelocityID) IsZero() bool { return id == "" }

// ── LoanCapitalVelocity ────────────────────────────────────────────────────────

// LoanCapitalVelocity captures Marx's point that the mass of loanable capital is
// not the quantity of currency: the same money, lent repeatedly, performs a far
// larger mass of loan-capital service. The same £20 lent five times over is £100
// of loan capital, but only if the £20 also served "at least four times as a
// means of purchase or payment" in between; without those purchases there are
// merely five claims of £20 each, not a capital of £100 (Ch. 31). The form of
// loan capital thus presupposes the content of reproduction: the lendings are
// capital only as the converted form of commodity-capital. Persisted as part of
// FloatingCapital.
//
// Invariant:
//
//	TimesLent >= 1
//	InterveningPurchases >= TimesLent - 1
//	LoanCapitalCreated == MoneyAmount × TimesLent
type LoanCapitalVelocity struct {
	MoneyAmount          decpence.Pence `json:"money_amount"`          // decimal pence; >= 0; the stock of money lent
	TimesLent            int64          `json:"times_lent"`            // >= 1
	InterveningPurchases int64          `json:"intervening_purchases"` // >= TimesLent - 1; purchases or payments between the loans
	LoanCapitalCreated   decpence.Pence `json:"loan_capital_created"`  // decimal pence; = MoneyAmount × TimesLent
}

// NewLoanCapitalVelocity builds and validates a LoanCapitalVelocity, computing
// LoanCapitalCreated = moneyAmount × timesLent so the invariant always holds.
//
//	timesLent < 1                          → ErrTimesLentTooLow
//	moneyAmount < 0                        → ErrNegativeMoneyAmount
//	interveningPurchases < timesLent - 1   → ErrLendingWithoutPurchases
//	moneyAmount × timesLent > MaxInt64     → ErrLoanCapitalOverflow
//
// Fixture (Marx, Vol. III Ch. 31): £20 lent 5 times, having served four times
// as a means of purchase or payment → £100 of loan capital (moneyAmount=2000,
// timesLent=5, interveningPurchases=4, LoanCapitalCreated=10000).
func NewLoanCapitalVelocity(moneyAmount decpence.Pence, timesLent, interveningPurchases int64) (LoanCapitalVelocity, error) {
	if timesLent < 1 {
		return LoanCapitalVelocity{}, ErrTimesLentTooLow
	}
	if moneyAmount < 0 {
		return LoanCapitalVelocity{}, ErrNegativeMoneyAmount
	}
	if interveningPurchases < timesLent-1 {
		return LoanCapitalVelocity{}, ErrLendingWithoutPurchases
	}
	if int64(moneyAmount) > math.MaxInt64/timesLent {
		return LoanCapitalVelocity{}, ErrLoanCapitalOverflow
	}
	return LoanCapitalVelocity{
		MoneyAmount:          moneyAmount,
		TimesLent:            timesLent,
		InterveningPurchases: interveningPurchases,
		LoanCapitalCreated:   moneyAmount * decpence.Pence(timesLent),
	}, nil
}

// ClaimsOnly returns the sum of the repeated lendings that are not loan capital
// because too few purchases intervened: the full lent total when
// interveningPurchases < timesLent - 1, otherwise zero. It is the amount that
// remains "only claims" (R-5cddf5); NewLoanCapitalVelocity rejects such input.
func ClaimsOnly(moneyAmount decpence.Pence, timesLent, interveningPurchases int64) decpence.Pence {
	if timesLent < 1 || interveningPurchases >= timesLent-1 {
		return 0
	}
	if int64(moneyAmount) > math.MaxInt64/timesLent {
		return math.MaxInt64 // saturate rather than overflow the product
	}
	return moneyAmount * decpence.Pence(timesLent)
}

// ── BankReserve ────────────────────────────────────────────────────────────────

// BankReserve is the metal reserve of a bank set against its deposits. Marx
// cites the Bank of England on 12 November 1857, the day the Bank Act of 1844
// was suspended: "the entire reserve of the Bank of England was only £580,751"
// against deposits of £22,500,000. A value type, never persisted; the matching
// seed row records the deposits as a FloatingCapital parcel.
type BankReserve struct {
	MetalReserve  decpence.Pence `json:"metal_reserve"`  // decimal pence; >= 0
	TotalDeposits decpence.Pence `json:"total_deposits"` // decimal pence; > 0
}

// ErrInvalidBankReserve is returned when MetalReserve < 0 or TotalDeposits <= 0.
var ErrInvalidBankReserve = errors.New("credit: bank reserve requires metal_reserve >= 0 and total_deposits > 0")

// NewBankReserve builds and validates a BankReserve.
func NewBankReserve(metalReserve, totalDeposits decpence.Pence) (BankReserve, error) {
	if metalReserve < 0 || totalDeposits <= 0 {
		return BankReserve{}, ErrInvalidBankReserve
	}
	return BankReserve{MetalReserve: metalReserve, TotalDeposits: totalDeposits}, nil
}

// ReserveRatioBP is the reserve as basis points of deposits, rounded half up.
// Nov 1857: 58,075,100 / 2,250,000,000 → 258 bp (about 2.6 per cent).
func (b BankReserve) ReserveRatioBP() int64 {
	if b.MetalReserve > math.MaxInt64/10000 {
		return math.MaxInt64
	}
	return int64((b.MetalReserve*10000 + b.TotalDeposits/2) / b.TotalDeposits)
}

// ── CirculationReserveSaving ───────────────────────────────────────────────────

// CirculationReserveSaving is the economy in the reserve of means of circulation
// that banking concentration produces — idle till-money that the credit system
// pools and lends out instead of leaving fallow. It belongs to the technique of
// banking (SourceBankingTechnique). A value type, never persisted
// independently.
type CirculationReserveSaving struct {
	Amount      decpence.Pence `json:"amount"` // decimal pence; >= 0
	Description string         `json:"description"`
}

// ── BillBrokerID ───────────────────────────────────────────────────────────────

// BillBrokerID identifies a BillBroker. The broker is a value type — it is not
// persisted — but it carries an ID so it can be referenced like the other domain
// types.
type BillBrokerID string

// NewBillBrokerID returns a fresh random BillBrokerID.
func NewBillBrokerID() BillBrokerID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return BillBrokerID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty BillBrokerID.
func (id BillBrokerID) IsZero() bool { return id == "" }

// ── BillBroker ─────────────────────────────────────────────────────────────────

// BillBroker is a Lombard Street bill-broker who redistributes the surplus
// deposits of agricultural districts to the manufacturing centres by
// rediscounting bills. A value type, never persisted.
type BillBroker struct {
	ID               BillBrokerID   `json:"id"`
	Name             string         `json:"name"`
	RediscountVolume decpence.Pence `json:"rediscount_volume"` // decimal pence
	Description      string         `json:"description"`
}

// ── Rediscount ─────────────────────────────────────────────────────────────────

// Rediscount records a single bill passed from its original discounter through a
// broker to the centre that ultimately holds it. A value type, never persisted.
type Rediscount struct {
	OriginalDiscounter string         `json:"original_discounter"`
	Broker             string         `json:"broker"`
	BillAmount         decpence.Pence `json:"bill_amount"` // decimal pence
}

// ── FloatingCapitalID ──────────────────────────────────────────────────────────

// FloatingCapitalID identifies a persisted FloatingCapital.
type FloatingCapitalID string

// NewFloatingCapitalID returns a fresh random FloatingCapitalID.
func NewFloatingCapitalID() FloatingCapitalID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("credit: rand: %w", err))
	}
	return FloatingCapitalID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty FloatingCapitalID.
func (id FloatingCapitalID) IsZero() bool { return id == "" }

// ── FloatingCapital ────────────────────────────────────────────────────────────

// FloatingCapital is the persisted entity for a parcel of loanable money-capital
// (Vol. III Ch. 31). It records the amount, which of the three sources it flows
// through, the velocity that multiplies a fixed money mass into a larger mass of
// loan capital, and any economy in the circulation reserve. The only persisted entity in this chapter.
//
// Invariants:
//
//	Amount >= 0
//	Source.IsValid()
//	Velocity.TimesLent >= 1 (enforced by NewLoanCapitalVelocity)
//	ReserveSaving.Amount >= 0
type FloatingCapital struct {
	ID            FloatingCapitalID        `json:"id"`
	Name          string                   `json:"name"`
	Amount        decpence.Pence           `json:"amount"` // decimal pence; >= 0
	Source        FloatingCapitalSource    `json:"source"` // 1, 2, 3 or 4
	Velocity      LoanCapitalVelocity      `json:"loan_capital_velocity"`
	ReserveSaving CirculationReserveSaving `json:"circulation_reserve_saving"`
	Description   string                   `json:"description"`
	CreatedAt     time.Time                `json:"created_at"`
}

// NewFloatingCapital constructs a FloatingCapital, enforcing invariants. ID and
// CreatedAt are left zero — the store assigns them.
//
//	amount < 0                  → ErrNegativeFloatingAmount
//	!source.IsValid()           → ErrInvalidFloatingSource
//	reserveSaving.Amount < 0    → ErrNegativeReserveSaving
//
// The velocity must already be constructed via NewLoanCapitalVelocity, which
// guarantees TimesLent >= 1 and the LoanCapitalCreated identity.
//
// Fixture (Marx, Vol. III Ch. 30 and 31): Ipswich farmers — former hoards that
// the spread of banking turns into deposits, lent on through London
// (Source=SourceBankingTechnique, growth without real accumulation).
func NewFloatingCapital(
	name string,
	amount decpence.Pence,
	source FloatingCapitalSource,
	velocity LoanCapitalVelocity,
	reserveSaving CirculationReserveSaving,
	description string,
) (FloatingCapital, error) {
	if amount < 0 {
		return FloatingCapital{}, ErrNegativeFloatingAmount
	}
	if !source.IsValid() {
		return FloatingCapital{}, ErrInvalidFloatingSource
	}
	if reserveSaving.Amount < 0 {
		return FloatingCapital{}, ErrNegativeReserveSaving
	}
	return FloatingCapital{
		Name:          name,
		Amount:        amount,
		Source:        source,
		Velocity:      velocity,
		ReserveSaving: reserveSaving,
		Description:   description,
	}, nil
}

// RelationToAccumulation returns whether this parcel of loanable capital moves
// inversely to real accumulation (the simple transformation of idle money),
// accompanies it (the conversion of capital and revenue into money, or the
// surplus of the improvement, which is not its cause), or grows
// without it (the technique of banking). This is the central distinction of the
// chapter.
func (f FloatingCapital) RelationToAccumulation() string {
	switch f.Source {
	case SourceSimpleTransformation:
		return "inverse to real accumulation — idle money transformed into loan capital swells when production stagnates"
	case SourceCapitalRevenueConversion:
		return "accompanies real accumulation — capital and revenue converted into money on the way to fresh investment"
	case SourceBankingTechnique:
		return "without real accumulation — the expansion of banking turns hoards and reserves into loan capital, which indicates no growth in productive capital"
	case SourceImprovementSurplus:
		return "accompanies real accumulation without causing it — idle loan capital already being drawn into use as the improvement begins"
	default:
		return "unknown source"
	}
}
