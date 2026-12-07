package circulation_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// #526, R-60a603: the labour leg of M—C is the money-form of the v that the
// agent-service purchase advanced. Mary's day at 3s. is 360 labour-minutes;
// at the MELT (£1 = 2,400 min) and this package's 100 pence to the £, that is
// 15 pence — 3s. exactly.
func TestLabourLegFromPurchase_MarysDay(t *testing.T) {
	t.Parallel()
	leg := circulation.LabourLegFromPurchase("5eed00000000000000060020", value.VariableCapital(360), 12)
	if leg.Amount != 15 || leg.LabourPowerHours != 12 {
		t.Fatalf("leg = %+v; want amount 15, hours 12", leg)
	}
	if leg.LabourPowerPurchaseID != "5eed00000000000000060020" || leg.VariableMinutes != 360 {
		t.Fatalf("leg source = %q, %d; want the purchase id and 360", leg.LabourPowerPurchaseID, leg.VariableMinutes)
	}
	if got := leg.Amount.Canonical(); got != 36 {
		t.Fatalf("canonical = %d, want 36d.", got)
	}
}

// A week of six days is 18s. = 90 pence; a v that is not a whole penny rounds
// half-up (100 min = 4.17 pence → 4), and VariableMinutes keeps it exact.
func TestLabourLegFromPurchase_Rounding(t *testing.T) {
	t.Parallel()
	if got := circulation.LabourLegFromPurchase("p", 2160, 72).Amount; got != 90 {
		t.Errorf("week = %d, want 90", got)
	}
	leg := circulation.LabourLegFromPurchase("p", 100, 1)
	if leg.Amount != 4 || leg.VariableMinutes != 100 {
		t.Errorf("100 min = %d pence (%d min kept), want 4 and 100", leg.Amount, leg.VariableMinutes)
	}
	if got := circulation.LabourLegFromPurchase("p", 12, 1).Amount; got != 1 {
		t.Errorf("12 min (half a penny) = %d, want 1", got)
	}
}
