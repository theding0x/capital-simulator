package simulation

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"time"
)

// TechnicalComposition is the material ratio of means of production to labour-power.
// TODO(Vol.I Ch.15): activated when machinery chapters extend the organic composition
// with quantified material input ratios (spindles per operative, etc.).
type TechnicalComposition struct {
	MeansOfProductionUnits int64 `json:"means_of_production_units"`
	LabourPowerUnits        int64 `json:"labour_power_units"`
}

// OrganicComposition is the value composition determined by the technical
// composition: Ratio = c/(c+v), always in [0,1).
type OrganicComposition struct {
	Ratio float64 `json:"ratio"`
}

// Concentration records the average capital per firm as accumulation proceeds.
// TODO(Vol.III Ch.15/27): activated when credit and concentration chapters model
// the growing average scale of capitals alongside centralisation.
type Concentration struct {
	TotalCapital Pence `json:"total_capital"`
	Firms        int64 `json:"firms"`
}

// AverageCapitalPerFirm returns TotalCapital / Firms, or 0 if Firms is zero.
func (c Concentration) AverageCapitalPerFirm() Pence {
	if c.Firms <= 0 {
		return 0
	}
	return Pence(int64(c.TotalCapital) / c.Firms)
}

// Centralisation records capital absorbed by merger or takeover rather than by
// surplus-value accumulation.
// TODO(Vol.III Ch.27): activated when the credit system chapter models joint-stock
// centralisation as a mechanism distinct from Ch.32's expropriation narrative.
type Centralisation struct {
	AcquiredCapital Pence `json:"acquired_capital"`
	FirmsAbsorbed   int64 `json:"firms_absorbed"`
}

// RelativeSurplusPopulation is the reserve army divided into its three strata:
// floating (factory workers displaced by machinery), latent (agricultural
// workers ready to enter industry), and stagnant (irregular casual labour).
// TODO(Vol.I Ch.25 extension): activated when RunGeneralLaw is extended to
// partition IndustrialReserveArmy.Size across the three strata by sector.
type RelativeSurplusPopulation struct {
	Floating int64 `json:"floating"`
	Latent   int64 `json:"latent"`
	Stagnant int64 `json:"stagnant"`
}

// Total returns the sum of the three strata.
func (r RelativeSurplusPopulation) Total() int64 {
	return r.Floating + r.Latent + r.Stagnant
}

// IndustrialReserveArmy is the aggregate reserve of labour and its proportion
// relative to the active army.
type IndustrialReserveArmy struct {
	Size               int64   `json:"size"`
	RelativeProportion float64 `json:"relative_proportion"`
}

// LabourDemand is the number of workers demanded by capital at a given
// composition and wage.
type LabourDemand struct {
	Workers int64 `json:"workers"`
}

// ComputeOrganicComposition derives the organic composition from the capital
// stock. Ratio = c/(c+v); always in [0,1).
func ComputeOrganicComposition(cs CapitalStock) OrganicComposition {
	total := float64(cs.ConstantCapital) + float64(cs.VariableCapital)
	if total <= 0 {
		return OrganicComposition{Ratio: 0}
	}
	return OrganicComposition{Ratio: float64(cs.ConstantCapital) / total}
}

// ComputeLabourDemand returns the number of workers demanded given total
// capital, organic composition, and the wage per worker in pence.
// Workers = total_capital * (1 - OC.Ratio) / wagePence.
func ComputeLabourDemand(totalCapital Pence, oc OrganicComposition, wagePence int64) LabourDemand {
	if wagePence <= 0 || totalCapital <= 0 {
		return LabourDemand{Workers: 0}
	}
	variablePortion := float64(totalCapital) * (1 - oc.Ratio)
	return LabourDemand{Workers: int64(math.Round(variablePortion / float64(wagePence)))}
}

// ComputeReserveArmy returns the industrial reserve army given total labour
// supply and current demand. Size is clamped to zero from below — workers do
// not disappear into negative employment.
func ComputeReserveArmy(supply int64, demand LabourDemand) IndustrialReserveArmy {
	size := supply - demand.Workers
	if size < 0 {
		size = 0
	}
	var proportion float64
	if demand.Workers > 0 {
		proportion = float64(size) / float64(demand.Workers)
	}
	return IndustrialReserveArmy{Size: size, RelativeProportion: proportion}
}

// GeneralLawScenarioID is a 96-bit hex identifier for a persisted scenario.
type GeneralLawScenarioID string

// IsZero reports whether the ID is unset.
func (s GeneralLawScenarioID) IsZero() bool { return s == "" }

// NewGeneralLawScenarioID generates a 96-bit hex identifier via crypto/rand.
func NewGeneralLawScenarioID() GeneralLawScenarioID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return GeneralLawScenarioID(hex.EncodeToString(b))
}

