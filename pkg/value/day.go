package value

import "math"

// DayPartition is the working day split at the point where the labourer has
// reproduced the value of his labour-power (Vol. I, Ch. 9). It is the one
// statement of the L-P1 law Total = Necessary + Surplus; each service's
// working-day type reads it from here (#598, R-ae684a).
type DayPartition struct {
	Necessary LabourMinutes
	Surplus   LabourMinutes
}

// SplitDay divides a day of total minutes after necessary minutes. A
// necessary part longer than the day gives a negative surplus, which callers
// refuse.
func SplitDay(total, necessary LabourMinutes) DayPartition {
	return DayPartition{Necessary: necessary, Surplus: total - necessary}
}

// Total is the whole working day.
func (p DayPartition) Total() LabourMinutes { return p.Necessary + p.Surplus }

// Partitions reports whether the two parts make up a day of total minutes.
func (p DayPartition) Partitions(total LabourMinutes) bool { return p.Total() == total }

// AtProductivity is the inverse law of Ch. 1 and Ch. 12: value is inversely
// proportional to productiveness. It rounds half-up, and returns v unchanged
// for a non-positive factor.
func AtProductivity(v LabourMinutes, factor float64) LabourMinutes {
	if factor <= 0 {
		return v
	}
	return LabourMinutes(math.Round(float64(v) / factor))
}
