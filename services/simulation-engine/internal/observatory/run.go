package observatory

import (
	"slices"
	"sync"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

const (
	// maxSeries caps the immiseration time-series retained per run (the abode
	// sparkline shows the most recent 60 periods).
	maxSeries = 60
	// maxHistory bounds the rate-of-profit series, which covers the whole run.
	maxHistory = 120
	// maxAdvancePerPoll bounds how many General-Law periods a single poll may
	// advance, so a crafted advance count cannot pin the CPU.
	maxAdvancePerPoll = 10
)

// Run is one in-memory Atlas simulation run, owned by a single browser session.
// It is seeded from the Manager's template and advanced on poll; it is never
// persisted. All access is guarded by mu.
type Run struct {
	mu      sync.Mutex
	economy economy                       // the capitals, their totals and the live levers
	periods []simulation.GeneralLawPeriod // past class relations, capped to maxSeries − 1
	history []DistSeriesPoint             // rates of profit since the opening, thinned to maxHistory − 1
	cycle   []CycleYear                   // past renewals and investments, capped to maxSeries − 1
	crises  []CrisisRecord                // every crisis since the opening
	credit  []CreditYear                  // past readings of interest, capped to maxSeries − 1
	money   []MoneyYear                   // past readings of the money form, capped to maxSeries − 1
	rent    []RentYear                    // past rents, capped to maxSeries − 1
	market  []MarketYear                  // past years of exchange, capped to maxSeries − 1
	firms   division                      // the capitals within each trade (firms.go)
	rateBP  int64                         // S ÷ capital of the year before
	stride  int64                         // periods between points of history; 0 counts as 1
	tick    int64
}

// RunSnapshot is the read-model projection of a Run at one instant; the
// transport layer maps it to the observatory snapshot response.
type RunSnapshot struct {
	Tick         int64
	Abode        simulation.AbodeState
	Readout      simulation.AbodeReadout
	Field        []Capital
	Periods      []simulation.GeneralLawPeriod
	Circulation  CirculationSnapshot
	Distribution DistributionSnapshot
	Firms        CentralisationSnapshot // the capitals within each trade, in the order of Field
	// Field aggregate, summed once under the lock so the transport layer does not
	// re-walk the field. GeneralRateBP = ΣS ÷ SumTotal, the capital advanced;
	// AverageRateBP is what capitals draw of it, after rent.
	SumTotal      int64
	SumCost       int64
	SumSurplus    int64
	GeneralRateBP int64
	AverageRateBP int64
	MobilityBP    int64 // the degree of equalisation of the rates of profit
	LandedPowerBP int64 // the part of its possible absolute rent that landed property takes
}

// Advance runs n periods of the economy (clamped to [0, maxAdvancePerPoll]),
// recording each in the capped immiseration and rate-of-profit series.
func (r *Run) Advance(n int) {
	n = min(max(n, 0), maxAdvancePerPoll)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.divide()
	for i := 0; i < n; i++ {
		a := r.economy.assess()
		r.record(a.point(r.tick))
		r.firms.history, r.firms.stride = thinned(r.firms.history, r.firms.stride, r.firms.reading(r.tick), r.tick)
		r.periods = capped(append(r.periods, a.lawPeriod(r.tick)), maxSeries-1)
		next, f, market := r.economy.moveMarket(a)
		r.market = capped(append(r.market, market), maxSeries-1)
		r.cycle = capped(append(r.cycle, a.cycleYear(r.tick, f)), maxSeries-1)
		r.crises = withYear(r.crises, a, f, r.tick, r.rateBP)
		r.money = capped(append(r.money, r.economy.moneyYear(a, r.tick)), maxSeries-1)
		r.credit = capped(r.creditWith(a, f), maxSeries-1)
		r.rent = capped(append(r.rent, a.rentYear(r.tick, r.credit[len(r.credit)-1].AveragePPM)), maxSeries-1)
		r.rateBP = a.GeneralRateBP
		r.firms = r.firms.year(r.economy, a, next, r.tick)
		r.economy = next
		r.tick++
	}
}

// divide founds the capitals within the trades on a run that has none yet.
func (r *Run) divide() {
	if r.firms.trades == nil {
		r.firms = newDivision(r.economy.capitals, defaultFirmCalibration())
	}
}

// record adds a point to the history of the whole run.
func (r *Run) record(p DistSeriesPoint) {
	r.history, r.stride = thinned(r.history, r.stride, p, p.Period)
}

// periodOf is the year of a point of a history of the whole run.
type periodOf interface{ year() int64 }

func (p DistSeriesPoint) year() int64    { return p.Period }
func (y CentralisationYear) year() int64 { return y.Period }

// thinned adds the point of the year to a history of the whole run, with the
// interval between its points. When the history is full, every second point is
// dropped and the interval doubles, so the opening is always kept.
func thinned[T periodOf](history []T, stride int64, p T, period int64) ([]T, int64) {
	stride = max(stride, 1)
	if period%stride != 0 {
		return history, stride
	}
	if len(history) == maxHistory-1 {
		stride *= 2
		history = slices.DeleteFunc(history, func(q T) bool { return q.year()%stride != 0 })
		if period%stride != 0 {
			return history, stride
		}
	}
	return append(history, p), stride
}

// creditWith is the record of credit with the year of the assessment added.
func (r *Run) creditWith(a assessment, f flows) []CreditYear {
	return append(slices.Clone(r.credit), creditYear(r.credit, a, f, r.tick))
}

// capped keeps the last n entries of a series.
func capped[T any](series []T, n int) []T {
	if len(series) > n {
		return series[len(series)-n:]
	}
	return series
}

// Levers is a partial change to a run: the three levers of the general law, the
// mobility of capital, the power of landed property and the fall in yields on the land. A
// nil field leaves its lever alone. Mobility and power are clamped to [0, 10000], the fall
// to [0, maxYieldFallBP].
type Levers struct {
	simulation.LeverUpdate
	MobilityBP    *int64
	LandedPowerBP *int64
	YieldFallBP   *int64
}

// Applied is the state of the levers after a change.
type Applied struct {
	Abode         simulation.AbodeState
	MobilityBP    int64
	LandedPowerBP int64
	YieldFallBP   int64
}

// ApplyLevers perturbs the run's live economy (clamped) and returns where
// every lever now stands.
func (r *Run) ApplyLevers(u Levers) Applied {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.economy = r.economy.applyLevers(u.LeverUpdate)
	if u.MobilityBP != nil {
		r.economy.mobilityBP = min(max(*u.MobilityBP, 0), 10000)
	}
	if u.LandedPowerBP != nil {
		r.economy.landedPowerBP = min(max(*u.LandedPowerBP, 0), 10000)
	}
	if u.YieldFallBP != nil {
		r.economy.yieldFallBP = min(max(*u.YieldFallBP, 0), maxYieldFallBP)
	}
	return Applied{Abode: r.economy.abode, MobilityBP: r.economy.mobilityBP, LandedPowerBP: r.economy.landedPowerBP, YieldFallBP: r.economy.yieldFallBP}
}

// Snapshot returns a race-free copy of the run's current state.
func (r *Run) Snapshot() RunSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.divide()
	a := r.economy.assess()
	// Both series end with the present reading, so each chart agrees with every
	// other display of the same figure.
	periods := append(slices.Clone(r.periods), a.lawPeriod(r.tick))
	history := append(slices.Clone(r.history), a.point(r.tick))
	next, f, market := r.economy.moveMarket(a)
	circ := DeriveCirculation(a, r.economy.abode.AccumulationRateBP)
	circ.Market = append(slices.Clone(r.market), market)
	circ.ReservesPence = next.reservesPence()
	circ.MoneyPutAsidePence = circ.ReservesPence + next.market.unspent - next.market.stock.sum()
	circ.UnspentPence = next.market.unspent
	circ.Plant = r.economy.plantSnapshot(f)
	circ.Plant.Cycle = append(slices.Clone(r.cycle), a.cycleYear(r.tick, f))
	circ.Plant.Money = append(slices.Clone(r.money), r.economy.moneyYear(a, r.tick))
	circ.Plant.FreedByTenDaysPence = r.economy.freedByTenDays()
	credit := r.creditWith(a, f)
	dist := DeriveDistribution(history, a, credit)
	dist.Rent.LandedPowerBP = r.economy.landedPowerBP
	dist.Rent.YieldFallBP = r.economy.yieldFallBP
	dist.Rent.Series = append(slices.Clone(r.rent), a.rentYear(r.tick, credit[len(credit)-1].AveragePPM))
	dist.Crises = withYear(r.crises, a, f, r.tick, r.rateBP)

	return RunSnapshot{
		Tick:          r.tick,
		Abode:         r.economy.abode,
		Readout:       a.Readout,
		Field:         a.Capitals,
		Periods:       periods,
		Circulation:   circ,
		Distribution:  dist,
		Firms:         r.firms.snapshot(r.tick),
		SumTotal:      a.Advanced,
		SumCost:       a.C + a.V,
		SumSurplus:    a.S,
		GeneralRateBP: a.GeneralRateBP,
		AverageRateBP: a.AverageRateBP,
		MobilityBP:    r.economy.mobilityBP,
		LandedPowerBP: r.economy.landedPowerBP,
	}
}
