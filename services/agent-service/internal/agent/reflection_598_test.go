package agent_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// Ch. 17 rounds necessary labour as Chs. 12 and 16 do (#598, R-b7ddc0).
func TestApplyToNecessaryLabour_RoundsHalfUp(t *testing.T) {
	t.Parallel()
	got := agent.LabourProductivity{Factor: 1.5}.ApplyToNecessaryLabour(1000)
	if got != 667 {
		t.Errorf("1000 min at factor 1.5 = %d, want 667", got)
	}
}

// Constant capital "creates no new value": neither a negative quantity nor a
// negative wear may enter a labour-process (#598, R-0c95c1).
func TestLabourProcessValidate_RefusesNegativeMeans(t *testing.T) {
	t.Parallel()
	for name, means := range map[string]agent.MeansOfProduction{
		"negative quantity": {RawMaterials: []agent.RawMaterial{{CommodityID: "cotton", Quantity: -10, SNLTPerUnit: 120}}},
		"negative wear":     {Instruments: []agent.Instrument{{CommodityID: "spindle", WearPerRun: -240}}},
	} {
		lp := agent.LabourProcess{WorkerID: "w", CapitalistID: "c", Duration: 720, NecessaryLabourMinutes: 360, Means: means}
		if err := lp.Validate(); err == nil {
			t.Errorf("%s: Validate = nil, want error", name)
		}
	}
}
