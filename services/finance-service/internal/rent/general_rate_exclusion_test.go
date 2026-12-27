package rent

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// The chapter's own example: industrial capital 85c + 15v, agricultural
// 75c + 25v, s′ = 100%.
func ch45Industry() []avgprofit.ProductionSphere {
	return []avgprofit.ProductionSphere{avgprofit.ComputeProductionSphere("industry", 100, 15, 10000)}
}

func TestGeneralRateExclusion(t *testing.T) {
	t.Parallel()
	part := func(n int64) *int64 { return &n }
	cases := []struct {
		name                         string
		surplus                      int64
		taken                        *int64
		rate, profit, rent, equalise int64
		wantErr                      error
	}{
		// Without landed property the two capitals share 40 on 200.
		{"no rent: all equalised, 20%", 25, part(0), 2000, 20, 0, 10, nil},
		{"whole excess taken, 15%", 25, nil, 1500, 15, 10, 0, nil},
		{"whole excess stated", 25, part(10), 1500, 15, 10, 0, nil},
		{"a part taken: the rest enters the rate", 25, part(4), 1800, 18, 4, 6, nil},
		{"no excess, no rent", 15, nil, 1500, 15, 0, 0, nil},
		{"more than the excess", 25, part(11), 0, 0, 0, 0, ErrAbsoluteRentAboveExcess},
	}
	for _, tc := range cases {
		got, err := ComputeGeneralRateExclusion(ch45Industry(), 100, tc.surplus, tc.taken)
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("%s: err = %v, want %v", tc.name, err, tc.wantErr)
		}
		if got.GeneralRateBP != tc.rate || got.AverageProfitAtGeneralRate != tc.profit ||
			got.RentLabourMinutes != tc.rent || got.EqualisedExcessLabourMinutes != tc.equalise {
			t.Errorf("%s: got %+v, want rate %d, profit %d, rent %d, equalised %d",
				tc.name, got, tc.rate, tc.profit, tc.rent, tc.equalise)
		}
		if got.RentEntersGeneralRate {
			t.Errorf("%s: the rent itself never enters the general rate", tc.name)
		}
	}
}
