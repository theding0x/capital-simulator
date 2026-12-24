// Package merchant implements Capital Vol. III, Part IV.
// This file covers Ch. 17 ("Commercial Profit").
//
// Commercial profit is not new value created by the merchant but a portion of
// the surplus-value produced in the industrial circuit. Productive (industrial)
// capital C = c+v produces s; merchant's capital B produces none but "shares in
// the profit pro rata to its magnitude". The general rate of profit is s over
// C+B, lower than s over C alone (Ch. 17: 180/900 = 20% becomes 180/1,000 =
// 18%). The mechanism is the price: the industrial capitalist sells to the
// merchant at k + p̄′·C, below value, and the merchant sells at value
// (CommercialPriceFormation: 1,062 → 1,080).
//
// Key invariants:
//   - AdjustedRateBP <= UnadjustedRateBP always. The exact rate s/(C+B) is
//     strictly below s/C whenever s > 0 and B > 0; on the rounded basis-point
//     figures the two may coincide when B is tiny, and both are 0 when s == 0.
//   - NewValueCreated == 0 on every type in this file: commercial activity
//     does not produce value — it distributes already-produced surplus-value.
//   - Conservation: ProductiveCapitalistShare + MerchantShare == TotalSurplusValue.
package merchant

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/capitalise"
)

// basisPoints is the fixed-point scale used throughout the merchant package:
// 1% = 100 bp, so a 20% rate = 2000 bp.
const basisPoints = int64(10000)

// Sentinel errors for Ch. 17 invariant violations.
var (
	// ErrNonPositiveCapital is returned when productive_capital or
	// commercial_capital is ≤ 0 — both must be strictly positive.
	ErrNonPositiveCapital = errors.New("merchant: capital must be positive")

	// ErrNegativeSurplusValue is returned when surplus_value is < 0.
	ErrNegativeSurplusValue = errors.New("merchant: surplus_value must be non-negative")

	// ErrNegativeLabourMinutes is returned when labour-time fields are
	// invalid (necessary ≤ 0, or workday < necessary, or minutes < 0).
	ErrNegativeLabourMinutes = errors.New("merchant: labour minutes out of range")

	// ErrCommercialCapitalExceedsTotal is reserved for future invariant
	// checks; currently unused but exported for completeness.
	ErrCommercialCapitalExceedsTotal = errors.New("merchant: commercial capital exceeds total")
)

// MaxMerchantMagnitude bounds each capital and surplus-value the Ch. 17
// constructors take, so that no product they form leaves int64. It is twice
// MaxPriceFormationPence: the price formation adds circulation costs to the
// merchant's capital.
const MaxMerchantMagnitude = 2 * MaxPriceFormationPence

// checkMagnitudes returns ErrMagnitudeTooLarge past MaxMerchantMagnitude.
func checkMagnitudes(ms ...Pence) error {
	for _, m := range ms {
		if m > MaxMerchantMagnitude {
			return ErrMagnitudeTooLarge
		}
	}
	return nil
}

// roundHalfUp computes (numer + denom/2) / denom — the canonical round-half-up
// idiom used throughout the simulator for basis-point quantities. The body is
// capitalise.RoundHalfUp, the single definition (R-c27726).
func roundHalfUp(numer, denom int64) int64 {
	return capitalise.RoundHalfUp(numer, denom)
}

// ── CommercialProfitID ───────────────────────────────────────────────────────

// CommercialProfitID identifies a persisted commercial-profit record.
// 96-bit hex from crypto/rand, matching every other domain ID in the simulator.
type CommercialProfitID string

// NewCommercialProfitID returns a fresh random CommercialProfitID.
func NewCommercialProfitID() CommercialProfitID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("merchant: rand: %w", err))
	}
	return CommercialProfitID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CommercialProfitID.
func (id CommercialProfitID) IsZero() bool { return id == "" }

// ── CommercialProfit ─────────────────────────────────────────────────────────

