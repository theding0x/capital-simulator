package circulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/surplusrate"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// Vol. II Ch. 1 — The Circuit of Money-Capital.

var (
	// ErrLabourMeansMismatch is returned when MeansCapacityHours ≠ LabourPowerHours.
	// Marx §I: "If the means of production at hand were insufficient, the excess labour
	// at the disposal of the purchaser could not be utilised."
	ErrLabourMeansMismatch = errors.New("circulation: means_capacity_hours must equal labour_power_hours")

	// ErrNoProductionPhase is returned when a commodity-capital record is attempted
	// without an intervening productive phase. Surplus-value arises only in P.
	ErrNoProductionPhase = errors.New("circulation: surplus-value requires a productive phase between M—C and C′")

	// ErrInvalidPhaseTransition is returned on an attempt to skip a phase or
	// re-enter a completed phase.
	ErrInvalidPhaseTransition = errors.New("circulation: invalid phase transition or re-entry of a completed phase")

	// ErrMagnitudeNotPreserved is returned when the advance magnitude is not
	// preserved across a form-change. Marx §I: "M is the same capital-value as P,
	// only it has a different mode of existence."
	ErrMagnitudeNotPreserved = errors.New("circulation: advance magnitude not preserved across form-change")

	// ErrPurchaseNotEquivalent is returned when the M—C purchase legs do not
	// sum to the money advanced (law L-MC3). M—C is a change of form, not of
	// magnitude: buying at value creates no surplus-value, so ΔM at this
	// node must be zero.
	ErrPurchaseNotEquivalent = errors.New("circulation: purchase legs must equal the money advanced (labour_amount + means_amount == advance.amount)")

	// ErrLabourPowerPurchaseUsed is returned when a purchase of labour-power
	// already opened the labour leg of another circuit: one purchase is one
	// advance of v (#526, R-60a603).
	ErrLabourPowerPurchaseUsed = errors.New("circulation: labour_power_purchase_id already opened another circuit's labour leg")

	// ErrLabourLegNotWageBill is returned when a stated labour_amount differs
	// from the wage bill of the named purchase of labour-power.
	ErrLabourLegNotWageBill = errors.New("circulation: labour_amount must equal the named purchase's wage bill at the MELT (or be omitted)")

	// ErrCompositionNotPreserved is returned when P's split into constant and
	// variable capital differs from the M—C legs that bought it. The capital
	// laid out in labour-power is the variable part, and that laid out in
	// means of production the constant part (Vol. I Ch. 8); passing from
	// M—C to P changes only their form, so c == MeansLeg.Amount and
	// v == LabourLeg.Amount.
	ErrCompositionNotPreserved = errors.New("circulation: productive capital must match the purchase legs (constant_pence == means_leg.amount, variable_pence == labour_leg.amount)")

	// ErrCapitalValueNotCarried is returned when C′ does not carry, as its
	// capital-value, the productive capital c + v that P consumed (L-Cp1), or
	// when its surplus-value is negative or the total overflows. C′ "contains
	// the capital-value P" (Vol. II Ch. 1 §II, Ch. 2 §I); a different
	// value_original would let C′ hold a capital that was never advanced
	// (#559, R-276921, R-8de162).
	ErrCapitalValueNotCarried = errors.New("circulation: commodity-capital value_original must equal the productive capital c + v, with value_surplus ≥ 0")

	// ErrRealisationExceedsValue is returned when a C′—M′ sale would realise
	// more money, cumulatively, than W(C′) = value_original + value_surplus. C′
	// is sold at its value (Vol. II Ch. 1 §III, Ch. 2 §I), so the proceeds of
	// successive sales can at most exhaust the value C′ holds (L-CM1, L-CM2;
	// #559).
	ErrRealisationExceedsValue = errors.New("circulation: realised money cannot exceed W(C′) = value_original + value_surplus")

	// ErrNothingRealised is returned when a realisation records no money.
	ErrNothingRealised = errors.New("circulation: realised_pence must be positive")
)

