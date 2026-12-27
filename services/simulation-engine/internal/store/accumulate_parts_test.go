package store_test

import (
	"context"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Accumulation enlarges the recorded parts with the capital, so the
// distribution computed from them still accounts for the whole of it.
func TestAccumulateCapital_EnlargesParts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := store.NewMemory()
	ic, err := m.CreateIndustrialCapital(ctx, circulation.IndustrialCapital{TotalPence: 500000, EconomyMode: circulation.EconomyMoney})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []circulation.CapitalPart{
		{Pence: 100000, Stage: circulation.StageMoney},
		{Pence: 300000, Stage: circulation.StageProduction},
		{Pence: 100000, Stage: circulation.StageCommodity},
	} {
		if _, err := m.RecordCapitalPart(ctx, ic.ID, p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.AccumulateCapital(ctx, ic.ID, 100000); err != nil {
		t.Fatal(err)
	}
	sd, err := m.Snapshot(ctx, ic.ID, circulation.StageDistribution{})
	if err != nil || sd.MoneyPence != 120000 || sd.ProductionPence != 360000 || sd.CommodityPence != 120000 {
		t.Fatalf("got %+v, %v", sd, err)
	}
}
