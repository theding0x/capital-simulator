// Vol. II Ch. 8 — Fixed Capital and Circulating Capital.
// Package composition models the fixed/circulating distinction within productive
// capital: instruments of labour (fixed) vs raw, auxiliary, and labour-power
// (circulating). The distinction applies ONLY to productive capital, never to
// money-capital or commodity-capital (Marx, §I).
package composition

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// Pence is this package's legacy money magnitude: decimal pence, 100 per £1
// (so Marx's £10,000 machine is 1,000,000; seed 00038, composition_test.go).
// It is not the canonical money scale (money.Pence, 240 per £1, ADR 0001); it
// stays as-is so stored and emitted values do not change. Convert at the
// package boundary with Canonical.
type Pence int64

// legacyPencePerPound is the scale of Pence: 100 per £1.
const legacyPencePerPound = 100

// Canonical converts p from the legacy 100-per-£ scale to canonical money.Pence
// (240 per £1), rounding half away from zero.
func (p Pence) Canonical() money.Pence { return money.Rescale(int64(p), legacyPencePerPound) }

// CapitalComponentID is the unique identifier for a CapitalComponent.
type CapitalComponentID string

// FixedCapitalItemID is the unique identifier for a FixedCapitalItem.
type FixedCapitalItemID string

// FixedCapitalSubcomponentID is the unique identifier for a FixedCapitalSubcomponent.
type FixedCapitalSubcomponentID string

// WearAndTearID is the unique identifier for a WearAndTear record.
type WearAndTearID string

// SinkingFundForItemID is the unique identifier for a SinkingFundForItem.
type SinkingFundForItemID string

// RepairID is the unique identifier for a Repair record.
type RepairID string

// CirculatingCycleID is the unique identifier for a CirculatingCycle.
type CirculatingCycleID string

// SinkingFundReinvestmentID is the unique identifier for a SinkingFundReinvestment.
type SinkingFundReinvestmentID string

// CapitalKind distinguishes fixed from circulating productive-capital components.
// The distinction is internal to productive capital only.
type CapitalKind string

const (
	KindFixed       CapitalKind = "fixed"
	KindCirculating CapitalKind = "circulating"
)

// RoleInProcess is the specific role a component plays in the labour-process.
// The role uniquely determines CapitalKind via KindForRole.
type RoleInProcess string

const (
	// RoleInstrumentOfLabour → KindFixed (machines, buildings, beasts of toil)
	RoleInstrumentOfLabour RoleInProcess = "instrument_of_labour"
	// RoleRawMaterial → KindCirculating (enters product bodily)
	RoleRawMaterial RoleInProcess = "raw_material"
	// RoleAuxiliaryMaterial → KindCirculating (Marx rejects Ramsay's misclassification
	// of auxiliaries as fixed even when they don't pass bodily into the product)
	RoleAuxiliaryMaterial RoleInProcess = "auxiliary_material"
	// RoleLabourPower → KindCirculating (variable capital always circulates)
	RoleLabourPower RoleInProcess = "labour_power"
)

// KindForRole returns the CapitalKind that the given role entails.
// RoleInstrumentOfLabour → KindFixed; all others → KindCirculating.
// A component that yields its value piecemeal is the exception: see KindFor.
func KindForRole(r RoleInProcess) CapitalKind {
	if r == RoleInstrumentOfLabour {
		return KindFixed
	}
	return KindCirculating
}

// KindFor returns the CapitalKind of a component in role r. The manner in which
// value circulates decides, not the name of the thing: an auxiliary or raw
// material that gives up its value piecemeal, as an instrument of labour does
// (Marx's manure and soil improvements), is fixed capital. Labour-power never is.
func KindFor(r RoleInProcess, transfersPiecemeal bool) CapitalKind {
	if transfersPiecemeal && (r == RoleAuxiliaryMaterial || r == RoleRawMaterial) {
		return KindFixed
	}
	return KindForRole(r)
}

// WearCause classifies why a fixed-capital item loses value.
type WearCause string

const (
	WearUse               WearCause = "use"                // proportional to use-time
	WearAtmospheric       WearCause = "atmospheric"        // rot, weather, corrosion
	WearMoralDepreciation WearCause = "moral_depreciation" // cheaper equivalents on market
)

// WearModel selects the per-period wear formula.
type WearModel string

const (
	WearLinear    WearModel = "linear"    // pence = purchased × period / life (default)
	WearQuadratic WearModel = "quadratic" // rail-with-speed: ∝ (speed/baseline)²
)

// RepairKind distinguishes running maintenance from capitalised large repairs.
type RepairKind string

