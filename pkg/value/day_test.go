package value_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
)

// The working day of Vol. I Ch. 9: six hours necessary, six surplus.
func TestSplitDay(t *testing.T) {
	t.Parallel()
	p := value.SplitDay(720, 360)
	if p.Surplus != 360 || p.Total() != 720 || !p.Partitions(720) {
		t.Errorf("SplitDay(720, 360) = %+v", p)
	}
	if p.Partitions(721) {
		t.Error("Partitions(721) = true, want false")
	}
}

func TestAtProductivity(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		v      value.LabourMinutes
		factor float64
		want   value.LabourMinutes
	}{
		{1000, 1.5, 667}, // rounded, never truncated
		{600, 2, 300},
		{4, 4.0 / 3.0, 3},
		{600, 0, 600}, // a non-positive factor changes nothing
	} {
		if got := value.AtProductivity(tt.v, tt.factor); got != tt.want {
			t.Errorf("AtProductivity(%d, %v) = %d, want %d", tt.v, tt.factor, got, tt.want)
		}
	}
}
