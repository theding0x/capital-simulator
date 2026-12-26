// Package circulation — Vol. II Ch. 15 §V: The Effects of a Change of Prices.
//
// This file adds RevaluedCapital (the advance required to restart production
// after the prices of the elements of production move), RealisedValueDelta (the
// gap between expected and actual realisation) and InventoryRevaluation (gains
// and losses on stock held when prices move).
//
// Marx's example: £900 of circulating capital, four-fifths materials. "If the
// materials of production drop to half" the £900 "is therefore reduced to £360
// plus £180, or £540. A sum of £360 is therefore released."
//
// Not modelled: §§I-IV of the chapter, on the additional capital needed to keep
// production going through the circulation period and on the periodic release
// of part of it. That is the chapter's main argument; only §V is here.
package circulation

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// Bounds that keep the revaluation arithmetic inside int64.
const (
	MaxRevaluationPence       Pence = 1_000_000_000_000
	MaxPriceChangeBasisPoints int64 = 1_000_000
)

var (
	// ErrInvalidRevaluation is returned for an advance or price change that
	// cannot be revalued.
	ErrInvalidRevaluation = errors.New("circulation: invalid revaluation")
	// ErrInvalidPeriod is returned for a period that is not YYYY, YYYY-Qn or
	// YYYY-MM.
	ErrInvalidPeriod = errors.New("circulation: period must be YYYY, YYYY-Qn or YYYY-MM")
)

var periodPattern = regexp.MustCompile(`^(\d{4})(?:-Q([1-4])|-(0[1-9]|1[0-2]))?$`)

// ParsePeriod returns the half-open UTC interval [from, to) a period names.
func ParsePeriod(period string) (from, to time.Time, err error) {
	m := periodPattern.FindStringSubmatch(period)
	if m == nil {
		return time.Time{}, time.Time{}, ErrInvalidPeriod
	}
	year, err := strconv.Atoi(m[1])
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidPeriod
	}
	month, months := 1, 12
	switch {
	case m[2] != "":
		quarter, qerr := strconv.Atoi(m[2])
		if qerr != nil {
			return time.Time{}, time.Time{}, ErrInvalidPeriod
		}
		month, months = 3*quarter-2, 3
	case m[3] != "":
		if month, err = strconv.Atoi(m[3]); err != nil {
			return time.Time{}, time.Time{}, ErrInvalidPeriod
		}
		months = 1
	}
	from = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	return from, from.AddDate(0, months, 0), nil
}

// --- Enums ------------------------------------------------------------------

// PriceFallCase names the three possible responses to a fall in input prices.
// Vol. II Ch. 4: "When value (prices) fall three cases are possible: The
// process of reproduction is continued on the same scale ... Or the process of
// reproduction is carried on a more extensive scale ... Or, finally, a larger
// stock of raw materials, etc., is laid in."
type PriceFallCase string

const (
	// CaseSameScale: production continues at the same scale; the released
	// capital sits idle or is hoarded.
	CaseSameScale PriceFallCase = "same_scale"
	// CaseExpandedScale: the freed capital is reinvested to expand output.
	CaseExpandedScale PriceFallCase = "expanded_scale"
	// CaseLargerStock: the freed capital is used to hold a larger raw-material
	// stock, anticipating a future price rebound.
	CaseLargerStock PriceFallCase = "larger_stock"
)

// PriceRiseCase names the three possible responses to a rise in input prices.
// Vol. II Ch. 4: "reproduction no longer takes place on its normal scale ...;
// or additional money-capital must be employed in order to maintain the old
// volume of work ...; or the money-fund for accumulation, when one exists, is
// employed entirely or partially".
type PriceRiseCase string

const (
	// CaseContractedScale: production shrinks because the same advance now
	// buys fewer inputs.
	CaseContractedScale PriceRiseCase = "contracted_scale"
	// CaseAdditionalCapital: new money-capital is injected to maintain scale.
	CaseAdditionalCapital PriceRiseCase = "additional_capital"
	// CaseAccumulationDrained: the capitalist draws on his accumulation fund
	// (sinking fund or reserve) to cover the higher advance.
	CaseAccumulationDrained PriceRiseCase = "accumulation_drained"
)

// --- ID types ---------------------------------------------------------------

// RevaluedCapitalID is a 96-bit hex identifier for a RevaluedCapital record.
type RevaluedCapitalID string

func (id RevaluedCapitalID) IsZero() bool { return id == "" }

// NewRevaluedCapitalID generates a 96-bit hex identifier via crypto/rand.
func NewRevaluedCapitalID() RevaluedCapitalID { return RevaluedCapitalID(newHexID()) }

// RealisedValueDeltaID is a 96-bit hex identifier for a RealisedValueDelta record.
type RealisedValueDeltaID string