// GeneralLawScenario is a persisted named simulation of the general law:
// a starting capital composition that accumulates over time while the organic
// composition rises due to productivity growth, depressing labour demand and
// expanding the industrial reserve army.
type GeneralLawScenario struct {
	ID                 GeneralLawScenarioID `json:"id"`
	Name               string               `json:"name"`
	ConstantCapital    Pence                `json:"constant_capital"`
	VariableCapital    Pence                `json:"variable_capital"`
	SurplusRate        float64              `json:"surplus_rate"`
	AccumulationRate   float64              `json:"accumulation_rate"`
	ProductivityGrowth float64              `json:"productivity_growth"`
	WagePence          int64                `json:"wage_pence"`
	WorkerSupply       int64                `json:"worker_supply"`
	Periods            int64                `json:"periods"`
	CreatedAt          time.Time            `json:"created_at"`
}

// GeneralLawSnapshot is the state of one period of a general-law simulation.
type GeneralLawSnapshot struct {
	Period             int64   `json:"period"`
	ConstantCapital    Pence   `json:"constant_capital"`
	VariableCapital    Pence   `json:"variable_capital"`
	OrganicComposition float64 `json:"organic_composition"`
	Workers            int64   `json:"workers"`
	WorkerSupply       int64   `json:"worker_supply"`
	ReserveArmySize    int64   `json:"reserve_army_size"`
	RelativeProportion float64 `json:"relative_proportion"`
}

// RunGeneralLaw simulates the general law of capitalist accumulation.
// Each period: the organic composition is computed from the current stock;
// labour demand and the reserve army are derived from it; then surplus-value
// is produced and reinvested.
//
// The rising composition is modelled stock-vs-flow (§25.1): new capital (the
// flow) is invested at a "marginal" composition higher than the existing
// stock, and the aggregate composition recorded each period is the
// size-weighted average of old stock + the flows accreted onto it.
// productivity_growth raises the marginal composition by closing a fraction of
// the remaining gap to full automation, so it asymptotes below 1.0 by
// mechanism — never pinned to a fictional ceiling — while labour is steadily,
// but never wholly, displaced.
//
// The labouring population is not a fixed stock (§25.1: "Accumulation of
// capital is, therefore, increase of the proletariat"). WorkerSupply is the
// proletariat at period 1; each later period it scales with the functioning
// capital, as in the abode model (AdvanceGeneralLaw). Demand for labour grows
// only with the variable part, which shrinks relative to the whole as the
// composition rises, so supply outruns demand and the reserve army grows in
// absolute size and in proportion to the active army (§25.4: "The greater the
// social wealth, the functioning capital ... the greater is the industrial
// reserve army"). With the composition unchanged (§25.1) demand and supply
// grow together and the reserve's proportion to the active army holds steady.
func RunGeneralLaw(s GeneralLawScenario) []GeneralLawSnapshot {
	if s.Periods <= 0 {
		return []GeneralLawSnapshot{}
	}
	result := make([]GeneralLawSnapshot, s.Periods)
	c := s.ConstantCapital
	v := s.VariableCapital
	// marginal is the composition of *new* capital (the flow), carried across
	// periods. It starts at the stock's composition and, with productivity
	// growth, climbs toward — but never reaches — full automation, while the
	// aggregate recorded each period is the size-weighted average of old stock
	// and the flows accreted onto it.
	marginal := ComputeOrganicComposition(CapitalStock{ConstantCapital: c, VariableCapital: v}).Ratio
	initialTotal := c + v
	for i := int64(0); i < s.Periods; i++ {
		oc := ComputeOrganicComposition(CapitalStock{ConstantCapital: c, VariableCapital: v})
		total := c + v
		demand := ComputeLabourDemand(total, oc, s.WagePence)
		supply := proletariatAt(s.WorkerSupply, initialTotal, total)
		army := ComputeReserveArmy(supply, demand)

		result[i] = GeneralLawSnapshot{
			Period:             i + 1,
			ConstantCapital:    c,
			VariableCapital:    v,
			OrganicComposition: oc.Ratio,
			Workers:            demand.Workers,
			WorkerSupply:       supply,
			ReserveArmySize:    army.Size,
			RelativeProportion: army.RelativeProportion,
		}

		// Productivity growth raises the marginal composition by closing a
		// fraction of the remaining gap to full automation, so new capital is
		// invested at an ever-higher composition than the existing stock. The
		// fraction lies in [0,1], so the marginal asymptotes below 1.0 with no
		// fictional ceiling, and the aggregate trails it as the weighted average.
		frac := math.Max(0, math.Min(1, s.ProductivityGrowth))
		marginal += frac * (1 - marginal)
		sv := ProduceSurplus(v, s.SurplusRate)
		additional := SplitSurplus(sv, s.AccumulationRate, marginal)
		c += additional.Constant
		v += additional.Variable
	}
	return result
}

// proletariatAt scales the initial labouring population by the growth of the
// functioning capital since period 1: round(initial × total / initialTotal).
// Scaling from the initial values each period keeps rounding from compounding.
// With no starting capital there is nothing to scale by, so the population
// stays at its initial size.
func proletariatAt(initial int64, initialTotal, total Pence) int64 {
	if initialTotal <= 0 {
		return initial
	}
	return int64(math.Round(float64(initial) * float64(total) / float64(initialTotal)))
}
