package simulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"sort"
	"time"
)

var (
	// ErrStrataSharesNotWhole is returned when the floating, latent and
	// stagnant shares are negative or do not sum to 10000 basis points.
	ErrStrataSharesNotWhole = errors.New("simulation: strata shares must be non-negative and sum to 10000 bp")
	// ErrCentralisationExceedsFirms is returned when a centralisation absorbs
	// at least as many firms as exist (the absorber itself must survive).
	ErrCentralisationExceedsFirms = errors.New("simulation: centralisation absorbs more firms than exist")
	// ErrCentralisationExceedsCapital is returned when the acquired capital
	// exceeds the total capital of the concentration.
	ErrCentralisationExceedsCapital = errors.New("simulation: centralisation acquires more capital than exists")
	// ErrCentralisationNegative is returned when a centralisation's acquired
	// capital or absorbed firm count is negative.
	ErrCentralisationNegative = errors.New("simulation: centralisation acquired_capital and firms_absorbed cannot be negative")
	// ErrCompositionInputInvalid is returned when a technical composition or
	// means-of-production price cannot yield a value composition.
	ErrCompositionInputInvalid = errors.New("simulation: technical composition inputs must be positive")
)

// TechnicalComposition is the material ratio of means of production to labour-power.
// The value composition follows from it via ComputeOrganicCompositionFromTechnical
// (Vol. I Ch. 25 §1).
type TechnicalComposition struct {
	MeansOfProductionUnits int64 `json:"means_of_production_units"`
	LabourPowerUnits       int64 `json:"labour_power_units"`
}

// OrganicComposition is the value composition determined by the technical
// composition: Ratio = c/(c+v), always in [0,1).
type OrganicComposition struct {
	Ratio float64 `json:"ratio"`
}

// Concentration records the average capital per firm as accumulation proceeds.
// Centralise (Vol. I Ch. 25 §2) changes the distribution of capital already to
// hand: firms fall, total capital is unchanged, the average per firm rises.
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
// "Expropriation of capitalist by capitalist, transformation of many small into
// few large capitals" (Vol. I Ch. 25 §2).
type Centralisation struct {
	AcquiredCapital Pence `json:"acquired_capital"`
	FirmsAbsorbed   int64 `json:"firms_absorbed"`
}

// RelativeSurplusPopulation is the reserve army divided into its three strata:
// floating (factory workers displaced by machinery), latent (agricultural
// workers ready to enter industry), and stagnant (irregular casual labour).
// ComputeRelativeSurplusPopulation partitions IndustrialReserveArmy.Size.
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
//
// Money fields (ConstantCapital, VariableCapital, WagePence) are in old pence,
// 240 to the pound, on the same scale as the Ch. 26, 32 and 33 money fields.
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
	// SupplyGrowthBP is the growth of the labouring population as a share of
	// the growth of capital; 0 counts as DefaultSupplyGrowthBP. Marx gives no
	// figure.
	SupplyGrowthBP int64     `json:"supply_growth_bp"`
	Periods        int64     `json:"periods"`
	CreatedAt      time.Time `json:"created_at"`
}

// DefaultSupplyGrowthBP has the population grow as fast as capital.
const DefaultSupplyGrowthBP = 10000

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
	WagePence          int64   `json:"wage_pence"` // wage paid this period
}

// RunGeneralLaw simulates the general law of capitalist accumulation.
//
// The series is attraction-only: it models accumulation (new capital at the
// marginal composition) but not repulsion (Vol. I Ch. 25 §2, the splitting-up
// of old capital). Repulsion is modelled only in the single-step
// AdvanceGeneralLaw (abode.go). PARTIAL.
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
// proletariat at period 1; each later period it grows with the functioning
// capital, by SupplyGrowthBP of the latter's growth. Where demand exceeds it,
// the wage is bid up until the variable capital is absorbed, no worker is
// counted who does not exist, and the surplus falls by what the wage gains
// (§25.1). Demand for labour grows
// only with the variable part, which shrinks relative to the whole as the
// composition rises, so supply outruns demand and the reserve army grows in
// absolute size and in proportion to the active army (§25.4: "The greater the
// social wealth, the functioning capital ... the greater is the industrial
// reserve army"). With the composition unchanged (§25.1) and a population
// growing more slowly than capital, the reserve is absorbed and wages rise;
// where the two grow alike its proportion holds steady.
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
	supplyGrowth := s.SupplyGrowthBP
	if supplyGrowth == 0 {
		supplyGrowth = DefaultSupplyGrowthBP
	}
	for i := int64(0); i < s.Periods; i++ {
		oc := ComputeOrganicComposition(CapitalStock{ConstantCapital: c, VariableCapital: v})
		total := c + v
		demand := ComputeLabourDemand(total, oc, s.WagePence)
		supply := proletariatAt(s.WorkerSupply, initialTotal, total, supplyGrowth)
		wage := s.WagePence
		if supply > 0 && demand.Workers > supply {
			demand.Workers = supply
			wage = max(wage, (int64(v)+supply-1)/supply)
		}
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
			WagePence:          wage,
		}

		// Productivity growth raises the marginal composition by closing a
		// fraction of the remaining gap to full automation, so new capital is
		// invested at an ever-higher composition than the existing stock. The
		// fraction lies in [0,1], so the marginal asymptotes below 1.0 with no
		// fictional ceiling, and the aggregate trails it as the weighted average.
		frac := math.Max(0, math.Min(1, s.ProductivityGrowth))
		marginal += frac * (1 - marginal)
		sv := ProduceSurplus(v, s.SurplusRate)
		if wage > s.WagePence {
			// The hands add what they added before; the rise comes out of s.
			newValue := math.Round(float64(supply) * float64(s.WagePence) * (1 + s.SurplusRate))
			sv = max(Pence(newValue)-v, 0)
		}
		additional := SplitSurplus(sv, s.AccumulationRate, marginal)
		c += additional.Constant
		v += additional.Variable
	}
	return result
}

