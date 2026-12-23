package observatory

import (
	"sync"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

const (
	// maxSeries caps the immiseration time-series retained per run (the abode
	// sparkline shows the most recent 60 periods).
	maxSeries = 60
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
	periods []simulation.GeneralLawPeriod // capped to the last maxSeries
	history []DistSeriesPoint             // past rates of profit, capped to maxSeries − 1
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
}

// Advance runs n periods of the economy (clamped to [0, maxAdvancePerPoll]),
// recording each in the capped immiseration and rate-of-profit series.
func (r *Run) Advance(n int) {
	n = min(max(n, 0), maxAdvancePerPoll)
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < n; i++ {
		a := r.economy.assess()
		r.history = capped(append(r.history, a.point(r.tick)), maxSeries-1)
		r.economy = r.economy.advance(a)
		r.tick++
		r.periods = capped(append(r.periods, simulation.GeneralLawPeriod{
			Period:               r.tick,
			WagePence:            a.Readout.WagePence,
			RateOfExploitationBP: a.Readout.RateOfExploitationBP,
			ReserveArmyCount:     a.Readout.ReserveArmyCount,
			OrganicCompositionBP: a.Readout.OrganicCompositionBP,
			EmployedCount:        a.Readout.EmployedCount,
		}), maxSeries)
	}
}

// capped keeps the last n entries of a series.
func capped[T any](series []T, n int) []T {
	if len(series) > n {
		return series[len(series)-n:]
	}
	return series
}

// ApplyLevers perturbs the run's live economy (clamped) and returns the new abode.
func (r *Run) ApplyLevers(u simulation.LeverUpdate) simulation.AbodeState {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.economy = r.economy.applyLevers(u)
	return r.economy.abode
}

// Snapshot returns a race-free copy of the run's current state.
func (r *Run) Snapshot() RunSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.economy.assess()
	periods := make([]simulation.GeneralLawPeriod, len(r.periods))
	copy(periods, r.periods)

	// The series ends with the present reading, so the chart agrees with every
	// other display of the general rate.
	history := make([]DistSeriesPoint, len(r.history), len(r.history)+1)
	copy(history, r.history)
	history = append(history, a.point(r.tick))

	return RunSnapshot{
		Tick:          r.tick,
		Abode:         r.economy.abode,
		Readout:       a.Readout,
		Field:         a.Capitals,
		Periods:       periods,
		Circulation:   DeriveCirculation(a, r.economy.abode.AccumulationRateBP),
		Distribution:  DeriveDistribution(history, a),
		SumTotal:      a.Advanced,
		SumCost:       a.C + a.V,
		SumSurplus:    a.S,
		GeneralRateBP: a.GeneralRateBP,
	}
}
