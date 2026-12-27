// Vol. II Ch. 15 §§I-IV: the capital a time of circulation calls for if
// production is not to stop, and the capital it periodically sets free.
package circulation

import (
	"errors"
	"math"
	"math/bits"
	"time"
)

// MinutesPerWeek is the unit of Marx's Ch. 15 schedules; minutes allow the
// half weeks of §I.
const MinutesPerWeek = 7 * 24 * 60

const (
	minutesPerDay = 24 * 60
	maxRows       = 1000
)

// ErrBadCirculationCapital rejects inputs outside the schedules' range.
var ErrBadCirculationCapital = errors.New("circulation: weekly outlay must be positive, variable within it, the working period at least a day, circulation not negative, and the periods and year within range")

// CirculationCapitalID identifies a CirculationCapital.
type CirculationCapitalID string

// NewCirculationCapitalID generates a 96-bit hex identifier via crypto/rand.
func NewCirculationCapitalID() CirculationCapitalID { return CirculationCapitalID(newHexID()) }

// CirculationCapital is a business laying out the same sum week after week,
// with a working period and a time of circulation.
type CirculationCapital struct {
	ID                       CirculationCapitalID `json:"id"`
	Label                    string               `json:"label"`
	WeeklyOutlayPence        Pence                `json:"weekly_outlay_pence"`
	WeeklyVariablePence      Pence                `json:"weekly_variable_pence"`
	WorkingPeriodMinutes     int64                `json:"working_period_minutes"`
	CirculationPeriodMinutes int64                `json:"circulation_period_minutes"`
	YearMinutes              int64                `json:"year_minutes"`
	CreatedAt                time.Time            `json:"created_at"`
}

// Validate checks the ranges.
func (c CirculationCapital) Validate() error {
	const maxPeriod = 5200 * MinutesPerWeek
	w, circ, y := c.WorkingPeriodMinutes, c.CirculationPeriodMinutes, c.YearMinutes
	if c.WeeklyOutlayPence <= 0 || c.WeeklyVariablePence < 0 || c.WeeklyVariablePence > c.WeeklyOutlayPence ||
		c.WeeklyOutlayPence > math.MaxInt64/(4*5200) ||
		w < minutesPerDay || w > maxPeriod || circ < 0 || circ > maxPeriod || y < w || y > maxPeriod ||
		y/w >= maxRows || circ/w >= maxRows {
		return ErrBadCirculationCapital
	}
	return nil
}

// mulDiv returns a x b / d rounded half up, for non-negative operands whose
// quotient is in range.
func mulDiv(a, b, d int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(d)/2, 0)
	q, _ := bits.Div64(hi+carry, lo, uint64(d))
	return int64(q)
}

func (c CirculationCapital) outlay(minutes int64) Pence {
	return Pence(mulDiv(int64(c.WeeklyOutlayPence), minutes, MinutesPerWeek))
}

// CapitalPortion is capital I (advanced for the first working period) or one of
// the shares of the additional capital that relieve it.
type CapitalPortion struct {
	Pence Pence `json:"pence"`
	// StartMinute is when the portion first enters production.
	StartMinute int64 `json:"start_minute"`
	// TurnedOverPence is what the portion turns over within the year, taken as
	// an independent capital (§§I-III).
	TurnedOverPence Pence `json:"turned_over_pence"`
}

// WorkingPeriodRow is one line of the year's schedule.
type WorkingPeriodRow struct {
	Number      int64 `json:"number"`
	StartMinute int64 `json:"start_minute"`
	EndMinute   int64 `json:"end_minute"`
	// ReturnMinute is when its commodity-capital has come back as money.
	ReturnMinute  int64 `json:"return_minute"`
	ReleasedPence Pence `json:"released_pence"`
}

