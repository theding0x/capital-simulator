// Package circulation — Vol. II Ch. 4: The Three Formulas of the Circuit.
// IndustrialCapital is the synthesis that shows every industrial capital
// occupying all three stages (M, P, C) simultaneously — Marx's Nebeneinander.
package circulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"time"
)

// newHexID returns a 96-bit (12-byte) random identifier as a hex string.
func newHexID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// --- Sentinel errors --------------------------------------------------------

var (
	ErrNonCapitalCounterparty    = errors.New("circulation: metamorphosis interlock requires both sides to be capital-form")
	ErrCreditWithoutMoneyEconomy = errors.New("circulation: cannot transition to EconomyCredit without first establishing EconomyMoney")
	ErrSinkingFundMismatch       = errors.New("circulation: annual_payment_pence * lifetime_years must equal fixed_capital_pence")
	ErrNonZeroDirectionPence     = errors.New("circulation: direction_pence must be non-zero for a value-revolution event")
	ErrUnknownAffecting          = errors.New("circulation: affecting must be means_of_production, labour_power or output")
	ErrStageBlocked              = errors.New("circulation: the stage is blocked by an open stagnation block")
	ErrPartsExceedCapital        = errors.New("circulation: capital parts would exceed the capital's total_pence")
	ErrPartsIncomplete           = errors.New("circulation: recorded capital parts do not account for total_pence; state the distribution")
	ErrInterlockCounterparty     = errors.New("circulation: interlock seller must be another recorded industrial capital")
	ErrSinkingFundComplete       = errors.New("circulation: the sinking fund already holds the whole fixed capital")
	ErrBadSupplyDemand           = errors.New("circulation: constant, variable and surplus pence must be non-negative, c + v positive and c + v + s within range")
	ErrNoProductiveCircuit       = errors.New("circulation: supply and demand need a productive circuit; the capital names none")
	ErrOtherProductiveCircuit    = errors.New("circulation: productive_circuit_id is not the capital's productive circuit")
	ErrNoCircuitSurplus          = errors.New("circulation: the productive circuit has recorded no C', so it has no surplus-value yet")
	ErrSupplyDemandDisagrees     = errors.New("circulation: stated c, v or s differ from the productive circuit's over the stated turnovers")
	ErrBackdatedMove             = errors.New("circulation: a move cannot be dated before the latest stage distribution")
	ErrBadStageMove              = errors.New("circulation: a part moves only to the next form of the circuit (money, production, commodity, money)")
	ErrBadPartPence              = errors.New("circulation: pence to move must be positive and no more than the part holds")
	ErrSnapshotDisagrees         = errors.New("circulation: stated distribution disagrees with the recorded capital parts")
	ErrStagesNotCoexisting       = errors.New("circulation: with no stagnation block open, a capital that holds all three forms cannot empty one of them")
)

// --- CapitalStage -----------------------------------------------------------

// CapitalStage names the three functional forms of industrial capital.
type CapitalStage string

const (
	StageMoney      CapitalStage = "money"
	StageProduction CapitalStage = "production"
	StageCommodity  CapitalStage = "commodity"
)

// --- IndustrialCapitalStatus ------------------------------------------------

// IndustrialCapitalStatus tracks whether the capital is running or halted by
// a persistent stagnation block.
type IndustrialCapitalStatus string

const (
	StatusActive IndustrialCapitalStatus = "active"
	StatusHalted IndustrialCapitalStatus = "halted"
)

// --- EconomyMode ------------------------------------------------------------

// EconomyMode names the mode of the economy in which this industrial capital
// operates. EconomyCredit presupposes EconomyMoney.
type EconomyMode string

const (
	EconomyNatural EconomyMode = "natural"
	EconomyMoney   EconomyMode = "money"
	EconomyCredit  EconomyMode = "credit"
)

// --- StageBlockReason -------------------------------------------------------

// StageBlockReason names the cause of a stagnation block at one stage.
type StageBlockReason string

const (
	BlockUnsoldCommodity          StageBlockReason = "unsold_commodity"
	BlockMissingMeansOfProduction StageBlockReason = "missing_means_of_production"
	BlockDelayedMoneyReturn       StageBlockReason = "delayed_money_return"
)

// --- MPSourceOrigin ---------------------------------------------------------

// MPSourceOrigin names the origin of means of production entering a circuit.
// Extends Ch. 3's MeansOfProductionSourceKind to include non-capitalist
// sources. Only OriginCapitalist and OriginMerchant may appear in a
// MetamorphosisInterlock.
type MPSourceOrigin string

