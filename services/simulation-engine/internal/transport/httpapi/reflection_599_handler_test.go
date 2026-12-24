package httpapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

func post599(t *testing.T, fn http.HandlerFunc, id, body string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.SetPathValue("id", id)
	rec := httptest.NewRecorder()
	fn(rec, req)
	return rec.Code
}

// #599, R-ea5ea2: an industrial capital's circuits exist and carry one C′,
// whether the C′ is recorded before the capital is formed or after.
func TestIndustrialCapitalCircuitsCarryOneCPrime(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mem := store.NewMemory()
	h := httpapi.New(slog.Default(), httpapi.Deps{
		IndustrialCapitals: mem, CommodityCircuits: mem, ProductiveCircuits: mem, MoneyCircuits: mem,
	})
	mill, err := mem.CreateCommodityCircuit(ctx, circulation.CommodityCircuit{
		Initial: circulation.OpeningCommodityCapital{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, PoundsTotal: 10000, LivingLabourMinutes: 307200},
		Mode:    circulation.ReproductionSimple,
	})
	if err != nil {
		t.Fatal(err)
	}
	pc, err := mem.CreateProductiveCircuit(ctx, circulation.ProductiveCircuit{
		ConstantPence: 37200, VariablePence: 5000, Mode: circulation.ReproductionSimple, MinCapitalisationIncrement: 100,
	})
	if err != nil {
		t.Fatal(err)
	}

	capital := func(cc, productive string) string {
		return `{"total_pence":500000,"economy_mode":"money","commodity_circuit_id":"` + cc + `","productive_circuit_id":"` + productive + `"}`
	}
	if got := post599(t, h.CreateIndustrialCapital, "", capital("0123456789abcdef01234567", "")); got != http.StatusBadRequest {
		t.Errorf("unknown circuit: status = %d, want 400", got)
	}
	if got := post599(t, h.CreateIndustrialCapital, "", capital(string(mill.ID), string(pc.ID))); got != http.StatusCreated {
		t.Fatalf("linked capital: status = %d, want 201", got)
	}
	// A different, internally consistent C′ (s = £64) is not this capital's.
	other := `{"value_original":42200,"value_surplus":6400,"living_labour_minutes":273600}`
	if got := post599(t, h.RecordExitCommodity, string(pc.ID), other); got != http.StatusConflict {
		t.Errorf("divergent C′: status = %d, want 409", got)
	}
	if got := post599(t, h.RecordExitCommodity, strings.ToUpper(string(pc.ID)), other); got != http.StatusConflict && got != http.StatusNotFound {
		t.Errorf("divergent C′ by uppercased id: status = %d, want it refused", got)
	}
	first, err := mem.CreateCommodityCircuit(ctx, circulation.CommodityCircuit{
		Initial:           circulation.OpeningCommodityCapital{ConstantPence: 37200, VariablePence: 5000, PoundsTotal: 10000},
		Mode:              circulation.ReproductionSimple,
		IsFirstInvestment: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := mem.CreateProductiveCircuit(ctx, circulation.ProductiveCircuit{
		ConstantPence: 37200, VariablePence: 5000, Mode: circulation.ReproductionSimple, MinCapitalisationIncrement: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := post599(t, h.CreateIndustrialCapital, "", capital(string(first.ID), string(fresh.ID))); got != http.StatusCreated {
		t.Fatalf("first-investment capital: status = %d, want 201", got)
	}
	if got := post599(t, h.RecordExitCommodity, string(fresh.ID), other); got != http.StatusCreated {
		t.Errorf("first C′ after a first investment: status = %d, want 201", got)
	}
	same := `{"value_original":42200,"value_surplus":7800,"living_labour_minutes":307200}`
	if got := post599(t, h.RecordExitCommodity, string(pc.ID), same); got != http.StatusCreated {
		t.Errorf("same C′: status = %d, want 201", got)
	}
}

// #599, R-6311b8: the HTTP form of C′ cannot open on an untraced s.
func TestCreateCommodityCircuit_SurplusWithoutLabourRefused(t *testing.T) {
	t.Parallel()
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":1000000,"living_labour_minutes":307200,"pounds_total":10000,"mode":"simple"}`
	if got := post599(t, newCCHandler(t).CreateCommodityCircuit, "", body); got != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", got)
	}
}
