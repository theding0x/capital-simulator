package avgprofit

// This file carries Ch. 8's argument: with the same rate of surplus-value in
// every branch but different organic compositions (different v/C splits), the
// individual rate of profit p′ = s/C differs across branches. Living labour —
// and therefore surplus-value, and therefore profit — is set in motion by the
// variable capital alone. A branch with a larger v/C sets more living labour in
// motion per £100 of total capital and shows a higher individual rate of profit.
//
// The equalisation of these individual rates into a general rate of profit is
// deferred to Ch. 9. This chapter only exhibits the divergence: Sphere B
// (100c + 600v, s′ = 100%) yields six times the surplus-value of Sphere A
// (600c + 100v, s′ = 100%) on the same total capital.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/surplusrate"
	"github.com/theding0x/capital-simulator/pkg/turnover"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// basisPoints is the fixed-point scale: 1% = 100 bp, so s′ of 100% = 10000 bp.
// Integer basis points keep rate computations exact across Marx's worked examples.
const basisPoints = 10000

// Value-magnitude types are declared once in the value package.
type LabourMinutes = value.LabourMinutes

// TotalCapital is C = c + v: the whole advance; denominator of the rate of profit.
type TotalCapital LabourMinutes

// ConstantCapital is c: the value of means of production consumed.
type ConstantCapital = value.ConstantCapital

// VariableCapital is v: the value of labour-power purchased; the sole index of
// living labour and therefore the sole source of surplus-value.
type VariableCapital = value.VariableCapital

// SurplusValue is s: the unpaid labour objectified in the product.
type SurplusValue = value.SurplusValue

// RateOfSurplusValue is s′ = s/v in basis points (10000 = 100%).
type RateOfSurplusValue int64

// SphereProfitRate is p′ = s/C for an individual branch, in basis points.
// Because C ≥ v, p′ ≤ s′; the gap between them measures the concealment wrought
// by the profit-form.
type SphereProfitRate int64

// LabourPowerIndex is the living labour-minutes (necessary plus surplus) set in
// motion per £100 of total capital. It makes visible the sole origin of surplus-value: the branch with
// the higher v/C index sets more living labour in motion and thus generates more
// surplus-value per pound of capital advanced.
type LabourPowerIndex int64

// Sentinel errors for invariant violations.
var (
	ErrNegativeMagnitude    = errors.New("avgprofit: magnitude must be non-negative")
	ErrVariableExceedsTotal = errors.New("avgprofit: variable capital exceeds total capital")
	ErrNoWorkers            = errors.New("avgprofit: a technical composition needs at least one worker")
	ErrInvalidTurnovers     = errors.New("avgprofit: turnovers a year must be positive")
)

// ProductionSphereID identifies a persisted production sphere (branch).
// 96-bit hex from crypto/rand, like every other domain ID in the simulator.
type ProductionSphereID string

// NewProductionSphereID returns a fresh random ProductionSphereID.
func NewProductionSphereID() ProductionSphereID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand should never fail; if it does, panic is appropriate.
		panic(fmt.Errorf("avgprofit: rand: %w", err))
	}
	return ProductionSphereID(hex.EncodeToString(b[:]))
}

// IsZero reports whether id is the empty ProductionSphereID.
func (id ProductionSphereID) IsZero() bool { return id == "" }