const (
	OriginCapitalist            MPSourceOrigin = "capitalist"
	OriginNonCapitalistProducer MPSourceOrigin = "non_capitalist_producer"
	OriginMerchant              MPSourceOrigin = "merchant"
	OriginIndependentLabourer   MPSourceOrigin = "independent_labourer"
	OriginImport                MPSourceOrigin = "import"
)

// isCapitalForm reports whether the origin is a capital-form seller.
func (o MPSourceOrigin) isCapitalForm() bool {
	return o == OriginCapitalist || o == OriginMerchant
}

// --- ValueRevolutionAffecting -----------------------------------------------

// ValueRevolutionAffecting names which element of the circuit is repriced.
type ValueRevolutionAffecting string

const (
	AffectingMeansOfProduction ValueRevolutionAffecting = "means_of_production"
	AffectingLabourPower       ValueRevolutionAffecting = "labour_power"
	AffectingOutput            ValueRevolutionAffecting = "output"
)

// --- ID types ---------------------------------------------------------------

// IndustrialCapitalID is a 96-bit hex identifier.
type IndustrialCapitalID string

func (id IndustrialCapitalID) IsZero() bool { return id == "" }

// NewIndustrialCapitalID generates a 96-bit hex identifier via crypto/rand.
func NewIndustrialCapitalID() IndustrialCapitalID {
	return IndustrialCapitalID(newHexID())
}

// CapitalPartID is a 96-bit hex identifier for a CapitalPart.
type CapitalPartID string

func (id CapitalPartID) IsZero() bool { return id == "" }

// NewCapitalPartID generates a 96-bit hex identifier via crypto/rand.
func NewCapitalPartID() CapitalPartID { return CapitalPartID(newHexID()) }

// StageDistributionID is a 96-bit hex identifier.
type StageDistributionID string

func (id StageDistributionID) IsZero() bool { return id == "" }

// NewStageDistributionID generates a 96-bit hex identifier via crypto/rand.
func NewStageDistributionID() StageDistributionID { return StageDistributionID(newHexID()) }

// StageBlockID is a 96-bit hex identifier.
type StageBlockID string

func (id StageBlockID) IsZero() bool { return id == "" }

// NewStageBlockID generates a 96-bit hex identifier via crypto/rand.
func NewStageBlockID() StageBlockID { return StageBlockID(newHexID()) }

// ValueRevolutionEventID is a 96-bit hex identifier.
type ValueRevolutionEventID string

func (id ValueRevolutionEventID) IsZero() bool { return id == "" }

// NewValueRevolutionEventID generates a 96-bit hex identifier via crypto/rand.
func NewValueRevolutionEventID() ValueRevolutionEventID {
	return ValueRevolutionEventID(newHexID())
}

// MoneyCapitalSetFreeID is a 96-bit hex identifier.
type MoneyCapitalSetFreeID string

func (id MoneyCapitalSetFreeID) IsZero() bool { return id == "" }

// NewMoneyCapitalSetFreeID generates a 96-bit hex identifier via crypto/rand.
func NewMoneyCapitalSetFreeID() MoneyCapitalSetFreeID {
	return MoneyCapitalSetFreeID(newHexID())
}

// MoneyCapitalTiedUpID is a 96-bit hex identifier.
type MoneyCapitalTiedUpID string

func (id MoneyCapitalTiedUpID) IsZero() bool { return id == "" }

// NewMoneyCapitalTiedUpID generates a 96-bit hex identifier via crypto/rand.
func NewMoneyCapitalTiedUpID() MoneyCapitalTiedUpID {
	return MoneyCapitalTiedUpID(newHexID())
}

// MetamorphosisInterlockID is a 96-bit hex identifier.
type MetamorphosisInterlockID string

func (id MetamorphosisInterlockID) IsZero() bool { return id == "" }

// NewMetamorphosisInterlockID generates a 96-bit hex identifier via crypto/rand.
func NewMetamorphosisInterlockID() MetamorphosisInterlockID {
	return MetamorphosisInterlockID(newHexID())
}

// SupplyDemandImbalanceID is a 96-bit hex identifier.
type SupplyDemandImbalanceID string

func (id SupplyDemandImbalanceID) IsZero() bool { return id == "" }

// NewSupplyDemandImbalanceID generates a 96-bit hex identifier via crypto/rand.
func NewSupplyDemandImbalanceID() SupplyDemandImbalanceID {
	return SupplyDemandImbalanceID(newHexID())
}

// SinkingFundID is a 96-bit hex identifier.
type SinkingFundID string

func (id SinkingFundID) IsZero() bool { return id == "" }

