package circulation

import (
	"errors"
	"testing"
)

const wk = MinutesPerWeek

// £100 a week; working period and time of circulation in weeks.
func business(working, circulation, year int64) CirculationCapital {
	return CirculationCapital{WeeklyOutlayPence: 10000, WeeklyVariablePence: 2000,
		WorkingPeriodMinutes: working, CirculationPeriodMinutes: circulation, YearMinutes: year}
}

// Ch. 15: £900 working nine weeks, three weeks circulating: £300 more, or £75
// a week on the £900 alone.
func TestScheduleAdditionalCapital(t *testing.T) {
	t.Parallel()
	s, err := business(9*wk, 3*wk, 51*wk).Schedule()
	if err != nil {
		t.Fatal(err)
	}
	if s.CapitalOnePence != 90000 || s.AdditionalPence != 30000 || s.TotalPence != 120000 || s.ReducedWeeklyOutlayPence != 7500 {
		t.Fatalf("got %+v", s)
	}
}

// §§I-III, Marx's three schedules over 51 weeks, and §III's 4 + 5 weeks.
func TestScheduleSections(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		w, c                                int64
		total, released, turnedOver, number int64
		portions                            []int64
	}{
		"I equal":            {45 * wk / 10, 45 * wk / 10, 90000, 0, 487500, 54167, []int64{45000, 45000}},
		"II working greater": {6 * wk, 3 * wk, 90000, 30000, 490000, 54444, []int64{60000, 30000}},
		"III multiple":       {3 * wk, 6 * wk, 90000, 0, 480000, 53333, []int64{30000, 30000, 30000}},
	} {
		s, err := business(tc.w, tc.c, 51*wk).Schedule()
		if err != nil {
			t.Fatal(name, err)
		}
		if int64(s.TotalPence) != tc.total || int64(s.ReleasedPence) != tc.released ||
			int64(s.AnnualTurnedOverPence) != tc.turnedOver || s.TurnoverNumberBasisPoints != tc.number || s.AnnualProductPence != 510000 {
			t.Errorf("%s: got %+v", name, s)
		}
		if len(s.Portions) != len(tc.portions) {
			t.Fatalf("%s: portions %+v", name, s.Portions)
		}
		for i, p := range s.Portions {
			if int64(p.Pence) != tc.portions[i] {
				t.Errorf("%s: portion %d = %d", name, i, p.Pence)
			}
		}
	}
	s, _ := business(4*wk, 5*wk, 51*wk).Schedule()
	if s.ReleasedPence != 10000 || len(s.Portions) != 3 || s.Portions[2].Pence != 10000 {
		t.Errorf("4+5: %+v", s)
	}
}

// §II: returns at the close of the 9th, 15th and 21st weeks, £300 free from
// the 12th; with a third in wages, £100 of it must be money (§IV).
func TestScheduleRows(t *testing.T) {
	t.Parallel()
	c := business(6*wk, 3*wk, 51*wk)
	c.WeeklyOutlayPence, c.WeeklyVariablePence = 10000, 3333
	s, _ := c.Schedule()
	for i, want := range []struct{ ret, released int64 }{{9, 0}, {15, 30000}, {21, 30000}} {
		r := s.Rows[i]
		if r.ReturnMinute != want.ret*wk || int64(r.ReleasedPence) != want.released {
			t.Errorf("row %d = %+v", i+1, r)
		}
	}
	if s.ReleasedMoneyMinimumPence != 9999 {
		t.Errorf("money minimum = %d", s.ReleasedMoneyMinimumPence)
	}
}

// §IV: circulation cut from three weeks to two releases £100 of the £900;
// prolonged to five it ties up £200 more.
func TestChangeCirculation(t *testing.T) {
	t.Parallel()
	c := business(6*wk, 3*wk, 51*wk)
	short, err := c.ChangeCirculation(2 * wk)
	if err != nil || short.NewTotalPence != 80000 || short.SetFreePence != 10000 || short.TiedUpPence != 0 {
		t.Fatalf("short = %+v, %v", short, err)
	}
	long, _ := c.ChangeCirculation(5 * wk)
	if long.TiedUpPence != 20000 || long.SetFreePence != 0 {
		t.Fatalf("long = %+v", long)
	}
	if _, err := c.ChangeCirculation(-1); !errors.Is(err, ErrBadCirculationCapital) {
		t.Errorf("err = %v", err)
	}
}
