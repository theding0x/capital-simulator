// Package merchant implements Capital Vol. III, Part IV, Ch. 16
// ("Commercial Capital"). Part IV opens here.
//
// Commercial capital (merchant's capital) is a form of the metamorphosis of
// commodity-capital and money-capital — M—C—M′ — that is separated off from
// the industrial circuit and becomes an independent mode of capital. Its
// specific function is the realisation of surplus-value (converting C′ into
// M′); it does not produce surplus-value of its own. The four functions
// distinguished here correspond to Marx's §1–§4 in the chapter:
//
//	§1 Realisation — the merchant buys C′ from the industrial capitalist below
//	                 its value and sells it at its value (Ch. 17: "he sells the
//	                 commodities at 1,062 + 18 = 1,080, i.e., at their price of
//	                 production … precisely because he has bought them from the
//	                 industrial capitalist below their value"). Ch. 16 states
//	                 only that £3,000 becomes £3,300; how is deferred to Ch. 17,
//	                 and MerchantCircuit enforces Ch. 17's answer.
//	§2 Storage     — the merchant holds stock until market conditions improve.
//	§3 Transport   — value is added by carriage, but only use-value to the buyer;
//	                 no new surplus-value from the merchant's standpoint.
//	§4 Distribution — breaking bulk, packaging, etc. — again no new s.
//
// The central invariant across all four functions is that
// SurplusValueProduced == 0: commercial capital is parasitic on the
// surplus-value produced in the industrial circuit.
package merchant

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// Pence is finance-service's decimal-pence money unit (100 to the £, the scale
// the Marx fixtures are written in: the linen merchant's £3,000 is 300,000). It
// is an alias of decpence.Pence, which carries the Canonical and LabourMinutes
// bridges to pkg/money's £sd scale (ADR 0001, #449, R-ae1bc1).
type Pence = decpence.Pence

// PencePerPound is the decimal scale: 100 pence to the £.
const PencePerPound = decpence.PerPound

// Sentinel errors for invariant violations in Ch. 16.
var (
	ErrNonPositiveMoney    = errors.New("merchant: money_advanced must be positive")
	ErrNoProfit            = errors.New("merchant: money_returned must exceed money_advanced plus circulation costs")
	ErrNonIndustrialSource = errors.New("merchant: source_capital must be industrial")
	ErrNegativeMagnitude   = errors.New("merchant: negative magnitude")
	// ErrSoldAboveValue: the merchant's selling price exceeds the value of the
	// commodity-capital. That is "profit upon alienation", which Marx refutes:
	// circulation adds no value (Ch. 17).
	// Circulation costs the merchant recovers are allowed for: they enter the
	// price as "a nominal value", not as profit.
	ErrSoldAboveValue = errors.New("merchant: money_returned exceeds the commodity's value plus circulation costs")
	// ErrNegativeCirculationCosts is returned when circulation_costs < 0.
	ErrNegativeCirculationCosts = errors.New("merchant: circulation_costs must be non-negative")
	// ErrBoughtBelowCostPrice: the industrial capitalist sold below c+v, so the
	// merchant's profit would come out of the capital advanced, not out of s.
	ErrBoughtBelowCostPrice = errors.New("merchant: money_advanced is below the commodity's cost-price c+v")
	// ErrValueMismatch: commodity_value is not the c+v+s of the commodity.
	ErrValueMismatch = errors.New("merchant: commodity_value must equal c+v+s")
)

// CommercialCapitalFunction enumerates the four functions of commercial capital
// distinguished in Vol. III Ch. 16. None produces surplus-value.
type CommercialCapitalFunction int

const (
	// FunctionRealisation — §1: the merchant converts C′ into M′ for the
	// industrial capitalist, realising the surplus-value already produced.
	FunctionRealisation CommercialCapitalFunction = 0
	// FunctionStorage — §2: the merchant holds stock of commodities, bearing
	// the costs of warehousing while awaiting a favourable price.
	FunctionStorage CommercialCapitalFunction = 1
	// FunctionTransport — §3: the merchant moves commodities from the site of
	// production to the site of consumption. Transport adds use-value to the
	// buyer but creates no surplus-value for the merchant.
	FunctionTransport CommercialCapitalFunction = 2
	// FunctionDistribution — §4: breaking bulk, re-packaging and allied
	// activities. Again, no surplus-value is generated.
	FunctionDistribution CommercialCapitalFunction = 3
)

// CommercialCapitalID identifies a persisted commercial-capital record.
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type CommercialCapitalID string

// NewCommercialCapitalID returns a fresh random CommercialCapitalID.
func NewCommercialCapitalID() CommercialCapitalID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("merchant: rand: %w", err))
	}
	return CommercialCapitalID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty CommercialCapitalID.
func (id CommercialCapitalID) IsZero() bool { return id == "" }

