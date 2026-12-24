package agent_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// R-6c9596: the value of labour-power has one magnitude. "daily value of
// labour-power is 3s., the value of the product of 6 working-hours".
func TestWageForm_ValueOfLabourPowerAgreesAtMELT(t *testing.T) {
	t.Parallel()
	wf := agent.WageForm{
		AgentID:          "5eed00000000000000190001",
		Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 100},
	}
	if err := wf.Validate(); !errors.Is(err, agent.ErrLabourPowerValueDisagrees) {
		t.Errorf("Validate() = %v, want ErrLabourPowerValueDisagrees", err)
	}
	wf.LabourPowerValue.NecessaryMinutes = 360
	if err := wf.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

// R-5661aa: paid labour is the labour-equivalent of the wage actually paid,
// the price of labour-power. "its price may ... rise to 4s. or fall to 2s."
func TestDecompose_FollowsPriceOfLabourPower(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		pence        agent.Pence
		paid, unpaid agent.LabourMinutes
	}{
		{"3s, at value", 36, 360, 360},
		{"4s, above value", 48, 480, 240},
		{"2s, below value", 24, 240, 480},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := agent.Decompose(agent.Wage{DailyPence: tc.pence, WorkingDayMinutes: 720})
			if got.PaidMinutes != tc.paid || got.UnpaidMinutes != tc.unpaid {
				t.Errorf("Decompose = %+v, want paid %d unpaid %d", got, tc.paid, tc.unpaid)
			}
		})
	}
}

func TestWageForm_WageAboveDaysProductRefused(t *testing.T) {
	t.Parallel()
	wf := agent.WageForm{
		AgentID:          "5eed00000000000000190001",
		Wage:             agent.Wage{DailyPence: 73, WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
	}
	if err := wf.Validate(); !errors.Is(err, agent.ErrWageExceedsWorkingDay) {
		t.Errorf("Validate() = %v, want ErrWageExceedsWorkingDay", err)
	}
}

// R-fe6771: the whole of a 7½-hour day appears as paid.
func TestAppearance_WholeDayAppearsPaid(t *testing.T) {
	t.Parallel()
	got := agent.Appearance(agent.Wage{DailyPence: 36, WorkingDayMinutes: 450})
	if got.PaidMinutes != 450 || got.UnpaidMinutes != 0 {
		t.Errorf("Appearance = %+v, want 450 paid, 0 unpaid", got)
	}
}

// R-e98b6d: the repricing is "purely nominal": 3s. a day stays 3s. even when
// 144 farthings do not divide by the new output of 30 pieces.
func TestRepricePieceWage_DayWageHeldWhenNotDivisible(t *testing.T) {
	t.Parallel()
	base := agent.PieceWage{PriceFarthings: 6, NormalOutput: 24}
	got := agent.RepricePoint(base, 1.25)
	if got.NormalOutput != 30 || got.DailyWageFarthings != 144 || got.PriceFarthings != 4 {
		t.Errorf("RepricePoint = %+v, want 30 pieces, 144f a day, 4f whole price", got)
	}
}

// R-b4b7cf: a settlement sent twice closes each leg once.
func TestExchangeSettlement_LegIDsAreStable(t *testing.T) {
	t.Parallel()
	s := agent.ExchangeSettlement{ExchangeID: "ex1", GiverID: "a", ReceiverID: "b", GiverCommodityID: "linen", ReceiverCommodityID: "coat", RealisedValue: 1200}
	g1, r1 := s.Legs()
	g2, r2 := s.Legs()
	if g1.ID.IsZero() || g1.ID != g2.ID || r1.ID != r2.ID || g1.ID == r1.ID || len(g1.ID) != 24 {
		t.Errorf("leg ids not stable and distinct: %q %q %q %q", g1.ID, g2.ID, r1.ID, r2.ID)
	}
}

// A worker's value of labour-power need not be a whole number of pence: the
// money statement may differ from the labour-time by less than one penny.
func TestWageForm_Validate_SubPennyRemainder(t *testing.T) {
	t.Parallel()
	wf := agent.WageForm{
		AgentID:          "a",
		Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 365},
	}
	if err := wf.Validate(); err != nil {
		t.Errorf("365 min against 36d: %v", err)
	}
	wf.LabourPowerValue.NecessaryMinutes = 370
	if err := wf.Validate(); !errors.Is(err, agent.ErrLabourPowerValueDisagrees) {
		t.Errorf("370 min against 36d: %v, want ErrLabourPowerValueDisagrees", err)
	}
}
