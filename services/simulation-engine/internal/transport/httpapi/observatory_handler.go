package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/observatory"
)

// snapshotIntervalMS is the advisory client poll interval echoed in the snapshot.
// Advancement is driven by the client's `advance` query param, not the server.
const snapshotIntervalMS = 2000

// observatorySnapshotResponse is the GET /v1/observatory/snapshot body: the whole
// field of industrial capitals, the aggregate vital-signs, and the hidden abode,
// for one session's in-memory run. Consumed by the Atlas page.
type observatorySnapshotResponse struct {
	Tick           int64              `json:"tick"`
	Running        bool               `json:"running"`
	IntervalMS     int64              `json:"interval_ms"`
	Capitals       []fieldCapitalDTO  `json:"capitals"`
	Aggregate      aggregateVitalsDTO `json:"aggregate"`
	Abode          abodeDTO           `json:"abode"`
	Circulation    circulationDTO     `json:"circulation"`
	Distribution   distributionDTO    `json:"distribution"`
	Centralisation centralisationDTO  `json:"centralisation"`
}

type fieldCapitalDTO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	TotalPence      int64  `json:"total_pence"`
	MoneyPence      int64  `json:"money_pence"`
	ProductionPence int64  `json:"production_pence"`
	CommodityPence  int64  `json:"commodity_pence"`
	CostPricePence  int64  `json:"cost_price_pence"`
	SurplusPence    int64  `json:"surplus_pence"`
	ConstantPence   int64  `json:"constant_pence"`
	VariablePence   int64  `json:"variable_pence"`
	SurplusRateBP   int64  `json:"surplus_rate_bp"` // its own s′, not the average
	ProfitPence     int64  `json:"profit_pence"`    // what it receives of Σs − rent
	Status          string `json:"status"`
	TurnoverNumber  int64  `json:"turnover_number"` // turnovers a year of the circulating capital
	FixedPence      int64  `json:"fixed_pence"`
	// The advance needed to keep a year's materials and wages in motion.
	CirculatingPence    int64                    `json:"circulating_pence"`
	AnnualSurplusRateBP int64                    `json:"annual_surplus_rate_bp"` // s′ × n
	TurnoverDays        observatory.TurnoverDays `json:"turnover_days"`
	// The merchant's parts of total_pence and of profit_pence.
	MerchantCapitalPence int64 `json:"merchant_capital_pence"`
	MerchantProfitPence  int64 `json:"merchant_profit_pence"`
	// The average profit on total_pence, which profit_pence equals at full mobility.
	AverageProfitPence int64 `json:"average_profit_pence"`
	RentPence          int64 `json:"rent_pence"` // paid to landowners, by farming alone

	Department     string `json:"department"`       // "I" or "II"
	OpeningShareBP int64  `json:"opening_share_bp"` // of the total capital
	ShareBP        int64  `json:"share_bp"`
	GrowthPPM      int64  `json:"growth_ppm"` // its capital now ÷ at the opening
	// New capital received this year less the profit it accumulates itself.
	InvestedFromOthersPence int64 `json:"invested_from_others_pence"`
	// The capitals the trade is divided into. They sum to total_pence.
	Firms []firmDTO `json:"firms"`
}

type firmDTO struct {
	Number      int   `json:"number"` // in the order of founding within the trade
	Pence       int64 `json:"pence"`
	ShareBP     int64 `json:"share_bp"`     // of the capital of the trade
	FoundedYear int64 `json:"founded_year"` // 0 for those standing at the opening
}

type centralisationDTO struct {
	Series []centralisationYearDTO `json:"series"` // since the opening, thinned
	Events []firmEventDTO          `json:"events"` // the latest, oldest first
}

type centralisationYearDTO struct {
	Period         int64 `json:"period"`
	Capitals       int64 `json:"capitals"`
	LargestShareBP int64 `json:"largest_share_bp"` // in its trade, averaged over the trades
	Absorbed       int64 `json:"absorbed"`         // since the opening
	Founded        int64 `json:"founded"`
}