// MoneyCircuitID is a 96-bit hex identifier.
type MoneyCircuitID string

func (id MoneyCircuitID) IsZero() bool { return id == "" }

// NewMoneyCircuitID generates a 96-bit hex identifier via crypto/rand.
func NewMoneyCircuitID() MoneyCircuitID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return MoneyCircuitID(hex.EncodeToString(b))
}

// CircuitMoment names each of the six moments in M—C(Lp+Mp)…P…C′—M′.
type CircuitMoment string

const (
	MomentM       CircuitMoment = "M"         // opening money-capital
	MomentMC      CircuitMoment = "M-C"       // purchase phase
	MomentP       CircuitMoment = "P"         // productive state
	MomentCPrime  CircuitMoment = "C-prime"   // commodity-capital
	MomentCMPrime CircuitMoment = "C-M-prime" // realisation phase
	MomentMPrime  CircuitMoment = "M-prime"   // closed, M′ returned
)

// phaseOrder maps each moment to its linear sequence index.
var phaseOrder = map[CircuitMoment]int{
	MomentM:       0,
	MomentMC:      1,
	MomentP:       2,
	MomentCPrime:  3,
	MomentCMPrime: 4,
	MomentMPrime:  5,
}

// MoneyAdvance is M: the opening money-capital advanced to begin the circuit.
type MoneyAdvance struct {
	Amount     Pence     `json:"amount"`
	AgentID    string    `json:"agent_id,omitempty"`
	AdvancedAt time.Time `json:"advanced_at"`
}

// LabourLeg is the M—L component of the purchase phase.
//
// When the leg is sourced from agent-service's purchase of labour-power
// (#526, R-60a603), LabourPowerPurchaseID names that purchase and
// VariableMinutes is the v it advanced, in labour-time; Amount is then the
// money-form of v at the MELT. A leg stated by the caller leaves both empty.
type LabourLeg struct {
	Amount                Pence                 `json:"amount"`
	LabourPowerHours      int64                 `json:"labour_power_hours"`
	LabourPowerPurchaseID string                `json:"labour_power_purchase_id,omitempty"`
	VariableMinutes       value.VariableCapital `json:"variable_minutes,omitempty"`
	// Exchange says whether the purchase bought labour-power at, below or
	// above its value, and SellerValueMinutes is that value per day. The v
	// that enters P is what was paid; these keep a departure from the exchange
	// of equivalents visible to the circuit (#597, R-f0b766).
	Exchange           string              `json:"exchange,omitempty"`
	SellerValueMinutes value.LabourMinutes `json:"seller_value_minutes,omitempty"`
}

// labourMinutesPerPenny is the MELT at this package's 100 pence to the £:
// £1 = 2,400 labour-minutes (pkg/money), so one penny here is 24 minutes.
const labourMinutesPerPenny = money.LabourMinutesPerPound / legacyPencePerPound

// ErrNotWholePence is returned when a sourced value is not a whole number of
// pence at this package's scale (one penny is 24 labour-minutes). Rounding it
// would send into P a c or v other than the one advanced (#597, R-83fc1f).
var ErrNotWholePence = errors.New("circulation: the value advanced is not a whole number of pence (24 labour-minutes each)")

// MoneyFormOf is the exact pence of a value in labour-minutes, or
// ErrNotWholePence.
func MoneyFormOf(minutes int64) (Pence, error) {
	if minutes%labourMinutesPerPenny != 0 {
		return 0, ErrNotWholePence
	}
	return Pence(minutes / labourMinutesPerPenny), nil
}

// LabourLegFromPurchase builds the labour leg from the v that a purchase of
// labour-power advanced: the wage bill in labour-time, expressed in this
// package's pence at the MELT, rounded half-up (the handler first refuses a
// bill that is not a whole number of pence). Marx's shilling figures are
// exact (1s. = 120 min = 5 pence); VariableMinutes keeps v exact either way.
func LabourLegFromPurchase(purchaseID string, v value.VariableCapital, labourPowerHours int64) LabourLeg {
	return LabourLeg{
		Amount:                Pence(surplusrate.RoundHalfUpDiv(int64(v), labourMinutesPerPenny)),
		LabourPowerHours:      labourPowerHours,
		LabourPowerPurchaseID: purchaseID,
		VariableMinutes:       v,
	}
}