const (
	RepairRunning RepairKind = "running" // circulating-capital cost; no life extension
	RepairLarge   RepairKind = "large"   // capitalised; extends ServiceLifeMinutes
)

// ReinvestmentKind classifies how sinking-fund money is reinvested in new instruments.
type ReinvestmentKind string

const (
	ReinvestmentIntensive ReinvestmentKind = "intensive" // more productive means of production
	ReinvestmentExtensive ReinvestmentKind = "extensive" // more means of production
)

// Sentinel errors.
var (
	ErrRoleKindMismatch               = errors.New("role and kind are inconsistent: use KindForRole to derive kind from role")
	ErrRunningRepairMustNotExtendLife = errors.New("running repair must not extend service life (service_life_extension_minutes must be 0)")
	ErrLargeRepairMustExtendLife      = errors.New("large repair must extend service life (service_life_extension_minutes must be > 0)")
	ErrZeroServiceLife                = errors.New("service_life_minutes must be positive")
	ErrInvalidRole                    = errors.New("role is not one of the valid RoleInProcess constants")
	ErrRepairOutOfRange               = errors.New("repair pence must be non-negative and the capitalised totals within range")
)

// CapitalComponent is one line-item of productive capital with an identified role
// and a derived kind. The kind is always derived from the role via KindForRole.
type CapitalComponent struct {
	ID                  CapitalComponentID `json:"id"`
	IndustrialCapitalID string             `json:"industrial_capital_id"`
	Kind                CapitalKind        `json:"kind"`
	Role                RoleInProcess      `json:"role"`
	Pence               Pence              `json:"pence"`
	EnteredAt           time.Time          `json:"entered_at"`
	// TransfersValuePiecemeal marks a material whose value passes to the
	// product over several periods of production.
	TransfersValuePiecemeal bool `json:"transfers_value_piecemeal,omitempty"`
}

// Validate confirms that Kind == KindFor(Role, TransfersValuePiecemeal) and that Role is a known constant.
func (c CapitalComponent) Validate() error {
	switch c.Role {
	case RoleInstrumentOfLabour, RoleRawMaterial, RoleAuxiliaryMaterial, RoleLabourPower:
		// valid
	default:
		return ErrInvalidRole
	}
	if c.Kind != KindFor(c.Role, c.TransfersValuePiecemeal) {
		return ErrRoleKindMismatch
	}
	return nil
}

// FixedCapitalItem is the bodily form of a fixed-capital component: a machine,
// building, beast of toil, or any instrument of labour. Its value transfers to
// the product piecemeal through WearAndTear over its ServiceLifeMinutes.
type FixedCapitalItem struct {
	ID                 FixedCapitalItemID `json:"id"`
	CapitalComponentID CapitalComponentID `json:"capital_component_id"`
	Description        string             `json:"description"`
	PencePurchased     Pence              `json:"pence_purchased"`
	ServiceLifeMinutes int64              `json:"service_life_minutes"`
	WearModel          WearModel          `json:"wear_model"`
	PurchasedAt        time.Time          `json:"purchased_at"`
	RetiredAt          *time.Time         `json:"retired_at,omitempty"`
}

// Validate returns an error if the item's service life is non-positive.
func (f FixedCapitalItem) Validate() error {
	if f.ServiceLifeMinutes <= 0 {
		return ErrZeroServiceLife
	}
	return nil
}

// BaselineSpeedBP is the speed ratio, in basis points, of ordinary traffic.
const BaselineSpeedBP int64 = 10_000

// ErrWearOutOfRange is returned for inputs under which wear cannot be computed.
var ErrWearOutOfRange = errors.New("composition: period and speed must be non-negative, service life positive and the wear within range")

// wearPence is purchased × period / life, half-up. Under WearQuadratic it is
// further multiplied by (speed/baseline)². Marx reports that doubling the speed
// "more than quadrupled the cost" of wear to the road; the square is that
// statement's lower bound. It scales the wear of one period: at a higher speed
// the value returns, and the part is used up, correspondingly sooner.
func wearPence(purchased Pence, life int64, model WearModel, periodMinutes, speedBP int64) (Pence, error) {
	if purchased < 0 || life <= 0 || periodMinutes < 0 || speedBP < 0 {
		return 0, ErrWearOutOfRange
	}
	num := new(big.Int).Mul(big.NewInt(int64(purchased)), big.NewInt(periodMinutes))
	den := big.NewInt(life)
	if model == WearQuadratic {
		speed := big.NewInt(speedBP)
		num.Mul(num, speed).Mul(num, speed)
		base := big.NewInt(BaselineSpeedBP)
		den.Mul(den, base).Mul(den, base)
	}
	num.Add(num, new(big.Int).Rsh(den, 1))
	num.Quo(num, den)
	if !num.IsInt64() {
		return 0, ErrWearOutOfRange
	}
	return Pence(num.Int64()), nil
}