type firmEventDTO struct {
	Period int64  `json:"period"`
	Trade  string `json:"trade"` // the id of the trade's capital
	Name   string `json:"name"`
	Number int    `json:"number"`
	By     int    `json:"by"` // the capital that absorbed it; 0 for a new capital
	Pence  int64  `json:"pence"`
}

type aggregateVitalsDTO struct {
	TotalSocialCapitalPence int64 `json:"total_social_capital_pence"`
	CostPricePence          int64 `json:"cost_price_pence"`
	SurplusPence            int64 `json:"surplus_pence"`
	AvgRateOfProfitBP       int64 `json:"avg_rate_of_profit_bp"`      // (s − rent) ÷ capital
	SurplusRateOnCapitalBP  int64 `json:"surplus_rate_on_capital_bp"` // s ÷ capital
	CapitalMobilityBP       int64 `json:"capital_mobility_bp"`        // 10000 = profits fully equalised
}

type abodeDTO struct {
	TotalVariablePence     int64                 `json:"total_variable_pence"`
	TotalSurplusPence      int64                 `json:"total_surplus_pence"`
	RateOfExploitationBP   int64                 `json:"rate_of_exploitation_bp"`
	NecessaryLabourMinutes int64                 `json:"necessary_labour_minutes"`
	SurplusLabourMinutes   int64                 `json:"surplus_labour_minutes"`
	OrganicCompositionBP   int64                 `json:"organic_composition_bp"`
	ReserveArmyCount       int64                 `json:"reserve_army_count"`
	ReserveArmyPressureBP  int64                 `json:"reserve_army_pressure_bp"`
	EmployedCount          int64                 `json:"employed_count"`
	WagePence              int64                 `json:"wage_pence"`
	TotalPopulation        int64                 `json:"total_population"`
	SurplusRateBaseBP      int64                 `json:"surplus_rate_base_bp"`
	BaseWagePence          int64                 `json:"base_wage_pence"`
	AccumulationRateBP     int64                 `json:"accumulation_rate_bp"`
	LawSeries              []generalLawPeriodDTO `json:"law_series"`
}

type generalLawPeriodDTO struct {
	Period               int64 `json:"period"`
	WagePence            int64 `json:"wage_pence"`
	RateOfExploitationBP int64 `json:"rate_of_exploitation_bp"`
	ReserveArmyCount     int64 `json:"reserve_army_count"`
	OrganicCompositionBP int64 `json:"organic_composition_bp"`
}

type deptCVSDTO struct {
	C int64 `json:"c"`
	V int64 `json:"v"`
	S int64 `json:"s"`
}

type circulationDTO struct {
	Departments struct {
		I  deptCVSDTO `json:"I"`
		II deptCVSDTO `json:"II"`
	} `json:"departments"`
	KeystoneExchangePence int64 `json:"keystone_exchange_pence"` // what the people of I buy from II
	DeptIIConstantPence   int64 `json:"dept_ii_constant_pence"`  // what II buys from I
	AccumulationRateBP    int64 `json:"accumulation_rate_bp"`
	Extended              bool  `json:"extended"`

	PlantByAge         []int64        `json:"plant_by_age"` // by completed years of use
	PlantAwaitingPence int64          `json:"plant_awaiting_pence"`
	HoardPence         int64          `json:"hoard_pence"`
	HoardedPence       int64          `json:"hoarded_pence"` // this year, net; may be negative
	CycleSeries        []cycleYearDTO `json:"cycle_series"`

	MoneySeries         []moneyYearDTO `json:"money_series"`            // the same years
	FreedByTenDaysPence int64          `json:"freed_by_ten_days_pence"` // if every trade sold ten days sooner

	AccumulatedPence   int64           `json:"accumulated_pence"`     // this year's profit; more than the rate where goods to consume run short
	StandingShareBP    int64           `json:"standing_share_bp"`     // of the product, made by Department I
	CalledForShareBP   int64           `json:"called_for_share_bp"`   // the same, as sales call for it
	ReservesPence      int64           `json:"reserves_pence"`        // put aside as the year closes
	UnspentPence       int64           `json:"unspent_pence"`         // incomes that found no goods, of all years
	MoneyPutAsidePence int64           `json:"money_put_aside_pence"` // the two, less the unsold goods
	MarketSeries       []marketYearDTO `json:"market_series"`         // the last 60 years
}

