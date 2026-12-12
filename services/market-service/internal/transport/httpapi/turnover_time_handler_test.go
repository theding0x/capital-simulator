package httpapi_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

func newTTHandler(t *testing.T) *httpapi.Handler {
	t.Helper()
	h := httpapi.New(store.NewMemory(), slog.Default())
	h.Circuits = millCircuits()
	return h
}

// createSpinningMill1871TT creates a TurnoverTime for the SpinningMill1871 fixture
// and returns the created id.
func createSpinningMill1871TT(t *testing.T, h *httpapi.Handler) string {
	t.Helper()
	return createTT(t, h, "5eed000000000000000502")
}

// createTT creates a TurnoverTime for the industrial capital ic.
func createTT(t *testing.T, h *httpapi.Handler, ic string) string {
	t.Helper()
	body := `{"industrial_capital_id":"` + ic + `"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateTurnoverTime(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create TurnoverTime status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	id, _ := resp["id"].(string)
	if id == "" {
		t.Fatal("create TurnoverTime response missing id")
	}
	return id
}

func TestCreateTurnoverTime_Created(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	body := `{"industrial_capital_id":"5eed000000000000000502"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateTurnoverTime(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["id"] == nil || resp["id"] == "" {
		t.Error("response missing id")
	}
	if resp["industrial_capital_id"] != "5eed000000000000000502" {
		t.Errorf("industrial_capital_id = %v, want 5eed000000000000000502", resp["industrial_capital_id"])
	}
}

func TestCreateTurnoverTime_MissingIndustrialCapitalID(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	body := `{"industrial_capital_id":""}`
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateTurnoverTime(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 for missing industrial_capital_id", w.Code)
	}
}

func TestCreateTurnoverTime_BadJSON(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time", strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateTurnoverTime(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 for malformed JSON", w.Code)
	}
}