// MeansLeg is the M—MP component of the purchase phase.
type MeansLeg struct {
	Amount             Pence `json:"amount"`
	MeansCapacityHours int64 `json:"means_capacity_hours"`
	// CommodityID, Quantity and ConstantMinutes are set when the leg is
	// sourced from commodity-service: ConstantMinutes is the value of that
	// quantity, and Amount its money-form at the MELT (#597, R-0a8cac).
	CommodityID     string                `json:"means_commodity_id,omitempty"`
	Quantity        float64               `json:"means_quantity,omitempty"`
	ConstantMinutes value.ConstantCapital `json:"constant_minutes,omitempty"`
}

// PurchasePhase records M—C: the money advance split into L and MP.
type PurchasePhase struct {
	MoneyCircuitID MoneyCircuitID `json:"money_circuit_id"`
	LabourLeg      LabourLeg      `json:"labour_leg"`
	MeansLeg       MeansLeg       `json:"means_leg"`
}

// Validate enforces the proportional law: means must absorb exactly the
// labour purchased. Insufficient means waste labour; excess means starve.
func (p PurchasePhase) Validate() error {
	if p.LabourLeg.LabourPowerHours != p.MeansLeg.MeansCapacityHours {
		return ErrLabourMeansMismatch
	}
	return nil
}

// Total returns LabourLeg.Amount + MeansLeg.Amount.
func (p PurchasePhase) Total() Pence {
	return p.LabourLeg.Amount + p.MeansLeg.Amount
}

// ProductiveState is P: labour-power × means of production combined and
// functioning. ConstantPence + VariablePence must equal the original advance.
type ProductiveState struct {
	MoneyCircuitID MoneyCircuitID `json:"money_circuit_id"`
	EnteredAt      time.Time      `json:"entered_at"`
	ConstantPence  Pence          `json:"constant_pence"`
	VariablePence  Pence          `json:"variable_pence"`
}

// TotalAdvance returns c + v, which must equal the original MoneyAdvance.Amount.
func (ps ProductiveState) TotalAdvance() Pence {
	return ps.ConstantPence + ps.VariablePence
}

// CommodityCapital is C′ = C + c: the commodity-form carrying surplus-value.
// ValueOriginal is the carried-over capital-value (= the original advance).
// ValueSurplus is the surplus-value crystallised in the commodity body.
type CommodityCapital struct {
	MoneyCircuitID MoneyCircuitID `json:"money_circuit_id"`
	CommodityID    string         `json:"commodity_id,omitempty"`
	ValueOriginal  Pence          `json:"value_original"`
	ValueSurplus   Pence          `json:"value_surplus"`
}

// Total returns C′ = ValueOriginal + ValueSurplus.
func (cc CommodityCapital) Total() Pence {
	return cc.ValueOriginal + cc.ValueSurplus
}

// Realisation records C′—M′, the sale of commodity-capital for money.
//
// RealisedPence is the cumulative money realised so far. A request to record
// a sale carries only the proceeds of that sale; the circuit accumulates them
// (WithRealisation). The circuit closes at M′ only when the cumulative total
// equals W(C′). Quantity sold (lbs) is deliberately not stored: this circuit
// carries value, not bodies; the Ch. 2 and Ch. 3 circuits carry quantities.
type Realisation struct {
	MoneyCircuitID MoneyCircuitID `json:"money_circuit_id"`
	SoldAt         time.Time      `json:"sold_at"`
	RealisedPence  Pence          `json:"realised_pence"`
}