// marketYearDTO is a year of exchange between the departments.
type marketYearDTO struct {
	Period             int64         `json:"period"`
	I                  deptMarketDTO `json:"I"`
	II                 deptMarketDTO `json:"II"`
	SuppliedPPM        int64         `json:"supplied_ppm"` // of the plant and new materials wanted
	Crisis             bool          `json:"crisis"`
	CrashedDepartments []string      `json:"crashed_departments"`
}

type deptMarketDTO struct {
	MadePence       int64 `json:"made_pence"`
	WantedPence     int64 `json:"wanted_pence"`
	BoughtPence     int64 `json:"bought_pence"`
	WrittenOffPence int64 `json:"written_off_pence"`
	UnsoldPence     int64 `json:"unsold_pence"` // as the year closes
	ClosedPence     int64 `json:"closed_pence"` // the capital of works closed in a crash
}

// moneyYearDTO is the money form of all capitals at the start of a year.
type moneyYearDTO struct {
	Period        int64 `json:"period"`
	PurchasePence int64 `json:"purchase_pence"` // for materials and labour-power
	WearPence     int64 `json:"wear_pence"`     // recovered from plant in use
	AwaitingPence int64 `json:"awaiting_pence"` // recovered from plant that was scrapped in a crisis or could not be replaced
	HoardPence    int64 `json:"hoard_pence"`
	Crisis        bool  `json:"crisis"`
}

type cycleYearDTO struct {
	Period        int64 `json:"period"`
	AdvancedPence int64 `json:"advanced_pence"`
	RenewedPence  int64 `json:"renewed_pence"`
	InvestedPence int64 `json:"invested_pence"`
	Crisis        bool  `json:"crisis"`
}

type crisisDTO struct {
	Period         int64 `json:"period"`
	DestroyedPence int64 `json:"destroyed_pence"`
	AdvancedPence  int64 `json:"advanced_pence"`
	RateBeforeBP   int64 `json:"rate_before_bp"`
	RateBP         int64 `json:"rate_bp"`
	RateAfterBP    int64 `json:"rate_after_bp"` // 0 until the next year
}

type distSeriesPointDTO struct {
	Period          int64 `json:"period"`
	PprimeBP        int64 `json:"pprime_bp"`
	ProfitMassPence int64 `json:"profit_mass_pence"`
	CompositionBP   int64 `json:"composition_bp"`
	Crisis          bool  `json:"crisis"`
	WithoutCausesBP int64 `json:"without_causes_bp"`
}

type creditYearDTO struct {
	Period             int64  `json:"period"`
	PprimeBP           int64  `json:"pprime_bp"` // the rate of profit after rent
	InterestPPM        *int64 `json:"interest_ppm"`
	AverageInterestPPM *int64 `json:"average_interest_ppm"`
	IdleMoneyPence     int64  `json:"idle_money_pence"`
	AdvancedPence      int64  `json:"advanced_pence"`
	SharePricePence    *int64 `json:"share_price_pence"`
	StockPricePence    *int64 `json:"stock_price_pence"`
	Crisis             bool   `json:"crisis"`
}

type trinityDTO struct {
	WagesPence  int64 `json:"wages_pence"`
	ProfitPence int64 `json:"profit_pence"`
	RentPence   int64 `json:"rent_pence"`
	// The two parts of profit.
	InterestPence   int64 `json:"interest_pence"`
	EnterprisePence int64 `json:"enterprise_pence"`
}

type soilDTO struct {
	ID      string `json:"id"` // "A" to "E", worst first
	Bushels int64  `json:"bushels"`
}

type investmentDTO struct {
	Soil                  string `json:"soil"`
	Order                 int64  `json:"order"` // 1 for the first on its soil
	CapitalPence          int64  `json:"capital_pence"`
	YieldThousandths      int64  `json:"yield_thousandths"` // of a bushel, for equal capital
	DifferentialRentPence int64  `json:"differential_rent_pence"`
	AbsoluteRentPence     int64  `json:"absolute_rent_pence"`
}

