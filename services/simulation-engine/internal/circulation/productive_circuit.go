package circulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// Pence is this package's legacy money magnitude: decimal pence, 100 per £1
// (Spinning Mill 1871 £422 advance is 42,200; seeds 00028-00034, 00049, 00064,
// 00069). It is not the canonical money scale (money.Pence, 240 per £1,
// ADR 0001); it stays as-is so stored and emitted values do not change.
// Convert at the package boundary with Canonical. Seed 00045 (workperiod, plain
// int64 at 240/£) and 00053 (reproduction) are other types and not part of
// circulation.Pence.
type Pence int64

// legacyPencePerPound is the scale of Pence: 100 per £1.
const legacyPencePerPound = 100

// Canonical converts p from the legacy 100-per-£ scale to canonical money.Pence
// (240 per £1), rounding half away from zero.
func (p Pence) Canonical() money.Pence { return money.Rescale(int64(p), legacyPencePerPound) }

// Errors returned by domain operations.
var (
	ErrIndivisibleProductionElement = errors.New("circulation: amount below minimum capitalisation increment")
	ErrCapitalisationNotConserved   = errors.New("circulation: delta constant + delta variable must equal amount capitalised")
	ErrSimpleReproductionNoGrowth   = errors.New("circulation: simple reproduction consumes all surplus-value; it cannot be capitalised")
	ErrCapitalisationExceedsHoard   = errors.New("circulation: amount exceeds the latent money-capital hoard")
	ErrInsufficientReserve          = errors.New("circulation: reserve draw exceeds balance")
	ErrPartialRealisation           = errors.New("circulation: commodity capital not fully realised")
	ErrNoCommodityCapital           = errors.New("circulation: no commodity capital recorded to realise")
	ErrSurplusExceeded              = errors.New("circulation: revenue, hoard and reserve would together exceed the surplus-value of C'")
	ErrValueRelationShift           = errors.New("circulation: value-relation shift detected mid-circuit")
)

// ReproductionMode describes how surplus-value is handled each circuit.
type ReproductionMode string

const (
	ReproductionSimple   ReproductionMode = "simple"
	ReproductionExtended ReproductionMode = "extended"
	ReproductionMixed    ReproductionMode = "mixed"
)

// ReserveDrawReason explains why a reserve was drawn.
type ReserveDrawReason string

const (
	ReserveDrawDelayedRealisation ReserveDrawReason = "delayed_realisation"
	ReserveDrawPriceRiseInMP      ReserveDrawReason = "price_rise_in_mp"
)

// ProductiveCircuitID is a 96-bit hex identifier.
type ProductiveCircuitID string

func (id ProductiveCircuitID) IsZero() bool { return id == "" }

// NewProductiveCircuitID generates a 96-bit hex identifier via crypto/rand.
func NewProductiveCircuitID() ProductiveCircuitID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return ProductiveCircuitID(hex.EncodeToString(b))
}

