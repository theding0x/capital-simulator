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
	rateBP  int64                         // the general rate of the year before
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
	// Field aggregate, summed once under the lock so the transport layer does not
	// re-walk the field. GeneralRateBP = ΣS ÷ SumTotal, the capital advanced.
	SumTotal      int64
	SumCost       int64
	SumSurplus    int64
	GeneralRateBP int64
	MobilityBP    int64 // the degree of equalisation of the rates of profit
}

// Advance runs n periods of the economy (clamped to [0, maxAdvancePerPoll]),
// recording each in the capped immiseration and rate-of-profit series.
func (r *Run) Advance(n int) {
	n = min(max(n, 0), maxAdvancePerPoll)
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < n; i++ {
		a := r.economy.assess()
		r.record(a.point(r.tick))
		r.periods = capped(append(r.periods, a.lawPeriod(r.tick)), maxSeries-1)
		next, f := r.economy.move(a)
		r.cycle = capped(append(r.cycle, a.cycleYear(r.tick, f)), maxSeries-1)
		r.crises = withYear(r.crises, a, f, r.tick, r.rateBP)
		r.credit = capped(r.creditWith(a, f), maxSeries-1)
		r.rateBP = a.GeneralRateBP
		r.economy = next
		r.tick++
	}
}

// record adds a point to the history of the whole run. When the history is full,
// every second point is dropped and the interval between points doubles, so the
// opening is always kept.
func (r *Run) record(p DistSeriesPoint) {
	r.stride = max(r.stride, 1)
	if p.Period%r.stride != 0 {
		return
	}
	if len(r.history) == maxHistory-1 {
		r.stride *= 2
		r.history = slices.DeleteFunc(r.history, func(q DistSeriesPoint) bool { return q.Period%r.stride != 0 })
		if p.Period%r.stride != 0 {
			return
		}
	}
	r.history = append(r.history, p)
}

// creditWith is the record of credit with the year of the assessment added.
func (r *Run) creditWith(a assessment, f flows) []CreditYear {
	return append(slices.Clone(r.credit), creditYear(r.credit, a, f, a.groundRent().TotalRentPence, r.tick))
}

// capped keeps the last n entries of a series.
func capped[T any](series []T, n int) []T {
	if len(series) > n {
		return series[len(series)-n:]
	}
	return series
}

// Levers is a partial change to a run: the three levers of the general law and
// the mobility of capital. A nil field leaves its lever alone.
type Levers struct {
	simulation.LeverUpdate
	MobilityBP *int64 // clamped to [0, 10000]
}

// ApplyLevers perturbs the run's live economy (clamped) and returns the new abode
// and mobility of capital.
func (r *Run) ApplyLevers(u Levers) (simulation.AbodeState, int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.economy = r.economy.applyLevers(u.LeverUpdate)
	if u.MobilityBP != nil {
		r.economy.mobilityBP = min(max(*u.MobilityBP, 0), 10000)
	}
	return r.economy.abode, r.economy.mobilityBP
}

// Snapshot returns a race-free copy of the run's current state.
func (r *Run) Snapshot() RunSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.economy.assess()
	// Both series end with the present reading, so each chart agrees with every
	// other display of the same figure.
	periods := append(slices.Clone(r.periods), a.lawPeriod(r.tick))
	history := append(slices.Clone(r.history), a.point(r.tick))
	_, f := r.economy.move(a)
	circ := DeriveCirculation(a, r.economy.abode.AccumulationRateBP)
	circ.Plant = r.economy.plantSnapshot(f)
	circ.Plant.Cycle = append(slices.Clone(r.cycle), a.cycleYear(r.tick, f))
	dist := DeriveDistribution(history, a, r.creditWith(a, f))
	dist.Crises = withYear(r.crises, a, f, r.tick, r.rateBP)

	return RunSnapshot{
		Tick:          r.tick,
		Abode:         r.economy.abode,
		Readout:       a.Readout,
		Field:         a.Capitals,
		Periods:       periods,
		Circulation:   circ,
		Distribution:  dist,
		SumTotal:      a.Advanced,
		SumCost:       a.C + a.V,
		SumSurplus:    a.S,
		GeneralRateBP: a.GeneralRateBP,
		MobilityBP:    r.economy.mobilityBP,
	}
}
