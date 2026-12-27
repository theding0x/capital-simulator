package circulation

import (
	"errors"
	"testing"
	"time"
)

// The Spinning Mill's £5,000: £1,000 in money, £3,000 in production, £1,000
// in yarn.
func millWithParts() (IndustrialCapital, []CapitalPart) {
	ic := IndustrialCapital{ID: "mill", TotalPence: 500000}
	return ic, []CapitalPart{
		{ID: "m", IndustrialCapitalID: "mill", Pence: 100000, Stage: StageMoney},
		{ID: "p", IndustrialCapitalID: "mill", Pence: 300000, Stage: StageProduction},
		{ID: "c", IndustrialCapitalID: "mill", Pence: 100000, Stage: StageCommodity},
	}
}

func TestMovePart(t *testing.T) {
	t.Parallel()
	ic, parts := millWithParts()
	now := time.Date(1871, 1, 28, 8, 0, 0, 0, time.UTC)

	mv, err := ic.MovePart(parts, nil, "p", 100000, StageCommodity, now)
	if err != nil {
		t.Fatal(err)
	}
	if mv.Source == nil || mv.Source.Pence != 200000 || mv.Moved.Pence != 100000 || mv.Moved.Stage != StageCommodity {
		t.Fatalf("split move = %+v", mv)
	}
	if _, err := ic.MovePart(parts, nil, "p", 0, StageMoney, now); !errors.Is(err, ErrBadStageMove) {
		t.Errorf("P to M err = %v", err)
	}
	if _, err := ic.MovePart(parts, nil, "p", 300001, StageCommodity, now); !errors.Is(err, ErrBadPartPence) {
		t.Errorf("over-move err = %v", err)
	}
	// Selling all the yarn with nothing behind it would leave no commodity form.
	if _, err := ic.MovePart(parts, nil, "c", 0, StageMoney, now); !errors.Is(err, ErrStagesNotCoexisting) {
		t.Errorf("emptying C' err = %v", err)
	}
	blocked := []StageBlock{{Stage: StageMoney}}
	if _, err := ic.MovePart(parts, blocked, "c", 0, StageMoney, now); !errors.Is(err, ErrStageBlocked) {
		t.Errorf("blocked M err = %v", err)
	}
	// Under a stagnation a form may run empty: production stops for want of money.
	if _, err := ic.MovePart(parts, blocked, "p", 0, StageCommodity, now); err != nil {
		t.Errorf("stagnating P to C' err = %v", err)
	}
}

func TestSnapshotAgreesWithParts(t *testing.T) {
	t.Parallel()
	ic, parts := millWithParts()
	sd, err := ic.Snapshot(StageDistribution{}, parts, nil, nil)
	if err != nil || sd.MoneyPence != 100000 || sd.ProductionPence != 300000 || sd.CommodityPence != 100000 {
		t.Fatalf("computed = %+v, %v", sd, err)
	}
	wrong := StageDistribution{MoneyPence: 200000, ProductionPence: 200000, CommodityPence: 100000}
	if _, err := ic.Snapshot(wrong, parts, nil, nil); !errors.Is(err, ErrSnapshotDisagrees) {
		t.Errorf("disagreeing err = %v", err)
	}
	// Parts for only some of the capital: the statement must contain them.
	if _, err := ic.Snapshot(wrong, parts[:1], nil, nil); err != nil {
		t.Errorf("containing err = %v", err)
	}
	// Steady state holds all three forms.
	empty := StageDistribution{MoneyPence: 500000}
	if _, err := ic.Snapshot(empty, nil, &sd, nil); !errors.Is(err, ErrStagesNotCoexisting) {
		t.Errorf("steady state err = %v", err)
	}
	if _, err := ic.Snapshot(empty, nil, nil, nil); err != nil {
		t.Errorf("first investment err = %v", err)
	}
	if _, err := ic.Snapshot(empty, nil, &sd, []StageBlock{{Stage: StageProduction}}); err != nil {
		t.Errorf("stagnation err = %v", err)
	}
}

func TestEnlargeParts(t *testing.T) {
	t.Parallel()
	_, parts := millWithParts()
	got, ok := EnlargeParts(parts, 500000, 600000)
	if !ok || got[0].Pence != 120000 || got[1].Pence != 360000 || got[2].Pence != 120000 {
		t.Fatalf("got %+v %v", got, ok)
	}
	if _, ok := EnlargeParts(parts[:1], 500000, 600000); ok {
		t.Error("incomplete parts enlarged")
	}
}

// §"Meeting of Demand and Supply": £800c + £200v turning over five times a
// year, s = £200 each time: demand £5,000, supply £6,000.
func TestSupplyDemandFromCircuit(t *testing.T) {
	t.Parallel()
	pc := ProductiveCircuit{ID: "pc", ConstantPence: 80000, VariablePence: 20000,
		ExitCommodity: &ExitCommodityCapital{ValueOriginal: 100000, ValueSurplus: 20000}}
	sdi, err := SupplyDemandFromCircuit("ic", "1871", pc, 5, SupplyDemandStatement{})
	if err != nil {
		t.Fatal(err)
	}
	if sdi.DemandPence != 500000 || sdi.SupplyPence != 600000 || sdi.ExcessPence != 100000 || sdi.ProductiveCircuitID != "pc" || sdi.Turnovers != 5 {
		t.Fatalf("got %+v", sdi)
	}
	wrong := Pence(20000)
	if _, err := SupplyDemandFromCircuit("ic", "1871", pc, 5, SupplyDemandStatement{SurplusPence: &wrong}); !errors.Is(err, ErrSupplyDemandDisagrees) {
		t.Errorf("err = %v", err)
	}
	pc.ExitCommodity = nil
	if _, err := SupplyDemandFromCircuit("ic", "1871", pc, 5, SupplyDemandStatement{}); !errors.Is(err, ErrNoCircuitSurplus) {
		t.Errorf("err = %v", err)
	}
}