// NewSinkingFundID generates a 96-bit hex identifier via crypto/rand.
func NewSinkingFundID() SinkingFundID { return SinkingFundID(newHexID()) }

// --- IndustrialCapital ------------------------------------------------------

// IndustrialCapital is the synthesising aggregate for Vol. II Ch. 4. It
// references one MoneyCircuit (Ch. 1), one ProductiveCircuit (Ch. 2), and one
// CommodityCircuit (Ch. 3) as views of the same advanced capital. Parts of
// the capital occupy all three stages simultaneously (Nebeneinander).
// §: "every individual industrial capital is present simultaneously in all
// three circuits."
type IndustrialCapital struct {
	ID                       IndustrialCapitalID     `json:"id"`
	AgentID                  string                  `json:"agent_id"`
	MoneyCircuitID           MoneyCircuitID          `json:"money_circuit_id"`
	ProductiveCircuitID      ProductiveCircuitID     `json:"productive_circuit_id"`
	CommodityCircuitID       CommodityCircuitID      `json:"commodity_circuit_id"`
	TotalPence               Pence                   `json:"total_pence"`
	EconomyMode              EconomyMode             `json:"economy_mode"`
	StagnationToleranceTicks int64                   `json:"stagnation_tolerance_ticks"`
	Status                   IndustrialCapitalStatus `json:"status"`
	// Parts are the recorded CapitalParts, populated on Get.
	Parts []CapitalPart `json:"parts,omitempty"`
	// Latest is the most recent StageDistribution, populated on Get.
	Latest *StageDistribution `json:"latest_distribution,omitempty"`
	// OpenBlocks are the currently open stagnation blocks, populated on Get.
	OpenBlocks []StageBlock `json:"open_blocks,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// TransitionEconomy advances the economy mode and enforces the presupposition
// that credit requires money (Vol. II Ch. 4 "Three Formulas"): a direct leap
// from EconomyNatural (or no mode) to EconomyCredit returns
// ErrCreditWithoutMoneyEconomy. Any other well-formed transition is accepted
// and the updated IndustrialCapital is returned.
func (ic IndustrialCapital) TransitionEconomy(to EconomyMode) (IndustrialCapital, error) {
	if to == EconomyCredit && ic.EconomyMode != EconomyMoney {
		return ic, ErrCreditWithoutMoneyEconomy
	}
	ic.EconomyMode = to
	return ic, nil
}

// Validate checks required fields.
func (ic IndustrialCapital) Validate() error {
	if ic.TotalPence <= 0 {
		return fmt.Errorf("circulation: total_pence must be positive")
	}
	switch ic.EconomyMode {
	case EconomyNatural, EconomyMoney, EconomyCredit:
	default:
		return fmt.Errorf("circulation: unknown economy_mode %q", ic.EconomyMode)
	}
	if ic.StagnationToleranceTicks < 0 {
		return fmt.Errorf("circulation: stagnation_tolerance_ticks must be non-negative")
	}
	return nil
}

// --- Stagnation -------------------------------------------------------------

// StagnationTick is the length of one stagnation tick: one day, the reading of
// a tick the Vol. I Ch. 15 machinery seeds already use.
const StagnationTick = 24 * time.Hour

// StatusAt derives the capital's status at now from its stage blocks: it is
// halted while any open block has lasted longer than StagnationToleranceTicks
// ("If this lasts for some time, production is restricted and the entire
// process brought to a halt"). Closing the block makes it active again. A
// tolerance of zero sets no bound, so it never halts.
func (ic IndustrialCapital) StatusAt(blocks []StageBlock, now time.Time) IndustrialCapitalStatus {
	if ic.StagnationToleranceTicks <= 0 {
		return StatusActive
	}
	for _, b := range blocks {
		if !b.IsOpen() {
			continue
		}
		d := now.Sub(b.OpenedAt)
		ticks, rest := int64(d/StagnationTick), d%StagnationTick
		if ticks > ic.StagnationToleranceTicks || (ticks == ic.StagnationToleranceTicks && rest > 0) {
			return StatusHalted
		}
	}
	return StatusActive
}

// AdmitPart checks a new CapitalPart against the capital: its stage must exist
// and not be blocked, and the parts together may not exceed the whole capital.
func (ic IndustrialCapital) AdmitPart(part CapitalPart, recorded []CapitalPart, blocks []StageBlock) error {
	switch part.Stage {
	case StageMoney, StageProduction, StageCommodity:
	default:
		return fmt.Errorf("circulation: unknown stage %q", part.Stage)
	}
	if part.Pence <= 0 {
		return fmt.Errorf("circulation: part pence must be positive")
	}
	for _, b := range blocks {
		if b.IsOpen() && b.Stage == part.Stage {
			return ErrStageBlocked
		}
	}
	room := ic.TotalPence
	for _, p := range recorded {
		room -= p.Pence
		if room < 0 {
			return ErrPartsExceedCapital
		}
	}
	if part.Pence > room {
		return ErrPartsExceedCapital
	}
	return nil
}

// DistributionFromParts sums the recorded parts by stage. It returns
// ErrPartsIncomplete unless together they make up exactly total.
func DistributionFromParts(parts []CapitalPart, total Pence) (StageDistribution, error) {
	var sd StageDistribution
	room := total
	for _, p := range parts {
		if p.Pence < 0 || p.Pence > room {
			return StageDistribution{}, ErrPartsIncomplete
		}
		room -= p.Pence
		switch p.Stage {
		case StageMoney:
			sd.MoneyPence += p.Pence
		case StageProduction:
			sd.ProductionPence += p.Pence
		case StageCommodity:
			sd.CommodityPence += p.Pence
		default:
			return StageDistribution{}, ErrPartsIncomplete
		}
	}
	if room != 0 {
		return StageDistribution{}, ErrPartsIncomplete
	}
	return sd, nil
}

// Next returns the functional form a part passes into from s: money buys the
// elements of production, production yields commodities, commodities are sold
// for money.
func (s CapitalStage) Next() CapitalStage {
	switch s {
	case StageMoney:
		return StageProduction
	case StageProduction:
		return StageCommodity
	case StageCommodity:
		return StageMoney
	}
	return ""
}

// Coexists reports whether all three forms are present at once.
func (sd StageDistribution) Coexists() bool {
	return sd.MoneyPence > 0 && sd.ProductionPence > 0 && sd.CommodityPence > 0
}

// sumByStage adds up the parts stage by stage.
func sumByStage(parts []CapitalPart) StageDistribution {
	var sd StageDistribution
	for _, p := range parts {
		switch p.Stage {
		case StageMoney:
			sd.MoneyPence += p.Pence
		case StageProduction:
			sd.ProductionPence += p.Pence
		case StageCommodity:
			sd.CommodityPence += p.Pence
		}
	}
	return sd
}

func anyOpen(blocks []StageBlock) bool {
	for _, b := range blocks {
		if b.IsOpen() {
			return true
		}
	}
	return false
}

// PartMove is the result of passing capital from one form into the next.
// Source is what stays behind when only a share of the part moved.
type PartMove struct {
	Moved  CapitalPart  `json:"moved"`
	Source *CapitalPart `json:"source,omitempty"`
}

// MovePart passes pence of part into stage to at time at; zero pence moves the
// whole part, anything less divides it. The destination must be the next form
// of the circuit and not blocked. While no stagnation block is open, a capital
// whose parts hold all three forms may not empty one of them (Vol. II Ch. 4,
// "present simultaneously in all three circuits").
func (ic IndustrialCapital) MovePart(parts []CapitalPart, blocks []StageBlock, id CapitalPartID, pence Pence, to CapitalStage, at time.Time) (PartMove, error) {
	i := 0
	for i < len(parts) && parts[i].ID != id {
		i++
	}
	if i == len(parts) {
		return PartMove{}, fmt.Errorf("circulation: unknown capital part %q", id)
	}
	part := parts[i]
	if to != part.Stage.Next() {
		return PartMove{}, ErrBadStageMove
	}
	if pence == 0 {
		pence = part.Pence
	}
	if pence < 0 || pence > part.Pence {
		return PartMove{}, ErrBadPartPence
	}
	for _, b := range blocks {
		if b.IsOpen() && b.Stage == to {
			return PartMove{}, ErrStageBlocked
		}
	}
	after := append([]CapitalPart(nil), parts...)
	var mv PartMove
	if pence == part.Pence {
		part.Stage, part.EnteredStageAt = to, at
		after[i] = part
		mv.Moved = part
	} else {
		rest := part
		rest.Pence -= pence
		after[i] = rest
		mv.Source = &rest
		mv.Moved = CapitalPart{ID: NewCapitalPartID(), IndustrialCapitalID: part.IndustrialCapitalID, Pence: pence, Stage: to, EnteredStageAt: at}
		after = append(after, mv.Moved)
	}
	if !anyOpen(blocks) && sumByStage(parts).Coexists() && !sumByStage(after).Coexists() {
		return PartMove{}, ErrStagesNotCoexisting
	}
	return mv, nil
}

// Snapshot settles the distribution to record. Stated all zero, it is computed
// from the parts, which must account for the whole capital. Otherwise the
// stated amounts must agree with the parts: equal to them when they account for
// the whole capital, and containing them when they account for only some of it.
// In steady state (the previous distribution held all three forms and no block
// is open) the new one must hold all three too.
func (ic IndustrialCapital) Snapshot(stated StageDistribution, parts []CapitalPart, previous *StageDistribution, blocks []StageBlock) (StageDistribution, error) {
	sd := stated
	computed, partsErr := DistributionFromParts(parts, ic.TotalPence)
	if stated.MoneyPence == 0 && stated.ProductionPence == 0 && stated.CommodityPence == 0 {
		if partsErr != nil {
			return StageDistribution{}, partsErr
		}
		sd.MoneyPence, sd.ProductionPence, sd.CommodityPence = computed.MoneyPence, computed.ProductionPence, computed.CommodityPence
	} else {
		if err := sd.Validate(ic.TotalPence); err != nil {
			return StageDistribution{}, err
		}
		held := sumByStage(parts)
		if sd.MoneyPence < held.MoneyPence || sd.ProductionPence < held.ProductionPence || sd.CommodityPence < held.CommodityPence {
			return StageDistribution{}, ErrSnapshotDisagrees
		}
	}
	if previous != nil && previous.Coexists() && !anyOpen(blocks) && !sd.Coexists() {
		return StageDistribution{}, ErrStagesNotCoexisting
	}
	return sd, nil
}

// EnlargeParts rescales parts that account for oldTotal so that they account
// for newTotal in the same proportions; the last part in circuit order absorbs
// the rounding. ok is false, and nothing changes, if the parts do not account
// for oldTotal.
func EnlargeParts(parts []CapitalPart, oldTotal, newTotal Pence) ([]CapitalPart, bool) {
	if _, err := DistributionFromParts(parts, oldTotal); err != nil || len(parts) == 0 || oldTotal <= 0 || newTotal < oldTotal {
		return nil, false
	}
	out := make([]CapitalPart, 0, len(parts))
	for _, stage := range []CapitalStage{StageMoney, StageProduction, StageCommodity} {
		for _, p := range parts {
			if p.Stage == stage {
				out = append(out, p)
			}
		}
	}
	room := newTotal
	for i := range out[:len(out)-1] {
		hi, lo := bits.Mul64(uint64(out[i].Pence), uint64(newTotal))
		q, _ := bits.Div64(hi, lo, uint64(oldTotal))
		out[i].Pence = Pence(q)
		room -= out[i].Pence
	}
	out[len(out)-1].Pence = room
	return out, true
}

// --- CapitalPart ------------------------------------------------------------

// CapitalPart is a divided share of the industrial capital currently present
// at one stage. Several parts of the same capital exist simultaneously, each
// at a different stage — Marx's Nebeneinander.
type CapitalPart struct {
	ID                  CapitalPartID       `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	Pence               Pence               `json:"pence"`
	Stage               CapitalStage        `json:"stage"`
	EnteredStageAt      time.Time           `json:"entered_stage_at"`
}

