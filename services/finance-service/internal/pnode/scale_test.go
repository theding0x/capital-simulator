package pnode

import "testing"

// The seam converts by the engine's named scale (#596, R-21319f): £78 is 7,800
// decimal pence whether the engine reckons 100 or 240 pence to the pound.
func TestFromScale(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, perPound, want int64 }{
		{7800, simulationPencePerPound, 7800},
		{18720, 240, 7800},
		{1, 240, 0},
		{2, 240, 1},
	} {
		if got := fromScale(tc.amount, tc.perPound); int64(got) != tc.want {
			t.Errorf("fromScale(%d, %d) = %d, want %d", tc.amount, tc.perPound, got, tc.want)
		}
	}
}
