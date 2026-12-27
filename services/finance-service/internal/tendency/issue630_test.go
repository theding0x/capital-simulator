package tendency

import "testing"

// R-4260a6 / R-efae76: s = s′·v rounds half up.
func TestLawSurplusValue_RoundsHalfUp(t *testing.T) {
	t.Parallel()
	if got := ComputeFallingProfitRateLaw(100, 100, 6667).SurplusValue; got != 67 {
		t.Errorf("law s = %d, want 67", got)
	}
	tr := BuildCompositionTrajectory("x", 6667, [][2]int64{{100, 100}})
	if got := tr.Periods[0].SurplusValue; got != 67 {
		t.Errorf("trajectory s = %d, want 67", got)
	}
}
