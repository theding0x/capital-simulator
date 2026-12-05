package agent_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// § core example from Ch. 19:
// "daily value of labour-power is 3s., the value of the product of 6
// working-hours; working-day is 12 hours"
// → DailyPence = 36 (3 shillings), NecessaryMinutes = 360 (6 h),
//   WorkingDayMinutes = 720.

func TestHourlyWage(t *testing.T) {
	t.Parallel()

	t.Run("standard fixture 3s/12h = 36/12 pence per hour", func(t *testing.T) {
		t.Parallel()
		w := agent.Wage{DailyPence: 36, WorkingDayMinutes: 720}
		got := agent.HourlyWage(w)
		if got.Numerator != 36 || got.Denominator != 12 {
			t.Fatalf("HourlyWage = %d/%d, want 36/12", got.Numerator, got.Denominator)
		}
	})

	t.Run("price falls: 2s/12h = 24/12 pence per hour", func(t *testing.T) {
		t.Parallel()
		// "value of labour-power may vary from 3 to 2 shillings"
		w := agent.Wage{DailyPence: 24, WorkingDayMinutes: 720}
		got := agent.HourlyWage(w)
		if got.Numerator != 24 || got.Denominator != 12 {
			t.Fatalf("HourlyWage = %d/%d, want 24/12", got.Numerator, got.Denominator)
		}
	})

	// #526 (R-eed482): a 7½-hour day was floored to whole pence per hour
	// while ComputeHourlyPrice kept the fraction; the two now agree.
	t.Run("part-hour day agrees with ComputeHourlyPrice", func(t *testing.T) {
		t.Parallel()
		w := agent.Wage{DailyPence: 36, WorkingDayMinutes: 450}
		got := agent.HourlyWage(w)
		want := agent.ComputeHourlyPrice(agent.DailyLabourPowerValue{Pence: 36}, agent.WorkingDayMinutes{Minutes: 450})
		if got != want {
			t.Fatalf("HourlyWage = %+v, want %+v", got, want)
		}
		if got.Numerator*450 != 36*60*got.Denominator {
			t.Fatalf("HourlyWage = %d/%d is not 36d over 7½ hours", got.Numerator, got.Denominator)
		}
	})

	t.Run("zero working hours returns the zero fraction", func(t *testing.T) {
		t.Parallel()
		w := agent.Wage{DailyPence: 36, WorkingDayMinutes: 0}
		if got := agent.HourlyWage(w); got != (agent.HourlyPriceOfLabour{}) {
			t.Fatalf("HourlyWage = %+v, want zero", got)
		}
	})
}

func TestDecompose(t *testing.T) {
	t.Parallel()

	lpv := agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360}
	w := agent.Wage{DailyPence: 36, WorkingDayMinutes: 720}

	t.Run("paid minutes equal necessary labour", func(t *testing.T) {
		t.Parallel()
		d := agent.Decompose(w, lpv)
		if d.PaidMinutes != lpv.NecessaryMinutes {
			t.Fatalf("PaidMinutes = %d, want %d", d.PaidMinutes, lpv.NecessaryMinutes)
		}
	})

	t.Run("decomposition covers full working day", func(t *testing.T) {
		t.Parallel()
		d := agent.Decompose(w, lpv)
		total := w.WorkingDayMinutes
		if d.PaidMinutes+d.UnpaidMinutes != total {
			t.Fatalf("PaidMinutes(%d) + UnpaidMinutes(%d) = %d, want %d",
				d.PaidMinutes, d.UnpaidMinutes, d.PaidMinutes+d.UnpaidMinutes, total)
		}
	})

	t.Run("standard fixture 6h paid 6h unpaid", func(t *testing.T) {
		t.Parallel()
		d := agent.Decompose(w, lpv)
		if d.PaidMinutes != 360 || d.UnpaidMinutes != 360 {
			t.Fatalf("Decompose = {%d, %d}, want {360, 360}", d.PaidMinutes, d.UnpaidMinutes)
		}
	})

	t.Run("wage rises lpv unchanged decomposition unchanged", func(t *testing.T) {
		t.Parallel()
		wRise := agent.Wage{DailyPence: 48, WorkingDayMinutes: 720}
		d := agent.Decompose(wRise, lpv)
		if d.PaidMinutes != 360 {
			t.Fatalf("PaidMinutes = %d, want 360", d.PaidMinutes)
		}
	})
}

