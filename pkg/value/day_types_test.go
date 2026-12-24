package value_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
)

// The two parts of the day are distinct types, declared here and nowhere else.
func TestDayPartition_NamedParts(t *testing.T) {
	t.Parallel()
	n, s := value.NecessaryLabour(360), value.SurplusLabour(360)
	p := value.DayPartition{Necessary: n, Surplus: s}
	if p.Total() != 720 {
		t.Fatalf("total = %d, want 720", p.Total())
	}
}