func TestGetTurnoverTime_NotFound(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/doesnotexist", nil)
	req.SetPathValue("id", "doesnotexist")
	w := httptest.NewRecorder()
	h.GetTurnoverTime(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestListTurnoverTimes_NonNullEmpty(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time", nil)
	w := httptest.NewRecorder()
	h.ListTurnoverTimes(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["items"] == nil {
		t.Error("items must not be null — empty slice must be []")
	}
}

func TestAddLabourTime_UpdatesProduction(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)

	// 1-week labour time in nanoseconds.
	weekNanos := int64(7 * 24 * 60 * 60 * 1_000_000_000)
	body := `{"nanos":604800000000000}`
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/"+id+"/labour-time", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.AddLabourTime(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("AddLabourTime status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	prod, _ := resp["production"].(map[string]any)
	if prod == nil {
		t.Fatal("response missing production")
	}
	got, _ := prod["labour_time_nanos"].(float64)
	if int64(got) != weekNanos {
		t.Errorf("labour_time_nanos = %d, want %d", int64(got), weekNanos)
	}
}

func TestAddLabourTime_NotFound(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	body := `{"nanos":1000}`
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/ghost/labour-time", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", "ghost")
	w := httptest.NewRecorder()
	h.AddLabourTime(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

// TestAddLabourTime_ConcurrentCirculationRejected verifies the invariant:
// production sub-spans cannot be added while a selling phase is open.
// §: "production time and circulation time are mutually exclusive."
func TestAddLabourTime_ConcurrentCirculationRejected(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)

	// Open a selling phase.
	sellBody := `{"industrial_capital_id":"5eed000000000000000502","commodity_circuit_id":"mill-commodity-circuit","opened_at":"1871-01-01T00:00:00Z"}`
	sr := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/"+id+"/selling-phase", strings.NewReader(sellBody))
	sr.Header.Set("Content-Type", "application/json")
	sr.SetPathValue("id", id)
	sw := httptest.NewRecorder()
	h.RecordSellingPhase(sw, sr)
	if sw.Code != http.StatusCreated {
		t.Fatalf("open selling phase status = %d, want 201", sw.Code)
	}

	// Try to add labour time while selling phase is open — must be rejected.
	labourBody := `{"nanos":1000}`
	lr := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/"+id+"/labour-time", strings.NewReader(labourBody))
	lr.Header.Set("Content-Type", "application/json")
	lr.SetPathValue("id", id)
	lw := httptest.NewRecorder()
	h.AddLabourTime(lw, lr)
	if lw.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 (concurrent production and circulation)", lw.Code)
	}
}

func TestGetActiveFraction_ReturnsValidRange(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)

	// Add 1-week labour time.
	labourBody := `{"nanos":604800000000000}`
	lr := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/"+id+"/labour-time", strings.NewReader(labourBody))
	lr.Header.Set("Content-Type", "application/json")
	lr.SetPathValue("id", id)
	lw := httptest.NewRecorder()
	h.AddLabourTime(lw, lr)
	if lw.Code != http.StatusOK {
		t.Fatalf("AddLabourTime: %d", lw.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/"+id+"/active-fraction", nil)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.GetActiveFraction(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GetActiveFraction status = %d; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	bp, _ := resp["active_fraction_basis_points"].(float64)
	// With no circulation, active fraction must be 10000 (100%).
	if int64(bp) != 10000 {
		t.Errorf("active_fraction_basis_points = %v, want 10000 (no circulation)", bp)
	}
	// The same week in simulation-engine's minutes, and n against the
	// 365-day year: 525600/10080 = 52.14 → 521,429 bp, the value
	// simulation-engine's TurnoverNumber gives (#526, R-824d76).
	for key, want := range map[string]int64{
		"production_minutes": 10080, "circulation_minutes": 0, "total_minutes": 10080,
		"year_minutes": 525600, "turnover_number_basis_points": 521429,
	} {
		if got, _ := resp[key].(float64); int64(got) != want {
			t.Errorf("%s = %v, want %d", key, resp[key], want)
		}
	}

	// Named as Ch. 16's 50-week year, the week is n = 50.
	req = httptest.NewRequest(http.MethodGet, "/v1/turnover-time/"+id+"/active-fraction?year_minutes=504000", nil)
	req.SetPathValue("id", id)
	w = httptest.NewRecorder()
	h.GetActiveFraction(w, req)
	resp = map[string]any{}
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if got, _ := resp["turnover_number_basis_points"].(float64); int64(got) != 500000 {
		t.Errorf("50-week year: n = %v, want 500000", resp["turnover_number_basis_points"])
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/turnover-time/"+id+"/active-fraction?year_minutes=7", nil)
	req.SetPathValue("id", id)
	w = httptest.NewRecorder()
	h.GetActiveFraction(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("unnamed year: status %d, want 400", w.Code)
	}
}

func TestGetActiveFraction_NotFound(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/ghost/active-fraction", nil)
	req.SetPathValue("id", "ghost")
	w := httptest.NewRecorder()
	h.GetActiveFraction(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestSetPerishability_Created(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	// Milk: 2-day window (172800000000000 ns).
	body := `{"commodity_id":"milk-cid","window_nanos":172800000000000}`
	req := httptest.NewRequest(http.MethodPost, "/v1/perishability", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SetPerishability(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("SetPerishability status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["id"] == nil || resp["id"] == "" {
		t.Error("response missing id")
	}
	if resp["commodity_id"] != "milk-cid" {
		t.Errorf("commodity_id = %v, want milk-cid", resp["commodity_id"])
	}
	if resp["window_nanos"] != float64(172800000000000) {
		t.Errorf("window_nanos = %v, want 172800000000000", resp["window_nanos"])
	}
}

func TestSetMarketSeparation_Created(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	body := `{"industrial_capital_id":"5eed000000000000000502","selling_market_id":"manchester","buying_market_id":"liverpool"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/market-separation", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SetMarketSeparation(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("SetMarketSeparation status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["id"] == nil || resp["id"] == "" {
		t.Error("response missing id")
	}
}

// postTT issues a POST to a turnover-time sub-route on the given handler.
func postTT(t *testing.T, fn http.HandlerFunc, id, path, body string, extra map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/"+id+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	for k, v := range extra {
		req.SetPathValue(k, v)
	}
	w := httptest.NewRecorder()
	fn(w, req)
	return w
}

func getTT(t *testing.T, h *httpapi.Handler, id string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/"+id, nil)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.GetTurnoverTime(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("get status = %d; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return resp
}

func latentNanos(t *testing.T, h *httpapi.Handler, id string) float64 {
	t.Helper()
	prod, _ := getTT(t, h, id)["production"].(map[string]any)
	return prod["latent_nanos"].(float64)
}

func openSelling(t *testing.T, h *httpapi.Handler, id string) {
	t.Helper()
	body := `{"industrial_capital_id":"5eed000000000000000502","commodity_circuit_id":"mill-commodity-circuit","opened_at":"1871-01-01T00:00:00Z"}`
	if w := postTT(t, h.RecordSellingPhase, id, "/selling-phase", body, nil); w.Code != http.StatusCreated {
		t.Fatalf("open selling phase status = %d", w.Code)
	}
}

// TestRecordLatentMP_DurationNotRegistrationCount covers issue #526
// (R-930b05): registering latent capital used to add a fixed 1-second tick,
// so LatentNanos counted registrations. Registering the £50 cotton
// stockpile twice while it is still latent adds nothing; entering production
// a week after it was held adds exactly that week.
func TestRecordLatentMP_DurationNotRegistrationCount(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)

	body := `{"industrial_capital_id":"5eed000000000000000502","pence":12000,"held_at":"1871-01-01T00:00:00Z"}`
	var lpcID string
	for i := 0; i < 2; i++ {
		w := postTT(t, h.RecordLatentMP, id, "/latent-mp", body, nil)
		if w.Code != http.StatusCreated {
			t.Fatalf("latent-mp status = %d; body: %s", w.Code, w.Body.String())
		}
		var resp map[string]any
		_ = json.NewDecoder(w.Body).Decode(&resp)
		lpcID, _ = resp["id"].(string)
	}
	if got := latentNanos(t, h, id); got != 0 {
		t.Fatalf("latent_nanos after two still-latent registrations = %v, want 0", got)
	}

	w := postTT(t, h.EnterLatentProduction, id, "/latent-mp/"+lpcID+"/enter-production",
		`{"entered_production_at":"1871-01-08T00:00:00Z"}`, map[string]string{"lpc_id": lpcID})
	if w.Code != http.StatusOK {
		t.Fatalf("enter-production status = %d; body: %s", w.Code, w.Body.String())
	}
	if got, want := latentNanos(t, h, id), float64(7*24*time.Hour); got != want {
		t.Fatalf("latent_nanos = %v, want %v (one week)", got, want)
	}

	// Entering twice is refused: the span is already closed.
	w = postTT(t, h.EnterLatentProduction, id, "/latent-mp/"+lpcID+"/enter-production",
		`{"entered_production_at":"1871-01-09T00:00:00Z"}`, map[string]string{"lpc_id": lpcID})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("second entry status = %d, want 422", w.Code)
	}
}

// TestRecordLatentMP_ClosedSpanAtRegistration accepts a span that is already
// closed when registered (entered_production_at given) and counts it once.
func TestRecordLatentMP_ClosedSpanAtRegistration(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)
	body := `{"industrial_capital_id":"5eed000000000000000502","pence":12000,"held_at":"1871-01-01T00:00:00Z","entered_production_at":"1871-01-03T00:00:00Z"}`
	if w := postTT(t, h.RecordLatentMP, id, "/latent-mp", body, nil); w.Code != http.StatusCreated {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body.String())
	}
	if got, want := latentNanos(t, h, id), float64(48*time.Hour); got != want {
		t.Fatalf("latent_nanos = %v, want %v", got, want)
	}
	bad := `{"industrial_capital_id":"5eed000000000000000502","pence":12000,"held_at":"1871-01-03T00:00:00Z","entered_production_at":"1871-01-01T00:00:00Z"}`
	if w := postTT(t, h.RecordLatentMP, id, "/latent-mp", bad, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("entry before held: status = %d, want 400", w.Code)
	}
}

// TestProductionSpans_RefusedWhileCirculating extends the mutual-exclusion
// invariant ("Time of circulation and time of production mutually exclude
// each other") from labour-time to the other production sub-spans: latent
// time and natural-process time cannot accrue while a selling phase is open.
func TestProductionSpans_RefusedWhileCirculating(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)
	openSelling(t, h, id)

	latent := `{"industrial_capital_id":"5eed000000000000000502","pence":12000,"held_at":"1871-01-01T00:00:00Z","entered_production_at":"1871-01-03T00:00:00Z"}`
	if w := postTT(t, h.RecordLatentMP, id, "/latent-mp", latent, nil); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("latent-mp while circulating: status = %d, want 422", w.Code)
	}
	natural := `{"industrial_capital_id":"5eed000000000000000502","process":"fermentation","duration_nanos":1209600000000000,"started_at":"1871-03-01T00:00:00Z"}`
	if w := postTT(t, h.RecordNaturalProcess, id, "/natural-process", natural, nil); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("natural-process while circulating: status = %d, want 422", w.Code)
	}
	prod, _ := getTT(t, h, id)["production"].(map[string]any)
	if prod["latent_nanos"].(float64) != 0 || prod["natural_process_nanos"].(float64) != 0 {
		t.Errorf("refused spans still accrued: %v", prod)
	}
}

// TestEnterLatentProduction_Errors covers the new endpoint's refusals: an
// unknown or foreign lpc_id is 404, a missing or pre-held entry time is 400,
// and entry while circulation is open is 422.
func TestEnterLatentProduction_Errors(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)
	other := createSpinningMill1871TT(t, h)
	body := `{"industrial_capital_id":"5eed000000000000000502","pence":12000,"held_at":"1871-01-08T00:00:00Z"}`
	w := postTT(t, h.RecordLatentMP, id, "/latent-mp", body, nil)
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	lpcID, _ := resp["id"].(string)

	enter := func(tt, lpc, b string) int {
		return postTT(t, h.EnterLatentProduction, tt, "/latent-mp/"+lpc+"/enter-production", b, map[string]string{"lpc_id": lpc}).Code
	}
	if c := enter(id, "ghost", `{"entered_production_at":"1871-01-09T00:00:00Z"}`); c != http.StatusNotFound {
		t.Errorf("unknown lpc: %d, want 404", c)
	}
	if c := enter(other, lpcID, `{"entered_production_at":"1871-01-09T00:00:00Z"}`); c != http.StatusNotFound {
		t.Errorf("lpc of another turnover: %d, want 404", c)
	}
	if c := enter(id, lpcID, `{}`); c != http.StatusBadRequest {
		t.Errorf("missing entered_production_at: %d, want 400", c)
	}
	if c := enter(id, lpcID, `{"entered_production_at":"1871-01-01T00:00:00Z"}`); c != http.StatusBadRequest {
		t.Errorf("entry before held_at: %d, want 400", c)
	}
	openSelling(t, h, id)
	if c := enter(id, lpcID, `{"entered_production_at":"1871-01-09T00:00:00Z"}`); c != http.StatusUnprocessableEntity {
		t.Errorf("entry while circulating: %d, want 422", c)
	}
}

// TestRecordNaturalProcess_NegativeDuration refuses a span that would
// subtract production time.
func TestRecordNaturalProcess_NegativeDuration(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	id := createSpinningMill1871TT(t, h)
	body := `{"industrial_capital_id":"5eed000000000000000502","process":"ripening","duration_nanos":-1,"started_at":"1871-03-01T00:00:00Z"}`
	if w := postTT(t, h.RecordNaturalProcess, id, "/natural-process", body, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}
