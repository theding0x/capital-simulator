package observatory

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// creditYears runs the economy, calling before (if any) ahead of each year, and gives
// the reading of credit and the assessment of every year.
func creditYears(e economy, years int64, before func(int64, *economy)) ([]CreditYear, []assessment) {
	var past []CreditYear
	var read []assessment
	for year := int64(0); year < years; year++ {
		if before != nil {
			before(year, &e)
		}
		a := e.assess()
		next, f := e.move(a)
		past = append(past, creditYear(past, a, f, a.groundRent().TotalRentPence, year))
		read = append(read, a)
		e = next
	}
	return past, read
}

// Vol. III Ch. 17: 720c + 180v + 180s and a merchant's capital of 100. The rate is 18%,
// the producers sell at 1,062 and the merchant at 1,080, the value.
func TestMerchant_MarxsCase(t *testing.T) {
	t.Parallel()
	k := Capital{
		FieldCapital:     circulation.FieldCapital{TotalPence: 100_000, CostPricePence: 90_000},
		CirculatingPence: 72_000, VariablePence: 18_000,
		TurnoversPerYear: 1, Days: TurnoverDays{Sell: 40}, // 90,000 × 40 ÷ 360
		ProfitPence: 18_000,
	}
	if k.MerchantCapitalPence() != 10_000 || k.MerchantProfitPence() != 1_800 || k.ProducerPricePence() != 106_200 {
		t.Errorf("merchant's capital %d, profit %d, producer's price %d; want 10000, 1800, 106200",
			k.MerchantCapitalPence(), k.MerchantProfitPence(), k.ProducerPricePence())
	}
}

func TestMerchant_Opening(t *testing.T) {
	t.Parallel()
	a := seedEconomy().assess()
	capital, profit := merchants(a.Capitals)
	if abs(capital-440_000) > 1_000 || abs(profit-46_400) > 200 {
		t.Errorf("merchants: capital %d, profit %d; the design has £4,400 and £464", capital, profit)
	}
	if rate := RateBP(a.S, a.Advanced-capital); abs(rate-1150) > 5 {
		t.Errorf("s on the producers' capital alone = %d bp, want 11.5%%", rate)
	}
}

// The merchant takes over a part of the advance and of the profit, and adds to neither.
func TestMerchant_PartsOfTheWhole(t *testing.T) {
	t.Parallel()
	for _, mobility := range []int64{0, 5000, 10000} {
		e := seedEconomy()
		e.mobilityBP = mobility
		checkMerchants(t, mobility, e)
	}
}

func checkMerchants(t *testing.T, mobility int64, e economy) {
	t.Helper()
	_, read := creditYears(e, 200, nil)
	for year, a := range read {
		var prices int64
		for _, k := range a.Capitals {
			m, p := k.MerchantCapitalPence(), k.MerchantProfitPence()
			if m <= 0 || m >= k.CirculatingAdvance() || p < 0 || p > k.ProfitPence {
				t.Fatalf("mobility %d, year %d, %s: merchant's capital %d of %d, profit %d of %d",
					mobility, year, k.Name, m, k.CirculatingAdvance(), p, k.ProfitPence)
			}
			// Merchant and producer draw the rate of the trade they share, to the penny.
			if want := mulDiv(k.ProfitPence, m, int64(k.TotalPence)); p != want {
				t.Fatalf("mobility %d, year %d, %s: merchant's profit %d, want %d", mobility, year, k.Name, p, want)
			}
			prices += k.ProducerPricePence() + p
		}
		if want := a.C + a.V + a.S; prices != want {
			t.Fatalf("mobility %d, year %d: prices %d, values %d", mobility, year, prices, want)
		}
	}
}

func TestMerchant_MoreSellingDays(t *testing.T) {
	t.Parallel()
	a := seedEconomy().assess()
	capital, profit := merchants(a.Capitals)
	slower := slices.Clone(a.Capitals)
	for i := range slower {
		slower[i].Days.Sell += 5
	}
	if c, p := merchants(slower); c <= capital || p <= profit {
		t.Errorf("with more selling days: capital %d → %d, profit %d → %d", capital, c, profit, p)
	}
}

// The record keeps the last sixty years without a gap, and the year a snapshot shows is
// the year then recorded.
func TestCredit_SeriesOfARun(t *testing.T) {
	t.Parallel()
	r := &Run{economy: seedEconomy()}
	for range 7 {
		r.Advance(10)
	}
	shown := r.Snapshot().Distribution.Credit
	if len(shown) != maxSeries {
		t.Fatalf("%d years, want %d", len(shown), maxSeries)
	}
	for i, y := range shown {
		if want := int64(70 - maxSeries + 1 + i); y.Period != want {
			t.Fatalf("point %d is year %d, want %d", i, y.Period, want)
		}
	}
	r.Advance(1)
	after := r.Snapshot().Distribution.Credit
	if got, want := after[maxSeries-2], shown[maxSeries-1]; !reflect.DeepEqual(got, want) {
		t.Errorf("recorded %+v, shown %+v", got, want)
	}
}

