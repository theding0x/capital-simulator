package valorisation

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/turnover"
)

func TestMulDivHalfUp(t *testing.T) {
	t.Parallel()
	if got := mulDivHalfUp(144_000, 41_667, 10_000); got != 600_005 {
		t.Errorf("locomotive v = %d, want 600005", got)
	}
	if got := mulDivHalfUp(math.MaxInt64, math.MaxInt64, 10_000); got != math.MaxInt64 {
		t.Errorf("overflow should saturate, got %d", got)
	}
	if got := mulDivHalfUp(-1, 5, 10); got != 0 {
		t.Errorf("negative operand = %d, want 0", got)
	}
	// The bound keeps the first product exact: the largest advance at a
	// one-minute period on the calendar year.
	n, _ := turnover.NumberBP(turnover.CalendarYear, 1)
	if got := mulDivHalfUp(int64(MaxAdvancePence), n, 10_000); got != int64(MaxAdvancePence)*n/10_000 {
		t.Errorf("bounded product = %d", got)
	}
}

func TestImpliedYear(t *testing.T) {
	t.Parallel()
	a := VariableCapitalAdvance{TurnoverPeriodMinutes: 50_400, TurnoversPerYearBasisPoints: 100_000}
	if y, ok := a.ImpliedYear(); !ok || y != turnover.MarxYear {
		t.Errorf("Capital A: %v, %v", y, ok)
	}
	a.TurnoversPerYearBasisPoints = 104_286
	if y, ok := a.ImpliedYear(); !ok || y != turnover.CalendarYear {
		t.Errorf("calendar: %v, %v", y, ok)
	}
	a.TurnoversPerYearBasisPoints = 12_345
	if _, ok := a.ImpliedYear(); ok {
		t.Error("an n neither year gives should not imply one")
	}
}
