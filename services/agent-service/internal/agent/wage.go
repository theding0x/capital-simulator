package agent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// WageFormID is a 96-bit hex identifier for WageForm records.
type WageFormID string

func (id WageFormID) IsZero() bool { return id == "" }

func NewWageFormID() WageFormID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return WageFormID(hex.EncodeToString(b))
}

// WageLabourValue is the Ch. 19 money-form of labour-power value: the daily
// pence equivalent and the necessary labour-time it represents.
type WageLabourValue struct {
	DailyPence       Pence         `json:"daily_pence"`
	NecessaryMinutes LabourMinutes `json:"necessary_minutes"`
}

// Wage is the money form paid per working day — the price of labour as it
// appears to workers, capitalists, and economists.
type Wage struct {
	DailyPence        Pence         `json:"daily_pence"`
	WorkingDayMinutes LabourMinutes `json:"working_day_minutes"`
}

// WageAppearance models the ideological inversion Ch. 19 critiques: wages
// appear to pay for the whole working day, concealing that part of it is
// unpaid. It is stated in minutes so that no part of a day such as 7½ hours
// drops out of the appearance (#597, R-fe6771).
type WageAppearance struct {
	PaidMinutes   LabourMinutes `json:"paid_minutes"`
	UnpaidMinutes LabourMinutes `json:"unpaid_minutes"`
}

// LabourDecomposition reveals the true paid/unpaid split beneath the wage form.
type LabourDecomposition struct {
	PaidMinutes   LabourMinutes `json:"paid_minutes"`
	UnpaidMinutes LabourMinutes `json:"unpaid_minutes"`
}

// WageForm is the persisted record linking an agent to their wage and
// labour-power value at a point in time.
type WageForm struct {
	ID               WageFormID      `json:"id"`
	AgentID          AgentID         `json:"agent_id"`
	Wage             Wage            `json:"wage"`
	LabourPowerValue WageLabourValue `json:"labour_power_value"`
	CreatedAt        time.Time       `json:"created_at"`
}

// HourlyWage returns the apparent price of one hour of labour — the form in
// which workers and economists reason about the cost of labour. It is the
// same exact fraction as ComputeHourlyPrice, so the wage form and the
// time-wage never disagree; flooring it to whole pence per hour made a
// 7½-hour day at 3s. read 4d. (#526, R-eed482).
func HourlyWage(w Wage) HourlyPriceOfLabour {
	return ComputeHourlyPrice(DailyLabourPowerValue{Pence: int64(w.DailyPence)}, WorkingDayMinutes{Minutes: w.WorkingDayMinutes})
}

// Decompose reveals the true paid/unpaid split beneath the wage form. The
// paid part is the labour-equivalent, at the MELT, of the wage actually paid:
// the price of labour-power, which "may ... rise to 4s. or fall to 2s." while
// the value stays at 3s. (Ch. 19). Reckoning the paid part from the value
// instead left a wage above or below value without effect (#597, R-5661aa).
func Decompose(w Wage) LabourDecomposition {
	paid := LabourMinutes(money.Pence(w.DailyPence).ToLabourMinutes())
	return LabourDecomposition{
		PaidMinutes:   paid,
		UnpaidMinutes: w.WorkingDayMinutes - paid,
	}
}

// Appearance models the ideological inversion: the wage form presents the
// whole working day as paid, making surplus labour invisible.
func Appearance(w Wage) WageAppearance {
	return WageAppearance{PaidMinutes: w.WorkingDayMinutes, UnpaidMinutes: 0}
}

var (
	// ErrLabourPowerValueDisagrees is returned when the money and the
	// labour-time statements of the value of labour-power differ at the MELT by
	// a whole penny or more
	// (1d. = 10 minutes): they are one magnitude (#597, R-6c9596).
	ErrLabourPowerValueDisagrees = errors.New("wage_form: labour_power_value daily_pence and necessary_minutes must be one magnitude at 1d = 10 labour-minutes")
	// ErrWageExceedsWorkingDay is returned when the wage stands for more
	// labour-time than the working day holds, leaving negative unpaid labour.
	ErrWageExceedsWorkingDay = errors.New("wage_form: daily_pence stands for more labour-time than working_day_minutes")
)

// ErrNecessaryExceedsWorkingDay is returned when a WageForm's necessary labour
// is longer than its working day. UnpaidMinutes = WorkingDayMinutes −
// NecessaryMinutes would then be negative: the wage would pay for more
// labour than the worker performs, which no wage-form conceals.
var ErrNecessaryExceedsWorkingDay = errors.New("wage_form: necessary_minutes cannot exceed working_day_minutes")

func (wf WageForm) Validate() error {
	if wf.AgentID.IsZero() {
		return errors.New("wage_form: agent_id is required")
	}
	if wf.Wage.DailyPence <= 0 {
		return errors.New("wage_form: daily_pence must be positive")
	}
	// The bound keeps HourlyWage and PenceToFarthings (×4) from overflowing.
	if wf.Wage.DailyPence > MaxDailyPence || wf.LabourPowerValue.DailyPence > MaxDailyPence {
		return ErrDailyPenceTooLarge
	}
	if wf.Wage.WorkingDayMinutes <= 0 {
		return errors.New("wage_form: working_day_minutes must be positive")
	}
	if wf.LabourPowerValue.DailyPence <= 0 {
		return errors.New("wage_form: labour_power_value daily_pence must be positive")
	}
	if wf.LabourPowerValue.NecessaryMinutes <= 0 {
		return errors.New("wage_form: necessary_minutes must be positive")
	}
	if wf.LabourPowerValue.NecessaryMinutes > wf.Wage.WorkingDayMinutes {
		return ErrNecessaryExceedsWorkingDay
	}
	// Money is whole pence, so the two may differ by less than one penny.
	gap := money.Pence(wf.LabourPowerValue.DailyPence).ToLabourMinutes() - int64(wf.LabourPowerValue.NecessaryMinutes)
	if penny := money.Pence(1).ToLabourMinutes(); gap <= -penny || gap >= penny {
		return ErrLabourPowerValueDisagrees
	}
	if money.Pence(wf.Wage.DailyPence).ToLabourMinutes() > int64(wf.Wage.WorkingDayMinutes) {
		return ErrWageExceedsWorkingDay
	}
	return nil
}
