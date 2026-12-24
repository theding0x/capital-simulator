package observatory

import "slices"

const (
	daysPerYear = 360 // as in TurnoverDays
	// ppm counts rates of interest in millionths: after a few hundred years they
	// are too low for basis points.
	ppm = 1_000_000
	// averageYears is the span of the average rate of interest. Marx denies that any
	// law fixes the average (Vol. III Ch. 22), so the span is an assumption.
	averageYears = 10
	sharePence   = 10_000 // the nominal value of the share shown, £100
	stockPence   = 300    // a year's income from the government stock shown, £3
	// maxPricePence bounds a capitalised income, so that a sum of prices at a rate of
	// interest close to nothing stays inside int64.
	maxPricePence = 1_000_000_000_000_000_000
)

// MerchantCapitalPence is the part of the circulating capital that lies in goods not
// yet sold, a year's materials and wages × selling days ÷ 360. It is merchant's
// capital (Vol. III Ch. 16), and the producer's advance is smaller by this sum. Marx
// counts it at the purchase price; here it is counted at cost, so that the total
// advance does not change.
func (k Capital) MerchantCapitalPence() int64 {
	return min(mulDiv(k.CirculatingPence+k.VariablePence, k.Days.Sell, daysPerYear), k.CirculatingAdvance())
}

// MerchantProfitPence is the merchant's part of the profit of the trade: its capital
// draws the rate of profit of the trade it serves, and adds no surplus-value (Ch. 17).
func (k Capital) MerchantProfitPence() int64 {
	return mulDiv(k.ProfitPence, k.MerchantCapitalPence(), int64(k.TotalPence))
}

// ProducerPricePence is what the merchant pays for the year's product: the cost-price
// with the producer's profit and, in farming, the rent. The merchant's profit completes
// the final price.
func (k Capital) ProducerPricePence() int64 {
	return k.PricePence() - k.MerchantProfitPence()
}

// CreditYear is the reading of loan capital for one year. A nil figure is absent:
// without idle money there is no rate of interest, and without an average above
// nothing no income can be capitalised.
type CreditYear struct {
	Period        int64
	AverageRateBP int64 // of profit after rent, which bounds the rate of interest
	AdvancedPence int64
	Crisis        bool

	IdlePence     int64 // the hoards as the year opens
	LoanablePence int64 // with the profit accumulated in the year
	BillsDuePence int64 // goods unsold at the producers' price; met in money only in a crisis

	InterestPence   int64 // for the total capital, whether borrowed or not
	EnterprisePence int64 // what is left of the surplus-value after rent and interest
	ShareBP         *int64
	InterestPPM     *int64 // of the total capital advanced
	AveragePPM      *int64 // of the last averageYears years, those without a rate left out

	SharePricePence *int64 // a share of £100 in the total capital
	StockPricePence *int64 // a government stock paying £3 a year
	FictitiousPence *int64 // all titles, if the whole capital were held in such shares
}

// creditYear reads interest in the year of the assessment. In an ordinary year the
// demand for loan capital is the money drawn on for investment, and bills are assumed
// to cancel against one another. In a crisis "the demand for loan capital is a demand for
// means of payment" (Vol. III Ch. 32) and the bills must be met in money. Interest takes the profit left after rent
// in the proportion of demand to the money at hand, up to all of it, its "maximum
// limit" (Ch. 22). past holds the years before, the latest last.
func creditYear(past []CreditYear, a assessment, f flows, period int64) CreditYear {
	y := CreditYear{Period: period, AverageRateBP: a.AverageRateBP, AdvancedPence: a.Advanced, Crisis: a.Crisis}
	var accumulated int64
	for i, k := range a.Capitals {
		y.IdlePence += k.HoardPence
		accumulated += a.accumulated[i]
		y.BillsDuePence += mulDiv(k.ProducerPricePence(), k.Days.Sell, daysPerYear)
	}
	y.LoanablePence = y.IdlePence + accumulated

	profit := a.S - a.Rent.TotalPence()
	if y.LoanablePence > 0 {
		// What a crash sets free or writes off is not money drawn on for investment.
		demand := accumulated - (f.Hoarded + f.WrittenOff - f.Freed)
		if a.Crisis {
			demand = y.BillsDuePence
		}
		demand = min(max(demand, 0), y.LoanablePence)
		y.InterestPence = mulDiv(profit, demand, y.LoanablePence)
		y.ShareBP = ptr(RateBP(demand, y.LoanablePence))
		y.InterestPPM = ptr(mulDiv(y.InterestPence, ppm, a.Advanced))
	}
	y.EnterprisePence = profit - y.InterestPence

	y.AveragePPM = averageInterest(past, y)
	y.StockPricePence = capitalise(stockPence, y.AveragePPM)
	y.FictitiousPence = capitalise(profit, y.AveragePPM)
	if y.FictitiousPence != nil && a.Advanced > 0 {
		// A share is the same part of all titles as its £100 is of the capital.
		y.SharePricePence = ptr(mulDiv(sharePence, *y.FictitiousPence, a.Advanced))
	}
	return y
}

// averageInterest is the simple mean of the yearly rates in the last averageYears
// years, the present one included.
func averageInterest(past []CreditYear, now CreditYear) *int64 {
	var sum, n int64
	for _, y := range append(slices.Clone(capped(past, averageYears-1)), now) {
		if y.InterestPPM != nil {
			sum += *y.InterestPPM
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return ptr(mulDiv(sum, 1, n))
}

// capitalise is the price of a yearly income at the average rate of interest: "every
// periodic income is capitalised by calculating it on the basis of the average rate of
// interest" (Vol. III Ch. 29). There is none without a rate above nothing.
func capitalise(incomePence int64, averagePPM *int64) *int64 {
	if averagePPM == nil || *averagePPM <= 0 {
		return nil
	}
	return ptr(min(mulDiv(incomePence, ppm, *averagePPM), maxPricePence))
}

func ptr[T any](x T) *T { return &x }

// merchants sums the merchant's capital and profit of all trades.
func merchants(capitals []Capital) (capital, profit int64) {
	for _, k := range capitals {
		capital += k.MerchantCapitalPence()
		profit += k.MerchantProfitPence()
	}
	return capital, profit
}

// InterestRateBP is the rate of interest in basis points, nil without one.
func (y CreditYear) InterestRateBP() *int64 {
	if y.InterestPPM == nil {
		return nil
	}
	return ptr(mulDiv(*y.InterestPPM, 1, ppm/10000))
}