// The figures of the design's trial calculation, on the default run.
func TestInterest_TrialFigures(t *testing.T) {
	t.Parallel()
	ys, _ := creditYears(seedEconomy(), 191, nil)
	for year, want := range map[int]int64{9: 12, 12: 50, 14: 80, 15: 35, 19: 7, 24: 72} { // ‰
		if got := *ys[year].InterestPPM / 1000; abs(got-want) > 1 {
			t.Errorf("year %d: interest %d‰, want %d‰", year, got, want)
		}
	}
	for year, want := range map[int]int64{10: 36, 30: 26, 60: 25, 190: 11} {
		if got := *ys[year].AveragePPM / 1000; abs(got-want) > 1 {
			t.Errorf("year %d: average interest %d‰, want %d‰", year, got, want)
		}
	}
	for year, want := range map[int]int64{10: 241, 14: 227, 60: 243} {
		if got := *ys[year].SharePricePence / 100; abs(got-want) > 2 {
			t.Errorf("year %d: the share stands at £%d, want £%d", year, got, want)
		}
	}
	for year, want := range map[int]int64{10: 84, 60: 122, 190: 279} {
		if got := *ys[year].StockPricePence / 100; abs(got-want) > 2 {
			t.Errorf("year %d: the stock stands at £%d, want £%d", year, got, want)
		}
	}
}

// Interest reaches its "maximum limit" (Vol. III Ch. 22), all the profit left after rent,
// in every crisis and in no other year; three years later it is low.
func TestInterest_OverTheCycle(t *testing.T) {
	t.Parallel()
	ys, read := creditYears(seedEconomy(), 200, nil)
	var crises int
	for year, y := range ys {
		if (*y.ShareBP == 10000) != y.Crisis {
			t.Errorf("year %d: crisis %v, interest's share %d bp", year, y.Crisis, *y.ShareBP)
		}
		if y.Crisis {
			crises++
			if share := *ys[year+3].ShareBP; share >= 1500 {
				t.Errorf("year %d, the third after a crisis: interest's share %d bp", year+3, share)
			}
		}
		rent := read[year].groundRent().TotalRentPence
		if y.InterestPence < 0 || y.EnterprisePence < 0 || rent+y.InterestPence+y.EnterprisePence != read[year].S {
			t.Errorf("year %d: rent %d + interest %d + enterprise %d ≠ s = %d", year, rent, y.InterestPence, y.EnterprisePence, read[year].S)
		}
	}
	if crises != 9 {
		t.Errorf("%d crises, want 9", crises)
	}
}

// Without idle money there is no rate of interest, and no price of paper or land.
func TestInterest_NoMoneyNoRate(t *testing.T) {
	t.Parallel()
	zero := int64(0)
	stop := simulation.LeverUpdate{AccumulationRateBP: &zero}
	ys, read := creditYears(seedEconomy().applyLevers(stop), 30, nil)
	for year, y := range ys {
		if y.ShareBP != nil || y.InterestPPM != nil || y.InterestRateBP() != nil || y.AveragePPM != nil ||
			y.SharePricePence != nil || y.StockPricePence != nil || y.FictitiousPence != nil || y.InterestPence != 0 {
			t.Fatalf("year %d without money: %+v", year, y)
		}
		d := DeriveDistribution(nil, read[year], ys[:year+1])
		if d.Rent.LandPricePence != nil || d.Rent.Grades[3].LandPricePence != nil || d.Rent.TotalRentPence == 0 {
			t.Fatalf("year %d without a rate: land price %v", year, d.Rent.LandPricePence)
		}
	}

	ys, _ = creditYears(seedEconomy(), 400, func(year int64, e *economy) {
		if year == 12 {
			*e = e.applyLevers(stop)
		}
	})
	for year, y := range ys {
		if (y.InterestPPM == nil) != (y.LoanablePence == 0) {
			t.Fatalf("year %d: money %d, rate %v", year, y.LoanablePence, y.InterestPPM)
		}
	}
	if ys[12].InterestPPM == nil || ys[12].LoanablePence >= ys[11].LoanablePence {
		t.Errorf("the hoards must carry interest on after accumulation stops: %+v", ys[12])
	}
	var gone int
	for gone = range ys {
		if gone > 12 && ys[gone].LoanablePence == 0 {
			break
		}
	}
	if gone <= 13 || gone > 40 {
		t.Errorf("hoards gone in year %d, want some years after 12", gone)
	}
}