type rentYearDTO struct {
	Period         int64  `json:"period"`
	RentPence      int64  `json:"rent_pence"`
	SurplusPence   int64  `json:"surplus_pence"`
	GrainPricePPM  int64  `json:"grain_price_ppm"`
	LandPricePence *int64 `json:"land_price_pence"`
	Crisis         bool   `json:"crisis"`
}

type rentDTO struct {
	Soils                      []soilDTO       `json:"soils"`
	Investments                []investmentDTO `json:"investments"` // best first; the last regulates the price
	RegulatingYieldThousandths int64           `json:"regulating_yield_thousandths"`
	DifferentialPence          int64           `json:"differential_pence"`
	AbsolutePence              int64           `json:"absolute_pence"`
	AbsoluteLimitPence         int64           `json:"absolute_limit_pence"` // at the full power of landed property
	TotalRentPence             int64           `json:"total_rent_pence"`
	ValuePence                 int64           `json:"value_pence"` // of the farm's product
	CostPence                  int64           `json:"cost_pence"`
	AverageProfitPence         int64           `json:"average_profit_pence"`
	PricePence                 int64           `json:"price_pence"`
	PriceIndexPPM              int64           `json:"price_index_ppm"`  // of grain, against the opening
	Reduced                    bool            `json:"reduced"`          // rents above all surplus-value, cut to it
	LandPricePence             *int64          `json:"land_price_pence"` // null without an average rate above 0
	LandedPowerBP              int64           `json:"landed_power_bp"`
	YieldFallBP                int64           `json:"yield_fall_bp"` // from one investment on a soil to the next
	Series                     []rentYearDTO   `json:"series"`        // the last 60 years, never thinned
}

type distributionDTO struct {
	GeneralRateBP int64 `json:"general_rate_bp"` // after rent

	MerchantCapitalPence int64 `json:"merchant_capital_pence"`
	MerchantProfitPence  int64 `json:"merchant_profit_pence"`
	ProducersRateBP      int64 `json:"producers_rate_bp"` // (s − rent) ÷ the producers' capital alone

	IdleMoneyPence  int64 `json:"idle_money_pence"` // the hoards as the year opens
	LoanablePence   int64 `json:"loanable_pence"`   // with the year's accumulation
	BillsDuePence   int64 `json:"bills_due_pence"`
	InterestPence   int64 `json:"interest_pence"`
	EnterprisePence int64 `json:"enterprise_pence"` // s − rent − interest
	// The rates are null without idle money, the prices without an average rate above 0.
	InterestShareBP    *int64          `json:"interest_share_bp"`
	InterestRateBP     *int64          `json:"interest_rate_bp"`
	AverageInterestPPM *int64          `json:"average_interest_ppm"` // of ten years, in millionths
	SharePricePence    *int64          `json:"share_price_pence"`
	StockPricePence    *int64          `json:"stock_price_pence"`
	FictitiousPence    *int64          `json:"fictitious_pence"`
	CreditSeries       []creditYearDTO `json:"credit_series"` // the last 60 years, never thinned

	DistSeries []distSeriesPointDTO `json:"dist_series"`
	Crises     []crisisDTO          `json:"crises"` // never thinned
	Rent       rentDTO              `json:"rent"`
	Trinity    trinityDTO           `json:"trinity"`
}

// GetObservatorySnapshot handles GET /v1/observatory/snapshot?advance=N. It reads
// the X-Atlas-Session header, advances that session's in-memory run by N periods
// (default 1), and returns the projection. No store I/O; nothing is persisted.
func (h *Handler) GetObservatorySnapshot(w http.ResponseWriter, r *http.Request) {
	if h.Observatory == nil {
		h.writeServerError(w, errors.New("observatory not configured"))
		return
	}
	advance := parseAdvance(r.URL.Query().Get("advance"))
	run := h.Observatory.GetOrCreate(r.Header.Get("X-Atlas-Session"))
	run.Advance(advance)
	writeJSON(w, http.StatusOK, buildSnapshotResponse(run.Snapshot(), advance))
}