// CommercialProfit is the persisted entity for a commercial-profit computation
// (Vol. III Ch. 17). It records the productive and commercial capital advanced,
// the total surplus-value produced in the industrial circuit, and the two rates
// of profit — unadjusted (over productive capital alone) and adjusted (over the
// combined total). NewValueCreated is always 0: the merchant appropriates but
// does not produce surplus-value.
type CommercialProfit struct {
	ID                CommercialProfitID `json:"id"`
	ProductiveCapital Pence              `json:"productive_capital"` // decimal pence; > 0
	CommercialCapital Pence              `json:"commercial_capital"` // decimal pence; > 0
	SurplusValue      Pence              `json:"surplus_value"`      // decimal pence; >= 0
	UnadjustedRateBP  int64              `json:"unadjusted_rate_bp"` // s/C_productive in bp, round-half-up
	AdjustedRateBP    int64              `json:"adjusted_rate_bp"`   // s/(C_productive+C_commercial) in bp, round-half-up
	NewValueCreated   int64              `json:"new_value_created"`  // always 0
	CreatedAt         time.Time          `json:"created_at"`
	// MoneyCircuitID optionally names the simulation-engine money circuit whose
	// realised surplus the merchant's share is deducted from (#596).
	MoneyCircuitID string `json:"money_circuit_id,omitempty"`
}

// MerchantShare is the part of s that falls to the merchant's capital,
// round_half_up(s × Cc / (Cp + Cc)) (Vol. III Ch. 17). It is the deduction the
// record makes from the surplus-value realised in the circuit. math/big keeps
// the product from overflowing on caller-supplied magnitudes.
func (c CommercialProfit) MerchantShare() Pence {
	total := new(big.Int).Add(big.NewInt(int64(c.ProductiveCapital)), big.NewInt(int64(c.CommercialCapital)))
	if total.Sign() <= 0 {
		return 0
	}
	num := new(big.Int).Mul(big.NewInt(int64(c.SurplusValue)), big.NewInt(int64(c.CommercialCapital)))
	num.Lsh(num, 1).Add(num, total)
	return Pence(num.Quo(num, total.Lsh(total, 1)).Int64())
}

// NewCommercialProfit constructs a CommercialProfit from the productive capital,
// commercial capital, and surplus value. Both capital arguments must be > 0;
// surplus_value must be >= 0. No ID or timestamp is assigned — the store does
// that on persistence.
//
//	UnadjustedRateBP = round_half_up(surplusValue * 10000, productiveCapital)
//	AdjustedRateBP   = round_half_up(surplusValue * 10000, productiveCapital + commercialCapital)
//
// Fixture verification (Ch. 17: 720c + 180v = 900, s = 180, merchant's 100):
//
//	productive=90000, commercial=10000, surplus=18000
//	unadjusted = round_half_up(18000*10000, 90000)  = 2000 bp (20%)
//	adjusted   = round_half_up(18000*10000, 100000) = 1800 bp (18%)
func NewCommercialProfit(productiveCapital, commercialCapital, surplusValue Pence) (CommercialProfit, error) {
	if err := checkMagnitudes(productiveCapital, commercialCapital, surplusValue); err != nil {
		return CommercialProfit{}, err
	}
	if productiveCapital <= 0 || commercialCapital <= 0 {
		return CommercialProfit{}, ErrNonPositiveCapital
	}
	if surplusValue < 0 {
		return CommercialProfit{}, ErrNegativeSurplusValue
	}
	unadj := roundHalfUp(int64(surplusValue)*basisPoints, int64(productiveCapital))
	adj := roundHalfUp(int64(surplusValue)*basisPoints, int64(productiveCapital+commercialCapital))
	return CommercialProfit{
		ProductiveCapital: productiveCapital,
		CommercialCapital: commercialCapital,
		SurplusValue:      surplusValue,
		UnadjustedRateBP:  unadj,
		AdjustedRateBP:    adj,
		NewValueCreated:   0,
	}, nil
}

// ── AdjustedGeneralRate ──────────────────────────────────────────────────────

// AdjustedGeneralRate is a value object representing the general rate of profit
// once commercial capital is included in the denominator. It is computed on
// demand, not persisted.
type AdjustedGeneralRate struct {
	ProductiveCapital Pence `json:"productive_capital"` // decimal pence
	CommercialCapital Pence `json:"commercial_capital"` // decimal pence
	SurplusValue      Pence `json:"surplus_value"`      // decimal pence
	UnadjustedRateBP  int64 `json:"unadjusted_rate_bp"`
	AdjustedRateBP    int64 `json:"adjusted_rate_bp"`
}

// Validate returns ErrNonPositiveCapital if either capital is ≤ 0, or
// ErrNegativeSurplusValue if surplus_value < 0.
func (a AdjustedGeneralRate) Validate() error {
	if a.ProductiveCapital <= 0 || a.CommercialCapital <= 0 {
		return ErrNonPositiveCapital
	}
	if a.SurplusValue < 0 {
		return ErrNegativeSurplusValue
	}
	return nil
}