func TestAppearance(t *testing.T) {
	t.Parallel()

	w := agent.Wage{DailyPence: 36, WorkingDayMinutes: 720}

	t.Run("all hours appear paid zero unpaid", func(t *testing.T) {
		t.Parallel()
		a := agent.Appearance(w)
		if a.PaidHours != 12 || a.UnpaidHours != 0 {
			t.Fatalf("Appearance = {%d, %d}, want {12, 0}", a.PaidHours, a.UnpaidHours)
		}
	})
}

func TestWageForm_Validate(t *testing.T) {
	t.Parallel()

	valid := agent.WageForm{
		AgentID:          agent.AgentID("abc123"),
		Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
	}

	t.Run("valid wage form", func(t *testing.T) {
		t.Parallel()
		if err := valid.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("missing agent_id", func(t *testing.T) {
		t.Parallel()
		wf := valid
		wf.AgentID = ""
		if err := wf.Validate(); err == nil {
			t.Fatal("expected error for empty agent_id")
		}
	})

	t.Run("zero daily_pence", func(t *testing.T) {
		t.Parallel()
		wf := valid
		wf.Wage.DailyPence = 0
		if err := wf.Validate(); err == nil {
			t.Fatal("expected error for zero daily_pence")
		}
	})

	t.Run("zero working_day_minutes", func(t *testing.T) {
		t.Parallel()
		wf := valid
		wf.Wage.WorkingDayMinutes = 0
		if err := wf.Validate(); err == nil {
			t.Fatal("expected error for zero working_day_minutes")
		}
	})

	t.Run("zero necessary_minutes", func(t *testing.T) {
		t.Parallel()
		wf := valid
		wf.LabourPowerValue.NecessaryMinutes = 0
		if err := wf.Validate(); err == nil {
			t.Fatal("expected error for zero necessary_minutes")
		}
	})
}

// TestWageForm_NecessaryExceedsWorkingDay covers issue #526 (R-0e46bf):
// UnpaidMinutes = WorkingDayMinutes − NecessaryMinutes, so a form whose
// necessary labour exceeds the working day decomposes into negative unpaid
// labour. Ch. 19's own fixture (3s. = 6 hours' value, 12-hour day) is valid;
// a 5-hour day against 6 hours of necessary labour is not: the wage would
// pay for labour the worker never performed. A day exactly equal to the
// necessary labour (no surplus) is admissible.
func TestWageForm_NecessaryExceedsWorkingDay(t *testing.T) {
	t.Parallel()
	mk := func(dayMinutes agent.LabourMinutes) agent.WageForm {
		return agent.WageForm{
			AgentID:          "5eed000000000000001900ff",
			Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: dayMinutes},
			LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
		}
	}
	if err := mk(720).Validate(); err != nil {
		t.Fatalf("Ch. 19 fixture rejected: %v", err)
	}
	if err := mk(360).Validate(); err != nil {
		t.Fatalf("day equal to necessary labour rejected: %v", err)
	}
	if err := mk(300).Validate(); !errors.Is(err, agent.ErrNecessaryExceedsWorkingDay) {
		t.Fatalf("expected ErrNecessaryExceedsWorkingDay, got %v", err)
	}
}

// A daily wage above MaxDailyPence would overflow the hourly fraction and
// the ×4 conversion to farthings (#526).
func TestWageFormValidate_DailyPenceBound(t *testing.T) {
	t.Parallel()
	wf := agent.WageForm{
		AgentID:          "5eed00000000000000190001",
		Wage:             agent.Wage{DailyPence: agent.Pence(agent.MaxDailyPence + 1), WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
	}
	if err := wf.Validate(); !errors.Is(err, agent.ErrDailyPenceTooLarge) {
		t.Errorf("Validate() = %v, want ErrDailyPenceTooLarge", err)
	}
}
