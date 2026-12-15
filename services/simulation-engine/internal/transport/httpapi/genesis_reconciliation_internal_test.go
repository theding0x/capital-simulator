package httpapi

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// stageGenesisReconciliation is the helper the Ch. 26 seed-scenario handler
// calls (#582, R-818496). Illustrative magnitudes: the stage forms 200,000
// pence; usury 40,000 + a 90,000 colonial transfer = 130,000 fits.
func TestStageGenesisReconciliation(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage, err := st.CreateHistoricalStage(t.Context(), simulation.HistoricalStage{
		Name: "England 15th-18th c.",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1450-1640", Method: "enclosure", LabourersExpropriated: 40000, CapitalFormed: 80000},
			{Period: "1500-1640", Method: "church property", LabourersExpropriated: 15000, CapitalFormed: 30000},
			{Period: "1500-1800", Method: "colonial plunder", LabourersExpropriated: 5000, CapitalFormed: 90000},
		},
	})
	if err != nil {
		t.Fatalf("seed stage: %v", err)
	}
	_, _ = st.CreateCapitalOrigin(t.Context(), simulation.CapitalOrigin{HistoricalStageID: stage.ID, Source: "usury", AmountPence: 40000})
	_, _ = st.CreateColonialTransfer(t.Context(), simulation.ColonialTransfer{
		HistoricalStageID: stage.ID, From: "Americas", To: "England", ValuePence: 90000, Method: "colonial-plunder",
	})
	h := New(nil, Deps{HistoricalStages: st, CapitalOrigins: st, ColonialTransfers: st, NationalDebts: st, ProtectionSystems: st})

	rec, err := h.stageGenesisReconciliation(t.Context(), stage)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.StageTotal != 200000 || rec.GenesisTotal != 130000 || rec.Unaccounted != 0 || !rec.Reconciled {
		t.Fatalf("got %+v, want 200000/130000/0/true", rec)
	}
}