// MoneyCircuit is the M—C(Lp+Mp)…P…C′—M′ form of capital in motion.
// Capital opens and closes in money-form; valorisation is M′ − M.
type MoneyCircuit struct {
	ID          MoneyCircuitID    `json:"id"`
	Advance     MoneyAdvance      `json:"advance"`
	Moment      CircuitMoment     `json:"moment"`
	Purchase    *PurchasePhase    `json:"purchase,omitempty"`
	Productive  *ProductiveState  `json:"productive,omitempty"`
	Commodity   *CommodityCapital `json:"commodity,omitempty"`
	Realisation *Realisation      `json:"realisation,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}

// SurplusRealised returns M′ − M. Valorisation is the difference between the
// money that returns and the money advanced, and M′ exists only when C′ has
// been sold in its entirety. Before the circuit closes at M′ it has recovered
// part of its capital in money-form; that is not a loss, and nothing has yet
// been valorised, so the figure is 0. Positive once closed ⇒ valorising;
// zero ⇒ simple reproduction.
func (mc MoneyCircuit) SurplusRealised() Pence {
	if mc.Moment != MomentMPrime || mc.Realisation == nil {
		return 0
	}
	return mc.Realisation.RealisedPence - mc.Advance.Amount
}

// realisedSoFar is the cumulative money realised in C′—M′ (0 if none).
func (mc MoneyCircuit) realisedSoFar() Pence {
	if mc.Realisation == nil {
		return 0
	}
	return mc.Realisation.RealisedPence
}

// UnrealisedPence is the part of W(C′) still held in commodity-form: the
// value of the yet unsold remainder of the product, which remains
// commodity-capital rather than being annihilated (L-CM2: circulation neither
// creates nor destroys value). It is W(C′) when nothing has been sold, and 0
// when no C′ has been recorded.
func (mc MoneyCircuit) UnrealisedPence() Pence {
	if mc.Commodity == nil {
		return 0
	}
	return mc.Commodity.Total() - mc.realisedSoFar()
}

// WithRealisation returns the circuit after one more sale of C′: the proceeds
// are added to the cumulative figure, SoldAt is that of the latest sale, and
// the circuit closes at M′ exactly when the cumulative total equals W(C′),
// otherwise it stays at C′—M′. It does not validate; see CheckRealisation.
func (mc MoneyCircuit) WithRealisation(r Realisation) MoneyCircuit {
	r.MoneyCircuitID = mc.ID
	r.RealisedPence += mc.realisedSoFar()
	mc.Realisation = &r
	mc.Moment = MomentCMPrime
	if mc.Commodity != nil && r.RealisedPence == mc.Commodity.Total() {
		mc.Moment = MomentMPrime
	}
	return mc
}

// CheckPurchase enforces the M—C invariants against this circuit's advance:
// first the proportional law of §I (PurchasePhase.Validate), then law L-MC3,
// MoneyAdvance.Amount == LabourLeg.Amount + MeansLeg.Amount. The equivalence
// belongs to the circuit rather than to the purchase alone, because a
// purchase is "equivalent" only relative to the money it converts.
func (mc MoneyCircuit) CheckPurchase(p PurchasePhase) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.Total() != mc.Advance.Amount {
		return ErrPurchaseNotEquivalent
	}
	return nil
}

// CheckProductive enforces the M—C → P invariants against this circuit:
// the magnitude law (c + v == M, ErrMagnitudeNotPreserved) and then the
// composition law (c == MeansLeg.Amount, v == LabourLeg.Amount,
// ErrCompositionNotPreserved). Marx §II: productive capital "consumes its
// own component parts", and those parts are the commodities M—C bought, so
// the split into c and v is settled at M—C, not chosen afresh at P. A
// circuit with no recorded purchase has no legs to compare against and
// returns ErrInvalidPhaseTransition.
func (mc MoneyCircuit) CheckProductive(ps ProductiveState) error {
	if mc.Purchase == nil {
		return ErrInvalidPhaseTransition
	}
	if ps.TotalAdvance() != mc.Advance.Amount {
		return ErrMagnitudeNotPreserved
	}
	if ps.ConstantPence != mc.Purchase.MeansLeg.Amount || ps.VariablePence != mc.Purchase.LabourLeg.Amount {
		return ErrCompositionNotPreserved
	}
	return nil
}

// CheckCommodity enforces the P → C′ invariants against this circuit (#559,
// R-276921), the C′ counterpart of CheckPurchase and CheckProductive. C′
// requires a productive phase (ErrNoProductionPhase), and its capital-value
// must be the c + v that P consumed (L-Cp1): "The 10,000 lbs. of yarn
// therefore represent a value of £500", of which £422 is the capital-value
// carried over and £78 the surplus-value created in P. Surplus-value may be
// zero (simple reproduction) but not negative, and the total must be
// representable (ErrCapitalValueNotCarried). Last, s must be what P's living
// labour yields over v (ErrSurplusNotFromLabour): ΔM ≙ s, and s arises in P.
func (mc MoneyCircuit) CheckCommodity(cc CommodityCapital) error {
	if mc.Productive == nil {
		return ErrNoProductionPhase
	}
	if cc.ValueSurplus < 0 || cc.ValueOriginal > math.MaxInt64-cc.ValueSurplus {
		return ErrCapitalValueNotCarried
	}
	if cc.ValueOriginal != mc.Productive.TotalAdvance() {
		return ErrCapitalValueNotCarried
	}
	return mc.checkSurplusFromP(cc.ValueSurplus)
}

// checkSurplusFromP ties C′'s surplus-value to the labour performed in P
// (#581, R-6d54cd, L-Mp2). The labour-power bought at M—C works its
// LabourPowerHours in P; the value that labour adds, less v, is the only s
// C′ may carry. Without a recorded purchase there is no labour to count.
func (mc MoneyCircuit) checkSurplusFromP(surplus Pence) error {
	if mc.Purchase == nil {
		return ErrNoProductionPhase
	}
	hours := mc.Purchase.LabourLeg.LabourPowerHours
	if hours < 0 || hours > math.MaxInt64/60 {
		return ErrSurplusNotFromLabour
	}
	return checkSurplusFromLabour(hours*60, mc.Productive.VariablePence, surplus)
}

// CheckRealisation enforces the C′—M′ invariants against this circuit's C′
// (#559, R-276921; R-3e7159). Vol. II Ch. 1 §III treats the sale of C′ as
// successive: if the capitalist sells "only 7,440 lbs. at their value of
// £372", he has replaced only the constant capital and must sell the whole
// product to realise the surplus-value. A partial sale is therefore accepted,
// the proceeds accumulate, and the sum may reach but not pass W(C′): C′ is
// sold at its value, and the money it returns cannot exceed the value it holds
// (L-CM1, L-CM2). r.RealisedPence is the proceeds of this sale alone.
func (mc MoneyCircuit) CheckRealisation(r Realisation) error {
	if mc.Commodity == nil {
		return ErrNoCommodityCapital
	}
	if r.RealisedPence <= 0 {
		return ErrNothingRealised
	}
	if r.RealisedPence > mc.UnrealisedPence() {
		return ErrRealisationExceedsValue
	}
	return nil
}

// CanRealise returns nil while C′ may still be sold: the circuit stands at
// C′ or already at C′—M′ (a partial sale). Once it has closed at M′, or
// before C′ exists, a sale is an invalid phase transition.
func (mc MoneyCircuit) CanRealise() error {
	if mc.Moment == MomentCPrime || mc.Moment == MomentCMPrime {
		return nil
	}
	return ErrInvalidPhaseTransition
}

// CanTransitionTo returns nil if the circuit can legally advance to next.
// Phases must appear in strict linear order; skipping or reversing is forbidden.
func (mc MoneyCircuit) CanTransitionTo(next CircuitMoment) error {
	currentRank, ok := phaseOrder[mc.Moment]
	if !ok {
		return ErrInvalidPhaseTransition
	}
	nextRank, ok := phaseOrder[next]
	if !ok {
		return ErrInvalidPhaseTransition
	}
	if nextRank != currentRank+1 {
		return ErrInvalidPhaseTransition
	}
	return nil
}