// ComputeLinearWear calculates the WearAndTear value transferred to the product
// during periodMinutes under the linear (default) model:
//
//	pence = PencePurchased × periodMinutes / ServiceLifeMinutes
//
// Rounded half-up. Inputs out of range give zero pence.
func ComputeLinearWear(item FixedCapitalItem, periodMinutes int64, cause WearCause) WearAndTear {
	p, _ := wearPence(item.PencePurchased, item.ServiceLifeMinutes, WearLinear, periodMinutes, BaselineSpeedBP)
	return WearAndTear{
		FixedCapitalItemID:   item.ID,
		Pence:                p,
		PeriodCoveredMinutes: periodMinutes,
		CalculatedAt:         time.Now().UTC(),
		Cause:                cause,
	}
}

// ComputeItemWear is the wear of one period for a whole item. An item with
// subcomponents wears as the sum of them, each at its own rate and under its own
// WearModel; one without wears as a single body. speedBP is the traffic speed
// against BaselineSpeedBP and matters only to WearQuadratic parts.
func ComputeItemWear(item FixedCapitalItem, subs []FixedCapitalSubcomponent, periodMinutes, speedBP int64, cause WearCause) (WearAndTear, error) {
	var total Pence
	if len(subs) == 0 {
		p, err := wearPence(item.PencePurchased, item.ServiceLifeMinutes, item.WearModel, periodMinutes, speedBP)
		if err != nil {
			return WearAndTear{}, err
		}
		total = p
	}
	for _, sub := range subs {
		p, err := wearPence(sub.Pence, sub.ServiceLifeMinutes, sub.WearModel, periodMinutes, speedBP)
		if err != nil {
			return WearAndTear{}, err
		}
		if p > math.MaxInt64-total {
			return WearAndTear{}, ErrWearOutOfRange
		}
		total += p
	}
	return WearAndTear{
		FixedCapitalItemID:   item.ID,
		Pence:                total,
		PeriodCoveredMinutes: periodMinutes,
		CalculatedAt:         time.Now().UTC(),
		Cause:                cause,
	}, nil
}

// LongestServiceLife is the life in minutes that sets an item's turnover: that
// of its longest-lived subcomponent, or its own where it has none.
func LongestServiceLife(item FixedCapitalItem, subs []FixedCapitalSubcomponent) int64 {
	if len(subs) == 0 {
		return item.ServiceLifeMinutes
	}
	var longest int64
	for _, sub := range subs {
		longest = max(longest, sub.ServiceLifeMinutes)
	}
	return longest
}

// CapitaliseRepair returns item with a large repair added to its advanced value
// and its life extended. A running repair leaves the item as it was: it is a
// running expense, not part of the fixed capital.
func CapitaliseRepair(item FixedCapitalItem, r Repair) (FixedCapitalItem, error) {
	if r.Kind != RepairLarge {
		return item, nil
	}
	if r.Pence < 0 || r.Pence > math.MaxInt64-item.PencePurchased ||
		r.ServiceLifeExtensionMinutes > math.MaxInt64-item.ServiceLifeMinutes {
		return item, ErrRepairOutOfRange
	}
	item.PencePurchased += r.Pence
	item.ServiceLifeMinutes += r.ServiceLifeExtensionMinutes
	return item, nil
}

// FixedCapitalSubcomponent is a homogeneous constituent of a FixedCapitalItem
// that wears at its own rate and may be replaced independently (e.g., railway
// rails vs earthworks vs sleepers in a British railway).
type FixedCapitalSubcomponent struct {
	ID                 FixedCapitalSubcomponentID `json:"id"`
	FixedCapitalItemID FixedCapitalItemID         `json:"fixed_capital_item_id"`
	Name               string                     `json:"name"`
	Pence              Pence                      `json:"pence"`
	ServiceLifeMinutes int64                      `json:"service_life_minutes"`
	WearModel          WearModel                  `json:"wear_model"`
	LastReplacedAt     time.Time                  `json:"last_replaced_at"`
}