// CommercialCapital is the persisted entity representing a merchant capital
// advance (Vol. III Ch. 16). The central invariant is SurplusValueProduced == 0:
// commercial capital appropriates a share of the surplus-value produced in the
// industrial circuit — it does not produce any itself.
type CommercialCapital struct {
	ID                   CommercialCapitalID       `json:"id"`
	MoneyAdvanced        Pence                     `json:"money_advanced"`         // decimal pence; >0
	CommodityDescription string                    `json:"commodity_description"`  // textual description of the commodity handled
	Function             CommercialCapitalFunction `json:"function"`               // realisation/storage/transport/distribution
	SurplusValueProduced Pence                     `json:"surplus_value_produced"` // decimal pence; always 0 — invariant of commercial capital
	CreatedAt            time.Time                 `json:"created_at"`
}

// NewCommercialCapital constructs a CommercialCapital from the money advanced, a
// commodity description, and the merchant's function. It returns ErrNonPositiveMoney
// if moneyAdvanced ≤ 0. SurplusValueProduced is always 0. No ID or timestamp is
// assigned — the store does that on persistence.
func NewCommercialCapital(moneyAdvanced Pence, commodityDescription string, fn CommercialCapitalFunction) (CommercialCapital, error) {
	if moneyAdvanced <= 0 {
		return CommercialCapital{}, ErrNonPositiveMoney
	}
	return CommercialCapital{
		MoneyAdvanced:        moneyAdvanced,
		CommodityDescription: commodityDescription,
		Function:             fn,
		SurplusValueProduced: 0,
	}, nil
}

// MerchantCircuit is the value object for the merchant's M—C—M′ circuit (§1).
// Commodity is the c+v+s of the commodity-capital the merchant takes off the
// industrial capitalist's hands; MoneyAdvanced is the price paid for it and
// MoneyReturned the price realised on sale. Computed on demand, not persisted.
//
// The circuit is bounded on both sides by the commodity's value (Ch. 17):
//
//	c+v ≤ MoneyAdvanced < MoneyReturned − CirculationCosts ≤ c+v+s
//
// CirculationCosts is what the merchant lays out on offices, clerks and the
// like, besides the purchase price, and recovers in the selling price. It adds
// to the price without adding value ("a nominal value", Ch. 17), so it is taken
// off again before the profit is counted. It is 0 unless stated.
//
// The upper bound says the merchant does not sell above value: his profit is
// not added in circulation. The lower bound says the industrial capitalist
// recovers at least his cost-price, so the merchant's profit can only come out
// of s. Together they give Profit() ≤ s, and when the merchant sells at value
// plus his costs IndustrialProfit() + Profit() == s exactly (Ch. 17: 162 + 18 =
// 180).
type MerchantCircuit struct {
	Commodity        CommodityCapitalForm `json:"commodity"`         // c+v+s of the C′ bought
	MoneyAdvanced    Pence                `json:"money_advanced"`    // decimal pence; price paid to the industrial capitalist
	CommodityValue   Pence                `json:"commodity_value"`   // decimal pence; = Commodity.TotalValue()
	CirculationCosts Pence                `json:"circulation_costs"` // decimal pence; ≥ 0; recovered in MoneyReturned
	MoneyReturned    Pence                `json:"money_returned"`    // decimal pence; price realised on sale
}

// Profit is the merchant's gain: MoneyReturned − MoneyAdvanced −
// CirculationCosts. It is a share of the industrial s, never value produced anew
// by the merchant.
func (c MerchantCircuit) Profit() Pence {
	return c.MoneyReturned - c.MoneyAdvanced - c.CirculationCosts
}

// IndustrialProfit is what the industrial capitalist keeps of s: the excess of
// the price the merchant paid over the cost-price c+v.
func (c MerchantCircuit) IndustrialProfit() Pence {
	return c.MoneyAdvanced - (c.Commodity.ConstantCapital + c.Commodity.VariableCapital)
}

// SoldAtValue reports whether the merchant's selling price is exactly c+v+s. With
// circulation costs to recover, his full price is above that.
func (c MerchantCircuit) SoldAtValue() bool { return c.MoneyReturned == c.CommodityValue }

// Validate returns ErrNonPositiveMoney if MoneyAdvanced ≤ 0,
// ErrNegativeCirculationCosts if CirculationCosts < 0, ErrNoProfit if
// MoneyReturned does not exceed MoneyAdvanced plus CirculationCosts,
// ErrSoldAboveValue if MoneyReturned exceeds the commodity's value plus
// CirculationCosts, and ErrBoughtBelowCostPrice if MoneyAdvanced is below
// c+v. The commodity form itself must be valid and CommodityValue must equal
// its c+v+s.
func (c MerchantCircuit) Validate() error {
	if err := c.Commodity.Validate(); err != nil {
		return err
	}
	if c.CommodityValue != c.Commodity.TotalValue() {
		return fmt.Errorf("%w: commodity_value %d, c+v+s %d", ErrValueMismatch, c.CommodityValue, c.Commodity.TotalValue())
	}
	if c.MoneyAdvanced <= 0 {
		return ErrNonPositiveMoney
	}
	if c.CirculationCosts < 0 {
		return ErrNegativeCirculationCosts
	}
	if c.Profit() <= 0 {
		return ErrNoProfit
	}
	if c.MoneyReturned-c.CirculationCosts > c.CommodityValue {
		return ErrSoldAboveValue
	}
	if c.MoneyAdvanced < c.Commodity.ConstantCapital+c.Commodity.VariableCapital {
		return ErrBoughtBelowCostPrice
	}
	return nil
}

