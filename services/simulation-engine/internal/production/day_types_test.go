package production_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/production"
)

// The parts of the working day are the shared types, not a local family
// (#598, R-ae684a). Assigning between them needs no conversion.
func TestWorkingDayParts_AreTheSharedTypes(t *testing.T) {
	t.Parallel()
	var n value.NecessaryLabour = production.NecessaryLabour(360)
	var s value.SurplusLabour = production.SurplusLabour(360)
	if got := (value.DayPartition{Necessary: n, Surplus: s}).Total(); got != 720 {
		t.Fatalf("total = %d, want 720", got)
	}
}
