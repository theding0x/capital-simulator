package observatory

import (
	"slices"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// RateBP returns round-half-up(10000 * num / den) in basis points; 0 when den <= 0.
func RateBP(num, den int64) int64 {
	return mulDiv(num, 10000, den)
}

// DeptCVS is the c/v/s decomposition of one department's product (pence).
type DeptCVS struct {
	C int64 `json:"c"`
	V int64 `json:"v"`
	S int64 `json:"s"`
}

// CirculationSnapshot is the Vol. II reproduction-scheme view: the proportion
// between the departments which reproduction requires. The two exchange figures
// are the sides of the condition I(v + Δv + consumed s) = II(c + Δc); without
// accumulation it is I(v + s) = II(c).
type CirculationSnapshot struct {
	Departments struct {
		I  DeptCVS `json:"I"`
		II DeptCVS `json:"II"`
	} `json:"departments"`
	KeystoneExchangePence int64 `json:"keystone_exchange_pence"`
	DeptIIConstantPence   int64 `json:"dept_ii_constant_pence"`
	AccumulationRateBP    int64 `json:"accumulation_rate_bp"`
	Extended              bool  `json:"extended"`
	Plant                 PlantSnapshot
}

// PlantSnapshot is the fixed capital of the whole economy and its turnover (Vol. II
// Ch. 8–9).
type PlantSnapshot struct {
	ByAge         []int64     // plant by completed years of use, at the start of the year
	AwaitingPence int64       // recovered from plant scrapped in last year's crisis, not yet spent
	HoardPence    int64       // latent money-capital, outside the capital advanced
	HoardedPence  int64       // added to the hoard this year, less what is drawn; may be negative
	Cycle         []CycleYear // the latest years, ending with the present
}

// CycleYear is what one year spends on replacing plant and as new capital.
type CycleYear struct {
	Period        int64
	AdvancedPence int64
	RenewedPence  int64
	InvestedPence int64
	Crisis        bool
}

// CrisisRecord is one crisis of the run. RateAfterBP is 0 until the next year.
type CrisisRecord struct {
	Period         int64
	DestroyedPence int64 // value of plant lost
	AdvancedPence  int64
	RateBeforeBP   int64
	RateBP         int64
	RateAfterBP    int64
}

// DistSeriesPoint is the state of the run at one period (0 is the opening) in
// the rate-of-profit series.
type DistSeriesPoint struct {
	Period          int64 `json:"period"`
	PprimeBP        int64 `json:"pprime_bp"`
	ProfitMassPence int64 `json:"profit_mass_pence"`
	CompositionBP   int64 `json:"composition_bp"`
	Crisis          bool  `json:"crisis"`
	WithoutCausesBP int64 `json:"without_causes_bp"` // p′ without the counteracting causes (Vol. III Ch. 14)
}

// SoilGrade is one band of the rent terrain — a soil of a given fertility worked
// with equal capital. The worst soil in cultivation regulates the market price
// and yields no differential rent (Vol. III Ch.39); a more fertile soil clears
// more output at that same price, and the surplus profit is differential rent.
type SoilGrade struct {
	ID                    string `json:"id"`                     // "A".."D", worst → best
	Name                  string `json:"name"`                   // "worst soil" …
	FertilityBP           int64  `json:"fertility_bp"`           // relative yield; worst soil = 10000
	YieldUnits            int64  `json:"yield_units"`            // output at equal capital
	IndividualPricePence  int64  `json:"individual_price_pence"` // the soil's own price of production per unit
	DifferentialRentPence int64  `json:"differential_rent_pence"`
	AbsoluteRentPence     int64  `json:"absolute_rent_pence"`
	TotalRentPence        int64  `json:"total_rent_pence"`
	LandPricePence        *int64 `json:"land_price_pence"` // rent ÷ average interest; nil without one
	Regulating            bool   `json:"regulating"`       // the worst soil that sets the price
}

// RentSnapshot is the Vol. III ground-rent terrain (Ch.37–47): differential rent
// across soil grades above a waterline set by the worst soil, plus the absolute
// rent landed property exacts on every soil out of agriculture's lower organic
// composition. The live run does not simulate agriculture, so total rent is an
// assumed share of the surplus-value (rentShareBP) and the terrain is scaled to it.
type RentSnapshot struct {
	Grades               []SoilGrade `json:"grades"`
	WaterlinePence       int64       `json:"waterline_pence"`         // regulating worst-soil price per unit
	CapitalPerGradePence int64       `json:"capital_per_grade_pence"` // equal capital advanced per soil
	DifferentialPence    int64       `json:"differential_pence"`      // Σ differential rent
	AbsolutePence        int64       `json:"absolute_pence"`          // Σ absolute rent (all soils)
	TotalRentPence       int64       `json:"total_rent_pence"`
	LandPricePence       *int64      `json:"land_price_pence"` // Σ capitalised rent; nil without a rate
}

// DistributionSnapshot is the Vol. III distribution view — the general rate of
// profit, merchant's capital, interest, paper claims, ground-rent, the trinity formula, and
// the p′ series.
type DistributionSnapshot struct {
	GeneralRateBP int64 `json:"general_rate_bp"`

	MerchantCapitalPence int64        // part of the capital advanced (credit.go)
	MerchantProfitPence  int64        // part of the surplus-value
	ProducersRateBP      int64        // the surplus-value on the producers' capital alone
	Credit               []CreditYear // the latest years, ending with the present

	DistSeries []DistSeriesPoint `json:"dist_series"`
	Crises     []CrisisRecord    // every crisis of the run; DistSeries is thinned and may miss some
	Rent       RentSnapshot      `json:"rent"`
	Trinity    struct {
		WagesPence  int64 `json:"wages_pence"`
		ProfitPence int64 `json:"profit_pence"`
		RentPence   int64 `json:"rent_pence"`
	} `json:"trinity"`
}

// rentShareBP is the share of surplus-value taken as ground-rent. It follows the
// example of the Vol. III Ch. 48 spec, rent 3 of a surplus of 20, and remains an
// assumption until agriculture is simulated.
const rentShareBP = 1500

// point records an assessment in the rate-of-profit series.
func (a assessment) point(period int64) DistSeriesPoint {
	return DistSeriesPoint{
		Period:          period,
		PprimeBP:        a.GeneralRateBP,
		ProfitMassPence: a.S,
		CompositionBP:   a.Readout.OrganicCompositionBP,
		Crisis:          a.Crisis,
		WithoutCausesBP: a.WithoutCausesBP,
	}
}

// lawPeriod records an assessment in the immiseration series.
func (a assessment) lawPeriod(period int64) simulation.GeneralLawPeriod {
	return simulation.GeneralLawPeriod{
		Period:               period,
		WagePence:            a.Readout.WagePence,
		RateOfExploitationBP: a.Readout.RateOfExploitationBP,
		ReserveArmyCount:     a.Readout.ReserveArmyCount,
		OrganicCompositionBP: a.Readout.OrganicCompositionBP,
		EmployedCount:        a.Readout.EmployedCount,
	}
}

// plantSnapshot reads the fixed capital as the year opens, with the sums it moves.
func (e economy) plantSnapshot(f flows) PlantSnapshot {
	p := PlantSnapshot{ByAge: make([]int64, e.cal.plantLife), HoardedPence: f.Hoarded}
	for _, k := range e.capitals {
		p.AwaitingPence += k.awaiting
		p.HoardPence += k.HoardPence
		for _, b := range k.plant {
			p.ByAge[b.age] += b.pence
		}
	}
	return p
}

func (a assessment) cycleYear(period int64, f flows) CycleYear {
	return CycleYear{Period: period, AdvancedPence: a.Advanced, RenewedPence: f.Renewed, InvestedPence: f.Invested, Crisis: a.Crisis}
}

// withYear is the list of crises once the year of the assessment is read: it gives a
// crisis of the year before its rate after, and adds a crisis of this year.
func withYear(crises []CrisisRecord, a assessment, f flows, period, rateBefore int64) []CrisisRecord {
	out := slices.Clone(crises)
	if n := len(out); n > 0 && out[n-1].Period == period-1 {
		out[n-1].RateAfterBP = a.GeneralRateBP
	}
	if a.Crisis {
		out = append(out, CrisisRecord{
			Period: period, DestroyedPence: f.Destroyed, AdvancedPence: a.Advanced,
			RateBeforeBP: rateBefore, RateBP: a.GeneralRateBP,
		})
	}
	return out
}

// DeriveCirculation divides the social product C + V + S between Department I
// (means of production) and Department II (means of consumption) in the
// proportion reproduction requires (Vol. II Ch. 20–21). Department I must
// replace all constant capital and supply what is accumulated, so its share is
// (C + ΔC) ÷ (C + V + S). Both departments carry the social composition.
func DeriveCirculation(a assessment, alphaBP int64) CirculationSnapshot {
	product := a.C + a.V + a.S
	needed := a.C + a.NewConstantPence
	dI := DeptCVS{
		C: mulDiv(a.C, needed, product),
		V: mulDiv(a.V, needed, product),
		S: mulDiv(a.S, needed, product),
	}
	dII := DeptCVS{C: a.C - dI.C, V: a.V - dI.V, S: a.S - dI.S}
	newCI := mulDiv(a.NewConstantPence, needed, product)

	var snap CirculationSnapshot
	snap.Departments.I = dI
	snap.Departments.II = dII
	snap.KeystoneExchangePence = dI.V + dI.S - newCI
	snap.DeptIIConstantPence = dII.C + a.NewConstantPence - newCI
	snap.AccumulationRateBP = alphaBP
	snap.Extended = a.NewConstantPence+a.NewVariablePence > 0
	return snap
}

// groundRent is the rent of the year, before the price of land is known.
func (a assessment) groundRent() RentSnapshot {
	return DeriveRent(mulDiv(a.S, rentShareBP, 10000), a.Readout, a.GeneralRateBP)
}

// DeriveDistribution projects the Vol. III distribution view from the run's history of
// the rate of profit, its present assessment and the readings of credit, of which the
// last is the present one. Merchant's profit, interest and rent are all parts of the
// one mass of surplus-value.
func DeriveDistribution(history []DistSeriesPoint, a assessment, credit []CreditYear) DistributionSnapshot {
	now := credit[len(credit)-1]
	rent := a.groundRent()
	rent.capitalise(now.AveragePPM)

	var dist DistributionSnapshot
	dist.GeneralRateBP = a.GeneralRateBP
	dist.MerchantCapitalPence, dist.MerchantProfitPence = merchants(a.Capitals)
	dist.ProducersRateBP = RateBP(a.S, a.Advanced-dist.MerchantCapitalPence)
	dist.Credit = credit
	dist.DistSeries = history
	dist.Rent = rent
	// Rent is a deduction from surplus-value, so the three revenues sum to v + s
	// (Vol. III Ch. 48).
	dist.Trinity.WagesPence = a.V
	dist.Trinity.ProfitPence = a.S - rent.TotalRentPence
	dist.Trinity.RentPence = rent.TotalRentPence
	return dist
}

// capitalise prices every soil, and all of them together, at the average rate of
// interest.
func (r *RentSnapshot) capitalise(averagePPM *int64) {
	r.LandPricePence = nil
	var sum int64
	for i := range r.Grades {
		g := &r.Grades[i]
		g.LandPricePence = capitalise(g.TotalRentPence, averagePPM)
		if g.LandPricePence == nil {
			return
		}
		sum += *g.LandPricePence
	}
	r.LandPricePence = &sum
}

// DeriveRent projects the Vol. III ground-rent terrain from the general rate of
// profit, scaled so that all soils together pay rentPence (to within the
// rounding of one capital across the grades). Four soils of rising fertility (Marx's
// canonical 1:2:3:4 yields, Ch.39) take equal capital; the worst regulates the
// market price — the waterline. A more fertile soil clears more output at that
// price, and the surplus profit is differential rent. Agriculture's lower
// organic composition makes its value exceed its price of production; that
// excess, withheld by the monopoly of landed property, is absolute rent, exacted
// on every soil including the worst. The price of land is left to
// RentSnapshot.capitalise. Pure — never mutates its inputs.
func DeriveRent(rentPence int64, r simulation.AbodeReadout, generalRateBP int64) RentSnapshot {
	const (
		nGrades   = 4
		agCompNum = 60        // agriculture's organic composition ≈ 60% of the social average
		unit      = 1_000_000 // a notional capital, to find the rent per pence advanced
	)

	// Absolute rent — agriculture's value above its price of production. Its lower
	// composition leaves more variable capital, hence more surplus, than the
	// average; landed property withholds that excess on every soil.
	agOCbp := r.OrganicCompositionBP * agCompNum / 100
	unitProfit := mulDiv(unit, generalRateBP, 10000)
	unitV := mulDiv(unit, 10000, 10000+agOCbp)
	unitAbsolute := max(mulDiv(unitV, r.RateOfExploitationBP, 10000)-unitProfit, 0)

	// The grades pay 0, 1, 2 and 3 waterlines of differential rent and one
	// absolute rent each. That gives the rent of a notional capital, and so the
	// capital per soil whose rent is rentPence.
	const differentials = nGrades * (nGrades - 1) / 2
	unitRent := differentials*(unit+unitProfit+unitAbsolute) + nGrades*unitAbsolute
	k := mulDiv(rentPence, unit, unitRent)
	priceProd := k + mulDiv(k, generalRateBP, 10000) // equal capital, equal price of production
	absolute := mulDiv(k, unitAbsolute, unit)

	// The regulating market price — the waterline — is the worst soil's price of
	// production plus the absolute rent it must yield to landed property: every
	// soil sells here; the worst pays it all out as absolute rent, the more
	// fertile keep the surplus above it as differential rent. (So the price-of-
	// production band + the absolute-rent band reach exactly the waterline.)
	waterline := priceProd + absolute

	names := [nGrades]string{"worst soil", "poorer soil", "richer soil", "best soil"}
	ids := [nGrades]string{"A", "B", "C", "D"}

	grades := make([]SoilGrade, nGrades)
	var sumDR, sumTotal int64
	for i := 0; i < nGrades; i++ {
		yield := int64(i + 1)                // 1, 2, 3, 4
		differential := int64(i) * waterline // (yield − worst yield) × the market price
		total := differential + absolute
		grades[i] = SoilGrade{
			ID:                    ids[i],
			Name:                  names[i],
			FertilityBP:           yield * 10000,
			YieldUnits:            yield,
			IndividualPricePence:  mulDiv(priceProd, 1, yield),
			DifferentialRentPence: differential,
			AbsoluteRentPence:     absolute,
			TotalRentPence:        total,
			Regulating:            i == 0,
		}
		sumDR += differential
		sumTotal += total
	}

	return RentSnapshot{
		Grades:               grades,
		WaterlinePence:       waterline,
		CapitalPerGradePence: k,
		DifferentialPence:    sumDR,
		AbsolutePence:        absolute * nGrades,
		TotalRentPence:       sumTotal,
	}
}
