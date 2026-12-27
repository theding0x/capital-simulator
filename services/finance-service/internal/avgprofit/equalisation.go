package avgprofit

// This file carries the capital-flow and equalisation logic for Ch. 10.
// Competition pulls rates toward the general rate: capital flows into
// spheres with above-average rates (inflow), out of spheres with below-
// average rates (outflow), and stabilises when rates are equal (stable).
// An Equalisation record captures one sphere's journey toward the general
// rate, together with the CapitalFlow that drives it.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
)

// CapitalFlowDirection encodes the direction of competitive capital movement.
type CapitalFlowDirection string

const (
	KindInflow  CapitalFlowDirection = "inflow"  // toward an above-average-rate sphere
	KindOutflow CapitalFlowDirection = "outflow" // away from a below-average-rate sphere
	KindStable  CapitalFlowDirection = "stable"  // sphere rate == general rate
)

// capitalFlowDirection maps signal vs benchmark to a direction constant.
// signal > benchmark -> KindInflow; signal < benchmark -> KindOutflow; equal -> KindStable.
func capitalFlowDirection(signal, benchmark int64) CapitalFlowDirection {
	switch {
	case signal > benchmark:
		return KindInflow
	case signal < benchmark:
		return KindOutflow
	default:
		return KindStable
	}
}

// CapitalFlow is a value object recording what drives competitive movement
// in a given sphere. Direction is derived from the rate comparison when
// generalRate != 0; otherwise from market price vs market value.
type CapitalFlow struct {
	SphereName        string               `json:"sphere_name"`
	CurrentSphereRate SphereProfitRate     `json:"current_sphere_rate"`
	GeneralRate       SphereProfitRate     `json:"general_rate"`
	MarketPrice       MarketPriceAmount    `json:"market_price"`
	MarketValue       CommodityValue       `json:"market_value"`
	Direction         CapitalFlowDirection `json:"direction"`
}

// ComputeCapitalFlow derives the CapitalFlow direction for a sphere.
// Priority: if generalRate != 0 use rate comparison; else if marketValue != 0
// use price vs value; else KindStable.
func ComputeCapitalFlow(name string, currentRate, generalRate SphereProfitRate, marketPrice MarketPriceAmount, marketValue CommodityValue) CapitalFlow {
	var dir CapitalFlowDirection
	switch {
	case generalRate != 0:
		dir = capitalFlowDirection(int64(currentRate), int64(generalRate))
	case marketValue != 0:
		dir = capitalFlowDirection(int64(marketPrice), int64(marketValue))
	default:
		dir = KindStable
	}
	return CapitalFlow{
		SphereName:        name,
		CurrentSphereRate: currentRate,
		GeneralRate:       generalRate,
		MarketPrice:       marketPrice,
		MarketValue:       marketValue,
		Direction:         dir,
	}
}

// EqualisationID identifies a persisted equalisation record.
// 96-bit hex from crypto/rand.
type EqualisationID string

// NewEqualisationID returns a fresh random EqualisationID.
func NewEqualisationID() EqualisationID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return EqualisationID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty EqualisationID.
func (id EqualisationID) IsZero() bool { return id == "" }

// MaxEqualisationSteps bounds the number of capital movements one simulated
// equalisation takes. A path that has not reached equilibrium by then is
// still converging, but not yet Equalised.
const MaxEqualisationSteps = 64

// Sentinel errors for equalisation inputs.
var (
	ErrNonPositiveSphereCapital = errors.New("avgprofit: sphere capital and unit cost-price must be positive")
	ErrFlowShareOutOfRange      = errors.New("avgprofit: flow share must be between 1 and 10000 basis points")
	ErrRateOutOfRange           = errors.New("avgprofit: rate of profit must not exceed MaxEqualisationRateBP")
	ErrEqualisationOverflow     = errors.New("avgprofit: equalisation magnitude overflows int64")
)

// MaxEqualisationRateBP bounds the rates an equalisation accepts (10000%), so
// 1 + p′ cannot overflow.
const MaxEqualisationRateBP = 1_000_000

