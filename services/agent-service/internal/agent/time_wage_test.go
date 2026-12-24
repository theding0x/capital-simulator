package agent_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// § unit measure: daily value 3s. (36p), 12-hour day (720 min) → price of 1 hour = 36/12 = 3d.
func TestComputeHourlyPrice_12Hour(t *testing.T) {
	t.Parallel()

	hp := agent.ComputeHourlyPrice(
		agent.DailyLabourPowerValue{Pence: 36},
		agent.WorkingDayMinutes{Minutes: 720},
	)
	if hp.Numerator != 36 {
		t.Errorf("numerator = %d, want 36", hp.Numerator)
	}
	if hp.Denominator != 12 {
		t.Errorf("denominator = %d, want 12", hp.Denominator)
	}
	if hp.AsFloat() != 3.0 {
		t.Errorf("as_float = %f, want 3.0", hp.AsFloat())
	}
}

// § 10-hour day: daily value 3s. (36p), 10 hours (600 min) → price = 36/10 = 3.6d (stored exact).
func TestComputeHourlyPrice_10Hour(t *testing.T) {
	t.Parallel()

	hp := agent.ComputeHourlyPrice(
		agent.DailyLabourPowerValue{Pence: 36},
		agent.WorkingDayMinutes{Minutes: 600},
	)
	if hp.Numerator != 36 || hp.Denominator != 10 {
		t.Errorf("fraction = %d/%d, want 36/10", hp.Numerator, hp.Denominator)
	}
	const want = 3.6
	if got := hp.AsFloat(); got != want {
		t.Errorf("as_float = %f, want %f", got, want)
	}
}

// § 15-hour day: daily value 3s. (36p), 15 hours (900 min) → price = 36/15 = 2.4d.
func TestComputeHourlyPrice_15Hour(t *testing.T) {
	t.Parallel()

	hp := agent.ComputeHourlyPrice(
		agent.DailyLabourPowerValue{Pence: 36},
		agent.WorkingDayMinutes{Minutes: 900},
	)
	if hp.Numerator != 36 || hp.Denominator != 15 {
		t.Errorf("fraction = %d/%d, want 36/15", hp.Numerator, hp.Denominator)
	}
	const want = 2.4
	if got := hp.AsFloat(); got != want {
		t.Errorf("as_float = %f, want %f", got, want)
	}
}

// Invariant: hourly price falls when the working day lengthens with unchanged daily value.
func TestComputeHourlyPrice_LongerDayLowersPrice(t *testing.T) {
	t.Parallel()

	v := agent.DailyLabourPowerValue{Pence: 36}
	short := agent.ComputeHourlyPrice(v, agent.WorkingDayMinutes{Minutes: 600})
	long := agent.ComputeHourlyPrice(v, agent.WorkingDayMinutes{Minutes: 720})

	if short.AsFloat() <= long.AsFloat() {
		t.Errorf("10h price (%f) should exceed 12h price (%f)", short.AsFloat(), long.AsFloat())
	}
}

// Invariant: fraction is stored exactly — numerator = daily pence, denominator = hours.
func TestComputeHourlyPrice_FractionIsExact(t *testing.T) {
	t.Parallel()

	v := agent.DailyLabourPowerValue{Pence: 36}
	m := agent.WorkingDayMinutes{Minutes: 720}
	hp := agent.ComputeHourlyPrice(v, m)

	if hp.Numerator != v.Pence {
		t.Errorf("numerator = %d, want %d", hp.Numerator, v.Pence)
	}
	if hp.Denominator != int64(m.Minutes)/60 {
		t.Errorf("denominator = %d, want %d", hp.Denominator, int64(m.Minutes)/60)
	}
}

// § nominal wage stable: 12h at 36p → total = 36p (no overtime).
func TestComputeSessionWage_NoOvertime(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		MinutesEmployed:       720,
		OvertimeHours:         agent.OvertimeHours{Hours: 0},
		OvertimeRatePence:     agent.OvertimeRatePence{Pence: 0},
		WagePeriod:            agent.WagePeriodDaily,
	}
	wage := agent.ComputeSessionWage(s)
	if wage.Pence != 36 {
		t.Errorf("nominal_wage = %d, want 36", wage.Pence)
	}
}

// § overtime: 12-hour normal day at 3d/h; 2 overtime hours at 4d → total = 36 + 8 = 44p.
func TestComputeSessionWage_WithOvertime(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		MinutesEmployed:       720,
		OvertimeHours:         agent.OvertimeHours{Hours: 2},
		OvertimeRatePence:     agent.OvertimeRatePence{Pence: 4},
		WagePeriod:            agent.WagePeriodDaily,
	}
	wage := agent.ComputeSessionWage(s)
	if wage.Pence != 44 {
		t.Errorf("nominal_wage = %d, want 44 (36 + 2×4)", wage.Pence)
	}
}