// --- StageDistribution ------------------------------------------------------

// StageDistribution is a snapshot of the capital's split across the three
// stages at a point in time.
// Invariant: MoneyPence + ProductionPence + CommodityPence == IndustrialCapital.TotalPence.
type StageDistribution struct {
	ID                  StageDistributionID `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	At                  time.Time           `json:"at"`
	MoneyPence          Pence               `json:"money_pence"`
	ProductionPence     Pence               `json:"production_pence"`
	CommodityPence      Pence               `json:"commodity_pence"`
}

// Total returns MoneyPence + ProductionPence + CommodityPence.
func (sd StageDistribution) Total() Pence {
	return sd.MoneyPence + sd.ProductionPence + sd.CommodityPence
}

// Validate checks that the three pence fields are non-negative and that their
// sum equals expectedTotal (when expectedTotal > 0).
func (sd StageDistribution) Validate(expectedTotal Pence) error {
	if sd.MoneyPence < 0 || sd.ProductionPence < 0 || sd.CommodityPence < 0 {
		return fmt.Errorf("circulation: stage distribution pence must be non-negative")
	}
	if expectedTotal > 0 && sd.Total() != expectedTotal {
		return fmt.Errorf("circulation: stage distribution total %d != industrial capital total %d",
			sd.Total(), expectedTotal)
	}
	return nil
}

// --- StageBlock -------------------------------------------------------------

// StageBlock records a stagnation at one stage. While ClosedAt is nil, new
// capital parts trying to enter Stage are deferred.
// §: "every stagnation in succession carries disorder into co-existence"
type StageBlock struct {
	ID                  StageBlockID        `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	Stage               CapitalStage        `json:"stage"`
	Reason              StageBlockReason    `json:"reason"`
	OpenedAt            time.Time           `json:"opened_at"`
	ClosedAt            *time.Time          `json:"closed_at,omitempty"`
}

