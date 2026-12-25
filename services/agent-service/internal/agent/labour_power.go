package agent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"time"
	"unicode/utf8"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// LabourMinutes is the canonical value-magnitude unit, declared once in
// pkg/value for every service (#526, R-c850e1).
type LabourMinutes = value.LabourMinutes

// AgentID is a 96-bit hex identifier for ch6 Worker and Capitalist agents.
type AgentID string

func (id AgentID) IsZero() bool { return id == "" }

func NewAgentID() AgentID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return AgentID(hex.EncodeToString(b))
}

// PurchaseID is a 96-bit hex identifier for LabourPowerPurchase records.
type PurchaseID string

func (id PurchaseID) IsZero() bool { return id == "" }

func NewPurchaseID() PurchaseID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return PurchaseID(hex.EncodeToString(b))
}

// AgentKind distinguishes the two sides of the labour market.
type AgentKind string

const (
	AgentKindWorker     AgentKind = "worker"
	AgentKindCapitalist AgentKind = "capitalist"
)

// ErrInvalidContract is returned when ContractDays is not positive and finite.
var ErrInvalidContract = errors.New("agent: contract duration must be positive and finite")

// LabourAgent holds the shared identity fields embedded by Worker and Capitalist.
// (The spec calls this "Agent"; the name LabourAgent avoids a conflict with the
// existing agent.Agent type introduced in Ch. 4.)
type LabourAgent struct {
	ID        AgentID   `json:"id"`
	Kind      AgentKind `json:"kind"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LabourPower is the aggregate of mental and physical capabilities existing in a
// human being that is put to work during the contracted period [§2].
type LabourPower struct {
	CapacityMinutesPerDay LabourMinutes `json:"capacity_minutes_per_day"`
}

// Worker is the agent who owns their labour-power and sells it as a commodity.
// They are "free" in the double sense: free to sell, and freed from other means
// of subsistence [§3, §4].
//
// LabourPowerValueMinutes is the value of a day's labour-power. It is always
// derived from the worker's SubsistenceBasket, which is required: "the value
// of the means of subsistence necessary for the maintenance of the labourer"
// [§5], never a free input (#526, R-842658, R-486fd9).
type Worker struct {
	LabourAgent
	OwnsLabourPower         bool              `json:"owns_labour_power"`
	OwnsCommoditiesToSell   bool              `json:"owns_commodities_to_sell"`
	LabourPower             LabourPower       `json:"labour_power"`
	LabourPowerValueMinutes LabourMinutes     `json:"labour_power_value_minutes"`
	SubsistenceBasket       SubsistenceBasket `json:"subsistence_basket"`
}

// ErrLabourPowerValueMismatch is returned when a worker's stated value of
// labour-power differs from the SNLT of their subsistence basket.
var ErrLabourPowerValueMismatch = errors.New("agent: labour_power_value_minutes must equal the subsistence basket's SNLT")

// ErrSubsistenceBasketRequired: the value of labour-power is the SNLT of the
// means of subsistence [§5], so a worker must carry the basket it comes from;
// a bare number is not accepted (#526, R-486fd9).
var ErrSubsistenceBasketRequired = errors.New("agent: subsistence_basket is required; the value of labour-power is derived from it")

func (w Worker) Validate() error {
	if w.LabourPower.CapacityMinutesPerDay <= 0 {
		return errors.New("agent: labour_power capacity_minutes_per_day must be positive")
	}
	if w.LabourPowerValueMinutes < 0 {
		return errors.New("agent: labour_power_value_minutes cannot be negative")
	}
	if len(w.SubsistenceBasket) == 0 {
		return ErrSubsistenceBasketRequired
	}
	if err := w.SubsistenceBasket.Validate(); err != nil {
		return err
	}
	if w.LabourPowerValueMinutes != w.SubsistenceBasket.TotalSNLT() {
		return ErrLabourPowerValueMismatch
	}
	return nil
}

// DeriveLabourPowerValue sets LabourPowerValueMinutes from the subsistence
// basket: the daily value of labour-power is the SNLT of the means of
// subsistence for the average day [§5]. A worker without a basket is refused
// (ErrSubsistenceBasketRequired), and a stated value that contradicts the
// basket is refused rather than overwritten.
func DeriveLabourPowerValue(w Worker) (Worker, error) {
	if len(w.SubsistenceBasket) == 0 {
		return w, ErrSubsistenceBasketRequired
	}
	if err := w.SubsistenceBasket.Validate(); err != nil {
		return w, err
	}
	derived := LabourPowerValue{Basket: w.SubsistenceBasket}.DailyValue()
	if w.LabourPowerValueMinutes != 0 && w.LabourPowerValueMinutes != derived {
		return w, ErrLabourPowerValueMismatch
	}
	w.LabourPowerValueMinutes = derived
	return w, nil
}

// Capitalist is the agent who possesses money-capital and purchases labour-power.
type Capitalist struct {
	LabourAgent
	MoneyCapital LabourMinutes `json:"money_capital"`
}

func (c Capitalist) Validate() error {
	if c.MoneyCapital < 0 {
		return errors.New("agent: money_capital cannot be negative")
	}
	return nil
}

// IsFreeLabourer returns true when the worker satisfies Marx's "double freedom":
// owns their labour-power AND lacks other commodities to sell [§3, §4].
func IsFreeLabourer(w Worker) bool {
	return w.OwnsLabourPower && !w.OwnsCommoditiesToSell
}

// ErrNotFreeLabourer is returned when labour-power is offered or bought from
// a worker who is not free in Marx's double sense [§3, §4]: "free in the double
// sense, that as a free man he can dispose of his labour-power as his own
// commodity, and that on the other hand he has no other commodity for sale".
var ErrNotFreeLabourer = errors.New("agent: seller must be a free labourer (owns_labour_power and not owns_commodities_to_sell)")

// ErrUnknownParty is returned when a labour-power contract names a worker or
// capitalist that does not exist.
var ErrUnknownParty = errors.New("agent: contract party not found")

// CheckFreeLabourer turns IsFreeLabourer into a precondition of M—C(Lp): only
// a doubly free worker can put labour-power on the market as a commodity.
func CheckFreeLabourer(w Worker) error {
	if !IsFreeLabourer(w) {
		return ErrNotFreeLabourer
	}
	return nil
}

// SubsistenceItem is a single commodity in the worker's subsistence basket.
// Essential marks physically indispensable items used by MinimumValue [§5].
type SubsistenceItem struct {
	Name        string        `json:"name"`
	SNLTMinutes LabourMinutes `json:"snlt_minutes"`
	Essential   bool          `json:"essential"`
}

// SubsistenceBasket is the set of commodities required to maintain and reproduce
// the worker [§5].
type SubsistenceBasket []SubsistenceItem

// MaxBasketItems bounds a basket so its SNLT sum cannot overflow.
const MaxBasketItems = 64

// MaxItemSNLTMinutes bounds one item's SNLT (a century of labour-minutes).
const MaxItemSNLTMinutes LabourMinutes = 100 * 365 * 24 * 60

// MaxItemNameLen bounds an item's name, in characters.
const MaxItemNameLen = 128

// ErrInvalidSubsistenceBasket is returned for a basket item with no name or an
// overlong one, a negative or oversized SNLT, or too many items.
var ErrInvalidSubsistenceBasket = fmt.Errorf("agent: subsistence_basket takes at most %d items, each with a name of 1 to %d characters and 0 <= snlt_minutes <= %d",
	MaxBasketItems, MaxItemNameLen, MaxItemSNLTMinutes)

// Validate checks every item in the basket.
func (b SubsistenceBasket) Validate() error {
	if len(b) > MaxBasketItems {
		return ErrInvalidSubsistenceBasket
	}
	for _, item := range b {
		if n := utf8.RuneCountInString(item.Name); n == 0 || n > MaxItemNameLen || item.SNLTMinutes < 0 || item.SNLTMinutes > MaxItemSNLTMinutes {
			return ErrInvalidSubsistenceBasket
		}
	}
	return nil
}

// TotalSNLT returns the sum of SNLT across all items in the basket.
func (b SubsistenceBasket) TotalSNLT() LabourMinutes {
	var total LabourMinutes
	for _, item := range b {
		total += item.SNLTMinutes
	}
	return total
}

// LabourPowerValue computes the value of labour-power from a SubsistenceBasket [§5].
type LabourPowerValue struct {
	Basket SubsistenceBasket `json:"basket"`
}

// DailyValue returns the value of one day's labour-power: the sum of SNLT of all
// subsistence items. Invariant: DailyValue() == Basket.TotalSNLT() [§5].
func (v LabourPowerValue) DailyValue() LabourMinutes {
	return v.Basket.TotalSNLT()
}

// MinimumValue returns the physical floor of labour-power value: SNLT of
// physically indispensable items only. Invariant: MinimumValue() <= DailyValue() [§5].
func (v LabourPowerValue) MinimumValue() LabourMinutes {
	var total LabourMinutes
	for _, item := range v.Basket {
		if item.Essential {
			total += item.SNLTMinutes
		}
	}
	return total
}

// ReproductionCost returns the total SNLT to reproduce labour-power for another
// day. Equals DailyValue() under normal conditions [§5].
func (v LabourPowerValue) ReproductionCost() LabourMinutes {
	return v.DailyValue()
}

// LabourPowerOffering is a worker's labour-power posted for sale.
// ID is added for persistence; it is not in the spec's field list but required
// for CRUD operations.
type LabourPowerOffering struct {
	ID                    AgentID       `json:"id"`
	OwnerID               AgentID       `json:"owner_id"`
	CapacityMinutesPerDay LabourMinutes `json:"capacity_minutes_per_day"`
	ContractDays          int64         `json:"contract_days"`
	AskingWage            LabourMinutes `json:"asking_wage"`
	CreatedAt             time.Time     `json:"created_at"`
}

func (o LabourPowerOffering) Validate() error {
	if o.OwnerID.IsZero() {
		return errors.New("agent: offering owner_id is required")
	}
	if o.CapacityMinutesPerDay <= 0 {
		return errors.New("agent: capacity_minutes_per_day must be positive")
	}
	if o.ContractDays <= 0 {
		return ErrInvalidContract
	}
	if o.AskingWage < 0 {
		return errors.New("agent: asking_wage cannot be negative")
	}
	return nil
}

// LabourPowerPurchase is the completed transaction of buying labour-power.
// SellerValueMinutes records the seller's daily value of labour-power at the
// moment of purchase, so the exchange can be judged against it: "the owner of
// the money pays the value of a day's labour-power" [§5]. WageMinutes is the
// daily wage, like the offering's asking wage (#526, R-842658).
type LabourPowerPurchase struct {
	ID                 PurchaseID    `json:"id"`
	SellerID           AgentID       `json:"seller_id"`
	BuyerID            AgentID       `json:"buyer_id"`
	WageMinutes        LabourMinutes `json:"wage_minutes"`
	SellerValueMinutes LabourMinutes `json:"seller_value_minutes"`
	ContractDays       int64         `json:"contract_days"`
	// CapacityMinutesPerDay is the daily labour-time of the labour-power
	// bought, recorded from the seller at the moment of sale. With
	// ContractDays it fixes the living labour the buyer acquires (#601).
	CapacityMinutesPerDay LabourMinutes `json:"capacity_minutes_per_day"`
	// WageFormID optionally names the seller's Ch. 19 wage-form; when set,
	// the daily wage must be the wage-form's daily pence at the MELT.
	WageFormID WageFormID `json:"wage_form_id,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// LabourPowerExchange says how a purchase's daily wage stands to the value of
// the labour-power bought.
type LabourPowerExchange string

const (
	// ExchangeAtValue is the exchange of equivalents Ch. 6 assumes.
	ExchangeAtValue LabourPowerExchange = "at_value"
	// ExchangeBelowValue pays less than the daily value of labour-power.
	ExchangeBelowValue LabourPowerExchange = "below_value"
	// ExchangeAboveValue pays more than the daily value of labour-power.
	ExchangeAboveValue LabourPowerExchange = "above_value"
	// ExchangeValueUnknown is a purchase whose seller had no recorded value.
	ExchangeValueUnknown LabourPowerExchange = "value_unknown"
)

// Exchange classifies the purchase against the seller's value of
// labour-power. A zero recorded value means the value was never stated.
func (p LabourPowerPurchase) Exchange() LabourPowerExchange {
	switch {
	case p.SellerValueMinutes <= 0:
		return ExchangeValueUnknown
	case p.WageMinutes == p.SellerValueMinutes:
		return ExchangeAtValue
	case p.WageMinutes < p.SellerValueMinutes:
		return ExchangeBelowValue
	default:
		return ExchangeAboveValue
	}
}

func (p LabourPowerPurchase) Validate() error {
	if p.SellerID.IsZero() {
		return errors.New("agent: purchase seller_id is required")
	}
	if p.BuyerID.IsZero() {
		return errors.New("agent: purchase buyer_id is required")
	}
	if p.WageMinutes < 0 {
		return errors.New("agent: wage_minutes cannot be negative")
	}
	if p.SellerValueMinutes < 0 {
		return errors.New("agent: seller_value_minutes cannot be negative")
	}
	if p.ContractDays <= 0 {
		return ErrInvalidContract
	}
	if _, err := p.AdvanceMinutes(); err != nil {
		return err
	}
	return nil
}

// Errors for the money side of the purchase (#526, R-a9ca47).
var (
	// ErrInsufficientMoneyCapital: the buyer cannot advance the wages.
	ErrInsufficientMoneyCapital = errors.New("agent: buyer's money_capital is less than wage_minutes × contract_days")
	// ErrAdvanceTooLarge: wage_minutes × contract_days does not fit.
	ErrAdvanceTooLarge = errors.New("agent: wage_minutes × contract_days is too large")
	// ErrWageFormMismatch: the purchase's daily wage is not the wage-form's.
	ErrWageFormMismatch = errors.New("agent: wage_minutes must equal the wage-form's daily_pence at the MELT (1d. = 10 min)")
	// ErrWageFormNotSellers: the wage-form belongs to someone else.
	ErrWageFormNotSellers = errors.New("agent: wage_form_id must name the seller's wage-form")
)

// AdvanceMinutes is the variable capital the purchase advances: the daily
// wage over the contract, in labour-minutes.
func (p LabourPowerPurchase) AdvanceMinutes() (LabourMinutes, error) {
	if p.WageMinutes < 0 || p.ContractDays <= 0 {
		return 0, nil
	}
	if p.WageMinutes > 0 && p.ContractDays > math.MaxInt64/int64(p.WageMinutes) {
		return 0, ErrAdvanceTooLarge
	}
	return p.WageMinutes * LabourMinutes(p.ContractDays), nil
}

// CheckWageForm ties the purchase to the seller's wage-form: Ch. 19's daily
// wage in pence is the money-form of the daily wage the purchase pays in
// labour-time, so the two must agree at the MELT (pkg/money).
func (p LabourPowerPurchase) CheckWageForm(wf WageForm) error {
	if wf.AgentID != p.SellerID {
		return ErrWageFormNotSellers
	}
	if value.LabourMinutesFromPence(money.Pence(wf.Wage.DailyPence)) != p.WageMinutes {
		return ErrWageFormMismatch
	}
	return nil
}

// AdvanceVariableCapital returns the capitalist after advancing the purchase's
// wages out of money capital. The money capital the Ch. 6 capitalist holds is
// what M—L spends; a buyer who cannot advance the wages cannot buy.
func (c Capitalist) AdvanceVariableCapital(p LabourPowerPurchase) (Capitalist, error) {
	adv, err := p.AdvanceMinutes()
	if err != nil {
		return c, err
	}
	if adv > c.MoneyCapital {
		return c, ErrInsufficientMoneyCapital
	}
	c.MoneyCapital -= adv
	return c, nil
}