func (id RealisedValueDeltaID) IsZero() bool { return id == "" }

// NewRealisedValueDeltaID generates a 96-bit hex identifier via crypto/rand.
func NewRealisedValueDeltaID() RealisedValueDeltaID {
	return RealisedValueDeltaID(newHexID())
}

// InventoryRevaluationID is a 96-bit hex identifier for an InventoryRevaluation record.
type InventoryRevaluationID string

func (id InventoryRevaluationID) IsZero() bool { return id == "" }

// NewInventoryRevaluationID generates a 96-bit hex identifier via crypto/rand.
func NewInventoryRevaluationID() InventoryRevaluationID {
	return InventoryRevaluationID(newHexID())
}

// SpeculativeHoldID is a 96-bit hex identifier for a SpeculativeHold record.
type SpeculativeHoldID string

func (id SpeculativeHoldID) IsZero() bool { return id == "" }

// NewSpeculativeHoldID generates a 96-bit hex identifier via crypto/rand.
func NewSpeculativeHoldID() SpeculativeHoldID { return SpeculativeHoldID(newHexID()) }

// CompoundCapitalAdjustmentID is a 96-bit hex identifier for a
// CompoundCapitalAdjustment record.
type CompoundCapitalAdjustmentID string

func (id CompoundCapitalAdjustmentID) IsZero() bool { return id == "" }

// NewCompoundCapitalAdjustmentID generates a 96-bit hex identifier via crypto/rand.
func NewCompoundCapitalAdjustmentID() CompoundCapitalAdjustmentID {
	return CompoundCapitalAdjustmentID(newHexID())
}

// --- RevaluedCapital --------------------------------------------------------

// RevaluedCapital records the change in the advance of capital required to
// restart production after a price revolution on means of production or
// labour-power. DeltaPence is signed: positive means more capital is needed
// (price rose); negative means capital is set free (price fell).
// §V: "A fall by half in the value, or price, of the elements of productive
// capital would first have the effect of diminishing by half the capital-value
// to be advanced for the continuation of Business X on the same scale".
type RevaluedCapital struct {
	ID                     RevaluedCapitalID      `json:"id"`
	ValueRevolutionEventID ValueRevolutionEventID `json:"value_revolution_event_id"`
	IndustrialCapitalID    IndustrialCapitalID    `json:"industrial_capital_id"`
	OldAdvancePence        Pence                  `json:"old_advance_pence"`
	NewAdvancePence        Pence                  `json:"new_advance_pence"`
	DeltaPence             Pence                  `json:"delta_pence"`
}

// Validate checks that DeltaPence == NewAdvancePence - OldAdvancePence.
func (rc RevaluedCapital) Validate() error {
	if rc.OldAdvancePence <= 0 {
		return fmt.Errorf("circulation: old_advance_pence must be positive")
	}
	if rc.NewAdvancePence <= 0 {
		return fmt.Errorf("circulation: new_advance_pence must be positive")
	}
	expected := rc.NewAdvancePence - rc.OldAdvancePence
	if rc.DeltaPence != expected {
		return fmt.Errorf("circulation: delta_pence %d != new_advance_pence - old_advance_pence %d",
			rc.DeltaPence, expected)
	}
	return nil
}

// DeriveRevaluedCapital applies the event's basis-points change to the part of
// the old advance that is laid out in the affected element, rounding half up,
// and leaves the rest of the advance unchanged:
//
//	New = Old - Affected + Affected * (10000 + BasisPointsChange) / 10000
//
// §V, materials only: £900 with £720 of materials halved gives £540.
func DeriveRevaluedCapital(evt ValueRevolutionEvent, oldAdvancePence, affectedPence Pence) (RevaluedCapital, error) {
	bp := evt.BasisPointsChange
	if oldAdvancePence <= 0 || oldAdvancePence > MaxRevaluationPence ||
		affectedPence <= 0 || affectedPence > oldAdvancePence ||
		bp < -10000 || bp > MaxPriceChangeBasisPoints {
		return RevaluedCapital{}, fmt.Errorf("%w: need 0 < affected <= old advance <= %d and -10000 <= basis points <= %d",
			ErrInvalidRevaluation, MaxRevaluationPence, MaxPriceChangeBasisPoints)
	}
	revalued := Pence((int64(affectedPence)*(10000+bp) + 5000) / 10000)
	newAdv := oldAdvancePence - affectedPence + revalued
	if newAdv <= 0 {
		return RevaluedCapital{}, fmt.Errorf("%w: nothing is left to advance", ErrInvalidRevaluation)
	}
	return RevaluedCapital{
		ID:                     NewRevaluedCapitalID(),
		ValueRevolutionEventID: evt.ID,
		IndustrialCapitalID:    evt.IndustrialCapitalID,
		OldAdvancePence:        oldAdvancePence,
		NewAdvancePence:        newAdv,
		DeltaPence:             newAdv - oldAdvancePence,
	}, nil
}