// parseAdvance returns the requested advance count: empty or invalid → 1, "0" →
// 0 (paused). Run.Advance clamps the upper bound.
func parseAdvance(q string) int {
	if q == "" {
		return 1
	}
	n, err := strconv.Atoi(q)
	if err != nil || n < 0 {
		return 1
	}
	return n
}

// buildSnapshotResponse maps a RunSnapshot to the wire DTO. Slices are always
// non-nil so the client never sees `null`.
func buildSnapshotResponse(snap observatory.RunSnapshot, advance int) observatorySnapshotResponse {
	resp := observatorySnapshotResponse{
		Tick:       snap.Tick,
		Running:    advance > 0,
		IntervalMS: snapshotIntervalMS,
		Capitals:   make([]fieldCapitalDTO, len(snap.Field)),
	}
	var opening int64
	for _, fc := range snap.Field {
		opening += fc.OpeningPence
	}
	for i, fc := range snap.Field {
		resp.Capitals[i] = fieldCapitalDTO{
			ID:                   string(fc.ID),
			Name:                 fc.Name,
			TotalPence:           int64(fc.TotalPence),
			MoneyPence:           int64(fc.MoneyPence),
			ProductionPence:      int64(fc.ProductionPence),
			CommodityPence:       int64(fc.CommodityPence),
			CostPricePence:       int64(fc.CostPricePence),
			SurplusPence:         int64(fc.SurplusPence),
			ConstantPence:        fc.ConstantPence,
			VariablePence:        fc.VariablePence,
			SurplusRateBP:        fc.SurplusRateBP,
			ProfitPence:          fc.ProfitPence,
			Status:               string(fc.Status),
			TurnoverNumber:       fc.TurnoversPerYear,
			FixedPence:           fc.FixedPence(),
			CirculatingPence:     fc.CirculatingAdvance(),
			AnnualSurplusRateBP:  fc.AnnualSurplusRateBP(),
			TurnoverDays:         fc.Days,
			MerchantCapitalPence: fc.MerchantCapitalPence(),
			MerchantProfitPence:  fc.MerchantProfitPence(),
			AverageProfitPence:   fc.AverageProfitPence,
			RentPence:            fc.RentPence,

			Department:              string(fc.Department),
			OpeningShareBP:          observatory.RateBP(fc.OpeningPence, opening),
			ShareBP:                 observatory.RateBP(int64(fc.TotalPence), snap.SumTotal),
			GrowthPPM:               fc.GrowthPPM(),
			InvestedFromOthersPence: fc.FromOthersPence,
			Firms:                   mapFirms(snap.Firms, i, int64(fc.TotalPence)),
		}
	}
	// The field aggregate is summed once in Run.Snapshot under the lock; reuse it.
	resp.Aggregate = aggregateVitalsDTO{
		TotalSocialCapitalPence: snap.SumTotal,
		CostPricePence:          snap.SumCost,
		SurplusPence:            snap.SumSurplus,
		AvgRateOfProfitBP:       snap.AverageRateBP,
		SurplusRateOnCapitalBP:  snap.GeneralRateBP,
		CapitalMobilityBP:       snap.MobilityBP,
	}
	ar := snap.Readout
	law := make([]generalLawPeriodDTO, len(snap.Periods))
	for i, p := range snap.Periods {
		law[i] = generalLawPeriodDTO{
			Period:               p.Period,
			WagePence:            p.WagePence,
			RateOfExploitationBP: p.RateOfExploitationBP,
			ReserveArmyCount:     p.ReserveArmyCount,
			OrganicCompositionBP: p.OrganicCompositionBP,
		}
	}
	resp.Abode = abodeDTO{
		TotalVariablePence:     ar.TotalVariablePence,
		TotalSurplusPence:      ar.TotalSurplusPence,
		RateOfExploitationBP:   ar.RateOfExploitationBP,
		NecessaryLabourMinutes: ar.NecessaryLabourMinutes,
		SurplusLabourMinutes:   ar.SurplusLabourMinutes,
		OrganicCompositionBP:   ar.OrganicCompositionBP,
		ReserveArmyCount:       ar.ReserveArmyCount,
		ReserveArmyPressureBP:  ar.ReserveArmyPressureBP,
		EmployedCount:          ar.EmployedCount,
		WagePence:              ar.WagePence,
		TotalPopulation:        ar.TotalPopulation,
		SurplusRateBaseBP:      snap.Abode.SurplusRateBaseBP,
		BaseWagePence:          snap.Abode.BaseWagePence,
		AccumulationRateBP:     snap.Abode.AccumulationRateBP,
		LawSeries:              law,
	}
	resp.Circulation = mapCirculationDTO(snap.Circulation)
	resp.Distribution = mapDistributionDTO(snap.Distribution)
	resp.Centralisation = mapCentralisationDTO(snap.Firms)
	return resp
}