// proletariatAt grows the initial labouring population by growthBP of the
// growth of the functioning capital since period 1. Scaling from the initial
// values each period keeps rounding from compounding. With no starting capital
// there is nothing to scale by, so the population stays at its initial size.
func proletariatAt(initial int64, initialTotal, total Pence, growthBP int64) int64 {
	if initialTotal <= 0 {
		return initial
	}
	grown := (float64(total) - float64(initialTotal)) / float64(initialTotal) * float64(growthBP) / 10000
	return int64(math.Round(float64(initial) * (1 + grown)))
}

// Validate reports whether the centralisation is well-formed.
func (cz Centralisation) Validate() error {
	if cz.AcquiredCapital < 0 || cz.FirmsAbsorbed < 0 {
		return ErrCentralisationNegative
	}
	return nil
}

// Centralise applies a centralisation to the concentration: the absorbed firms
// disappear, total capital is unchanged (only its distribution alters, Vol. I
// Ch. 25 §2), so the average capital per firm rises. At least one firm must
// survive, and no more capital can change hands than exists.
func (c Concentration) Centralise(cz Centralisation) (Concentration, error) {
	if err := cz.Validate(); err != nil {
		return Concentration{}, err
	}
	if cz.FirmsAbsorbed >= c.Firms {
		return Concentration{}, ErrCentralisationExceedsFirms
	}
	if cz.AcquiredCapital > c.TotalCapital {
		return Concentration{}, ErrCentralisationExceedsCapital
	}
	return Concentration{TotalCapital: c.TotalCapital, Firms: c.Firms - cz.FirmsAbsorbed}, nil
}

// ComputeOrganicCompositionFromTechnical derives the value composition from the
// technical composition: c = means-of-production units x unit price, v =
// labour-power units x wage, ratio = c/(c+v) (Vol. I Ch. 25 §1: the value
// composition reflects the technical one, though only approximately because
// the unit value of the means of production falls).
func ComputeOrganicCompositionFromTechnical(tc TechnicalComposition, meansUnitPrice Pence, wagePence int64) (OrganicComposition, error) {
	if tc.MeansOfProductionUnits < 0 || tc.LabourPowerUnits <= 0 || meansUnitPrice <= 0 || wagePence <= 0 {
		return OrganicComposition{}, ErrCompositionInputInvalid
	}
	c := float64(tc.MeansOfProductionUnits) * float64(meansUnitPrice)
	v := float64(tc.LabourPowerUnits) * float64(wagePence)
	return OrganicComposition{Ratio: c / (c + v)}, nil
}

// StrataShares apportions the reserve army across its three forms in basis
// points. Marx names the forms (Vol. I Ch. 25 §4) but gives no shares, so any
// shares supplied are illustrative.
type StrataShares struct {
	FloatingBP int64 `json:"floating_bp"`
	LatentBP   int64 `json:"latent_bp"`
	StagnantBP int64 `json:"stagnant_bp"`
}

// ComputeRelativeSurplusPopulation partitions the reserve army into floating,
// latent and stagnant strata by largest remainder, so the strata always sum to
// army.Size exactly. Ties go to floating, then latent, then stagnant.
func ComputeRelativeSurplusPopulation(army IndustrialReserveArmy, shares StrataShares) (RelativeSurplusPopulation, error) {
	bps := [3]int64{shares.FloatingBP, shares.LatentBP, shares.StagnantBP}
	if bps[0] < 0 || bps[1] < 0 || bps[2] < 0 || bps[0]+bps[1]+bps[2] != 10000 {
		return RelativeSurplusPopulation{}, ErrStrataSharesNotWhole
	}
	var parts, rem [3]int64
	var assigned int64
	for i, bp := range bps {
		parts[i] = army.Size * bp / 10000
		rem[i] = army.Size * bp % 10000
		assigned += parts[i]
	}
	order := []int{0, 1, 2}
	sort.SliceStable(order, func(a, b int) bool { return rem[order[a]] > rem[order[b]] })
	for k := int64(0); k < army.Size-assigned; k++ {
		parts[order[k]]++
	}
	return RelativeSurplusPopulation{Floating: parts[0], Latent: parts[1], Stagnant: parts[2]}, nil
}
