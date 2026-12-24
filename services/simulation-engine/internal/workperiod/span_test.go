package workperiod_test

import (
	"errors"
	"testing"

	wp "github.com/theding0x/capital-simulator/services/simulation-engine/internal/workperiod"
)

// Ch. 13: "the time of production is here longer than the labour-time". Winter
// grain has 10 working-days in a year's span, so the Ch. 12 floor is measured
// against the span, not the days of labour (#598, R-9c991c).
func TestCheckNaturalFloor_UsesProductionSpan(t *testing.T) {
	t.Parallel()
	corn := wp.WorkingPeriod{
		IndustrialCapitalID: "farm", CommodityID: "corn", WorkingDayCount: 10,
		ProductionDaysCount: 365, Mode: wp.ModeConnected, WorkingDayLengthMinutes: 600,
	}
	if err := corn.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := wp.CheckNaturalFloor(corn, 365); err != nil {
		t.Errorf("10 labour-days in a 365-day span = %v, want nil", err)
	}
	corn.ProductionDaysCount = 200
	var premature *wp.PrematureDeliveryError
	if err := wp.CheckNaturalFloor(corn, 365); !errors.As(err, &premature) || premature.ShortfallDays() != 165 {
		t.Errorf("200-day span = %v, want a shortfall of 165", err)
	}
	corn.ProductionDaysCount = 9
	if err := corn.Validate(); !errors.Is(err, wp.ErrProductionSpanTooShort) {
		t.Errorf("span shorter than the labour-days = %v, want ErrProductionSpanTooShort", err)
	}
}