// NewAdjustedGeneralRate builds and validates an AdjustedGeneralRate.
func NewAdjustedGeneralRate(productiveCapital, commercialCapital, surplusValue Pence) (AdjustedGeneralRate, error) {
	if err := checkMagnitudes(productiveCapital, commercialCapital, surplusValue); err != nil {
		return AdjustedGeneralRate{}, err
	}
	if productiveCapital <= 0 || commercialCapital <= 0 {
		return AdjustedGeneralRate{}, ErrNonPositiveCapital
	}
	if surplusValue < 0 {
		return AdjustedGeneralRate{}, ErrNegativeSurplusValue
	}
	unadj := roundHalfUp(int64(surplusValue)*basisPoints, int64(productiveCapital))
	adj := roundHalfUp(int64(surplusValue)*basisPoints, int64(productiveCapital+commercialCapital))
	return AdjustedGeneralRate{
		ProductiveCapital: productiveCapital,
		CommercialCapital: commercialCapital,
		SurplusValue:      surplusValue,
		UnadjustedRateBP:  unadj,
		AdjustedRateBP:    adj,
	}, nil
}

// ── SurplusValueDeduction ────────────────────────────────────────────────────

// SurplusValueDeduction records the division of the total surplus-value between
// the productive capitalist and the merchant, in proportion to their respective
// capital advances (decimal pence as the unit for the value magnitudes, matching the
// sibling CommercialProfit in this file — #413).
//
// Conservation invariant: ProductiveCapitalistShare + MerchantShare == TotalSurplusValue.
type SurplusValueDeduction struct {
	TotalSurplusValue         Pence `json:"total_surplus_value"`         // decimal pence
	ProductiveCapitalistShare Pence `json:"productive_capitalist_share"` // decimal pence
	MerchantShare             Pence `json:"merchant_share"`              // decimal pence
}

// NewSurplusValueDeduction builds a SurplusValueDeduction, splitting
// totalSurplusValue in proportion to productiveCapital : commercialCapital.
//
//	MerchantShare              = round_half_up(total * commercial, productive + commercial)
//	ProductiveCapitalistShare  = total - MerchantShare
func NewSurplusValueDeduction(totalSurplusValue, productiveCapital, commercialCapital Pence) (SurplusValueDeduction, error) {
	if err := checkMagnitudes(totalSurplusValue, productiveCapital, commercialCapital); err != nil {
		return SurplusValueDeduction{}, err
	}
	if productiveCapital <= 0 || commercialCapital <= 0 {
		return SurplusValueDeduction{}, ErrNonPositiveCapital
	}
	if totalSurplusValue < 0 {
		return SurplusValueDeduction{}, ErrNegativeSurplusValue
	}
	total := productiveCapital + commercialCapital
	merchantShare := Pence(roundHalfUp(int64(totalSurplusValue*commercialCapital), int64(total)))
	return SurplusValueDeduction{
		TotalSurplusValue:         totalSurplusValue,
		ProductiveCapitalistShare: totalSurplusValue - merchantShare,
		MerchantShare:             merchantShare,
	}, nil
}

// ── CommercialWorker ─────────────────────────────────────────────────────────

// CommercialWorker is the value object for a commercial wage-worker employed by
// the merchant (Vol. III Ch. 17). The worker performs unpaid labour for the
// merchant (enabling a larger profit share) but creates no new value — all value
// is produced in the industrial circuit.
//
//	NewValueCreated  = 0 always.
//	UnpaidLabourMinutes = WorkdayMinutes - NecessaryLabourMinutes.
type CommercialWorker struct {
	NecessaryLabourMinutes int64 `json:"necessary_labour_minutes"` // LabourMinutes; > 0
	WorkdayMinutes         int64 `json:"workday_minutes"`          // LabourMinutes; >= Necessary
	UnpaidLabourMinutes    int64 `json:"unpaid_labour_minutes"`    // = Workday - Necessary
	NewValueCreated        int64 `json:"new_value_created"`        // always 0
}

// NewCommercialWorker builds and validates a CommercialWorker.
// necessaryLabourMinutes must be > 0; workdayMinutes must be >= necessaryLabourMinutes.
func NewCommercialWorker(necessaryLabourMinutes, workdayMinutes int64) (CommercialWorker, error) {
	if necessaryLabourMinutes <= 0 {
		return CommercialWorker{}, ErrNegativeLabourMinutes
	}
	if workdayMinutes < necessaryLabourMinutes {
		return CommercialWorker{}, ErrNegativeLabourMinutes
	}
	return CommercialWorker{
		NecessaryLabourMinutes: necessaryLabourMinutes,
		WorkdayMinutes:         workdayMinutes,
		UnpaidLabourMinutes:    workdayMinutes - necessaryLabourMinutes,
		NewValueCreated:        0,
	}, nil
}