func mapFirms(c observatory.CentralisationSnapshot, i int, total int64) []firmDTO {
	out := []firmDTO{}
	if i < len(c.Firms) {
		for _, f := range c.Firms[i] {
			out = append(out, firmDTO{Number: f.Number, Pence: f.Pence, ShareBP: observatory.RateBP(f.Pence, total), FoundedYear: f.FoundedYear})
		}
	}
	return out
}

func mapCentralisationDTO(c observatory.CentralisationSnapshot) centralisationDTO {
	dto := centralisationDTO{
		Series: make([]centralisationYearDTO, len(c.Series)),
		Events: make([]firmEventDTO, len(c.Events)),
	}
	for i, y := range c.Series {
		dto.Series[i] = centralisationYearDTO(y)
	}
	for i, e := range c.Events {
		dto.Events[i] = firmEventDTO(e)
	}
	return dto
}

func mapCirculationDTO(c observatory.CirculationSnapshot) circulationDTO {
	dto := circulationDTO{
		KeystoneExchangePence: c.KeystoneExchangePence,
		DeptIIConstantPence:   c.DeptIIConstantPence,
		AccumulationRateBP:    c.AccumulationRateBP,
		Extended:              c.Extended,
		PlantByAge:            append([]int64{}, c.Plant.ByAge...),
		PlantAwaitingPence:    c.Plant.AwaitingPence,
		HoardPence:            c.Plant.HoardPence,
		HoardedPence:          c.Plant.HoardedPence,
		CycleSeries:           make([]cycleYearDTO, len(c.Plant.Cycle)),
		MoneySeries:           make([]moneyYearDTO, len(c.Plant.Money)),
		FreedByTenDaysPence:   c.Plant.FreedByTenDaysPence,
		AccumulatedPence:      c.AccumulatedPence,
		StandingShareBP:       c.StandingShareBP,
		CalledForShareBP:      c.CalledForShareBP,
		ReservesPence:         c.ReservesPence,
		UnspentPence:          c.UnspentPence,
		MoneyPutAsidePence:    c.MoneyPutAsidePence,
		MarketSeries:          make([]marketYearDTO, len(c.Market)),
	}
	for i, y := range c.Market {
		dto.MarketSeries[i] = marketYearDTO{
			Period: y.Period, I: deptMarketDTO(y.I), II: deptMarketDTO(y.II),
			SuppliedPPM: y.SuppliedPPM, Crisis: y.Crisis, CrashedDepartments: []string{},
		}
		for d, name := range []observatory.Department{observatory.DepartmentI, observatory.DepartmentII} {
			if y.Crashed[d] {
				dto.MarketSeries[i].CrashedDepartments = append(dto.MarketSeries[i].CrashedDepartments, string(name))
			}
		}
	}
	for i, y := range c.Plant.Money {
		dto.MoneySeries[i] = moneyYearDTO(y)
	}
	for i, y := range c.Plant.Cycle {
		dto.CycleSeries[i] = cycleYearDTO(y)
	}
	dto.Departments.I = deptCVSDTO{C: c.Departments.I.C, V: c.Departments.I.V, S: c.Departments.I.S}
	dto.Departments.II = deptCVSDTO{C: c.Departments.II.C, V: c.Departments.II.V, S: c.Departments.II.S}
	return dto
}

