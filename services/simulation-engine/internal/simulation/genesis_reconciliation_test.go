package simulation

import "testing"

// Fixtures follow the 00098 seed: stage 5eed...2601 forms 200,000 pence
// (enclosure 80,000 + church property 30,000 + colonial plunder and slave
// trade 90,000); genesis is usury 40,000 + colonial transfer 90,000. The
// magnitudes are illustrative; Marx gives none for these episodes.

func genesisStageFixture() HistoricalStage {
	return HistoricalStage{
		PrimitiveAccumulations: []PrimitiveAccumulation{
			{CapitalFormed: 80_000},
			{CapitalFormed: 30_000},
			{CapitalFormed: 90_000},
		},
	}
}

func TestReconcileGenesis_SeedFits(t *testing.T) {
	t.Parallel()
	stage := genesisStageFixture()
	genesis := ComputeGenesis("s",
		[]CapitalOrigin{{Source: "usury", AmountPence: 40_000}},
		[]ColonialTransfer{{ValuePence: 90_000}}, nil, nil)
	got := ReconcileGenesis(stage, genesis)
	if got.StageTotal != 200_000 || got.GenesisTotal != 130_000 {
		t.Fatalf("totals = %d/%d, want 200000/130000", got.StageTotal, got.GenesisTotal)
	}
	if !got.Reconciled || got.Unaccounted != 0 {
		t.Fatalf("want reconciled with 0 unaccounted, got %+v", got)
	}
}

func TestReconcileGenesis_ExactMatchReconciles(t *testing.T) {
	t.Parallel()
	genesis := IndustrialCapitalGenesis{TotalCapitalFormedPence: 200_000}
	if got := ReconcileGenesis(genesisStageFixture(), genesis); !got.Reconciled {
		t.Fatalf("GenesisTotal == StageTotal must reconcile, got %+v", got)
	}
}

func TestReconcileGenesis_Overshoot(t *testing.T) {
	t.Parallel()
	// The pre-#582 seed: 200,000 + 120,000 origins + 180,000 transfers
	// = 500,000 against a 200,000 stage.
	genesis := IndustrialCapitalGenesis{TotalCapitalFormedPence: 500_000}
	got := ReconcileGenesis(genesisStageFixture(), genesis)
	if got.Reconciled {
		t.Fatal("500,000 against a 200,000 stage must not reconcile")
	}
	if got.Unaccounted != 300_000 {
		t.Fatalf("unaccounted = %d, want 300000", got.Unaccounted)
	}
}

func TestReconcileGenesis_EmptyGenesis(t *testing.T) {
	t.Parallel()
	got := ReconcileGenesis(genesisStageFixture(), ComputeGenesis("s", nil, nil, nil, nil))
	if !got.Reconciled || got.GenesisTotal != 0 {
		t.Fatalf("empty genesis must reconcile, got %+v", got)
	}
}