// IsOpen reports whether the block has not been closed.
func (b StageBlock) IsOpen() bool { return b.ClosedAt == nil }

// --- ValueRevolutionEvent ---------------------------------------------------

// ValueRevolutionEvent records a price change on means of production, labour
// power, or output. DirectionPence > 0 means prices rose (money tied up);
// DirectionPence < 0 means prices fell (money set free).
//
// Ch. 15 extends the record with BasisPointsChange (the percentage change
// expressed in basis points, e.g., -2000 for a 20% fall) and
// RevaluedCapitalPence (the new advance required after the revolution, derived
// by DeriveRevaluedCapital and stored here for quick reference).
// §: "value (prices) fall — a part of the money-capital existing hitherto
// is set free … The opposite occurs if the value of the elements of
// replacement of a commodity-capital increases."
type ValueRevolutionEvent struct {
	ID                   ValueRevolutionEventID   `json:"id"`
	IndustrialCapitalID  IndustrialCapitalID      `json:"industrial_capital_id"`
	Affecting            ValueRevolutionAffecting `json:"affecting"`
	DirectionPence       Pence                    `json:"direction_pence"`
	OccurredAt           time.Time                `json:"occurred_at"`
	BasisPointsChange    int64                    `json:"basis_points_change"`
	RevaluedCapitalPence Pence                    `json:"revalued_capital_pence"`
}