func TestAverageInterest(t *testing.T) {
	t.Parallel()
	year := func(rate int64) CreditYear { return CreditYear{InterestPPM: &rate} }
	past := make([]CreditYear, 0, 12)
	for range 3 {
		past = append(past, year(900_000)) // older than ten years: out of the average
	}
	for range 9 {
		past = append(past, year(20_000))
	}
	if got := averageInterest(past, year(30_000)); *got != 21_000 {
		t.Errorf("average = %d, want 21000", *got)
	}
	past[11], past[10] = CreditYear{}, CreditYear{} // no rate: left out, not counted as 0
	if got := averageInterest(past, CreditYear{}); *got != 20_000 {
		t.Errorf("average = %d, want 20000", *got)
	}
	if got := averageInterest(nil, year(0)); got == nil || *got != 0 {
		t.Errorf("average of a true 0%% = %v, want 0", got)
	}
	if got := averageInterest(nil, CreditYear{}); got != nil {
		t.Errorf("average = %d without any rate", *got)
	}
}

// Vol. III Ch. 29: a fixed income rises in price as interest falls, and there is no
// price at a rate of nothing.
func TestCapitalise(t *testing.T) {
	t.Parallel()
	at := func(rate int64) *int64 { return capitalise(stockPence, &rate) }
	if got := at(50_000); *got != 6_000 {
		t.Errorf("£3 at 5%% = %d, want £60", *got)
	}
	if *at(25_000) <= *at(50_000) {
		t.Error("a fall in interest must raise the price")
	}
	if at(0) != nil || capitalise(stockPence, nil) != nil {
		t.Error("no price without a rate above nothing")
	}
	one := int64(1)
	if got := capitalise(math.MaxInt64, &one); *got != maxPricePence {
		t.Errorf("price = %d, want the bound", *got)
	}
}

// A share stands at its nominal value when the profit after rent equals average interest.
func TestShareAtPar(t *testing.T) {
	t.Parallel()
	a := seedEconomy().assess()
	profit := a.S - a.groundRent().TotalRentPence
	rate := mulDiv(profit, ppm, a.Advanced)
	past := slices.Repeat([]CreditYear{{InterestPPM: &rate}}, averageYears-1)
	a.Crisis = true // interest takes the whole profit
	for i := range a.Capitals {
		a.Capitals[i].HoardPence = 1
		a.accumulated[i] = 0
	}
	y := creditYear(past, a, flows{}, a.groundRent().TotalRentPence, 9)
	if *y.ShareBP != 10000 || abs(*y.SharePricePence-sharePence) > 1 {
		t.Errorf("share of profit %d bp, price %d, want 10000 and £100", *y.ShareBP, *y.SharePricePence)
	}
}

// Idle money without a borrower bears a true 0%, which is not the same as no rate.
func TestInterest_NoDemand(t *testing.T) {
	t.Parallel()
	a := seedEconomy().assess()
	clear(a.accumulated)
	a.Capitals[0].HoardPence = 1_000
	y := creditYear(nil, a, flows{}, 0, 0)
	if y.InterestPPM == nil || *y.InterestPPM != 0 || y.InterestPence != 0 || y.SharePricePence != nil {
		t.Errorf("idle money without demand: %+v", y)
	}
}

func TestCredit_LongRunsStayBounded(t *testing.T) {
	t.Parallel()
	for _, u := range []simulation.LeverUpdate{
		{},
		{AccumulationRateBP: ptr(int64(10000)), SurplusRateBaseBP: ptr(int64(math.MaxInt64)), BaseWagePence: ptr(int64(1))},
		{AccumulationRateBP: ptr(int64(1))},
	} {
		e := seedEconomy().applyLevers(u)
		var past []CreditYear
		for year := int64(0); year < 10_000; year++ {
			a := e.assess()
			next, f := e.move(a)
			past = capped(append(past, creditYear(past, a, f, a.groundRent().TotalRentPence, year)), maxSeries)
			y := past[len(past)-1]
			d := DeriveDistribution(nil, a, past)
			ok := y.InterestPence >= 0 && y.EnterprisePence >= 0 && y.BillsDuePence >= 0 && d.MerchantProfitPence >= 0
			for _, x := range []*int64{y.ShareBP, y.InterestPPM, y.AveragePPM, y.SharePricePence, y.StockPricePence, y.FictitiousPence, d.Rent.LandPricePence} {
				ok = ok && (x == nil || *x >= 0)
			}
			if !ok || (y.ShareBP != nil && *y.ShareBP > 10000) {
				t.Fatalf("levers %+v, year %d: %+v", u, year, y)
			}
			e = next
		}
	}
}
