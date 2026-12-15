package circulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// TestSurplusFromLabour (#581, R-6d54cd): s is the value living labour adds in
// P less v. Spinning Mill 1871: £500 of yarn less £372 carried over is £128 of
// new value, 307,200 labour-minutes at £1 = 2,400; less v = £50, s = £78. At
// v = £64 the same labour leaves s = £64 (Vol. II Ch. 1 §III).
func TestSurplusFromLabour(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		minutes int64
		v       circulation.Pence
		want    circulation.Pence
		wantErr error
	}{
		{"Spinning Mill 1871, v £50", 307200, 5000, 7800, nil},
		{"Spinning Mill 1871, v £64", 307200, 6400, 6400, nil},
		{"labour that only reproduces v", 120000, 5000, 0, nil},
		{"half a penny rounds up", 12, 0, 1, nil},
		{"no labour, no value", 0, 0, 0, nil},
		{"labour short of v", 119976, 5000, 0, circulation.ErrSurplusNotFromLabour},
		{"no labour but v advanced", 0, 5000, 0, circulation.ErrSurplusNotFromLabour},
		{"negative minutes", -1, 0, 0, circulation.ErrSurplusNotFromLabour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := circulation.SurplusFromLabour(tt.minutes, tt.v)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("s = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestMoneyCircuitCheckCommodity_SurplusFromP (#581, R-6d54cd): C′ may carry
// only the s that the labour bought at M—C yields in P. The Spinning Mill's
// 5,120 hours yield £78; a C′ claiming £78 from 3,000 hours (£75 of new value)
// or from no labour at all is refused.
func TestMoneyCircuitCheckCommodity_SurplusFromP(t *testing.T) {
	t.Parallel()
	threeThousand := spinningMillAtP()
	threeThousand.Purchase.LabourLeg.LabourPowerHours = 3000
	threeThousand.Purchase.MeansLeg.MeansCapacityHours = 3000
	noLabour := spinningMillAtP()
	noLabour.Purchase.LabourLeg.LabourPowerHours = 0
	noLabour.Purchase.MeansLeg.MeansCapacityHours = 0
	noPurchase := spinningMillAtP()
	noPurchase.Purchase = nil

	tests := []struct {
		name    string
		mc      circulation.MoneyCircuit
		surplus circulation.Pence
		wantErr error
	}{
		{"5,120 hours yield £78", spinningMillAtP(), 7800, nil},
		{"£78 asserted, £79 produced", spinningMillAtP(), 7900, circulation.ErrSurplusNotFromLabour},
		{"£78 from 3,000 hours", threeThousand, 7800, circulation.ErrSurplusNotFromLabour},
		{"£25 from 3,000 hours", threeThousand, 2500, nil},
		{"s from no labour", noLabour, 7800, circulation.ErrSurplusNotFromLabour},
		{"no purchase recorded", noPurchase, 7800, circulation.ErrNoProductionPhase},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cc := circulation.CommodityCapital{ValueOriginal: 42200, ValueSurplus: tt.surplus}
			if err := tt.mc.CheckCommodity(cc); !errors.Is(err, tt.wantErr) {
				t.Errorf("CheckCommodity = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