// Validate checks that DirectionPence is non-zero.
func (e ValueRevolutionEvent) Validate() error {
	if e.DirectionPence == 0 {
		return ErrNonZeroDirectionPence
	}
	return nil
}

// MoneyCapitalSetFree records the money capital freed when input prices fall.
type MoneyCapitalSetFree struct {
	ID                     MoneyCapitalSetFreeID  `json:"id"`
	ValueRevolutionEventID ValueRevolutionEventID `json:"value_revolution_event_id"`
	IndustrialCapitalID    IndustrialCapitalID    `json:"industrial_capital_id"`
	AmountPence            Pence                  `json:"amount_pence"`
}

// MoneyCapitalTiedUp records the additional money capital required when input
// prices rise.
type MoneyCapitalTiedUp struct {
	ID                     MoneyCapitalTiedUpID   `json:"id"`
	ValueRevolutionEventID ValueRevolutionEventID `json:"value_revolution_event_id"`
	IndustrialCapitalID    IndustrialCapitalID    `json:"industrial_capital_id"`
	AmountPence            Pence                  `json:"amount_pence"`
}

// --- ValueRevolutionResult --------------------------------------------------

// ValueRevolutionResult bundles the event with the emitted record.
type ValueRevolutionResult struct {
	Event   ValueRevolutionEvent `json:"event"`
	SetFree *MoneyCapitalSetFree `json:"set_free,omitempty"`
	TiedUp  *MoneyCapitalTiedUp  `json:"tied_up,omitempty"`
}

// ApplyValueRevolution creates the SetFree or TiedUp record an event calls for.
// Only a change in the value of the elements of productive capital (means of
// production or labour-power) calls for one: DirectionPence > 0 ties
// money-capital up, DirectionPence < 0 sets it free. A change in the value of
// the output appreciates or depreciates the commodity-capital on hand, so the
// event is recorded with neither.
func ApplyValueRevolution(evt ValueRevolutionEvent) (ValueRevolutionResult, error) {
	if err := evt.Validate(); err != nil {
		return ValueRevolutionResult{}, err
	}
	res := ValueRevolutionResult{Event: evt}
	switch evt.Affecting {
	case AffectingOutput:
		return res, nil
	case AffectingMeansOfProduction, AffectingLabourPower:
	default:
		return ValueRevolutionResult{}, ErrUnknownAffecting
	}
	if evt.DirectionPence > 0 {
		res.TiedUp = &MoneyCapitalTiedUp{
			ID:                     NewMoneyCapitalTiedUpID(),
			ValueRevolutionEventID: evt.ID,
			IndustrialCapitalID:    evt.IndustrialCapitalID,
			AmountPence:            evt.DirectionPence,
		}
	} else {
		res.SetFree = &MoneyCapitalSetFree{
			ID:                     NewMoneyCapitalSetFreeID(),
			ValueRevolutionEventID: evt.ID,
			IndustrialCapitalID:    evt.IndustrialCapitalID,
			AmountPence:            -evt.DirectionPence,
		}
	}
	return res, nil
}

