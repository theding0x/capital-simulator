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

// CirculationSnapshot is the Vol. II reproduction-scheme view: the two departments as
// their trades make them. The two exchange figures are the sides of the condition
// I(v + Δv + consumed s) = II(c + Δc) as the year has them: what the people of I want of
// consumption goods, and what II wants of means of production.
type CirculationSnapshot struct {
	Departments struct {
		I  DeptCVS `json:"I"`
		II DeptCVS `json:"II"`
	} `json:"departments"`
	KeystoneExchangePence int64 `json:"keystone_exchange_pence"`
	DeptIIConstantPence   int64 `json:"dept_ii_constant_pence"`
	AccumulationRateBP    int64 `json:"accumulation_rate_bp"`
	Extended              bool  `json:"extended"`
	// The part of the product that Department I makes, and the part that sales call for.
	// Both are 0 without two departments.
	StandingShareBP  int64
	CalledForShareBP int64
	// AccumulatedPence is the profit accumulated this year. Where consumption goods run short
	// it exceeds the accumulation rate, because capitalists cannot consume the rest.
	AccumulatedPence int64
	// ReservesPence is all that is put aside as the year closes: hoards, the wear fund and
	// what waits for plant. UnspentPence sums the incomes for which there were no goods. The
	// two together, less the unsold goods, are MoneyPutAsidePence.
	ReservesPence      int64
	UnspentPence       int64
	MoneyPutAsidePence int64
	Market             []MarketYear // the latest years, ending with the present
	Plant              PlantSnapshot
}

// PlantSnapshot is the fixed capital of the whole economy and its turnover (Vol. II
// Ch. 8–9).
type PlantSnapshot struct {
	ByAge         []int64     // plant by completed years of use, at the start of the year
	AwaitingPence int64       // set aside for plant scrapped in a crisis or not to be had, not yet spent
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
	AwaitingPence int64 // set aside for plant scrapped in a crisis or not to be had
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

// DeriveCirculation sums each department's c, v and s from its trades, s being the profit
// and rent they receive, so that c + v + s is the price of its product (Vol. II Ch. 20–21).
// The two sides of the exchange between the departments need not agree: reproduction only
// succeeds if they happen to.
func DeriveCirculation(a assessment, alphaBP int64) CirculationSnapshot {
	var snap CirculationSnapshot
	for i, k := range a.Capitals {
		d := &snap.Departments.I
		if k.Department == DepartmentII {
			d = &snap.Departments.II
		}
		d.C += k.ConstantPence
		d.V += k.VariablePence
		d.S += k.ProfitPence + k.RentPence
		snap.Extended = snap.Extended || a.saved[i] > 0
	}
	x := a.exchange
	snap.KeystoneExchangePence, snap.DeptIIConstantPence = x.fromII, x.fromI
	snap.AccumulationRateBP = alphaBP
	for _, pence := range a.accumulated {
		snap.AccumulatedPence += pence
	}
	snap.StandingShareBP = RateBP(x.made[0], x.made.sum())
	snap.CalledForShareBP = mulDiv(x.calledFor, 10000, ppm)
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
