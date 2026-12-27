package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

// § Westphalian flax: peasants who all spun flax are forcibly expropriated;
// large establishments arise; their output enters the commodity market.
const westphalianFlaxBody = `{
  "name": "Westphalian flax spinning",
  "households_engaged": 2000,
  "annual_output_pence": 48000
}`

// seedStageForMarket creates a historical stage in the memory store and returns its ID.
func seedStageForMarket(t *testing.T, st *store.Memory) simulation.HistoricalStageID {
	t.Helper()
	stage, err := st.CreateHistoricalStage(t.Context(), simulation.HistoricalStage{
		Name:        "England 15th–18th c.",
		Description: "Primitive accumulation",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1450–1640", Method: "enclosure", LabourersExpropriated: 40000, CapitalFormed: 80000},
		},
	})
	if err != nil {
		t.Fatalf("seedStageForMarket: %v", err)
	}
	return stage.ID
}

func TestCreateDomesticIndustry_Success(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stageID := seedStageForMarket(t, st)
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})

	req := httptest.NewRequest(http.MethodPost,
		"/v1/historical-stages/"+string(stageID)+"/domestic-industries",
		strings.NewReader(westphalianFlaxBody))
	req.SetPathValue("id", string(stageID))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateDomesticIndustry(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); !strings.Contains(loc, "domestic-industries") {
		t.Errorf("missing or wrong Location header: %q", loc)
	}
	var resp struct {
		ID                string `json:"id"`
		HouseholdsEngaged int64  `json:"households_engaged"`
		AnnualOutputPence int64  `json:"annual_output_pence"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID == "" {
		t.Error("response missing id")
	}
	if resp.HouseholdsEngaged != 2000 {
		t.Errorf("households_engaged = %d, want 2000", resp.HouseholdsEngaged)
	}
	if resp.AnnualOutputPence != 48000 {
		t.Errorf("annual_output_pence = %d, want 48000", resp.AnnualOutputPence)
	}
}

func TestCreateDomesticIndustry_BadRequest_MalformedJSON(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})

	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages/abc/domestic-industries",
		strings.NewReader(`{nope`))
	req.SetPathValue("id", "abc")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateDomesticIndustry(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestCreateDomesticIndustry_BadRequest_ZeroHouseholds(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})

	body := `{"name":"test","households_engaged":0,"annual_output_pence":1000}`
	req := httptest.NewRequest(http.MethodPost, "/v1/historical-stages/abc/domestic-industries",
		strings.NewReader(body))
	req.SetPathValue("id", "abc")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateDomesticIndustry(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestComputeMarketFormation_Success(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{})

	// § Westphalian flax: 1500 of 2000 households expropriated.
	body := `{"name":"Westphalian flax spinning","households_engaged":2000,"annual_output_pence":48000,"expropriated":1500}`
	req := httptest.NewRequest(http.MethodPost, "/v1/market-formation", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ComputeMarketFormation(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		LabourersProletarianised  int64  `json:"labourers_proletarianised"`
		NewWageLabourers          int64  `json:"new_wage_labourers"`
		DomesticIndustryDestroyed bool   `json:"domestic_industry_destroyed"`
		MarketSizePence           int64  `json:"market_size_pence"`
		Period                    string `json:"period"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.NewWageLabourers != resp.LabourersProletarianised {
		t.Errorf("invariant: new_wage_labourers(%d) != labourers_proletarianised(%d)",
			resp.NewWageLabourers, resp.LabourersProletarianised)
	}
	if resp.NewWageLabourers != 1500 {
		t.Errorf("want 1500 new wage labourers, got %d", resp.NewWageLabourers)
	}
	// 1500 of 2000 households set free → 3/4 of 48000d is commoditised.
	if resp.MarketSizePence != 36000 {
		t.Errorf("want market_size_pence 36000, got %d", resp.MarketSizePence)
	}
	if resp.DomesticIndustryDestroyed {
		t.Error("partial expropriation should not destroy the industry")
	}
}

func TestComputeMarketFormation_BadRequest_MalformedJSON(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{})

	req := httptest.NewRequest(http.MethodPost, "/v1/market-formation", strings.NewReader(`{bad`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ComputeMarketFormation(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestGetHomeMarket_Success(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stageID := seedStageForMarket(t, st)

	_, _ = st.CreateDomesticIndustry(t.Context(), simulation.DomesticIndustry{
		HistoricalStageID: stageID,
		Name:              "Westphalian flax spinning",
		HouseholdsEngaged: 2000,
		AnnualOutputPence: 48000,
	})
	_, _ = st.CreateDomesticIndustry(t.Context(), simulation.DomesticIndustry{
		HistoricalStageID: stageID,
		Name:              "Westphalian linen weaving",
		HouseholdsEngaged: 1000,
		AnnualOutputPence: 24000,
	})

	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})
	req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages/"+string(stageID)+"/home-market", nil)
	req.SetPathValue("id", string(stageID))
	w := httptest.NewRecorder()
	h.GetHomeMarket(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		CommoditisedOutputPence int64 `json:"commoditised_output_pence"`
		WageLabourers           int64 `json:"wage_labourers"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.CommoditisedOutputPence != 72000 {
		t.Errorf("want commoditised_output_pence 72000, got %d", resp.CommoditisedOutputPence)
	}
	if resp.WageLabourers != 3000 {
		t.Errorf("want 3000 wage_labourers, got %d", resp.WageLabourers)
	}
}

func TestGetHomeMarket_NotFound(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})

	req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages/nonexistent/home-market", nil)
	req.SetPathValue("id", "nonexistent")
	w := httptest.NewRecorder()
	h.GetHomeMarket(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetHomeMarket_EmptyReturnsZero(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stageID := seedStageForMarket(t, st)

	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})
	req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages/"+string(stageID)+"/home-market", nil)
	req.SetPathValue("id", string(stageID))
	w := httptest.NewRecorder()
	h.GetHomeMarket(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		CommoditisedOutputPence int64 `json:"commoditised_output_pence"`
		WageLabourers           int64 `json:"wage_labourers"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.CommoditisedOutputPence != 0 || resp.WageLabourers != 0 {
		t.Errorf("empty stage should yield zero home market size, got %+v", resp)
	}
}

func postFormation(h *httpapi.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/market-formation", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ComputeMarketFormation(w, req)
	return w
}

// R-a69baf: bound by the stage's free proletarians. The seeded stage frees
// 40,000 (illustrative); the flax industry (2,000 households) defaults to all
// of its households expropriated.
func TestComputeMarketFormation_BoundByStage(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stageID := seedStageForMarket(t, st)
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})
	base := `"name":"Westphalian flax spinning","households_engaged":2000,"annual_output_pence":48000,"historical_stage_id":"` + string(stageID) + `"`

	w := postFormation(h, `{`+base+`}`)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		NewWageLabourers      int64 `json:"new_wage_labourers"`
		MarketSizePence       int64 `json:"market_size_pence"`
		StageFreeProletarians int64 `json:"stage_free_proletarians"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.NewWageLabourers != 2000 || resp.MarketSizePence != 48000 || resp.StageFreeProletarians != 40000 {
		t.Errorf("got %+v, want 2000 / 48000 / 40000", resp)
	}

	if w := postFormation(h, `{`+base+`,"expropriated":40001}`); w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 above the stage's free proletarians, got %d: %s", w.Code, w.Body.String())
	}
	if w := postFormation(h, `{`+base+`,"expropriated":1500}`); w.Code != http.StatusOK {
		t.Fatalf("want 200 within the stage, got %d: %s", w.Code, w.Body.String())
	}
	missing := strings.Replace(base, string(stageID), "missing", 1)
	if w := postFormation(h, `{`+missing+`}`); w.Code != http.StatusNotFound {
		t.Fatalf("want 404 for unknown stage, got %d", w.Code)
	}
}

// R-6722aa: home market defaults to the stage's expropriated labourers; the
// ?expropriated= query narrows it. Households 2,000 + 1,000 are illustrative
// beside Marx's Westphalian flax.
func TestGetHomeMarket_ExpropriatedQuery(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stageID := seedStageForMarket(t, st) // 40,000 expropriated
	for _, di := range []simulation.DomesticIndustry{
		{HistoricalStageID: stageID, Name: "flax", HouseholdsEngaged: 2000, AnnualOutputPence: 48000},
		{HistoricalStageID: stageID, Name: "weaving", HouseholdsEngaged: 1000, AnnualOutputPence: 24000},
	} {
		if _, err := st.CreateDomesticIndustry(t.Context(), di); err != nil {
			t.Fatalf("seed industry: %v", err)
		}
	}
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})
	get := func(query string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages/"+string(stageID)+"/home-market"+query, nil)
		req.SetPathValue("id", string(stageID))
		w := httptest.NewRecorder()
		h.GetHomeMarket(w, req)
		return w
	}
	decode := func(w *httptest.ResponseRecorder) (out struct {
		CommoditisedOutputPence int64 `json:"commoditised_output_pence"`
		ExpropriatedAllocated   int64 `json:"expropriated_allocated"`
	}) {
		if err := json.NewDecoder(w.Body).Decode(&out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return out
	}

	if got := decode(get("")); got.CommoditisedOutputPence != 72000 || got.ExpropriatedAllocated != 3000 {
		t.Errorf("default: got %+v, want 72000 / 3000", got)
	}
	if got := decode(get("?expropriated=2500")); got.CommoditisedOutputPence != 60000 || got.ExpropriatedAllocated != 2500 {
		t.Errorf("?expropriated=2500: got %+v, want 60000 / 2500", got)
	}
	if got := decode(get("?expropriated=0")); got.CommoditisedOutputPence != 0 {
		t.Errorf("?expropriated=0: want no market, got %+v", got)
	}
	if w := get("?expropriated=40000"); w.Code != http.StatusOK {
		t.Errorf("the stage's own figure: want 200, got %d", w.Code)
	}
	// The override cannot report more wage-labourers than the stage separated
	// from their means of production (#614, R-c42068).
	for _, q := range []string{"?expropriated=-1", "?expropriated=abc", "?expropriated=40001"} {
		if w := get(q); w.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", q, w.Code)
		}
	}
}

// The home market defaults to the stage's free proletarians, which the linked
// Ch. 27 events bound (illustrative magnitudes).
func TestGetHomeMarket_DefaultsToFreeProletarians(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stageID := seedStageForMarket(t, st) // 40,000 expropriated
	if _, err := st.CreateEnclosureEvent(t.Context(), simulation.EnclosureEvent{
		HistoricalStageID: stageID, Period: "illustrative", AcresEnclosed: 1,
		PopulationDisplaced: 40000, NewProletarians: 1000, Beneficiary: "illustrative landlord",
	}); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := st.CreateDomesticIndustry(t.Context(), simulation.DomesticIndustry{
		HistoricalStageID: stageID, Name: "flax", HouseholdsEngaged: 2000, AnnualOutputPence: 48000,
	}); err != nil {
		t.Fatalf("seed industry: %v", err)
	}
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, DomesticIndustries: st, EnclosureEvents: st})
	req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages/"+string(stageID)+"/home-market", nil)
	req.SetPathValue("id", string(stageID))
	w := httptest.NewRecorder()
	h.GetHomeMarket(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		WageLabourers int64 `json:"wage_labourers"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.WageLabourers != 1000 {
		t.Errorf("wage_labourers = %d, want 1000", resp.WageLabourers)
	}
}