// --- MetamorphosisInterlock -------------------------------------------------

// MetamorphosisInterlock records that one industrial capital's M—C is the
// counterpart of another's C—M, both sides being in capital-form.
// §: "it is always M—C on one side and C—M on the other, but not always an
// intermingling of metamorphoses of capitals."
type MetamorphosisInterlock struct {
	ID                        MetamorphosisInterlockID `json:"id"`
	BuyerIndustrialCapitalID  IndustrialCapitalID      `json:"buyer_industrial_capital_id"`
	SellerIndustrialCapitalID IndustrialCapitalID      `json:"seller_industrial_capital_id"`
	SellerMPSourceOrigin      MPSourceOrigin           `json:"seller_mp_source_origin"`
	Pence                     Pence                    `json:"pence"`
	OccurredAt                time.Time                `json:"occurred_at"`
}

// Validate returns ErrNonCapitalCounterparty if the seller's origin is not
// capital-form.
func (mi MetamorphosisInterlock) Validate() error {
	if !mi.SellerMPSourceOrigin.isCapitalForm() {
		return ErrNonCapitalCounterparty
	}
	if mi.Pence <= 0 {
		return fmt.Errorf("circulation: interlock pence must be positive")
	}
	return nil
}

// --- OrganicComposition -----------------------------------------------------

// OrganicComposition is the value-composition of capital: c (constant) and
// v (variable). RatioBasisPoints returns 10000 * c / v (integer, no float64).
type OrganicComposition struct {
	ConstantPence Pence `json:"constant_pence"`
	VariablePence Pence `json:"variable_pence"`
}

// Total returns ConstantPence + VariablePence.
func (oc OrganicComposition) Total() Pence { return oc.ConstantPence + oc.VariablePence }

// LabourDemandPence returns the demand for labour-power in pence: exactly v,
// and "not one iota greater." Vol. II Ch. 4: the advance that buys labour
// equals variable capital precisely.
func (oc OrganicComposition) LabourDemandPence() Pence { return oc.VariablePence }

// RatioBasisPoints returns 10000 * c / v. Returns 0 when VariablePence == 0.
func (oc OrganicComposition) RatioBasisPoints() int64 {
	if oc.VariablePence == 0 {
		return 0
	}
	return int64(10000 * oc.ConstantPence / oc.VariablePence)
}

// --- SupplyDemandImbalance --------------------------------------------------

// SupplyDemandImbalance captures the structural gap between supply and demand
// generated by surplus-value for one industrial capital over one period.
// §: "if the composition of his commodity-capital is 80c + 20v + 20s, his
// demand is equal to 80c + 20v, hence … one-fifth smaller than his supply."
type SupplyDemandImbalance struct {
	ID                  SupplyDemandImbalanceID `json:"id"`
	IndustrialCapitalID IndustrialCapitalID     `json:"industrial_capital_id"`
	Period              string                  `json:"period"`
	DemandPence         Pence                   `json:"demand_pence"`
	SupplyPence         Pence                   `json:"supply_pence"`
	ExcessPence         Pence                   `json:"excess_pence"`
	// ProductiveCircuitID is the circuit the figures are taken from, over
	// Turnovers of it. Empty on records that state their own magnitudes.
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id,omitempty"`
	Turnovers           int64               `json:"turnovers,omitempty"`
}

// SupplyDemandStatement is what a caller says it expects; a nil field says
// nothing.
type SupplyDemandStatement struct {
	ConstantPence, VariablePence, SurplusPence *Pence
}

// SupplyDemandFromCircuit takes the period's supply and demand from the
// productive circuit: turnovers of it fall within the period, so demand is
// (c + v) x turnovers and the excess of supply is its surplus-value x turnovers.
// Anything stated must agree.
func SupplyDemandFromCircuit(ic IndustrialCapitalID, period string, pc ProductiveCircuit, turnovers int64, stated SupplyDemandStatement) (SupplyDemandImbalance, error) {
	if pc.ExitCommodity == nil {
		return SupplyDemandImbalance{}, ErrNoCircuitSurplus
	}
	if turnovers <= 0 {
		return SupplyDemandImbalance{}, ErrBadSupplyDemand
	}
	times := func(p Pence) (Pence, bool) {
		if p < 0 || int64(p) > math.MaxInt64/turnovers {
			return 0, false
		}
		return p * Pence(turnovers), true
	}
	c, ok1 := times(pc.ConstantPence)
	v, ok2 := times(pc.VariablePence)
	s, ok3 := times(pc.ExitCommodity.ValueSurplus)
	if !ok1 || !ok2 || !ok3 {
		return SupplyDemandImbalance{}, ErrBadSupplyDemand
	}
	oc := OrganicComposition{ConstantPence: c, VariablePence: v}
	if err := ValidateSupplyDemandInput(oc, s); err != nil {
		return SupplyDemandImbalance{}, err
	}
	differs := func(said *Pence, got Pence) bool { return said != nil && *said != got }
	if differs(stated.ConstantPence, c) || differs(stated.VariablePence, v) || differs(stated.SurplusPence, s) {
		return SupplyDemandImbalance{}, ErrSupplyDemandDisagrees
	}
	sdi := ComputeSupplyDemandImbalance(ic, period, oc, s)
	sdi.ProductiveCircuitID, sdi.Turnovers = pc.ID, turnovers
	return sdi, nil
}

