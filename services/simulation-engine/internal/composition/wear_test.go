package composition_test

import (
	"testing"

	comp "github.com/theding0x/capital-simulator/services/simulation-engine/internal/composition"
)

// "If you doubled the speed of the engine, you more than quadrupled the cost of
// wear and tear of the road": the quadratic model gives the fourfold floor.
func TestComputeItemWear_DoubledSpeed(t *testing.T) {
	t.Parallel()
	rails := comp.FixedCapitalItem{PencePurchased: 200_000, ServiceLifeMinutes: 20, WearModel: comp.WearQuadratic}
	base, err := comp.ComputeItemWear(rails, nil, 1, comp.BaselineSpeedBP, comp.WearUse)
	if err != nil {
		t.Fatal(err)
	}
	fast, err := comp.ComputeItemWear(rails, nil, 1, 2*comp.BaselineSpeedBP, comp.WearUse)
	if err != nil {
		t.Fatal(err)
	}
	if base.Pence != 10_000 || fast.Pence != 40_000 {
		t.Errorf("wear = %d then %d, want 10000 then 40000", base.Pence, fast.Pence)
	}
}

// A soil improvement or manure that yields its value over several periods is
// fixed capital; labour-power never is.
func TestKindFor_PiecemealMaterial(t *testing.T) {
	t.Parallel()
	manure := comp.CapitalComponent{Role: comp.RoleAuxiliaryMaterial, TransfersValuePiecemeal: true, Kind: comp.KindFixed}
	if err := manure.Validate(); err != nil {
		t.Errorf("piecemeal manure as fixed: %v", err)
	}
	if got := comp.KindFor(comp.RoleLabourPower, true); got != comp.KindCirculating {
		t.Errorf("labour-power = %s", got)
	}
}

// A large repair is added to the fixed capital; a running one is not.
func TestCapitaliseRepair(t *testing.T) {
	t.Parallel()
	loco := comp.FixedCapitalItem{PencePurchased: 1_000_000, ServiceLifeMinutes: 100}
	got, err := comp.CapitaliseRepair(loco, comp.Repair{Kind: comp.RepairLarge, Pence: 200_000, ServiceLifeExtensionMinutes: 20})
	if err != nil || got.PencePurchased != 1_200_000 || got.ServiceLifeMinutes != 120 {
		t.Errorf("large repair: %+v, %v", got, err)
	}
	got, err = comp.CapitaliseRepair(loco, comp.Repair{Kind: comp.RepairRunning, Pence: 500})
	if err != nil || got != loco {
		t.Errorf("running repair changed the item: %+v, %v", got, err)
	}
}