// § "If, e.g., the habitual working-day is 10 hours and the daily value of the
// labour-power 3s., the price of the working-hour is 3 3/5d. … Daily or weekly
// wages remain, despite all this, unchanged." A 10-hour day at 3s. pays 36d.,
// not the 30d. produced by flooring 3 3/5d. to 3d. and multiplying back (#523).
func TestComputeSessionWage_TenHourDayPaysDailyValue(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 600},
		MinutesEmployed:       600,
		WagePeriod:            agent.WagePeriodDaily,
	}
	if got := agent.ComputeSessionWage(s).Pence; got != 36 {
		t.Errorf("nominal_wage = %d, want 36 (3s. for the 10-hour day)", got)
	}
}

// Invariant: a labourer employed for exactly the normal day earns the daily
// value of labour-power whatever that day's length, so lengthening the day lowers only
// the hourly price (36/10 → 36/12 → 36/15), never the daily wage.
func TestComputeSessionWage_NominalWageIndependentOfDayLength(t *testing.T) {
	t.Parallel()

	for _, minutes := range []agent.LabourMinutes{600, 630, 720, 900} {
		s := agent.WorkingSession{
			AgentID:               "worker1",
			DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
			WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: minutes},
			MinutesEmployed:       minutes,
			WagePeriod:            agent.WagePeriodDaily,
		}
		if got := agent.ComputeSessionWage(s).Pence; got != 36 {
			t.Errorf("minutes=%d: nominal_wage = %d, want 36", minutes, got)
		}
	}
}

// § overtime on the non-divisible day: 10-hour normal day at 3s. plus 2
// overtime hours at 4d. → 36 + 8 = 44d.
func TestComputeSessionWage_TenHourDayWithOvertime(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 600},
		MinutesEmployed:       600,
		OvertimeHours:         agent.OvertimeHours{Hours: 2},
		OvertimeRatePence:     agent.OvertimeRatePence{Pence: 4},
		WagePeriod:            agent.WagePeriodDaily,
	}
	if got := agent.ComputeSessionWage(s).Pence; got != 44 {
		t.Errorf("nominal_wage = %d, want 44 (36 + 2×4)", got)
	}
}

// Boundary: a positive session shorter than one hour passes Validate, so the
// wage computation must not divide by its zero whole-hour count.
func TestComputeSessionWage_SubHourSessionDoesNotPanic(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 30},
		MinutesEmployed:       30,
		WagePeriod:            agent.WagePeriodDaily,
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if got := agent.ComputeSessionWage(s).Pence; got != 36 {
		t.Errorf("nominal_wage = %d, want 36", got)
	}
}

// Validate rejects zero agent_id.
func TestWorkingSession_Validate_MissingAgentID(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		MinutesEmployed:       720,
		WagePeriod:            agent.WagePeriodDaily,
	}
	if err := s.Validate(); err == nil {
		t.Error("expected validation error for empty agent_id")
	}
}

// Validate rejects invalid wage_period.
func TestWorkingSession_Validate_InvalidPeriod(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		MinutesEmployed:       720,
		WagePeriod:            agent.WagePeriod("monthly"),
	}
	if err := s.Validate(); err == nil {
		t.Error("expected validation error for invalid wage_period")
	}
}

// Validate accepts weekly period.
func TestWorkingSession_Validate_WeeklyPeriod(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		MinutesEmployed:       720,
		OvertimeHours:         agent.OvertimeHours{Hours: 0},
		OvertimeRatePence:     agent.OvertimeRatePence{Pence: 0},
		WagePeriod:            agent.WagePeriodWeekly,
	}
	if err := s.Validate(); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

// HourlyPriceOfLabour.AsFloat returns 0 for zero denominator.
func TestHourlyPriceOfLabour_AsFloat_ZeroDenominator(t *testing.T) {
	t.Parallel()

	hp := agent.HourlyPriceOfLabour{Numerator: 36, Denominator: 0}
	if hp.AsFloat() != 0 {
		t.Errorf("as_float = %f, want 0 for zero denominator", hp.AsFloat())
	}
}

