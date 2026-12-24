package circulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// Vol. II Ch. 2: revenue, hoard and reserve are all parts of the £78 of
// surplus-value, so together they cannot exceed it (#598, R-cd2dd2).
func TestCheckSurplusClaim(t *testing.T) {
	t.Parallel()
	pc := circulation.ProductiveCircuit{
		ExitCommodity:       &circulation.ExitCommodityCapital{ValueOriginal: 42200, ValueSurplus: 7800},
		RevenueCircuits:     []circulation.RevenueCircuit{{Amount: 3000}},
		LatentMoneyCapital:  circulation.LatentMoneyCapital{Accumulated: 1000},
		CapitalisationSteps: []circulation.CapitalisationStep{{AmountInjected: 2000}},
		ReserveFund:         circulation.ReserveFund{Balance: 500},
		ReserveDraws:        []circulation.ReserveDraw{{DrawnPence: 300}},
	}
	if got := pc.SurplusClaimed(); got != 6800 {
		t.Fatalf("SurplusClaimed = %d, want 6800", got)
	}
	if err := pc.CheckSurplusClaim(1000); err != nil {
		t.Errorf("claim of the remaining 1000 = %v, want nil", err)
	}
	if err := pc.CheckSurplusClaim(1001); !errors.Is(err, circulation.ErrSurplusExceeded) {
		t.Errorf("claim of 1001 = %v, want ErrSurplusExceeded", err)
	}
	pc.ExitCommodity = nil
	if err := pc.CheckSurplusClaim(1); !errors.Is(err, circulation.ErrNoCommodityCapital) {
		t.Errorf("claim before C' = %v, want ErrNoCommodityCapital", err)
	}
}

// After a capitalisation step the productive capital is larger, and a C' of
// the next P must carry the enlarged c + v (#559 R-8de162).
func TestCheckExitCommodity_FollowsCapitalisation(t *testing.T) {
	t.Parallel()
	pc := circulation.ProductiveCircuit{ConstantPence: 45000, VariablePence: 5000}
	c := circulation.ExitCommodityCapital{ValueOriginal: 42200, ValueSurplus: 7800, LivingLabourMinutes: 307200}
	if err := pc.CheckExitCommodity(c); !errors.Is(err, circulation.ErrCapitalValueNotCarried) {
		t.Errorf("C' on the pre-capitalisation £422 = %v, want ErrCapitalValueNotCarried", err)
	}
	c.ValueOriginal = 50000
	if err := pc.CheckExitCommodity(c); err != nil {
		t.Errorf("C' on the enlarged £500 = %v, want nil", err)
	}
}