// EqualisationInput describes one sphere at the moment competition finds its
// rate of profit out of line with the general rate.
//
// SphereCapital is the capital invested in the sphere (C, consumed in one
// turnover); UnitCostPrice is the cost-price k of one unit, so the sphere
// supplies SphereCapital / k units. FlowShareBP is the share of the gap
// between the sphere's capital and its equilibrium capital that moves in each
// round of competition (10000 = the whole gap at once).
type EqualisationInput struct {
	SphereName    string           `json:"sphere_name"`
	InitialRate   SphereProfitRate `json:"initial_rate"`
	TargetRate    SphereProfitRate `json:"target_rate"`
	SphereCapital TotalCapital     `json:"sphere_capital"`
	UnitCostPrice CostPrice        `json:"unit_cost_price"`
	FlowShareBP   int64            `json:"flow_share_bp"`
}

// EqualisationStep is the sphere's state after a round of competition, and
// the capital that flows in (positive) or out (negative) before the next.
type EqualisationStep struct {
	Step          int               `json:"step"`
	SphereCapital TotalCapital      `json:"sphere_capital"`
	Supply        int64             `json:"supply"`       // units: SphereCapital / UnitCostPrice, half-up
	MarketPrice   MarketPriceAmount `json:"market_price"` // per unit: SocialDemand × k / SphereCapital, half-up
	Rate          SphereProfitRate  `json:"rate"`         // (SocialDemand − SphereCapital) / SphereCapital, bp half-up
	CapitalMoved  int64             `json:"capital_moved"`
}

// Equalisation is a persisted record of competition pulling a sphere's rate
// toward the general rate.
//
// Ch. 10: "capital withdraws from a sphere with a low rate of profit and
// invades others, which yield a higher profit. Through this incessant outflow
// and influx … it creates such a ratio of supply to demand that the average
// profit in the various spheres of production becomes the same". The model
// holds the social demand for the sphere's product fixed at what it pays at
// the starting rate, SocialDemand = C₀ × (1 + p′₀). Inflowing capital raises
// supply, so the same demand buys more units at a lower market price and the
// sphere's rate falls; outflow does the reverse. Each round moves FlowShareBP
// of the gap to the equilibrium capital SocialDemand / (1 + p̄′), so Path
// approaches the general rate monotonically and never overshoots.
//
// This follows ONE sphere against a general rate given from outside: it does
// not say where the capital comes from. ComputeSocialEqualisation takes the
// spheres together, conserving social capital and total profit.
//
// Only the inputs are persisted; Path and the summary fields are rebuilt by
// SimulateEqualisation on read. Flow carries the CapitalFlow value object
// that triggered the movement.
type Equalisation struct {
	ID            EqualisationID       `json:"id"`
	SphereName    string               `json:"sphere_name"`
	InitialRate   SphereProfitRate     `json:"initial_rate"` // sphere's current rate
	TargetRate    SphereProfitRate     `json:"target_rate"`  // general rate
	SphereCapital TotalCapital         `json:"sphere_capital"`
	UnitCostPrice CostPrice            `json:"unit_cost_price"`
	FlowShareBP   int64                `json:"flow_share_bp"`
	SocialDemand  LabourMinutes        `json:"social_demand"` // C₀ × (1 + p′₀), half-up
	Direction     CapitalFlowDirection `json:"direction"`
	Path          []EqualisationStep   `json:"path"`
	FinalCapital  TotalCapital         `json:"final_capital"`
	FinalRate     SphereProfitRate     `json:"final_rate"`
	IsConverging  bool                 `json:"is_converging"` // |FinalRate − TargetRate| < |InitialRate − TargetRate|
	Equalised     bool                 `json:"equalised"`     // FinalCapital reached the equilibrium capital
	Flow          CapitalFlow          `json:"flow"`
	CreatedAt     time.Time            `json:"created_at"`
}

// Input returns the inputs the record was simulated from.
func (e Equalisation) Input() EqualisationInput {
	return EqualisationInput{
		SphereName:    e.SphereName,
		InitialRate:   e.InitialRate,
		TargetRate:    e.TargetRate,
		SphereCapital: e.SphereCapital,
		UnitCostPrice: e.UnitCostPrice,
		FlowShareBP:   e.FlowShareBP,
	}
}

// Validate refuses inputs SimulateEqualisation would refuse.
func (e Equalisation) Validate() error {
	return e.Input().validate()
}

