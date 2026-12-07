package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// #526, R-60a603: one purchase of labour-power is one advance of v, so it
// can open the labour leg of one circuit only.
func TestRecordPurchase_LabourPowerPurchaseSpentOnce(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()
	open := func() circulation.MoneyCircuit {
		mc, err := mem.CreateMoneyCircuit(ctx, circulation.MoneyCircuit{Advance: circulation.MoneyAdvance{Amount: 135}})
		if err != nil {
			t.Fatal(err)
		}
		return mc
	}
	pp := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLegFromPurchase("5eed00000000000000060020", 360, 12),
		MeansLeg:  circulation.MeansLeg{Amount: 120, MeansCapacityHours: 12},
	}
	first, second := open(), open()
	got, err := mem.RecordPurchase(ctx, first.ID, pp)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if got.Purchase.LabourLeg.LabourPowerPurchaseID != "5eed00000000000000060020" || got.Purchase.LabourLeg.VariableMinutes != 360 {
		t.Fatalf("leg source not kept: %+v", got.Purchase.LabourLeg)
	}
	if _, err := mem.RecordPurchase(ctx, second.ID, pp); !errors.Is(err, circulation.ErrLabourPowerPurchaseUsed) {
		t.Fatalf("second: err = %v, want ErrLabourPowerPurchaseUsed", err)
	}
	if mc, _ := mem.GetMoneyCircuit(ctx, second.ID); mc.Moment != circulation.MomentM {
		t.Fatalf("refused purchase moved the circuit to %q", mc.Moment)
	}
}