// MoneyCapital returns the money-capital the revaluation sets free or ties up.
// At most one result is non-nil; both are nil when the advance is unchanged.
func (rc RevaluedCapital) MoneyCapital() (*MoneyCapitalSetFree, *MoneyCapitalTiedUp) {
	switch {
	case rc.DeltaPence < 0:
		return &MoneyCapitalSetFree{
			ID:                     NewMoneyCapitalSetFreeID(),
			ValueRevolutionEventID: rc.ValueRevolutionEventID,
			IndustrialCapitalID:    rc.IndustrialCapitalID,
			AmountPence:            -rc.DeltaPence,
		}, nil
	case rc.DeltaPence > 0:
		return nil, &MoneyCapitalTiedUp{
			ID:                     NewMoneyCapitalTiedUpID(),
			ValueRevolutionEventID: rc.ValueRevolutionEventID,
			IndustrialCapitalID:    rc.IndustrialCapitalID,
			AmountPence:            rc.DeltaPence,
		}
	}
	return nil, nil
}

// --- RealisedValueDelta -----------------------------------------------------

// RealisedValueDelta records the gap between the expected and actual
// realisation of commodity-capital when output prices shift.
// AffectingOutput events change RealisedValueDelta, not RevaluedCapital.
// §V: "In the case of a fall in prices a portion of the capital is lost, and
// must consequently be made good by a new advance of money-capital."
type RealisedValueDelta struct {
	ID                       RealisedValueDeltaID   `json:"id"`
	ValueRevolutionEventID   ValueRevolutionEventID `json:"value_revolution_event_id"`
	IndustrialCapitalID      IndustrialCapitalID    `json:"industrial_capital_id"`
	ExpectedRealisationPence Pence                  `json:"expected_realisation_pence"`
	ActualRealisationPence   Pence                  `json:"actual_realisation_pence"`
	DeltaPence               Pence                  `json:"delta_pence"`
}

// SurplusAgainstOriginalAdvance returns the surplus measured against the
// original advance, not the revalued capital: surplus = actual_realisation -
// old_advance_pence. This is the spec's rule, not a sentence of the chapter.
func (r RealisedValueDelta) SurplusAgainstOriginalAdvance(oldAdvancePence Pence) Pence {
	return r.ActualRealisationPence - oldAdvancePence
}

// Validate checks that DeltaPence == ActualRealisationPence - ExpectedRealisationPence.
func (r RealisedValueDelta) Validate() error {
	if r.ExpectedRealisationPence <= 0 {
		return fmt.Errorf("circulation: expected_realisation_pence must be positive")
	}
	expected := r.ActualRealisationPence - r.ExpectedRealisationPence
	if r.DeltaPence != expected {
		return fmt.Errorf("circulation: delta_pence %d != actual - expected %d",
			r.DeltaPence, expected)
	}
	return nil
}

// --- InventoryRevaluation ---------------------------------------------------

// InventoryRevaluation records a paper gain or loss on commodity stock held
// when prices move. The delta is unrealised until the inventory leaves stock.
// §V: on a rise of value capitalist X "would realise a gain on his product
// circulating as commodity-capital and on his available productive supply."
type InventoryRevaluation struct {
	ID                  InventoryRevaluationID `json:"id"`
	IndustrialCapitalID IndustrialCapitalID    `json:"industrial_capital_id"`
	CommodityID         string                 `json:"commodity_id"`
	QuantityHeld        int64                  `json:"quantity_held"`
	OldUnitPence        Pence                  `json:"old_unit_pence"`
	NewUnitPence        Pence                  `json:"new_unit_pence"`
	DeltaPence          Pence                  `json:"delta_pence"`
	// OccurredAt dates the price movement. A zero value means undated, and
	// an undated row falls in no period.
	OccurredAt time.Time `json:"occurred_at"`
}

// Validate checks that DeltaPence == QuantityHeld * (NewUnitPence - OldUnitPence).
func (inv InventoryRevaluation) Validate() error {
	if inv.QuantityHeld <= 0 {
		return fmt.Errorf("circulation: quantity_held must be positive")
	}
	if inv.OldUnitPence <= 0 {
		return fmt.Errorf("circulation: old_unit_pence must be positive")
	}
	if inv.NewUnitPence <= 0 {
		return fmt.Errorf("circulation: new_unit_pence must be positive")
	}
	expected := Pence(inv.QuantityHeld) * (inv.NewUnitPence - inv.OldUnitPence)
	if inv.DeltaPence != expected {
		return fmt.Errorf("circulation: delta_pence %d != quantity * (new - old) %d",
			inv.DeltaPence, expected)
	}
	return nil
}