// ProductiveCircuit is the P…C'—M'—C…P form of the capital circuit.
// It starts and ends in production; circulation is the connecting link between
// two functionings of productive capital.
type ProductiveCircuit struct {
	ID                         ProductiveCircuitID  `json:"id"`
	AgentID                    string               `json:"agent_id,omitempty"`
	ConstantPence              Pence                `json:"constant_pence"`
	VariablePence              Pence                `json:"variable_pence"`
	Mode                       ReproductionMode     `json:"mode"`
	MinCapitalisationIncrement Pence                `json:"min_capitalisation_increment_pence"`
	LatentMoneyCapital         LatentMoneyCapital   `json:"latent_money_capital"`
	ReserveFund                ReserveFund          `json:"reserve_fund"`
	RevenueCircuits            []RevenueCircuit     `json:"revenue_circuits"`
	CapitalisationSteps        []CapitalisationStep `json:"capitalisation_steps"`
	ReserveDraws               []ReserveDraw        `json:"reserve_draws"`
	// ExitCommodity is C', recorded once the circuit's P has produced it.
	ExitCommodity *ExitCommodityCapital `json:"exit_commodity,omitempty"`
	// ExitRealisation is the full C'—M' sale; nil while C' is unsold.
	ExitRealisation *ExitRealisation `json:"exit_realisation,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
}

// TotalAdvance returns the active money-capital (C+V) currently deployed in production.
func (p ProductiveCircuit) TotalAdvance() Pence {
	return p.ConstantPence + p.VariablePence
}

func (p ProductiveCircuit) Validate() error {
	if p.ConstantPence <= 0 {
		return errors.New("circulation: constant_pence must be positive")
	}
	if p.VariablePence <= 0 {
		return errors.New("circulation: variable_pence must be positive")
	}
	if p.Mode != ReproductionSimple && p.Mode != ReproductionExtended && p.Mode != ReproductionMixed {
		return errors.New("circulation: mode must be simple, extended, or mixed")
	}
	if p.MinCapitalisationIncrement <= 0 {
		return errors.New("circulation: min_capitalisation_increment_pence must be positive")
	}
	return nil
}

// ValidateCapitalisation checks a proposed injection of amount, split into
// additional constant (dc) and variable (dv) capital, against the circuit's
// current state. Expanded reproduction grows P only by capitalised
// surplus-value (Vol. II Ch. 2 §II/§III), so the injection must:
//   - not occur under simple reproduction, where all surplus-value is
//     consumed as revenue;
//   - be conserved: dc + dv == amount;
//   - respect the minimum capitalisation increment (indivisible elements);
//   - not exceed the accumulated latent hoard, the only source of m.
func (p ProductiveCircuit) ValidateCapitalisation(amount, dc, dv Pence) error {
	return ValidateCapitalisation(p.Mode, p.LatentMoneyCapital.Accumulated, p.MinCapitalisationIncrement, amount, dc, dv)
}

// ValidateCapitalisation is the state-free form of
// ProductiveCircuit.ValidateCapitalisation, for stores that hold the circuit's
// fields as columns rather than as a ProductiveCircuit value.
func ValidateCapitalisation(mode ReproductionMode, hoard, minIncrement, amount, dc, dv Pence) error {
	if mode == ReproductionSimple {
		return ErrSimpleReproductionNoGrowth
	}
	if dc+dv != amount {
		return ErrCapitalisationNotConserved
	}
	if amount > 0 && amount < minIncrement {
		return ErrIndivisibleProductionElement
	}
	if amount > hoard {
		return ErrCapitalisationExceedsHoard
	}
	return nil
}

// RevenueCircuit records the c—m—c personal-consumption exit from C'—M'.
// This circuit falls outside the capital circuit entirely.
type RevenueCircuit struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	Amount              Pence               `json:"amount"`
	SpentAt             time.Time           `json:"spent_at"`
}

// LatentMoneyCapital is the hoarded m awaiting the minimum-capitalisation threshold.
// While hoarded it does not function as capital and earns no surplus-value.
type LatentMoneyCapital struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	Accumulated         Pence               `json:"accumulated"`
	Threshold           Pence               `json:"threshold"`
}

// IsArmed reports whether accumulated m has reached the minimum-capitalisation threshold.
func (l LatentMoneyCapital) IsArmed() bool { return l.Accumulated >= l.Threshold }

// CapitalisationStep records the moment a hoard crosses the threshold and is
// injected into the circuit as additional constant + variable capital.
// DeltaConstantPence + DeltaVariablePence must equal AmountInjected.
type CapitalisationStep struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	AmountInjected      Pence               `json:"amount_injected"`
	DeltaConstantPence  Pence               `json:"delta_constant_pence"`
	DeltaVariablePence  Pence               `json:"delta_variable_pence"`
	OccurredAt          time.Time           `json:"occurred_at"`
}

// ReserveFund is a part of the accumulation-fund held to absorb circulation
// disturbances. It is funded from accumulated surplus-value, never from the
// active money-capital M.
type ReserveFund struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	Balance             Pence               `json:"balance"`
}

// ReserveDraw records a single withdrawal from the reserve fund.
type ReserveDraw struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	DrawnPence          Pence               `json:"drawn_pence"`
	Reason              ReserveDrawReason   `json:"reason"`
	OccurredAt          time.Time           `json:"occurred_at"`
}
