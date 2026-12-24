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
	Money         []MoneyYear // the same years
	// FreedByTenDaysPence is the purchase money set free if every trade sold ten days
	// sooner, or at once where it now takes less (Vol. II Ch. 15).
	FreedByTenDaysPence int64
}

// MoneyYear is the money form of capital at the start of a year: what must lie as money
// for the circuit to go on.
type MoneyYear struct {
	Period        int64
	PurchasePence int64 // to buy a year's materials and labour-power, × buying days ÷ 360
	WearPence     int64 // recovered from plant still in use (Vol. II Ch. 8)
	AwaitingPence int64 // recovered from plant scrapped in a crisis
	HoardPence    int64 // latent money-capital (Vol. II Ch. 2)
	Crisis        bool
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

// RentSnapshot is the ground-rent of the year (Vol. III Ch. 37–46), with the latest years.
type RentSnapshot struct {
	RentReading
	LandedPowerBP  int64
	YieldFallBP    int64
	LandPricePence *int64     // rent ÷ average interest; nil without a rate
	Series         []RentYear // ending with the present
}

// RentYear is one year of rent and of the prices of grain and land.
type RentYear struct {
	Period         int64
	RentPence      int64
	SurplusPence   int64
	GrainPricePPM  int64
	LandPricePence *int64
	Crisis         bool
}

// DistributionSnapshot is the Vol. III distribution view — the general rate of
// profit, merchant's capital, interest, paper claims, ground-rent, the trinity formula, and
// the p′ series.
type DistributionSnapshot struct {
	GeneralRateBP int64 `json:"general_rate_bp"` // after rent

	MerchantCapitalPence int64        // part of the capital advanced (credit.go)
	MerchantProfitPence  int64        // part of the surplus-value
	ProducersRateBP      int64        // the profit after rent on the producers' capital alone
	Credit               []CreditYear // the latest years, ending with the present

	DistSeries []DistSeriesPoint `json:"dist_series"`
	Crises     []CrisisRecord    // every crisis of the run; DistSeries is thinned and may miss some
	Rent       RentSnapshot      `json:"rent"`
	Trinity    struct {
		WagesPence  int64 `json:"wages_pence"`
		ProfitPence int64 `json:"profit_pence"`
		RentPence   int64 `json:"rent_pence"`
		// Profit divides into these two (Ch. 23).
		InterestPence   int64
		EnterprisePence int64
	} `json:"trinity"`
}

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

// moneyYear reads the money form of all capitals as the year opens.
func (e economy) moneyYear(a assessment, period int64) MoneyYear {
	y := MoneyYear{Period: period, Crisis: a.Crisis}
	for _, k := range e.capitals {
		y.PurchasePence += mulDiv(k.CirculatingPence+k.VariablePence, k.Days.Buy, daysPerYear)
		for _, b := range k.plant {
			y.WearPence += mulDiv(b.pence, b.age, e.cal.plantLife)
		}
		y.AwaitingPence += k.awaiting
		y.HoardPence += k.HoardPence
	}
	return y
}

// freedByTenDays is the money that leaves the circuit when goods sell ten days sooner:
// "the mere contraction of the period of turnover" makes it superfluous (Vol. II Ch. 15).
func (e economy) freedByTenDays() int64 {
	var freed int64
	for _, k := range e.capitals {
		freed += mulDiv(k.CirculatingPence+k.VariablePence, min(k.Days.Sell, 10), daysPerYear)
	}
	return freed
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

// rentYear records the rent of the assessment, with the price of land at the average rate
// of interest: it is "nothing but the capitalised rent" (Vol. III Ch. 39).
func (a assessment) rentYear(period int64, averagePPM *int64) RentYear {
	rent := a.Rent.TotalPence()
	return RentYear{
		Period: period, RentPence: rent, SurplusPence: a.S, GrainPricePPM: a.Rent.GrainPricePPM,
		LandPricePence: capitalise(rent, averagePPM), Crisis: a.Crisis,
	}
}

// DeriveDistribution projects the Vol. III distribution view from the run's history of
// the rate of profit, its present assessment and the readings of credit, of which the
// last is the present one. Merchant's profit, interest and rent are all parts of the
// one mass of surplus-value.
func DeriveDistribution(history []DistSeriesPoint, a assessment, credit []CreditYear) DistributionSnapshot {
	now := credit[len(credit)-1]
	rent := a.Rent.TotalPence()

	var dist DistributionSnapshot
	dist.GeneralRateBP = a.AverageRateBP
	dist.MerchantCapitalPence, dist.MerchantProfitPence = merchants(a.Capitals)
	dist.ProducersRateBP = RateBP(a.S-rent, a.Advanced-dist.MerchantCapitalPence)
	dist.Credit = credit
	dist.DistSeries = history
	dist.Rent = RentSnapshot{RentReading: a.Rent, LandPricePence: capitalise(rent, now.AveragePPM)}
	// Rent is a deduction from surplus-value, so the three revenues sum to v + s
	// (Vol. III Ch. 48).
	dist.Trinity.WagesPence = a.V
	dist.Trinity.ProfitPence = a.S - rent
	dist.Trinity.RentPence = rent
	dist.Trinity.InterestPence = now.InterestPence
	dist.Trinity.EnterprisePence = now.EnterprisePence
	return dist
}
