package circulation

import (
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/pkg/turnover"
)

// The nanosecond record converts to simulation-engine's minutes (#526,
// R-824d76): Marx's India voyage, four months out and four back.
func TestTurnoverTime_Minutes(t *testing.T) {
	t.Parallel()
	month := int64(30 * 24 * time.Hour)
	tt := TurnoverTime{
		Production:  ProductionTime{LabourTimeNanos: int64(29 * time.Second)},
		Circulation: CirculationTime{SellingTimeNanos: 4 * month, BuyingTimeNanos: 4 * month},
	}
	got := tt.Minutes()
	if got.Production != 0 || got.Circulation != 345_600 || got.Total != 345_600 {
		t.Errorf("minutes = %+v", got)
	}
	n, err := tt.TurnoverNumberBP(turnover.MarxYear)
	if err != nil || n != 14_583 { // 504000/345600 = 1.4583…
		t.Errorf("n = %d, %v; want 14583", n, err)
	}
	if _, err := (TurnoverTime{}).TurnoverNumberBP(turnover.CalendarYear); err == nil {
		t.Error("an empty record has no turnover number")
	}
}
