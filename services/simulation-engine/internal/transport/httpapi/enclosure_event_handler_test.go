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

const sutherlandBody = `{
  "period": "1814–1820",
  "acres_enclosed": 794000,
  "population_displaced": 15000,
  "beneficiary": "Countess of Sutherland"
}`

func TestCreateEnclosureEvent_Success(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: st})

	req := httptest.NewRequest(http.MethodPost, "/v1/enclosure-events", strings.NewReader(sutherlandBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateEnclosureEvent(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); !strings.HasPrefix(loc, "/v1/enclosure-events/") {
		t.Errorf("missing or wrong Location header: %q", loc)
	}
	var resp struct {
		ID                  string `json:"id"`
		AcresEnclosed       int64  `json:"acres_enclosed"`
		PopulationDisplaced int64  `json:"population_displaced"`
		Beneficiary         string `json:"beneficiary"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID == "" {
		t.Error("response missing id")
	}
	if resp.AcresEnclosed != 794000 {
		t.Errorf("acres_enclosed = %d, want 794000", resp.AcresEnclosed)
	}
	if resp.PopulationDisplaced != 15000 {
		t.Errorf("population_displaced = %d, want 15000", resp.PopulationDisplaced)
	}
	if resp.Beneficiary != "Countess of Sutherland" {
		t.Errorf("beneficiary = %q, want Countess of Sutherland", resp.Beneficiary)
	}
}

func TestCreateEnclosureEvent_BadRequest_MalformedJSON(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: store.NewMemory()})
	req := httptest.NewRequest(http.MethodPost, "/v1/enclosure-events", strings.NewReader(`{nope`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateEnclosureEvent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestCreateEnclosureEvent_BadRequest_ZeroAcres(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: store.NewMemory()})
	body := `{"period":"1450–1540","acres_enclosed":0,"population_displaced":40000,"beneficiary":"landed gentry"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/enclosure-events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateEnclosureEvent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateEnclosureEvent_BadRequest_MissingPeriod(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: store.NewMemory()})
	body := `{"period":"","acres_enclosed":500000,"population_displaced":40000,"beneficiary":"landed gentry"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/enclosure-events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateEnclosureEvent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestListEnclosureEvents_ReturnsNonNilSlice(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: store.NewMemory()})
	req := httptest.NewRequest(http.MethodGet, "/v1/enclosure-events", nil)
	w := httptest.NewRecorder()
	h.ListEnclosureEvents(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if got := strings.TrimSpace(w.Body.String()); got == "null" {
		t.Errorf("response is null, want []: %q", got)
	}
}

func TestListEnclosureEvents_ReturnsCreated(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: st})

	createReq := httptest.NewRequest(http.MethodPost, "/v1/enclosure-events",
		strings.NewReader(`{"period":"1760–1820","acres_enclosed":3000000,"population_displaced":150000,"beneficiary":"improving landlords"}`))
	createReq.Header.Set("Content-Type", "application/json")
	cw := httptest.NewRecorder()
	h.CreateEnclosureEvent(cw, createReq)
	if cw.Code != http.StatusCreated {
		t.Fatalf("create want 201, got %d: %s", cw.Code, cw.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/enclosure-events", nil)
	w := httptest.NewRecorder()
	h.ListEnclosureEvents(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var got []map[string]any
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 event, got %d", len(got))
	}
	if got[0]["beneficiary"] != "improving landlords" {
		t.Errorf("beneficiary = %v, want improving landlords", got[0]["beneficiary"])
	}
}
func stageWithLabourers(t *testing.T, st *store.Memory, labourers int64) simulation.HistoricalStage {
	t.Helper()
	stage, err := st.CreateHistoricalStage(t.Context(), simulation.HistoricalStage{
		Name: "England 15th-18th c.",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1450-1640", Method: "enclosure", LabourersExpropriated: labourers, CapitalFormed: 80000},
		},
	})
	if err != nil {
		t.Fatalf("seed stage: %v", err)
	}
	return stage
}

func postEnclosure(h *httpapi.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/enclosure-events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateEnclosureEvent(w, req)
	return w
}

// R-f5a6f0/R-50f24d: Sutherland (15,000 inhabitants, 794,000 acres, Ch. 27
// l.47) linked to a stage; the stage's 20,000 labourers are illustrative.
func TestCreateEnclosureEvent_LinkedToStage(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage := stageWithLabourers(t, st, 20000)
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})

	body := `{"historical_stage_id":"` + string(stage.ID) + `","period":"1814–1820","acres_enclosed":794000,` +
		`"population_displaced":15000,"new_proletarians":15000,"beneficiary":"Countess of Sutherland"}`
	w := postEnclosure(h, body)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		HistoricalStageID string `json:"historical_stage_id"`
		NewProletarians   int64  `json:"new_proletarians"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.HistoricalStageID != string(stage.ID) || resp.NewProletarians != 15000 {
		t.Errorf("got %+v", resp)
	}

	// A second wave pushing the total beyond the stage's 20,000 is refused.
	over := `{"historical_stage_id":"` + string(stage.ID) + `","period":"illustrative","acres_enclosed":1000,` +
		`"population_displaced":5001,"beneficiary":"illustrative landlord"}`
	if w := postEnclosure(h, over); w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for exceeding the stage, got %d: %s", w.Code, w.Body.String())
	}
	exact := strings.Replace(over, "5001", "5000", 1)
	if w := postEnclosure(h, exact); w.Code != http.StatusCreated {
		t.Fatalf("want 201 at exactly the stage total, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateEnclosureEvent_UnknownStage404(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})
	body := `{"historical_stage_id":"missing","period":"1814–1820","acres_enclosed":794000,"population_displaced":1,"beneficiary":"x"}`
	if w := postEnclosure(h, body); w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateEnclosureEvent_BadRequest_ProletariansExceedDisplaced(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EnclosureEvents: store.NewMemory()})
	body := `{"period":"1814–1820","acres_enclosed":794000,"population_displaced":10,"new_proletarians":11,"beneficiary":"x"}`
	if w := postEnclosure(h, body); w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestListExpropriationEpisodes(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	stage := stageWithLabourers(t, st, 20000)
	h := httpapi.New(nil, httpapi.Deps{HistoricalStages: st, EnclosureEvents: st})

	get := func(id string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/v1/historical-stages/"+id+"/expropriation-episodes", nil)
		req.SetPathValue("id", id)
		w := httptest.NewRecorder()
		h.ListExpropriationEpisodes(w, req)
		return w
	}

	t.Run("empty stage yields empty arrays, not null", func(t *testing.T) {
		w := get(string(stage.ID))
		if w.Code != http.StatusOK {
			t.Fatalf("want 200, got %d", w.Code)
		}
		if body := w.Body.String(); strings.Contains(body, "null") {
			t.Errorf("response must not contain null: %s", body)
		}
	})

	_ = postEnclosure(h, `{"historical_stage_id":"`+string(stage.ID)+`","period":"1814–1820","acres_enclosed":794000,`+
		`"population_displaced":15000,"new_proletarians":15000,"beneficiary":"Countess of Sutherland"}`)

	t.Run("totals follow linked events", func(t *testing.T) {
		w := get(string(stage.ID))
		var resp struct {
			Episodes                   []simulation.ExpropriationEpisode `json:"episodes"`
			TotalPeasantsDispossessed  int64                             `json:"total_peasants_dispossessed"`
			TotalProletarians          int64                             `json:"total_proletarians"`
			TotalAcresEnclosed         int64                             `json:"total_acres_enclosed"`
			StageLabourersExpropriated int64                             `json:"stage_labourers_expropriated"`
		}
		if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(resp.Episodes) != 1 || resp.TotalPeasantsDispossessed != 15000 || resp.TotalProletarians != 15000 ||
			resp.TotalAcresEnclosed != 794000 || resp.StageLabourersExpropriated != 20000 {
			t.Errorf("got %+v", resp)
		}
	})

	t.Run("unknown stage is 404", func(t *testing.T) {
		if w := get("missing"); w.Code != http.StatusNotFound {
			t.Fatalf("want 404, got %d", w.Code)
		}
	})
}
