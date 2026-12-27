package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

const englandBody = `{
  "name": "England 15th-18th c.",
  "description": "agrarian expropriation creating free proletariat",
  "primitive_accumulations": [
    {"period": "1450-1640", "method": "enclosure of common lands", "labourers_expropriated": 40000, "capital_formed": 80000},
    {"period": "1500-1640", "method": "expropriation of church property", "labourers_expropriated": 15000, "capital_formed": 30000},
    {"period": "1500-1800", "method": "colonial plunder and slave trade", "labourers_expropriated": 0, "capital_formed": 90000}
  ]
}`

func TestCreateHistoricalStage_Success(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})

	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages", strings.NewReader(englandBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateHistoricalStage(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); !strings.HasPrefix(loc, "/v1/historical-stages/") {
		t.Errorf("missing or wrong Location header: %q", loc)
	}
	var resp struct {
		ID                         string `json:"id"`
		TotalCapitalFormed         int64  `json:"total_capital_formed"`
		TotalLabourersExpropriated int64  `json:"total_labourers_expropriated"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID == "" {
		t.Error("response missing id")
	}
	if resp.TotalCapitalFormed != 200000 {
		t.Errorf("TotalCapitalFormed = %d, want 200000", resp.TotalCapitalFormed)
	}
	if resp.TotalLabourersExpropriated != 55000 {
		t.Errorf("TotalLabourersExpropriated = %d, want 55000", resp.TotalLabourersExpropriated)
	}
}

func TestCreateHistoricalStage_BadRequest_MalformedJSON(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages", strings.NewReader(`{nope`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateHistoricalStage(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestCreateHistoricalStage_BadRequest_MissingName(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	body := `{"name":"","primitive_accumulations":[{"period":"x","method":"y","labourers_expropriated":1,"capital_formed":1}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateHistoricalStage(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestCreateHistoricalStage_BadRequest_NoEpisodes(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	body := `{"name":"Empty","description":"","primitive_accumulations":[]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateHistoricalStage(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestCreateHistoricalStage_BadRequest_NonPositiveCapital(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	body := `{"name":"X","description":"","primitive_accumulations":[{"period":"p","method":"m","labourers_expropriated":1,"capital_formed":0}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateHistoricalStage(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateHistoricalStage_Conflict_DuplicateName(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages", strings.NewReader(englandBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.CreateHistoricalStage(w, req)
		if i == 0 && w.Code != http.StatusCreated {
			t.Fatalf("first create want 201, got %d: %s", w.Code, w.Body.String())
		}
		if i == 1 && w.Code != http.StatusConflict {
			t.Fatalf("second create want 409, got %d", w.Code)
		}
	}
}

func TestListHistoricalStages_ReturnsNonNilSlice(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages", nil)
	w := httptest.NewRecorder()
	h.ListHistoricalStages(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if got := strings.TrimSpace(w.Body.String()); got == "null" {
		t.Errorf("response is null, want []: %q", got)
	}
}

func TestListHistoricalStages_ReturnsCreated(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	if _, err := st.CreateHistoricalStage(context.Background(), simulation.HistoricalStage{
		Name:        "Seed",
		Description: "fixture",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "p", Method: "m", LabourersExpropriated: 10, CapitalFormed: 100},
		},
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})
	req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages", nil)
	w := httptest.NewRecorder()
	h.ListHistoricalStages(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var got []map[string]any
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 stage, got %d", len(got))
	}
	if got[0]["name"] != "Seed" {
		t.Errorf("name = %v, want Seed", got[0]["name"])
	}
}

func TestSeedScenarioFromStage_NotFound(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	body := `{"pre_capitalist_workers":100000,"composition_ratio":0.8,"surplus_rate":1.0,"periods":3}`
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages/missing/seed-scenario", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", "missing")
	w := httptest.NewRecorder()
	h.SeedScenarioFromStage(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSeedScenarioFromStage_Success(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	created, err := st.CreateHistoricalStage(context.Background(), simulation.HistoricalStage{
		Name:        "England 15th-18th c.",
		Description: "agrarian expropriation",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1450-1640", Method: "enclosure", LabourersExpropriated: 40000, CapitalFormed: 80000},
			{Period: "1500-1640", Method: "church", LabourersExpropriated: 15000, CapitalFormed: 30000},
			{Period: "1500-1800", Method: "plunder", LabourersExpropriated: 0, CapitalFormed: 90000},
		},
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	h := seedScenarioHandler(st)
	body := `{"pre_capitalist_workers":100000,"composition_ratio":0.8,"surplus_rate":1.0,"periods":3}`
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages/"+string(created.ID)+"/seed-scenario", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", string(created.ID))
	w := httptest.NewRecorder()
	h.SeedScenarioFromStage(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		StageID       string `json:"stage_id"`
		SeededCapital struct {
			ConstantCapital int64 `json:"constant_capital"`
			VariableCapital int64 `json:"variable_capital"`
		} `json:"seeded_capital"`
		Separation struct {
			DisplacedWorkers int64 `json:"displaced_workers"`
			FreeProletarians int64 `json:"free_proletarians"`
		} `json:"separation"`
		Cycles []struct {
			Period int64 `json:"period"`
		} `json:"cycles"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.StageID != string(created.ID) {
		t.Errorf("stage_id = %s, want %s", resp.StageID, created.ID)
	}
	if total := resp.SeededCapital.ConstantCapital + resp.SeededCapital.VariableCapital; total != 200000 {
		t.Errorf("seeded c+v = %d, want 200000", total)
	}
	if resp.Separation.FreeProletarians != resp.Separation.DisplacedWorkers {
		t.Errorf("invariant violated: FP=%d, DW=%d", resp.Separation.FreeProletarians, resp.Separation.DisplacedWorkers)
	}
	if len(resp.Cycles) != 3 {
		t.Errorf("cycles length = %d, want 3", len(resp.Cycles))
	}
}

func TestSeedScenarioFromStage_BadRequest_BadInputs(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: store.NewMemory(), EnclosureEvents: store.NewMemory()})
	cases := []struct {
		name string
		body string
	}{
		{"malformed", `{nope`},
		{"negative_pre_capitalist", `{"pre_capitalist_workers":-1,"composition_ratio":0.5,"surplus_rate":1.0,"periods":1}`},
		{"composition_ratio_ge_one", `{"pre_capitalist_workers":1,"composition_ratio":1.0,"surplus_rate":1.0,"periods":1}`},
		{"negative_surplus_rate", `{"pre_capitalist_workers":1,"composition_ratio":0.5,"surplus_rate":-0.1,"periods":1}`},
		{"zero_periods", `{"pre_capitalist_workers":1,"composition_ratio":0.5,"surplus_rate":1.0,"periods":0}`},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages/x/seed-scenario", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.SetPathValue("id", "x")
			w := httptest.NewRecorder()
			h.SeedScenarioFromStage(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

// seedScenarioHandler wires every store the seed-scenario handler reads.
func seedScenarioHandler(st *store.Memory) *httpapi.Handler {
	return httpapi.New(nil, httpapi.Deps{
		HistoricalStages: st, EnclosureEvents: st,
		CapitalOrigins: st, ColonialTransfers: st, NationalDebts: st, ProtectionSystems: st,
	})
}

func seedEngland(t *testing.T, st *store.Memory) simulation.HistoricalStage {
	t.Helper()
	created, err := st.CreateHistoricalStage(context.Background(), simulation.HistoricalStage{
		Name: "England 15th-18th c.",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1450-1640", Method: "enclosure", LabourersExpropriated: 40000, CapitalFormed: 80000},
			{Period: "1500-1640", Method: "church", LabourersExpropriated: 15000, CapitalFormed: 30000},
			{Period: "1500-1800", Method: "plunder", LabourersExpropriated: 0, CapitalFormed: 90000},
		},
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return created
}

func postSeed(h *httpapi.Handler, id simulation.HistoricalStageID, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages/"+string(id)+"/seed-scenario", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", string(id))
	w := httptest.NewRecorder()
	h.SeedScenarioFromStage(w, req)
	return w
}

// R-8338b1: with a wage, v = min(total, free proletarians x wage) and the
// response carries the labour market, genesis reconciliation and the
// displaced population of linked enclosure events. Wage 2,500 pence is
// ILLUSTRATIVE; stage magnitudes follow the seed (not Marx's).
func TestSeedScenarioFromStage_WageSeedsLabourMarket(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage := seedEngland(t, st) // 55,000 expropriated, 200,000 pence capital
	_, _ = st.CreateEnclosureEvent(t.Context(), simulation.EnclosureEvent{
		HistoricalStageID: stage.ID, Period: "illustrative", AcresEnclosed: 1000,
		PopulationDisplaced: 15000, NewProletarians: 10000, Beneficiary: "illustrative landlord",
	})
	_, _ = st.CreateColonialTransfer(t.Context(), simulation.ColonialTransfer{
		HistoricalStageID: stage.ID, From: "Americas", To: "England", ValuePence: 90000, Method: "colonial-plunder",
	})

	w := postSeed(seedScenarioHandler(st), stage.ID,
		`{"pre_capitalist_workers":100000,"wage_pence":2500,"surplus_rate":1.0,"periods":2}`)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		SeededCapital struct {
			ConstantCapital int64 `json:"constant_capital"`
			VariableCapital int64 `json:"variable_capital"`
		} `json:"seeded_capital"`
		LabourMarket *struct {
			Supply          int64 `json:"supply"`
			Demand          int64 `json:"demand"`
			ReserveArmySize int64 `json:"reserve_army_size"`
		} `json:"labour_market"`
		GenesisCapitalFormed int64 `json:"genesis_capital_formed"`
		GenesisReconciled    bool  `json:"genesis_reconciled"`
		EnclosureDisplaced   int64 `json:"enclosure_displaced"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// 55,000 x 2,500 exceeds the 200,000 total, so v takes the whole total.
	if resp.SeededCapital.VariableCapital != 200000 || resp.SeededCapital.ConstantCapital != 0 {
		t.Errorf("seeded = %+v, want v=200000 c=0", resp.SeededCapital)
	}
	if resp.LabourMarket == nil {
		t.Fatal("labour_market missing")
	}
	if resp.LabourMarket.Supply != 50000 || resp.LabourMarket.Demand != 80 || resp.LabourMarket.ReserveArmySize != 49920 {
		t.Errorf("labour_market = %+v, want supply 50000 / demand 80 / reserve 49920", *resp.LabourMarket)
	}
	if resp.GenesisCapitalFormed != 90000 || !resp.GenesisReconciled {
		t.Errorf("genesis = %d reconciled=%v, want 90000/true", resp.GenesisCapitalFormed, resp.GenesisReconciled)
	}
	if resp.EnclosureDisplaced != 15000 {
		t.Errorf("enclosure_displaced = %d, want 15000", resp.EnclosureDisplaced)
	}
}

func TestSeedScenarioFromStage_WithoutWageOmitsLabourMarket(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage := seedEngland(t, st)
	w := postSeed(seedScenarioHandler(st), stage.ID,
		`{"pre_capitalist_workers":100000,"composition_ratio":0.8,"surplus_rate":1.0,"periods":1}`)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(w.Body).Decode(&raw); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := raw["labour_market"]; ok {
		t.Error("labour_market must be omitted without wage_pence")
	}
}

// R-44f336: a stage that dispossesses more than the pre-capitalist population
// is rejected, not clamped.
func TestSeedScenarioFromStage_BadRequest_DisplacedExceedsPopulation(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage := seedEngland(t, st) // 55,000 displaced
	w := postSeed(seedScenarioHandler(st), stage.ID,
		`{"pre_capitalist_workers":50000,"composition_ratio":0.5,"surplus_rate":1.0,"periods":1}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

// Ch. 26: a stage that separated no producer cannot seed variable capital.
func TestSeedScenarioFromStage_BadRequest_NoSeparation(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage, err := st.CreateHistoricalStage(t.Context(), simulation.HistoricalStage{
		Name: "Colonial plunder",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1500-1800", Method: "colonial plunder", CapitalFormed: 90000},
		},
	})
	if err != nil {
		t.Fatalf("seed stage: %v", err)
	}
	w := postSeed(seedScenarioHandler(st), stage.ID,
		`{"pre_capitalist_workers":100000,"composition_ratio":0.8,"surplus_rate":1.0,"periods":1}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

// Free proletarians come from what the linked Ch. 27 events record
// (illustrative magnitudes).
func TestSeedScenarioFromStage_FreeProletariansFromLinkedEvents(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage := seedEngland(t, st)
	if _, err := st.CreateEnclosureEvent(t.Context(), simulation.EnclosureEvent{
		HistoricalStageID: stage.ID, Period: "illustrative", AcresEnclosed: 1,
		PopulationDisplaced: 15000, NewProletarians: 10000, Beneficiary: "illustrative landlord",
	}); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	w := postSeed(seedScenarioHandler(st), stage.ID,
		`{"pre_capitalist_workers":100000,"composition_ratio":0.8,"surplus_rate":1.0,"periods":1}`)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Separation struct {
			Displaced int64 `json:"displaced_workers"`
			Free      int64 `json:"free_proletarians"`
		} `json:"separation"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Separation.Displaced != 55000 || resp.Separation.Free != 50000 {
		t.Errorf("separation = %+v, want displaced 55000 / free 50000", resp.Separation)
	}
}