func mapDistributionDTO(d observatory.DistributionSnapshot) distributionDTO {
	series := make([]distSeriesPointDTO, len(d.DistSeries))
	for i, p := range d.DistSeries {
		series[i] = distSeriesPointDTO{
			Period:          p.Period,
			PprimeBP:        p.PprimeBP,
			ProfitMassPence: p.ProfitMassPence,
			CompositionBP:   p.CompositionBP,
			Crisis:          p.Crisis,
			WithoutCausesBP: p.WithoutCausesBP,
		}
	}
	crises := make([]crisisDTO, len(d.Crises))
	for i, c := range d.Crises {
		crises[i] = crisisDTO(c)
	}
	credit := make([]creditYearDTO, len(d.Credit))
	for i, y := range d.Credit {
		credit[i] = creditYearDTO{
			Period:             y.Period,
			PprimeBP:           y.AverageRateBP,
			InterestPPM:        y.InterestPPM,
			AverageInterestPPM: y.AveragePPM,
			IdleMoneyPence:     y.IdlePence,
			AdvancedPence:      y.AdvancedPence,
			SharePricePence:    y.SharePricePence,
			StockPricePence:    y.StockPricePence,
			Crisis:             y.Crisis,
		}
	}
	now := d.Credit[len(d.Credit)-1] // the present year, always there

	return distributionDTO{
		GeneralRateBP:        d.GeneralRateBP,
		MerchantCapitalPence: d.MerchantCapitalPence,
		MerchantProfitPence:  d.MerchantProfitPence,
		ProducersRateBP:      d.ProducersRateBP,
		IdleMoneyPence:       now.IdlePence,
		LoanablePence:        now.LoanablePence,
		BillsDuePence:        now.BillsDuePence,
		InterestPence:        now.InterestPence,
		EnterprisePence:      now.EnterprisePence,
		InterestShareBP:      now.ShareBP,
		InterestRateBP:       now.InterestRateBP(),
		AverageInterestPPM:   now.AveragePPM,
		SharePricePence:      now.SharePricePence,
		StockPricePence:      now.StockPricePence,
		FictitiousPence:      now.FictitiousPence,
		CreditSeries:         credit,
		DistSeries:           series,
		Crises:               crises,
		Rent:                 mapRentDTO(d.Rent),
		Trinity: trinityDTO{
			WagesPence:      d.Trinity.WagesPence,
			ProfitPence:     d.Trinity.ProfitPence,
			RentPence:       d.Trinity.RentPence,
			InterestPence:   d.Trinity.InterestPence,
			EnterprisePence: d.Trinity.EnterprisePence,
		},
	}
}

// mapRentDTO maps the ground-rent; its lists are empty, never null, without farming.
func mapRentDTO(r observatory.RentSnapshot) rentDTO {
	dto := rentDTO{
		Soils:                      []soilDTO{},
		Investments:                make([]investmentDTO, len(r.Investments)),
		RegulatingYieldThousandths: r.RegulatingYieldPPM / 1000,
		DifferentialPence:          r.DifferentialPence,
		AbsolutePence:              r.AbsolutePence,
		AbsoluteLimitPence:         r.AbsoluteLimitPence,
		TotalRentPence:             r.TotalPence(),
		ValuePence:                 r.ValuePence,
		CostPence:                  r.CostPence,
		AverageProfitPence:         r.AverageProfitPence,
		PricePence:                 r.PricePence,
		PriceIndexPPM:              r.GrainPricePPM,
		Reduced:                    r.Reduced,
		LandPricePence:             r.LandPricePence,
		LandedPowerBP:              r.LandedPowerBP,
		YieldFallBP:                r.YieldFallBP,
		Series:                     make([]rentYearDTO, len(r.Series)),
	}
	if len(r.Investments) > 0 {
		for _, s := range observatory.Soils() {
			dto.Soils = append(dto.Soils, soilDTO{ID: s.Name, Bushels: s.Bushels})
		}
	}
	for i, in := range r.Investments {
		dto.Investments[i] = investmentDTO{
			Soil: in.Soil, Order: in.Order, CapitalPence: in.CapitalPence, YieldThousandths: in.YieldPPM / 1000,
			DifferentialRentPence: in.DifferentialPence, AbsoluteRentPence: in.AbsolutePence,
		}
	}
	for i, y := range r.Series {
		dto.Series[i] = rentYearDTO(y)
	}
	return dto
}