// --- SpeculativeHold --------------------------------------------------------

// SpeculativeHold registers that a capitalist is holding a commodity in
// anticipation of a favourable price movement. A gain from it appropriates
// value already produced; it creates no surplus-value.
type SpeculativeHold struct {
	ID                   SpeculativeHoldID   `json:"id"`
	IndustrialCapitalID  IndustrialCapitalID `json:"industrial_capital_id"`
	CommodityID          string              `json:"commodity_id"`
	HeldSince            time.Time           `json:"held_since"`
	AnticipatedDirection int8                `json:"anticipated_direction"`
}

// Validate checks that AnticipatedDirection is +1 (expecting price rise) or
// -1 (expecting price fall).
func (s SpeculativeHold) Validate() error {
	if s.AnticipatedDirection != 1 && s.AnticipatedDirection != -1 {
		return fmt.Errorf("circulation: anticipated_direction must be +1 or -1")
	}
	if s.CommodityID == "" {
		return fmt.Errorf("circulation: commodity_id is required")
	}
	return nil
}

// --- CompoundCapitalAdjustment ----------------------------------------------

// CompoundCapitalAdjustment collects the three delta streams — revaluation,
// realisation, and inventory — for one industrial capital over one period.
//
// NetEffectPence == RealisationDeltaPence + InventoryDeltaPence: the gains
// (positive) and losses (negative). RevaluationDeltaPence is reported beside it
// and is not added in, because it is a change in the advance required, not a
// gain or loss: a fall in input prices releases capital (§V: "A sum of £360 is
// therefore released"), while a fall in the product's price loses it.
type CompoundCapitalAdjustment struct {
	ID                    CompoundCapitalAdjustmentID `json:"id"`
	IndustrialCapitalID   IndustrialCapitalID         `json:"industrial_capital_id"`
	Period                string                      `json:"period"`
	RevaluationDeltaPence Pence                       `json:"revaluation_delta_pence"`
	RealisationDeltaPence Pence                       `json:"realisation_delta_pence"`
	InventoryDeltaPence   Pence                       `json:"inventory_delta_pence"`
	NetEffectPence        Pence                       `json:"net_effect_pence"`
}

// NetEffect returns the sum of the gains and losses.
func (c CompoundCapitalAdjustment) NetEffect() Pence {
	return c.RealisationDeltaPence + c.InventoryDeltaPence
}

// Validate checks the net-effect invariant.
func (c CompoundCapitalAdjustment) Validate() error {
	expected := c.NetEffect()
	if c.NetEffectPence != expected {
		return fmt.Errorf("circulation: net_effect_pence %d != realisation + inventory %d",
			c.NetEffectPence, expected)
	}
	return nil
}

// --- PriceCaseRecord --------------------------------------------------------

// PriceCaseRecord stores the operator-selected outcome case for a
// ValueRevolutionEvent. FallCase and RiseCase are mutually exclusive.
type PriceCaseRecord struct {
	ValueRevolutionEventID ValueRevolutionEventID `json:"value_revolution_event_id"`
	FallCase               *PriceFallCase         `json:"fall_case,omitempty"`
	RiseCase               *PriceRiseCase         `json:"rise_case,omitempty"`
}

// Validate checks mutual exclusivity of FallCase and RiseCase.
func (p PriceCaseRecord) Validate() error {
	if p.FallCase != nil && p.RiseCase != nil {
		return fmt.Errorf("circulation: fall_case and rise_case are mutually exclusive")
	}
	if p.FallCase == nil && p.RiseCase == nil {
		return fmt.Errorf("circulation: one of fall_case or rise_case is required")
	}
	return nil
}

// --- PriceRevolutionRecord --------------------------------------------------

// PriceRevolutionRecord bundles a ValueRevolutionEvent with all derived rows,
// returned by GET /v1/price-revolutions/{id}.
type PriceRevolutionRecord struct {
	Event           ValueRevolutionEvent   `json:"event"`
	RevaluedCapital *RevaluedCapital       `json:"revalued_capital,omitempty"`
	RealisedDelta   *RealisedValueDelta    `json:"realised_delta,omitempty"`
	SetFree         *MoneyCapitalSetFree   `json:"set_free,omitempty"`
	TiedUp          *MoneyCapitalTiedUp    `json:"tied_up,omitempty"`
	Revaluations    []InventoryRevaluation `json:"inventory_revaluations"`
	FallCase        *PriceFallCase         `json:"fall_case,omitempty"`
	RiseCase        *PriceRiseCase         `json:"rise_case,omitempty"`
}
