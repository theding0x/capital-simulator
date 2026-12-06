// Package turnover is the single definition of turnover time and the number
// of turnovers n shared by every service (#526, R-824d76, R-0ff316).
//
// Turnover time is measured in whole minutes; market-service keeps its
// phase spans in nanoseconds and converts with MinutesFromNanos. n is a
// scaled integer in basis points of a turnover (n = 1 is 10,000), rounded
// half-up like every other scaled magnitude (pkg/surplusrate). Vol. III
// carries n in tenths (Manchester's 8½ is 85); TenthsToBP and BPToTenths
// convert.
//
// Marx measures the year two ways, and a derivation of n must name which:
// Ch. 7 takes the calendar year ("so the year is the natural unit for
// measuring the turnovers of functioning capital"), and
// Ch. 16 "a year of 50 weeks", which is what makes Capital A's five-week
// period come out at exactly n = 10.
package turnover

import (
	"errors"
	"fmt"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
)

// Year is a reference year in minutes. Only the named years are valid.
type Year int64

const (
	// MinutesPerWeek is seven days of minutes.
	MinutesPerWeek int64 = 7 * 24 * 60
	// CalendarYear is the 365-day year of Vol. II Ch. 7.
	CalendarYear Year = 365 * 24 * 60 // 525,600
	// MarxYear is Vol. II Ch. 16's "year of 50 weeks".
	MarxYear Year = Year(50 * MinutesPerWeek) // 504,000

	// BasisPointsPerTurnover scales n: one turnover is 10,000.
	BasisPointsPerTurnover int64 = 10_000
	// TenthsPerTurnover scales Vol. III's n: one turnover is 10.
	TenthsPerTurnover int64 = 10

	// MaxTurnoverMinutes bounds a turnover time at a century of minutes,
	// which keeps every product below int64.
	MaxTurnoverMinutes int64 = 100 * 525_600

	nanosPerMinute int64 = 60_000_000_000
)

var (
	// ErrUnknownYear is returned for a reference year that is neither of
	// the named years.
	ErrUnknownYear = errors.New("turnover: reference year must be the 365-day year (525600) or Marx's 50-week year (504000)")
	// ErrNonPositiveTurnoverTime is returned for a turnover time outside
	// 1..MaxTurnoverMinutes.
	ErrNonPositiveTurnoverTime = errors.New("turnover: turnover time must be positive and at most a century")
)

// ParseYear accepts a year in minutes when it is one of the named years.
func ParseYear(minutes int64) (Year, error) {
	switch Year(minutes) {
	case CalendarYear, MarxYear:
		return Year(minutes), nil
	}
	return 0, fmt.Errorf("%w: got %d", ErrUnknownYear, minutes)
}

// NumberBP returns n = year / turnover time in basis points of a turnover,
// rounded half-up.
func NumberBP(year Year, turnoverMinutes int64) (int64, error) {
	if _, err := ParseYear(int64(year)); err != nil {
		return 0, err
	}
	if turnoverMinutes <= 0 || turnoverMinutes > MaxTurnoverMinutes {
		return 0, fmt.Errorf("%w: got %d min", ErrNonPositiveTurnoverTime, turnoverMinutes)
	}
	return surplusrate.RoundHalfUpDiv(BasisPointsPerTurnover*int64(year), turnoverMinutes), nil
}

// TenthsToBP converts Vol. III's tenths of a turnover to basis points; exact.
func TenthsToBP(tenths int64) int64 {
	return tenths * (BasisPointsPerTurnover / TenthsPerTurnover)
}

// BPToTenths converts basis points of a turnover to tenths, rounded half-up.
// It requires bp >= 0.
func BPToTenths(bp int64) int64 {
	return surplusrate.RoundHalfUpDiv(bp, BasisPointsPerTurnover/TenthsPerTurnover)
}

// MinutesFromNanos converts a span in nanoseconds to whole minutes, rounded
// half-up; a negative span is 0.
func MinutesFromNanos(nanos int64) int64 {
	if nanos <= 0 {
		return 0
	}
	return surplusrate.RoundHalfUpDiv(nanos, nanosPerMinute)
}