// ComputeSupplyDemandImbalance derives a SupplyDemandImbalance from an
// OrganicComposition and a surplus-value magnitude.
// demand = c + v; supply = c + v + s; excess = s.
func ComputeSupplyDemandImbalance(ic IndustrialCapitalID, period string, oc OrganicComposition, surplusPence Pence) SupplyDemandImbalance {
	demand := oc.Total()
	supply := demand + surplusPence
	return SupplyDemandImbalance{
		ID:                  NewSupplyDemandImbalanceID(),
		IndustrialCapitalID: ic,
		Period:              period,
		DemandPence:         demand,
		SupplyPence:         supply,
		ExcessPence:         surplusPence,
	}
}

// ValidateSupplyDemandInput rejects magnitudes under which supply could fall
// short of demand, or wrap.
func ValidateSupplyDemandInput(oc OrganicComposition, surplusPence Pence) error {
	c, v := oc.ConstantPence, oc.VariablePence
	if c < 0 || v < 0 || surplusPence < 0 ||
		c > math.MaxInt64-v || c+v <= 0 || surplusPence > math.MaxInt64-(c+v) {
		return ErrBadSupplyDemand
	}
	return nil
}

// AggregateSupplyDemandImbalance is the class-level total across all capitals.
type AggregateSupplyDemandImbalance struct {
	Period      string `json:"period"`
	DemandPence Pence  `json:"demand_pence"`
	SupplyPence Pence  `json:"supply_pence"`
	ExcessPence Pence  `json:"excess_pence"`
}

// --- SinkingFund ------------------------------------------------------------

// SinkingFund models the annual depreciation reserve for fixed capital.
// §: "he pays every year one-tenth, or £400, into a sinking fund."
// Invariant: AnnualPaymentPence * LifetimeYears == FixedCapitalPence.
type SinkingFund struct {
	ID                  SinkingFundID       `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	FixedCapitalPence   Pence               `json:"fixed_capital_pence"`
	LifetimeYears       int64               `json:"lifetime_years"`
	AnnualPaymentPence  Pence               `json:"annual_payment_pence"`
	AccumulatedPence    Pence               `json:"accumulated_pence"`
}

// Validate checks the sinking-fund invariant: the annual payment times the
// lifetime is exactly the fixed capital, so a capital that does not divide into
// whole pence over its years is refused.
func (sf SinkingFund) Validate() error {
	if sf.FixedCapitalPence <= 0 {
		return fmt.Errorf("circulation: fixed_capital_pence must be positive")
	}
	if sf.LifetimeYears <= 0 {
		return fmt.Errorf("circulation: lifetime_years must be positive")
	}
	years := Pence(sf.LifetimeYears)
	if sf.FixedCapitalPence%years != 0 || sf.AnnualPaymentPence != sf.FixedCapitalPence/years {
		return ErrSinkingFundMismatch
	}
	if sf.AccumulatedPence < 0 || sf.AccumulatedPence > sf.FixedCapitalPence {
		return fmt.Errorf("circulation: accumulated_pence must lie between zero and fixed_capital_pence")
	}
	return nil
}

// UndepreciatedPence is the value of the fixed capital not yet returned to the
// fund: Marx's £3,600 beside £400 in money after the first year.
func (sf SinkingFund) UndepreciatedPence() Pence {
	return max(sf.FixedCapitalPence-sf.AccumulatedPence, 0)
}

// Tick books one annual payment, never past the fixed capital itself. A full
// fund returns ErrSinkingFundComplete.
func (sf SinkingFund) Tick() (SinkingFund, error) {
	room := sf.UndepreciatedPence()
	if room == 0 {
		return sf, ErrSinkingFundComplete
	}
	sf.AccumulatedPence += min(sf.AnnualPaymentPence, room)
	return sf, nil
}