// ── UnpaidCommercialLabour ───────────────────────────────────────────────────

// UnpaidCommercialLabour is the value object for the unpaid portion of
// commercial labour time. Like all commercial activity, it creates no new value
// — it is a form of unpaid labour that enables the merchant to appropriate a
// greater share of the industrial surplus-value.
type UnpaidCommercialLabour struct {
	Minutes         int64 `json:"minutes"`           // LabourMinutes; >= 0
	NewValueCreated int64 `json:"new_value_created"` // always 0
}

// NewUnpaidCommercialLabour builds and validates an UnpaidCommercialLabour.
// minutes must be >= 0.
func NewUnpaidCommercialLabour(minutes int64) (UnpaidCommercialLabour, error) {
	if minutes < 0 {
		return UnpaidCommercialLabour{}, ErrNegativeLabourMinutes
	}
	return UnpaidCommercialLabour{
		Minutes:         minutes,
		NewValueCreated: 0,
	}, nil
}

// ── WholesaleRetailSpread ────────────────────────────────────────────────────

// WholesaleRetailSpread is the value object for the price spread between the
// wholesale price paid by the merchant and the retail price charged to the
// consumer. The spread is a form of commercial profit — a deduction from the
// surplus-value — not new value created in trade.
type WholesaleRetailSpread struct {
	WholesalePrice Pence `json:"wholesale_price"` // decimal pence; > 0
	RetailPrice    Pence `json:"retail_price"`    // decimal pence; > WholesalePrice
	SpreadPence    Pence `json:"spread_pence"`    // decimal pence; = RetailPrice - WholesalePrice
}

// NewWholesaleRetailSpread builds and validates a WholesaleRetailSpread.
// wholesalePrice must be > 0; retailPrice must be > wholesalePrice.
func NewWholesaleRetailSpread(wholesalePrice, retailPrice Pence) (WholesaleRetailSpread, error) {
	if wholesalePrice <= 0 {
		return WholesaleRetailSpread{}, ErrNonPositiveCapital
	}
	if retailPrice <= wholesalePrice {
		return WholesaleRetailSpread{}, ErrNonPositiveCapital
	}
	return WholesaleRetailSpread{
		WholesalePrice: wholesalePrice,
		RetailPrice:    retailPrice,
		SpreadPence:    retailPrice - wholesalePrice,
	}, nil
}

// ── CommercialPriceFormation ─────────────────────────────────────────────────

// ErrNonPositiveMerchantCapital is returned when merchant_capital ≤ 0 or the
// industrial capital c+v is 0.
var ErrNonPositiveMerchantCapital = errors.New("merchant: industrial capital c+v and merchant_capital must be positive")

// MaxPriceFormationPence bounds each of c, v, s, the merchant's capital and the
// circulation costs in CommercialPriceFormation (£10,000,000 at 100 per £), so
// every product the pro-rata split forms (s × (B+K), s × 10,000) stays inside
// int64.
const MaxPriceFormationPence Pence = 1_000_000_000

// ErrMagnitudeTooLarge is returned when an input exceeds MaxPriceFormationPence
// (price formation) or MaxMerchantMagnitude (the other Ch. 17 constructors).
var ErrMagnitudeTooLarge = errors.New("merchant: magnitude too large")

