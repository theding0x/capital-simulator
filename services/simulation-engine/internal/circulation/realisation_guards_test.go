package circulation_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// Issue #559 (R-276921, R-8de162): the C′ that leaves P and the money it
// realises in C′—M′ are tied to the capital actually advanced. L-Cp1: C′
// carries the productive capital c + v as its capital-value; L-CM1/L-CM2:
// realised money cannot exceed W(C′), so M′ − M cannot exceed s.

// spinningMillAtP is the Vol. II Ch. 1 §II circuit standing at P:
// M = £422, c = £372, v = £50.
func spinningMillAtP() circulation.MoneyCircuit {
	mc := spinningMillAtMC()
	mc.Moment = circulation.MomentP
	mc.Productive = &circulation.ProductiveState{ConstantPence: 37200, VariablePence: 5000}
	return mc
}

// spinningMillAtCPrime is the same circuit with its £500 of yarn recorded.
func spinningMillAtCPrime() circulation.MoneyCircuit {
	mc := spinningMillAtP()
	mc.Moment = circulation.MomentCPrime
	mc.Commodity = &circulation.CommodityCapital{ValueOriginal: 42200, ValueSurplus: 7800}
	return mc
}

// TestMoneyCircuitCheckCommodity: "The 10,000 lbs. of yarn therefore
// represent a value of £500" — £422 of capital-value carried over from P plus
// £78 of surplus-value. C′ cannot carry a capital-value other than the c + v
// that P consumed.
func TestMoneyCircuitCheckCommodity(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		mc       circulation.MoneyCircuit
		original circulation.Pence
		surplus  circulation.Pence
		wantErr  error
	}{
		{"Spinning Mill 1871: £422 + £78", spinningMillAtP(), 42200, 7800, nil},
		{"surplus-value short of what P's labour yields", spinningMillAtP(), 42200, 0, circulation.ErrSurplusNotFromLabour},
		{"capital-value inflated to £500", spinningMillAtP(), 50000, 7800, circulation.ErrCapitalValueNotCarried},
		{"capital-value short by a penny", spinningMillAtP(), 42199, 7800, circulation.ErrCapitalValueNotCarried},
		{"negative surplus-value", spinningMillAtP(), 42200, -1, circulation.ErrCapitalValueNotCarried},
		{"no productive phase", spinningMillAtMC(), 42200, 7800, circulation.ErrNoProductionPhase},
		{"total overflows", spinningMillAtP(), 42200, math.MaxInt64, circulation.ErrCapitalValueNotCarried},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cc := circulation.CommodityCapital{ValueOriginal: tt.original, ValueSurplus: tt.surplus}
			if err := tt.mc.CheckCommodity(cc); !errors.Is(err, tt.wantErr) {
				t.Errorf("CheckCommodity = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// spinningMillPartlySold is the circuit after the sale of 7,440 lbs at £372:
// at C′—M′, 37200 realised, 12800 still in commodity-form.
func spinningMillPartlySold() circulation.MoneyCircuit {
	mc := spinningMillAtCPrime()
	mc.Moment = circulation.MomentCMPrime
	mc.Realisation = &circulation.Realisation{RealisedPence: 37200}
	return mc
}

// TestMoneyCircuitCheckRealisation keeps the Ch. 1 spec's partial sales
// (§III: "selling only 7,440 lbs. at their value of £372") and refuses only a
// realisation above W(C′): the yarn holds £500 of value, so no sale of it at
// value returns more than £500. From a circuit already at C′—M′ the bound is
// the unrealised remainder (see the cumulative cases below).
func TestMoneyCircuitCheckRealisation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		mc       circulation.MoneyCircuit
		realised circulation.Pence
		wantErr  error
	}{
		{"whole C′ at value: £500", spinningMillAtCPrime(), 50000, nil},
		{"§III partial: 7,440 lbs at £372", spinningMillAtCPrime(), 37200, nil},
		{"§III break-even: £422", spinningMillAtCPrime(), 42200, nil},
		{"above value by a penny", spinningMillAtCPrime(), 50001, circulation.ErrRealisationExceedsValue},
		{"above value: £600", spinningMillAtCPrime(), 60000, circulation.ErrRealisationExceedsValue},
		{"nothing realised", spinningMillAtCPrime(), 0, circulation.ErrNothingRealised},
		{"negative", spinningMillAtCPrime(), -1, circulation.ErrNothingRealised},
		{"no C′ recorded", spinningMillAtP(), 50000, circulation.ErrNoCommodityCapital},
		{"cumulative: 37200 already + 12800 closes", spinningMillPartlySold(), 12800, nil},
		{"cumulative: 37200 already + 12801 exceeds", spinningMillPartlySold(), 12801, circulation.ErrRealisationExceedsValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := circulation.Realisation{RealisedPence: tt.realised}
			if err := tt.mc.CheckRealisation(r); !errors.Is(err, tt.wantErr) {
				t.Errorf("CheckRealisation = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// TestMoneyCircuitCheckRealisation_SurplusBoundedByS: once guarded, M′ − M
// never exceeds the s that C′ carries (L-CM2), whether or not the sale closes
// the circuit (before M′, SurplusRealised is 0).
func TestMoneyCircuitCheckRealisation_SurplusBoundedByS(t *testing.T) {
	t.Parallel()
	mc := spinningMillAtCPrime()
	for _, realised := range []circulation.Pence{1, 37200, 42200, 49999, 50000, 50001, 90000} {
		r := circulation.Realisation{RealisedPence: realised}
		if mc.CheckRealisation(r) != nil {
			continue
		}
		closed := mc.WithRealisation(r)
		if got := closed.SurplusRealised(); got > mc.Commodity.ValueSurplus {
			t.Errorf("realised %d accepted with M′ − M = %d > s = %d", realised, got, mc.Commodity.ValueSurplus)
		}
	}
}

// TestProductiveCircuitCheckExitCommodity (Vol. II Ch. 2 §I): C′ "contains the
// capital-value P" — the circuit's own £372 + £50 — plus the surplus-value
// created in P. A C′ whose capital-value differs from c + v does not carry the
// capital actually advanced.
func TestProductiveCircuitCheckExitCommodity(t *testing.T) {
	t.Parallel()
	pc := circulation.ProductiveCircuit{ConstantPence: 37200, VariablePence: 5000}
	tests := []struct {
		name     string
		original circulation.Pence
		surplus  circulation.Pence
		wantErr  error
	}{
		{"Spinning Mill 1871: £422 + £78", 42200, 7800, nil},
		{"zero surplus-value from 307,200 minutes", 42200, 0, circulation.ErrSurplusNotFromLabour},
		{"capital-value £500", 50000, 7800, circulation.ErrCapitalValueNotCarried},
		{"capital-value £1", 100, 7800, circulation.ErrCapitalValueNotCarried},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := circulation.ExitCommodityCapital{ValueOriginal: tt.original, ValueSurplus: tt.surplus, LivingLabourMinutes: 307200}
			if err := pc.CheckExitCommodity(c); !errors.Is(err, tt.wantErr) {
				t.Errorf("CheckExitCommodity = %v, want %v", err, tt.wantErr)
			}
		})
	}
	// The shape checks of ExitCommodityCapital.Validate still apply first.
	if err := pc.CheckExitCommodity(circulation.ExitCommodityCapital{ValueOriginal: 42200, ValueSurplus: -1}); err == nil {
		t.Error("negative surplus-value accepted")
	}
}
