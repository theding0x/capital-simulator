package agent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"time"
)

// WorkingSessionID is a 96-bit hex identifier for WorkingSession records.
type WorkingSessionID string

func (id WorkingSessionID) IsZero() bool { return id == "" }

func NewWorkingSessionID() WorkingSessionID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return WorkingSessionID(hex.EncodeToString(b))
}

// DailyLabourPowerValue is the money expression of the daily value of labour-power
// — the numerator of the Ch. 20 hourly-price fraction.
type DailyLabourPowerValue struct {
	Pence int64 `json:"pence"`
}

// HourlyPriceOfLabour is the price of one hour of labour expressed as an exact
// rational fraction (DailyLabourPowerValue / WorkingDayMinutes÷60). Stored without
// rounding so the inverse relationship between day length and hourly price is exact.
// It is reduced only by the factor the minutes share with 60, so a whole-hour
// day reads as pence/hours (36/9 for 9 hours, not 4/1).
type HourlyPriceOfLabour struct {
	Numerator   int64 `json:"numerator"`
	Denominator int64 `json:"denominator"`
}

// AsFloat returns the decimal approximation for display.
func (h HourlyPriceOfLabour) AsFloat() float64 {
	if h.Denominator == 0 {
		return 0
	}
	return float64(h.Numerator) / float64(h.Denominator)
}

// WorkingDayMinutes is the total duration of a time-wage working session in minutes.
type WorkingDayMinutes struct {
	Minutes LabourMinutes `json:"minutes"`
}

// OvertimeHours is the number of hours worked beyond the normal working day.
type OvertimeHours struct {
	Hours int64 `json:"hours"`
}

// OvertimeRatePence is the extra pay per overtime hour (often above the normal
// hourly rate, though Marx shows the capitalist still extracts unpaid labour).
type OvertimeRatePence struct {
	Pence int64 `json:"pence"`
}

// WagePeriod indicates whether the base daily value is expressed as a daily or
// weekly wage.
type WagePeriod string

const (
	WagePeriodDaily  WagePeriod = "daily"
	WagePeriodWeekly WagePeriod = "weekly"
)

// NominalWage is the total money received for a working session (normal pay plus
// overtime). It is the magnitude that appears to the worker as their wage.
type NominalWage struct {
	Pence int64 `json:"pence"`
}

// WorkingSession is the persisted record grouping all inputs for a time-wage
// calculation tied to an agent for a single period.
type WorkingSession struct {
	ID                    WorkingSessionID      `json:"id"`
	AgentID               AgentID               `json:"agent_id"`
	WageFormID            WageFormID            `json:"wage_form_id,omitempty"`
	DailyLabourPowerValue DailyLabourPowerValue `json:"daily_labour_power_value"`
	WorkingDayMinutes     WorkingDayMinutes     `json:"working_day_minutes"`
	OvertimeHours         OvertimeHours         `json:"overtime_hours"`
	OvertimeRatePence     OvertimeRatePence     `json:"overtime_rate_pence"`
	WagePeriod            WagePeriod            `json:"wage_period"`
	CreatedAt             time.Time             `json:"created_at"`
}

// MaxDailyPence bounds a daily value so that ComputeHourlyPrice's numerator
// (pence × at most 60) cannot overflow int64.
const MaxDailyPence = math.MaxInt64 / 60

// ErrDailyPenceTooLarge is returned when a daily value exceeds MaxDailyPence.
var ErrDailyPenceTooLarge = errors.New("time_wage: daily_labour_power_value.pence is too large")

// ErrTimeWageInvalidPeriod is returned when wage_period is neither "daily" nor "weekly".
var ErrTimeWageInvalidPeriod = errors.New("time_wage: wage_period must be 'daily' or 'weekly'")

func (s WorkingSession) Validate() error {
	if s.AgentID.IsZero() {
		return errors.New("time_wage: agent_id is required")
	}
	if s.WageFormID.IsZero() && s.DailyLabourPowerValue.Pence <= 0 {
		return errors.New("time_wage: daily_labour_power_value.pence must be positive when wage_form_id is absent")
	}
	if s.DailyLabourPowerValue.Pence > MaxDailyPence {
		return ErrDailyPenceTooLarge
	}
	if s.WorkingDayMinutes.Minutes <= 0 {
		return errors.New("time_wage: working_day_minutes.minutes must be positive")
	}
	if s.OvertimeHours.Hours < 0 {
		return errors.New("time_wage: overtime_hours.hours cannot be negative")
	}
	if s.OvertimeRatePence.Pence < 0 {
		return errors.New("time_wage: overtime_rate_pence.pence cannot be negative")
	}
	if s.WagePeriod != WagePeriodDaily && s.WagePeriod != WagePeriodWeekly {
		return ErrTimeWageInvalidPeriod
	}
	return nil
}

// ComputeHourlyPrice returns the price of one hour of labour as an exact rational
// fraction: daily value in pence ÷ working-day hours, where the hours may be
// fractional. With g = gcd(60, minutes) the fraction is
// (pence · 60/g) / (minutes/g), which equals pence / hours exactly and, for a
// whole-hour day, is pence / hours itself (36/12 for 3s. over 12 hours).
// A 9½-hour day gives 72/19, not 36/9: the old Minutes/60 denominator dropped
// the part-hour, and was zero for a session under an hour (#526, R-900e25).
// Never rounds — the fraction is the invariant form Marx uses to show that
// lengthening the day lowers the hourly price even when nominal pay is unchanged.
// A non-positive day has no hourly price and returns the zero fraction.
func ComputeHourlyPrice(v DailyLabourPowerValue, m WorkingDayMinutes) HourlyPriceOfLabour {
	minutes := int64(m.Minutes)
	if minutes <= 0 {
		return HourlyPriceOfLabour{}
	}
	g := gcd(60, minutes)
	return HourlyPriceOfLabour{Numerator: v.Pence * (60 / g), Denominator: minutes / g}
}

// gcd returns the greatest common divisor of two positive integers.
func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// ComputeSessionWage returns the total nominal money paid for the session:
// (daily value of labour-power for the normal day) + (overtime hours × overtime rate).
//
// The normal day is paid at the daily value of labour-power in full, whatever its
// length: "Daily or weekly wages remain, despite all this, unchanged" (Ch. 20). The
// hourly price is only the rational fraction DailyLabourPowerValue / hours (see
// ComputeHourlyPrice); multiplying it back by the hours returns the daily value
// exactly, so the wage never passes through a rounded hourly rate. Flooring
// that rate first (36/10 → 3d.) would pay a 10-hour day at 3s. only 30d. (#523).
func ComputeSessionWage(s WorkingSession) NominalWage {
	normalPay := s.DailyLabourPowerValue.Pence
	overtimePay := s.OvertimeHours.Hours * s.OvertimeRatePence.Pence
	return NominalWage{Pence: normalPay + overtimePay}
}