// CommercialPriceFormation is the price mechanism by which the merchant's
// profit is drawn out of s (Vol. III Ch. 17). Industrial capital C = c+v
// produces s; merchant's capital B shares in it pro rata. The industrial
// capitalists sell C′ to the merchant at its cost-price plus the average profit
// on C, below value; the merchant adds the average profit on B and sells at
// value:
//
//	"the price at which C is sold by the owners of the industrial capital of
//	900 to the merchants = 720c + 180v + 162s = 1,062. If the dealer then adds
//	the average profit of 18% to his capital of 100, he sells the commodities
//	at 1,062 + 18 = 1,080, i.e., at their price of production"
//
// Circulation costs K, advanced "besides the merchant's capital", are capital too
// and share in the profit, so the rate is s/(C+B+K). They create no value, and
// the merchant recovers them on top of it. Ch. 17's second case, K = 50:
//
//	"the total surplus-value of 180 is distributed with respect to a productive
//	capital of 900 plus a merchant's capital of 150, together = 1,050. ... The
//	industrial capitalist sells his commodities to the merchant at 900 + 154 2/7
//	..., and the merchant sells them at 1,130 (1,080 + 50 for costs which he must
//	recover)"
//
// Computed on demand, not persisted. Marx's own simplification is kept: C
// turns over once, so the capital advanced equals the cost-price c+v. K likewise
// passes whole into the price; the part that is fixed capital, which the text
// says enters only by its wear and tear, is not separated.
type CommercialPriceFormation struct {
	Commodity        CommodityCapitalForm  `json:"commodity"`         // c+v+s produced by industrial capital
	MerchantCapital  Pence                 `json:"merchant_capital"`  // B; decimal pence; > 0; excludes K
	CirculationCosts Pence                 `json:"circulation_costs"` // K; decimal pence; >= 0
	Rates            AdjustedGeneralRate   `json:"rates"`             // s/C and s/(C+B+K); its commercial_capital is B+K
	Deduction        SurplusValueDeduction `json:"deduction"`         // s split pro rata C : B+K
	IndustrialPrice  Pence                 `json:"industrial_price"`  // c+v + industrial share; below value
	MerchantPrice    Pence                 `json:"merchant_price"`    // industrial price + merchant share + K; == value + K
	Circuit          MerchantCircuit       `json:"circuit"`           // the merchant's M—C—M′ at these prices
	NewValueCreated  int64                 `json:"new_value_created"` // always 0
}

// NewCommercialPriceFormation derives Ch. 17's prices from the industrial
// product f, the merchant's capital and the circulation costs he advances besides
// it (0 for the simple case).
//
// Rounding: only the merchant's share, s(B+K)/(C+B+K), is rounded, half-up to the
// penny, by NewSurplusValueDeduction; the industrial share is the rest of s. So
// the two shares sum to s exactly and the merchant's selling price is c+v+s plus
// the costs with no drift, while the industrial price is within half a penny of
// the exact fraction. The rate in basis points is for display and never enters
// the prices.
//
// It returns ErrNonIndustrialSource / ErrNegativeMagnitude for a bad form,
// ErrNegativeCirculationCosts, ErrMagnitudeTooLarge past MaxPriceFormationPence,
// ErrNonPositiveMerchantCapital when c+v or merchantCapital is not positive,
// and ErrNoProfit when s is too small for the merchant's share to reach a
// penny (no M—C—M′ circuit exists then).
func NewCommercialPriceFormation(f CommodityCapitalForm, merchantCapital, circulationCosts Pence) (CommercialPriceFormation, error) {
	if err := f.Validate(); err != nil {
		return CommercialPriceFormation{}, err
	}
	for _, m := range []Pence{f.ConstantCapital, f.VariableCapital, f.SurplusValue, merchantCapital, circulationCosts} {
		if m > MaxPriceFormationPence {
			return CommercialPriceFormation{}, ErrMagnitudeTooLarge
		}
	}
	industrial := f.ConstantCapital + f.VariableCapital
	if industrial <= 0 || merchantCapital <= 0 {
		return CommercialPriceFormation{}, ErrNonPositiveMerchantCapital
	}
	if circulationCosts < 0 {
		return CommercialPriceFormation{}, ErrNegativeCirculationCosts
	}
	commercial := merchantCapital + circulationCosts
	rates, err := NewAdjustedGeneralRate(industrial, commercial, f.SurplusValue)
	if err != nil {
		return CommercialPriceFormation{}, err
	}
	d, err := NewSurplusValueDeduction(f.SurplusValue, industrial, commercial)
	if err != nil {
		return CommercialPriceFormation{}, err
	}
	industrialPrice := industrial + d.ProductiveCapitalistShare
	merchantPrice := industrialPrice + d.MerchantShare + circulationCosts
	circuit, err := NewMerchantCircuitWithCosts(f, industrialPrice, circulationCosts, merchantPrice)
	if err != nil {
		return CommercialPriceFormation{}, err
	}
	return CommercialPriceFormation{
		Commodity:        f,
		MerchantCapital:  merchantCapital,
		CirculationCosts: circulationCosts,
		Rates:            rates,
		Deduction:        d,
		IndustrialPrice:  industrialPrice,
		MerchantPrice:    merchantPrice,
		Circuit:          circuit,
		NewValueCreated:  0,
	}, nil
}