// WearAndTear records the value transferred from a FixedCapitalItem to the
// product in one period. Many WearAndTear rows exist over the item's life.
type WearAndTear struct {
	ID                   WearAndTearID      `json:"id"`
	FixedCapitalItemID   FixedCapitalItemID `json:"fixed_capital_item_id"`
	Pence                Pence              `json:"pence"`
	PeriodCoveredMinutes int64              `json:"period_covered_minutes"`
	CalculatedAt         time.Time          `json:"calculated_at"`
	Cause                WearCause          `json:"cause"`
}

// SinkingFundForItem accumulates the money-form of value shed by a fixed-capital
// item as WearAndTear. When AccumulatedPence reaches TargetPence (== PencePurchased)
// the item may be replaced.
type SinkingFundForItem struct {
	ID                 SinkingFundForItemID `json:"id"`
	FixedCapitalItemID FixedCapitalItemID   `json:"fixed_capital_item_id"`
	AccumulatedPence   Pence                `json:"accumulated_pence"`
	TargetPence        Pence                `json:"target_pence"` // == FixedCapitalItem.PencePurchased
}

// Repair records maintenance expenditure on a fixed-capital item. Running repairs
// are part of circulating-capital costs and must not extend service life; large
// repairs are capitalised and must extend service life.
type Repair struct {
	ID                          RepairID           `json:"id"`
	FixedCapitalItemID          FixedCapitalItemID `json:"fixed_capital_item_id"`
	Kind                        RepairKind         `json:"kind"`
	Pence                       Pence              `json:"pence"`
	OccurredAt                  time.Time          `json:"occurred_at"`
	ServiceLifeExtensionMinutes int64              `json:"service_life_extension_minutes"`
}

// Validate enforces the running/large-repair life-extension invariants.
func (r Repair) Validate() error {
	switch r.Kind {
	case RepairRunning:
		if r.ServiceLifeExtensionMinutes != 0 {
			return ErrRunningRepairMustNotExtendLife
		}
	case RepairLarge:
		if r.ServiceLifeExtensionMinutes <= 0 {
			return ErrLargeRepairMustExtendLife
		}
	}
	return nil
}

// CirculatingCycle records one full replacement cycle of a circulating-capital
// component. Many cycles occur within one FixedCapitalItem.ServiceLifeMinutes.
type CirculatingCycle struct {
	ID                 CirculatingCycleID `json:"id"`
	CapitalComponentID CapitalComponentID `json:"capital_component_id"`
	StartedAt          time.Time          `json:"started_at"`
	EndedAt            time.Time          `json:"ended_at"`
	Pence              Pence              `json:"pence"`
}

// SinkingFundReinvestment records a reinvestment of sinking-fund money into
// improved or additional instruments of labour. This is reproduction on an
// extended scale funded by released fixed-capital value — not from accumulated
// surplus-value (Ch. 2's LatentMoneyCapital).
type SinkingFundReinvestment struct {
	ID                 SinkingFundReinvestmentID `json:"id"`
	FixedCapitalItemID FixedCapitalItemID        `json:"fixed_capital_item_id"`
	Pence              Pence                     `json:"pence"`
	Kind               ReinvestmentKind          `json:"kind"`
	OccurredAt         time.Time                 `json:"occurred_at"`
}

// ID generators — 96-bit hex via crypto/rand.

func newID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// NewCapitalComponentID returns a new unique CapitalComponentID.
func NewCapitalComponentID() CapitalComponentID { return CapitalComponentID(newID()) }

// NewFixedCapitalItemID returns a new unique FixedCapitalItemID.
func NewFixedCapitalItemID() FixedCapitalItemID { return FixedCapitalItemID(newID()) }

// NewFixedCapitalSubcomponentID returns a new unique FixedCapitalSubcomponentID.
func NewFixedCapitalSubcomponentID() FixedCapitalSubcomponentID {
	return FixedCapitalSubcomponentID(newID())
}

// NewWearAndTearID returns a new unique WearAndTearID.
func NewWearAndTearID() WearAndTearID { return WearAndTearID(newID()) }

// NewSinkingFundForItemID returns a new unique SinkingFundForItemID.
func NewSinkingFundForItemID() SinkingFundForItemID { return SinkingFundForItemID(newID()) }

// NewRepairID returns a new unique RepairID.
func NewRepairID() RepairID { return RepairID(newID()) }

// NewCirculatingCycleID returns a new unique CirculatingCycleID.
func NewCirculatingCycleID() CirculatingCycleID { return CirculatingCycleID(newID()) }

// NewSinkingFundReinvestmentID returns a new unique SinkingFundReinvestmentID.
func NewSinkingFundReinvestmentID() SinkingFundReinvestmentID {
	return SinkingFundReinvestmentID(newID())
}