// TestComputeHourlyPrice_FractionalHourDay covers issue #526 (R-900e25): the
// denominator used to be Minutes/60, truncated to whole hours, so a 9½-hour
// day (570 min) at 3s. priced the hour at 36/9 = 4d. instead of
// 36 ÷ 9½ = 72/19 ≈ 3.79d. — the day's last half-hour vanished from the
// fraction that is supposed to show how a longer day cheapens the hour.
func TestComputeHourlyPrice_FractionalHourDay(t *testing.T) {
	t.Parallel()
	hp := agent.ComputeHourlyPrice(
		agent.DailyLabourPowerValue{Pence: 36},
		agent.WorkingDayMinutes{Minutes: 570},
	)
	if hp.Numerator != 72 || hp.Denominator != 19 {
		t.Fatalf("fraction = %d/%d, want 72/19", hp.Numerator, hp.Denominator)
	}
	// 9½ hours lies between 9 and 10, so the price must too.
	nine := agent.ComputeHourlyPrice(agent.DailyLabourPowerValue{Pence: 36}, agent.WorkingDayMinutes{Minutes: 540})
	ten := agent.ComputeHourlyPrice(agent.DailyLabourPowerValue{Pence: 36}, agent.WorkingDayMinutes{Minutes: 600})
	if !(hp.AsFloat() < nine.AsFloat() && hp.AsFloat() > ten.AsFloat()) {
		t.Fatalf("9½h price %f not between 10h %f and 9h %f", hp.AsFloat(), ten.AsFloat(), nine.AsFloat())
	}
}

// TestComputeHourlyPrice_UnderAnHour covers the other half of R-900e25: a
// session shorter than 60 minutes had denominator 0, so the fraction was
// undefined and AsFloat silently returned 0. A 45-minute stint at 3s. a day
// prices the hour at 36 ÷ ¾ = 48d.
func TestComputeHourlyPrice_UnderAnHour(t *testing.T) {
	t.Parallel()
	hp := agent.ComputeHourlyPrice(
		agent.DailyLabourPowerValue{Pence: 36},
		agent.WorkingDayMinutes{Minutes: 45},
	)
	if hp.Denominator == 0 {
		t.Fatal("denominator is zero for a 45-minute session")
	}
	if got := hp.AsFloat(); got != 48 {
		t.Fatalf("as_float = %f, want 48", got)
	}
}

// TestComputeHourlyPrice_StrictlyDecreasing checks the Ch. 20 law minute by
// minute: with the daily value fixed, every lengthening of the day — not
// only whole-hour steps — lowers the price of an hour.
func TestComputeHourlyPrice_StrictlyDecreasing(t *testing.T) {
	t.Parallel()
	v := agent.DailyLabourPowerValue{Pence: 36}
	prev := agent.ComputeHourlyPrice(v, agent.WorkingDayMinutes{Minutes: 1})
	for m := agent.LabourMinutes(2); m <= 18*60; m++ {
		hp := agent.ComputeHourlyPrice(v, agent.WorkingDayMinutes{Minutes: m})
		// a/b < c/d  ⇔  a·d < c·b for positive denominators.
		if hp.Numerator*prev.Denominator >= prev.Numerator*hp.Denominator {
			t.Fatalf("price did not fall from %d to %d minutes: %d/%d vs %d/%d",
				m-1, m, prev.Numerator, prev.Denominator, hp.Numerator, hp.Denominator)
		}
		prev = hp
	}
}

// TestWorkingSession_DailyPenceBound keeps ComputeHourlyPrice's numerator
// (pence × up to 60) inside int64: a session above MaxDailyPence is refused.
func TestWorkingSession_DailyPenceBound(t *testing.T) {
	t.Parallel()
	s := agent.WorkingSession{
		AgentID:               "5eed000000000000001900ff",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: agent.MaxDailyPence + 1},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 7},
		MinutesEmployed:       7,
		WagePeriod:            agent.WagePeriodDaily,
	}
	if err := s.Validate(); !errors.Is(err, agent.ErrDailyPenceTooLarge) {
		t.Fatalf("expected ErrDailyPenceTooLarge, got %v", err)
	}
	s.DailyLabourPowerValue.Pence = agent.MaxDailyPence
	if err := s.Validate(); err != nil {
		t.Fatalf("MaxDailyPence rejected: %v", err)
	}
	if hp := agent.ComputeHourlyPrice(s.DailyLabourPowerValue, s.WorkingDayMinutes); hp.Numerator <= 0 {
		t.Fatalf("numerator overflowed: %d", hp.Numerator)
	}
}