// CirculationSchedule is what follows from a CirculationCapital.
type CirculationSchedule struct {
	// CapitalOnePence serves the working period, AdditionalPence the time of
	// circulation.
	CapitalOnePence Pence `json:"capital_one_pence"`
	AdditionalPence Pence `json:"additional_pence"`
	TotalPence      Pence `json:"total_pence"`
	// Without additional capital the same capital I is spread over the whole
	// turnover period, and the scale of production falls.
	ReducedWeeklyOutlayPence Pence `json:"reduced_weekly_outlay_pence"`
	// ReleasedPence is set free at the close of each working period once the
	// first return is in: the part of the time of circulation in excess of a
	// whole number of working periods (§IV).
	ReleasedPence Pence `json:"released_pence"`
	// ReleasedMoneyMinimumPence is the wage share of it, which must be held as
	// money (§IV).
	ReleasedMoneyMinimumPence Pence              `json:"released_money_minimum_pence"`
	AnnualProductPence        Pence              `json:"annual_product_pence"`
	AnnualTurnedOverPence     Pence              `json:"annual_turned_over_pence"`
	TurnoverNumberBasisPoints int64              `json:"turnover_number_basis_points"`
	Portions                  []CapitalPortion   `json:"portions"`
	Rows                      []WorkingPeriodRow `json:"rows"`
}

// Schedule works out the year.
func (c CirculationCapital) Schedule() (CirculationSchedule, error) {
	if err := c.Validate(); err != nil {
		return CirculationSchedule{}, err
	}
	w, circ, year := c.WorkingPeriodMinutes, c.CirculationPeriodMinutes, c.YearMinutes
	turnover := w + circ
	s := CirculationSchedule{
		CapitalOnePence:          c.outlay(w),
		AdditionalPence:          c.outlay(circ),
		ReducedWeeklyOutlayPence: Pence(mulDiv(int64(c.outlay(w)), MinutesPerWeek, turnover)),
		ReleasedPence:            c.outlay(circ % w),
		AnnualProductPence:       c.outlay(year),
		Portions:                 []CapitalPortion{},
		Rows:                     []WorkingPeriodRow{},
	}
	s.TotalPence = s.CapitalOnePence + s.AdditionalPence
	s.ReleasedMoneyMinimumPence = Pence(mulDiv(int64(s.ReleasedPence), int64(c.WeeklyVariablePence), int64(c.WeeklyOutlayPence)))

	for start := int64(0); start < turnover; {
		length := min(w, turnover-start)
		p := CapitalPortion{Pence: c.outlay(length), StartMinute: start}
		if start < year {
			p.TurnedOverPence = Pence(mulDiv(int64(p.Pence), year-start, turnover))
		}
		s.AnnualTurnedOverPence += p.TurnedOverPence
		s.Portions = append(s.Portions, p)
		start += length
	}
	if s.TotalPence > 0 {
		s.TurnoverNumberBasisPoints = mulDiv(int64(s.AnnualTurnedOverPence), 10000, int64(s.TotalPence))
	}
	for n := int64(1); (n-1)*w < year; n++ {
		row := WorkingPeriodRow{Number: n, StartMinute: (n - 1) * w, EndMinute: n * w, ReturnMinute: n*w + circ}
		if row.EndMinute > turnover {
			row.ReleasedPence = s.ReleasedPence
		}
		s.Rows = append(s.Rows, row)
	}
	return s, nil
}

// CirculationChange is the effect of a longer or shorter time of circulation on
// the capital that must be advanced for the same scale of production (§IV).
type CirculationChange struct {
	CirculationPeriodMinutes int64 `json:"circulation_period_minutes"`
	OldTotalPence            Pence `json:"old_total_pence"`
	NewTotalPence            Pence `json:"new_total_pence"`
	SetFreePence             Pence `json:"set_free_pence"`
	TiedUpPence              Pence `json:"tied_up_pence"`
}

// ChangeCirculation compares the capital needed at a new time of circulation.
func (c CirculationCapital) ChangeCirculation(minutes int64) (CirculationChange, error) {
	next := c
	next.CirculationPeriodMinutes = minutes
	if err := c.Validate(); err != nil {
		return CirculationChange{}, err
	}
	if err := next.Validate(); err != nil {
		return CirculationChange{}, err
	}
	ch := CirculationChange{
		CirculationPeriodMinutes: minutes,
		OldTotalPence:            c.outlay(c.WorkingPeriodMinutes + c.CirculationPeriodMinutes),
		NewTotalPence:            c.outlay(c.WorkingPeriodMinutes + minutes),
	}
	ch.SetFreePence = max(ch.OldTotalPence-ch.NewTotalPence, 0)
	ch.TiedUpPence = max(ch.NewTotalPence-ch.OldTotalPence, 0)
	return ch, nil
}