func (in EqualisationInput) validate() error {
	if in.InitialRate < 0 || in.TargetRate < 0 {
		return ErrNegativeMagnitude
	}
	if in.InitialRate > MaxEqualisationRateBP || in.TargetRate > MaxEqualisationRateBP {
		return ErrRateOutOfRange
	}
	if in.SphereCapital <= 0 || in.UnitCostPrice <= 0 {
		return ErrNonPositiveSphereCapital
	}
	if in.FlowShareBP < 1 || in.FlowShareBP > basisPoints {
		return ErrFlowShareOutOfRange
	}
	return nil
}

// SimulateEqualisation runs competition on one sphere until its capital
// reaches the equilibrium that yields the general rate, or until
// MaxEqualisationSteps movements have been made.
func SimulateEqualisation(in EqualisationInput) (Equalisation, error) {
	if err := in.validate(); err != nil {
		return Equalisation{}, err
	}
	k0, unit := int64(in.SphereCapital), int64(in.UnitCostPrice)
	demand, ok := mulDivHalfUp(k0, basisPoints+int64(in.InitialRate), basisPoints)
	if !ok {
		return Equalisation{}, ErrEqualisationOverflow
	}
	equilibrium, ok := mulDivHalfUp(demand, basisPoints, basisPoints+int64(in.TargetRate))
	if !ok || equilibrium <= 0 {
		return Equalisation{}, ErrEqualisationOverflow
	}

	state := func(step int, capital int64) (EqualisationStep, error) {
		// equilibrium ≤ capital ≤ k0 or k0 ≤ capital ≤ equilibrium, and both
		// ends are ≤ demand, so demand − capital ≥ 0.
		price, ok1 := mulDivHalfUp(demand, unit, capital)
		rate, ok2 := mulDivHalfUp(demand-capital, basisPoints, capital)
		if !ok1 || !ok2 {
			return EqualisationStep{}, ErrEqualisationOverflow
		}
		return EqualisationStep{
			Step:          step,
			SphereCapital: TotalCapital(capital),
			Supply:        surplusrate.RoundHalfUpDiv(capital, unit),
			MarketPrice:   MarketPriceAmount(price),
			Rate:          SphereProfitRate(rate),
		}, nil
	}

	capital := k0
	var path []EqualisationStep
	for step := 0; ; step++ {
		s, err := state(step, capital)
		if err != nil {
			return Equalisation{}, err
		}
		gap := equilibrium - capital
		if gap != 0 && step < MaxEqualisationSteps {
			s.CapitalMoved = flowFor(gap, in.FlowShareBP)
		}
		path = append(path, s)
		if s.CapitalMoved == 0 {
			break
		}
		capital += s.CapitalMoved
	}

	flow := ComputeCapitalFlow(in.SphereName, in.InitialRate, in.TargetRate, 0, 0)
	last := path[len(path)-1]
	return Equalisation{
		SphereName:    in.SphereName,
		InitialRate:   in.InitialRate,
		TargetRate:    in.TargetRate,
		SphereCapital: in.SphereCapital,
		UnitCostPrice: in.UnitCostPrice,
		FlowShareBP:   in.FlowShareBP,
		SocialDemand:  LabourMinutes(demand),
		Direction:     flow.Direction,
		Path:          path,
		FinalCapital:  last.SphereCapital,
		FinalRate:     last.Rate,
		IsConverging:  absDiff(last.Rate, in.TargetRate) < absDiff(in.InitialRate, in.TargetRate),
		Equalised:     int64(last.SphereCapital) == equilibrium,
		Flow:          flow,
	}, nil
}

// flowFor returns the capital that moves to close shareBP of gap: at least one
// unit toward equilibrium, and never past it.
func flowFor(gap, shareBP int64) int64 {
	mag := gap
	if mag < 0 {
		mag = -mag
	}
	move, ok := mulDivHalfUp(mag, shareBP, basisPoints)
	if !ok || move > mag {
		move = mag
	}
	if move < 1 {
		move = 1
	}
	if gap < 0 {
		return -move
	}
	return move
}

func absDiff(a, b SphereProfitRate) SphereProfitRate {
	if a > b {
		return a - b
	}
	return b - a
}