// § "If, e.g., the working-day is 10 hours, and the daily value of labour-power
// 3 shillings … If the labourer … works 12 hours, the price of labour remaining
// the same, his daily wage now rises to 3 shillings 7 1/5 d." (43 1/5d.), and
// with a 12-hour normal day "only 6 or 8 hours … only 2s. or 1s. 6d." (#594).
func TestComputeSessionWage_FollowsMinutesEmployed(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name             string
		normal, employed agent.LabourMinutes
		exactNum, exactD int64
		pence            int64
	}{
		{"10h price, 12h worked: 43 1/5d", 600, 720, 216, 5, 43},
		{"12h price, 8h worked: 2s", 720, 480, 24, 1, 24},
		{"12h price, 6h worked: 1s 6d", 720, 360, 18, 1, 18},
		{"not employed", 720, 0, 0, 1, 0},
		{"half penny rounds up", 720, 30, 3, 2, 2},
		{"below half rounds down", 600, 605, 363, 10, 36},
	}
	for _, tc := range cases {
		s := agent.WorkingSession{
			AgentID:               "worker1",
			DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
			WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: tc.normal},
			MinutesEmployed:       tc.employed,
			WagePeriod:            agent.WagePeriodDaily,
		}
		if err := s.Validate(); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		exact := agent.ComputeOrdinaryPay(s)
		if exact.Numerator != tc.exactNum || exact.Denominator != tc.exactD {
			t.Errorf("%s: exact = %d/%d, want %d/%d", tc.name, exact.Numerator, exact.Denominator, tc.exactNum, tc.exactD)
		}
		if got := agent.ComputeSessionWage(s).Pence; got != tc.pence {
			t.Errorf("%s: wage = %d, want %d", tc.name, got, tc.pence)
		}
	}
}

// Overtime begins where the normal day ends, so it cannot be combined with
// ordinary-rate time that falls short of, or runs past, the normal day.
func TestWorkingSession_Validate_OvertimeNeedsFullNormalDay(t *testing.T) {
	t.Parallel()

	s := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		OvertimeHours:         agent.OvertimeHours{Hours: 1},
		OvertimeRatePence:     agent.OvertimeRatePence{Pence: 4},
		WagePeriod:            agent.WagePeriodDaily,
	}
	for _, employed := range []agent.LabourMinutes{480, 780} {
		s.MinutesEmployed = employed
		if err := s.Validate(); !errors.Is(err, agent.ErrOvertimeOutsideNormalDay) {
			t.Errorf("employed=%d: got %v, want ErrOvertimeOutsideNormalDay", employed, err)
		}
	}
}

// The minute, hour and rate bounds keep the wage arithmetic inside int64.
func TestWorkingSession_Validate_Bounds(t *testing.T) {
	t.Parallel()

	base := agent.WorkingSession{
		AgentID:               "worker1",
		DailyLabourPowerValue: agent.DailyLabourPowerValue{Pence: 36},
		WorkingDayMinutes:     agent.WorkingDayMinutes{Minutes: 720},
		MinutesEmployed:       720,
		WagePeriod:            agent.WagePeriodDaily,
	}
	for name, mutate := range map[string]func(*agent.WorkingSession){
		"negative employed":       func(s *agent.WorkingSession) { s.MinutesEmployed = -1 },
		"employed over a week":    func(s *agent.WorkingSession) { s.MinutesEmployed = agent.MaxSessionMinutes + 1 },
		"normal day over a week":  func(s *agent.WorkingSession) { s.WorkingDayMinutes.Minutes = agent.MaxSessionMinutes + 1 },
		"overtime over a week":    func(s *agent.WorkingSession) { s.OvertimeHours.Hours = agent.MaxSessionMinutes/60 + 1 },
		"overtime rate too large": func(s *agent.WorkingSession) { s.OvertimeRatePence.Pence = agent.MaxDailyPence + 1 },
	} {
		s := base
		mutate(&s)
		if err := s.Validate(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	top := base
	top.DailyLabourPowerValue.Pence = agent.MaxDailyPence
	top.WorkingDayMinutes.Minutes = 1
	top.MinutesEmployed = agent.MaxSessionMinutes
	if err := top.Validate(); err != nil {
		t.Fatalf("extreme but valid session rejected: %v", err)
	}
	if got := agent.ComputeSessionWage(top).Pence; got != agent.MaxDailyPence*agent.MaxSessionMinutes {
		t.Fatalf("wage overflowed: %d", got)
	}
}

// A wage near the top of the range is compressed without wrapping int64.
func TestReserveArmyPressure_LargeWageDoesNotOverflow(t *testing.T) {
	t.Parallel()
	p := agent.ReserveArmyPressure{Magnitude: 1, WorkforceTotal: 2}
	nominal := int64(agent.MaxDailyPence) * agent.MaxSessionMinutes
	if got, want := p.CompressPence(nominal), nominal/2+nominal%2; got != want {
		t.Fatalf("compressed = %d, want %d", got, want)
	}
}