// ProductionSphere is the persisted entity: a branch of production. Inputs are
// Name, C (total capital), V (variable capital), SRate (s′ in basis points) and
// the turnovers a year; C and V may instead be derived from a PricedTechnique.
// SurplusValue and IndividualProfitRate are those of a single turnover.
// The derived fields — ConstantCapital, SurplusValue, IndividualProfitRate,
// VariablePercent, LabourPowerIndex — are filled by ComputeProductionSphere.
type ProductionSphere struct {
	ID                   ProductionSphereID `json:"id"`
	Name                 string             `json:"name"`
	C                    TotalCapital       `json:"c"`
	V                    VariableCapital    `json:"v"`
	SRate                RateOfSurplusValue `json:"s_rate"`
	ConstantCapital      ConstantCapital    `json:"constant_capital"`
	SurplusValue         SurplusValue       `json:"surplus_value"`
	IndividualProfitRate SphereProfitRate   `json:"individual_profit_rate"`
	VariablePercent      int64              `json:"variable_percent"`
	LabourPowerIndex     LabourPowerIndex   `json:"labour_power_index"`
	// TurnoversTenths is n, turnovers a year in tenths (10 = once).
	TurnoversTenths  int64            `json:"turnovers_tenths"`
	AnnualProfitRate SphereProfitRate `json:"annual_profit_rate"` // s·n/C
	// Technique is the technical composition behind c and v, when recorded.
	Technique *PricedTechnique `json:"technical_composition,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

// Validate enforces the invariants on the user-supplied input fields.
func (s ProductionSphere) Validate() error {
	if s.C < 0 || s.V < 0 {
		return ErrNegativeMagnitude
	}
	if s.SRate < 0 {
		return ErrNegativeMagnitude
	}
	if int64(s.V) > int64(s.C) {
		return ErrVariableExceedsTotal
	}
	return nil
}

// surplusValue computes s = s′·v / 10000, rounded half-up as
// simulation-engine's MassByRate does (surplusrate: never truncate).
func surplusValue(sRate RateOfSurplusValue, v VariableCapital) SurplusValue {
	return SurplusValue(surplusrate.RoundHalfUpDiv(int64(sRate)*int64(v), basisPoints))
}

// individualProfitRate computes p′ = s/C in basis points, rounded half-up.
// Rounding is required: Sphere A (s=100, C=700) → 1,000,000/700 = 1428.57 → 1429.
// Truncation gives the wrong 1428.
// Implementation: if C <= 0 { 0 } else (s*10000 + C/2) / C.
func individualProfitRate(s SurplusValue, c TotalCapital) SphereProfitRate {
	if c <= 0 {
		return 0
	}
	return SphereProfitRate((int64(s)*basisPoints + int64(c)/2) / int64(c))
}

// variablePercent computes v·100 / C as an integer percentage.
func variablePercent(v VariableCapital, c TotalCapital) int64 {
	if c <= 0 {
		return 0
	}
	return int64(v) * 100 / int64(c)
}

// LabourPowerIndexOf computes (v+s)·money.LabourMinutesPerPound·100 / C,
// half-up. Ch. 8 distinguishes variable capital's value as "a certain amount of
// materialised labour" from its value as an index of the living labour it sets
// in motion, which "is always greater than the labour which it incorporates":
// the labour that replaces the wage plus the surplus-labour, v + s. It
// saturates at MaxInt64 rather than wrapping.
func LabourPowerIndexOf(v VariableCapital, s SurplusValue, c TotalCapital) LabourPowerIndex {
	if c <= 0 || v < 0 || s < 0 {
		return 0
	}
	living, ok := addNonNeg(int64(v), int64(s))
	if !ok {
		return math.MaxInt64
	}
	idx, ok := mulDivHalfUp(living, money.LabourMinutesPerPound*100, int64(c))
	if !ok {
		return math.MaxInt64
	}
	return LabourPowerIndex(idx)
}

// ComputeProductionSphere derives all fields from the user-supplied inputs.
// The capital turns over once a year until WithTurnovers says otherwise. It is
// a pure constructor: it assigns no ID or timestamp — the store does that on
// persistence.
func ComputeProductionSphere(name string, c TotalCapital, v VariableCapital, sRate RateOfSurplusValue) ProductionSphere {
	s := surplusValue(sRate, v)
	return ProductionSphere{
		Name:                 name,
		C:                    c,
		V:                    v,
		SRate:                sRate,
		ConstantCapital:      ConstantCapital(int64(c) - int64(v)),
		SurplusValue:         s,
		IndividualProfitRate: individualProfitRate(s, c),
		VariablePercent:      variablePercent(v, c),
		LabourPowerIndex:     LabourPowerIndexOf(v, s, c),
		TurnoversTenths:      turnover.TenthsPerTurnover,
		AnnualProfitRate:     individualProfitRate(s, c),
	}
}

// PricedTechnique is a sphere's technical composition together with the value of
// a unit of its means of production and the wage of one labourer: the step from
// Ch. 8's technical composition to its value composition.
type PricedTechnique struct {
	MeansOfProduction int64 `json:"means_of_production"` // physical units of Mp
	Workers           int64 `json:"workers"`
	UnitValue         int64 `json:"unit_value"`    // value of one unit of Mp
	Wage              int64 `json:"wage"`          // wage of one labourer
	MpPerWorker       int64 `json:"mp_per_worker"` // derived
}

// Technical returns the physical ratio, without the prices.
func (p PricedTechnique) Technical() TechnicalComposition {
	return TechnicalComposition{MeansOfProduction: p.MeansOfProduction, Workers: p.Workers}
}

// ComputeProductionSphereFromTechnique derives c and v from the technique and
// its prices, keeping the technique on the sphere. The same technique with
// dearer means of production gives a higher value composition and, at the same
// s′, a lower rate of profit.
func ComputeProductionSphereFromTechnique(name string, tech PricedTechnique, sRate RateOfSurplusValue) (ProductionSphere, error) {
	if sRate < 0 {
		return ProductionSphere{}, ErrNegativeMagnitude
	}
	value, err := tech.Technical().ValueComposition(tech.UnitValue, tech.Wage)
	if err != nil {
		return ProductionSphere{}, err
	}
	if tech.Workers == 0 {
		return ProductionSphere{}, ErrNoWorkers
	}
	if _, ok := mulNonNeg(int64(sRate), int64(value.Variable)); !ok {
		return ProductionSphere{}, ErrCompositionOverflow
	}
	sphere := ComputeProductionSphere(name, value.Total(), value.Variable, sRate)
	tech.MpPerWorker = tech.Technical().MpPerWorker()
	sphere.Technique = &tech
	return sphere, nil
}

// WithTurnovers sets n, the turnovers a year in tenths, and derives the annual
// rate of profit s·n/C from it (Ch. 8's second source of unequal rates). s and
// IndividualProfitRate remain those of one turnover.
func (s ProductionSphere) WithTurnovers(tenths int64) (ProductionSphere, error) {
	if tenths <= 0 {
		return ProductionSphere{}, ErrInvalidTurnovers
	}
	num, ok := mulNonNeg(basisPoints, tenths)
	if !ok {
		return ProductionSphere{}, ErrCompositionOverflow
	}
	var rate int64
	if s.C > 0 {
		den, ok := mulNonNeg(int64(s.C), turnover.TenthsPerTurnover)
		if !ok {
			return ProductionSphere{}, ErrCompositionOverflow
		}
		if rate, ok = mulDivHalfUp(int64(s.SurplusValue), num, den); !ok {
			return ProductionSphere{}, ErrCompositionOverflow
		}
	}
	s.TurnoversTenths = tenths
	s.AnnualProfitRate = SphereProfitRate(rate)
	return s, nil
}

// ComputeProductionSphereFromSurplus is ComputeProductionSphere for a capital
// whose s was produced and measured, not assumed: s is kept exactly and the
// rate of surplus-value s/v (half-up) is derived from it. v must be positive
// when s is.
func ComputeProductionSphereFromSurplus(name string, c TotalCapital, v VariableCapital, s SurplusValue) ProductionSphere {
	var rate RateOfSurplusValue
	if v > 0 {
		rate = RateOfSurplusValue((int64(s)*basisPoints + int64(v)/2) / int64(v))
	}
	sphere := ComputeProductionSphere(name, c, v, rate)
	sphere.SurplusValue = s
	sphere.IndividualProfitRate = individualProfitRate(s, c)
	sphere.LabourPowerIndex = LabourPowerIndexOf(v, s, c)
	sphere.AnnualProfitRate = sphere.IndividualProfitRate
	return sphere
}