// NewMerchantCircuit builds and validates a MerchantCircuit for the
// commodity-capital form f bought at moneyAdvanced and sold at moneyReturned,
// without circulation costs.
func NewMerchantCircuit(f CommodityCapitalForm, moneyAdvanced, moneyReturned Pence) (MerchantCircuit, error) {
	return NewMerchantCircuitWithCosts(f, moneyAdvanced, 0, moneyReturned)
}

// NewMerchantCircuitWithCosts is NewMerchantCircuit for a merchant who also lays
// out circulationCosts and recovers them in moneyReturned (Ch. 17: 1,054 2/7 + 50
// laid out, 1,130 returned).
func NewMerchantCircuitWithCosts(f CommodityCapitalForm, moneyAdvanced, circulationCosts, moneyReturned Pence) (MerchantCircuit, error) {
	c := MerchantCircuit{
		Commodity:        f,
		MoneyAdvanced:    moneyAdvanced,
		CommodityValue:   f.TotalValue(),
		CirculationCosts: circulationCosts,
		MoneyReturned:    moneyReturned,
	}
	if err := c.Validate(); err != nil {
		return MerchantCircuit{}, err
	}
	return c, nil
}

// CommodityCapitalForm is the value object for the commodity-capital form that
// the merchant takes off the industrial capitalist's hands (§1). It records the
// triple decomposition (c+v+s) of the commodity-capital's value, and requires
// that SourceCapital == "industrial" — commercial capital can only handle what
// industrial capital has already produced. Computed on demand, not persisted.
//
// c, v and s here are the money-form of the commodity-capital's value, in the
// merchant package's decimal Pence (100 per £). Value returns them as the
// labour-time magnitudes of pkg/value (#526, R-c850e1).
type CommodityCapitalForm struct {
	ConstantCapital Pence  `json:"constant_capital"` // decimal pence; ≥0
	VariableCapital Pence  `json:"variable_capital"` // decimal pence; ≥0
	SurplusValue    Pence  `json:"surplus_value"`    // decimal pence; ≥0
	SourceCapital   string `json:"source_capital"`   // always "industrial"
}

// Value returns c, v and s as labour-time at the MELT: the money-form brought
// back to the substance it expresses.
func (f CommodityCapitalForm) Value() (value.ConstantCapital, value.VariableCapital, value.SurplusValue) {
	return value.ConstantCapital(f.ConstantCapital.LabourMinutes()),
		value.VariableCapital(f.VariableCapital.LabourMinutes()),
		value.SurplusValue(f.SurplusValue.LabourMinutes())
}

// TotalValue is the sum c+v+s: the total value of the commodity-capital form.
func (f CommodityCapitalForm) TotalValue() Pence {
	return f.ConstantCapital + f.VariableCapital + f.SurplusValue
}

// Validate returns ErrNonIndustrialSource if SourceCapital != "industrial", or
// ErrNegativeMagnitude if any of c, v, s is negative.
func (f CommodityCapitalForm) Validate() error {
	if f.SourceCapital != "industrial" {
		return ErrNonIndustrialSource
	}
	if f.ConstantCapital < 0 || f.VariableCapital < 0 || f.SurplusValue < 0 {
		return ErrNegativeMagnitude
	}
	return nil
}

// NewCommodityCapitalForm builds and validates a CommodityCapitalForm,
// automatically setting SourceCapital = "industrial".
func NewCommodityCapitalForm(c, v, s Pence) (CommodityCapitalForm, error) {
	f := CommodityCapitalForm{
		ConstantCapital: c,
		VariableCapital: v,
		SurplusValue:    s,
		SourceCapital:   "industrial",
	}
	if err := f.Validate(); err != nil {
		return CommodityCapitalForm{}, err
	}
	return f, nil
}

// LinenMerchantExample is the Marx §1 fixture: £3,000 advanced by a linen
// merchant who buys 30,000 yards at 10p/yard = 300,000 pence. This exemplar
// is used as the canonical test fixture for this chapter; it is not persisted.
type LinenMerchantExample struct {
	MoneyAdvanced     Pence  `json:"money_advanced"`       // 300000 decimal pence (£3,000)
	YardsBought       int64  `json:"yards_bought"`         // 30,000 yards
	PricePerYardPence Pence  `json:"price_per_yard_pence"` // 10 decimal pence/yard
	Description       string `json:"description"`
}

// LinenMerchant returns the Marx §1 linen-merchant fixture.
func LinenMerchant() LinenMerchantExample {
	return LinenMerchantExample{
		MoneyAdvanced:     300000,
		YardsBought:       30000,
		PricePerYardPence: 10,
		Description:       "Marx §1 (Ch. 16): £3,000 advanced, 30,000 yards at 10p/yard = 300,000 pence",
	}
}
