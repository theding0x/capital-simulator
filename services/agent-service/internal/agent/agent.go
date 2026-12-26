package agent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"time"
)

type ID string
type Class string
type Pence int64
type CircuitType string

const (
	CapitalistClass Class = "capitalist"
	WorkerClass     Class = "worker"
	Miser           Class = "miser"
	Owner           Class = "owner"
)

const (
	CircuitCMC CircuitType = "C-M-C"
	CircuitMCM CircuitType = "M-C-M-prime"
)

var (
	ErrInsufficientFunds = errors.New("agent: insufficient funds")
	ErrNotCapitalist     = errors.New("agent: operation requires capitalist class")
	ErrWrongClass        = errors.New("agent: operation not permitted for this class")
)

type Agent struct {
	ID            ID        `json:"id"`
	Name          string    `json:"name"`
	Class         Class     `json:"class"`
	MoneyBalance  Pence     `json:"money_balance"`
	LabourMinutes int64     `json:"labour_minutes"`
	Hoarding      bool      `json:"hoarding"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SurplusValue is always computed as MReturned - MAdvanced; never stored independently.
type CapitalCircuit struct {
	ID           ID          `json:"id"`
	AgentID      ID          `json:"agent_id"`
	MAdvanced    Pence       `json:"m_advanced"`
	CommodityID  string      `json:"commodity_id"`
	MReturned    Pence       `json:"m_returned"`
	SurplusValue Pence       `json:"surplus_value"`
	CircuitType  CircuitType `json:"circuit_type"`
	// MoneyCircuitID names the completed money circuit (Vol. II Ch. 1) whose
	// M and M′ this record carries, when it was not asserted by the caller.
	MoneyCircuitID string `json:"money_circuit_id,omitempty"`
	// SurplusOrigin is derived, never stored: see Origin.
	SurplusOrigin SurplusOrigin `json:"surplus_origin"`
	CreatedAt     time.Time     `json:"created_at"`
}

// SurplusOrigin says whether a circuit's ΔM has been accounted for.
type SurplusOrigin string

const (
	// SurplusNone: M′ equals M; there is nothing to explain.
	SurplusNone SurplusOrigin = "none"
	// SurplusUnexplained: M′ differs from M and the record shows only
	// circulation. This is the contradiction Ch. 4 ends on: the difference
	// appears in circulation, which Ch. 5 shows cannot create it.
	SurplusUnexplained SurplusOrigin = "unexplained"
	// SurplusFromProduction: M and M′ were read from a completed money
	// circuit, whose s was created by living labour in P.
	SurplusFromProduction SurplusOrigin = "production"
)

// Origin classifies the circuit's ΔM.
func (c CapitalCircuit) Origin() SurplusOrigin {
	switch {
	case c.MoneyCircuitID != "":
		return SurplusFromProduction
	case c.SurplusValue != 0:
		return SurplusUnexplained
	default:
		return SurplusNone
	}
}

func (id ID) IsZero() bool { return id == "" }

func NewID() ID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return ID(hex.EncodeToString(b))
}

func (a Agent) Validate() error {
	if a.Name == "" {
		return errors.New("agent: name is required")
	}
	switch a.Class {
	case CapitalistClass, WorkerClass, Miser, Owner:
	default:
		return errors.New("agent: unknown class")
	}
	if a.MoneyBalance < 0 {
		return errors.New("agent: money_balance cannot be negative")
	}
	return nil
}

func (c CapitalCircuit) Validate() error {
	if c.AgentID.IsZero() {
		return errors.New("circuit: agent_id is required")
	}
	if c.MAdvanced <= 0 {
		return errors.New("circuit: m_advanced must be positive")
	}
	if c.CommodityID == "" {
		return errors.New("circuit: commodity_id is required")
	}
	switch c.CircuitType {
	case CircuitCMC, CircuitMCM:
	default:
		return errors.New("circuit: unknown circuit_type")
	}
	if c.SurplusValue != c.MReturned-c.MAdvanced {
		return errors.New("circuit: surplus_value must equal m_returned - m_advanced")
	}
	return nil
}

// MayRecordCircuit reports whether the agent's class can go through a circuit of
// type t. A miser hoards instead of circulating, so no circuit is his; a worker
// or a mere owner does not buy in order to sell dearer.
func (a Agent) MayRecordCircuit(t CircuitType) error {
	switch {
	case a.Class == Miser:
		return ErrNotCapitalist
	case (a.Class == WorkerClass || a.Class == Owner) && t == CircuitMCM:
		return ErrWrongClass
	}
	return nil
}

// Advance deducts mAdvanced from MoneyBalance. Returns ErrNotCapitalist for
// Miser agents and ErrInsufficientFunds if mAdvanced > MoneyBalance.
func (a Agent) Advance(mAdvanced Pence) (Agent, error) {
	if a.Class == Miser {
		return Agent{}, ErrNotCapitalist
	}
	if mAdvanced > a.MoneyBalance {
		return Agent{}, ErrInsufficientFunds
	}
	out := a
	out.MoneyBalance -= mAdvanced
	return out, nil
}

func (a Agent) Realise(circuit CapitalCircuit) Agent {
	out := a
	out.MoneyBalance += circuit.MReturned
	return out
}

// Errors of a circuit that names a money circuit (#601, R-ea04d6).
var (
	// ErrMoneyCircuitOpen: the named circuit has not returned to M′.
	ErrMoneyCircuitOpen = errors.New("circuit: the money circuit has not completed C′—M′")
	// ErrMoneyCircuitMismatch: the circuit belongs to another agent, is not
	// M—C—M′, or its M or M′ differs from the figure the caller states.
	ErrMoneyCircuitMismatch = errors.New("circuit: does not agree with the money circuit named")
	// ErrMoneyCircuitUsed: one money circuit returns its money once.
	ErrMoneyCircuitUsed = errors.New("circuit: the money circuit is already recorded")
)

// CompletedMoneyCircuit is what a capital circuit reads from a money circuit
// that has closed at M′.
type CompletedMoneyCircuit struct {
	ID        string
	AgentID   ID
	MAdvanced Pence
	MReturned Pence
}

// FromMoneyCircuit takes c's M and M′ from m. A figure c already states must
// agree with m's.
func (c CapitalCircuit) FromMoneyCircuit(m CompletedMoneyCircuit) (CapitalCircuit, error) {
	if m.AgentID != c.AgentID || c.CircuitType != CircuitMCM ||
		(c.MAdvanced != 0 && c.MAdvanced != m.MAdvanced) ||
		(c.MReturned != 0 && c.MReturned != m.MReturned) {
		return CapitalCircuit{}, ErrMoneyCircuitMismatch
	}
	c.MoneyCircuitID = m.ID
	c.MAdvanced, c.MReturned = m.MAdvanced, m.MReturned
	c.SurplusValue = c.MReturned - c.MAdvanced
	c.SurplusOrigin = c.Origin()
	return c, nil
}

// Reinvest creates a new M-C-M' circuit using the agent's full balance as
// MAdvanced. Valid only for Capitalist agents.
func (a Agent) Reinvest(commodityID string, mReturned Pence) (CapitalCircuit, Agent, error) {
	if a.Class != CapitalistClass {
		return CapitalCircuit{}, Agent{}, ErrNotCapitalist
	}
	if a.MoneyBalance <= 0 {
		return CapitalCircuit{}, Agent{}, ErrInsufficientFunds
	}
	circuit := CapitalCircuit{
		ID:           NewID(),
		AgentID:      a.ID,
		MAdvanced:    a.MoneyBalance,
		CommodityID:  commodityID,
		MReturned:    mReturned,
		SurplusValue: mReturned - a.MoneyBalance,
		CircuitType:  CircuitMCM,
		CreatedAt:    time.Now().UTC(),
	}
	if err := circuit.Validate(); err != nil {
		return CapitalCircuit{}, Agent{}, err
	}
	advanced, err := a.Advance(circuit.MAdvanced)
	if err != nil {
		return CapitalCircuit{}, Agent{}, err
	}
	realised := advanced.Realise(circuit)
	return circuit, realised, nil
}

// Hoard sets the Hoarding flag on a Miser agent. Returns ErrNotCapitalist for
// non-Miser agents. Balance is unaffected (idempotent no-op on balance).
func (a Agent) Hoard() (Agent, error) {
	if a.Class != Miser {
		return Agent{}, ErrNotCapitalist
	}
	out := a
	out.Hoarding = true
	return out, nil
}
