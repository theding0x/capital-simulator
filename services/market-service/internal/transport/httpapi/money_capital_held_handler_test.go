package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// Marx's India case: eight months (240 days) before the money returns.
func TestGetMoneyCapitalAdvance_India(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("GET", "/v1/money-capital-advance?wages_pence_per_day=4800&materials_pence_per_day=24000&wage_interval_days=7&supply_renewal_days=30&return_days=240", nil)
	w := httptest.NewRecorder()
	h.GetMoneyCapitalAdvance(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var got circulation.MoneyCapitalAdvanceResult
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.MaterialReservePence != 30*24000 || got.AdvanceAgainstReturnPence != 240*28800 {
		t.Errorf("got %+v", got)
	}
}

func TestGetMoneyCapitalAdvance_BadInput(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	for _, q := range []string{
		"wages_pence_per_day=x&materials_pence_per_day=1&wage_interval_days=1&supply_renewal_days=1&return_days=0",
		"wages_pence_per_day=1&materials_pence_per_day=1&wage_interval_days=0&supply_renewal_days=1&return_days=0",
		"wages_pence_per_day=1&materials_pence_per_day=1&wage_interval_days=1&supply_renewal_days=1",
	} {
		w := httptest.NewRecorder()
		h.GetMoneyCapitalAdvance(w, httptest.NewRequest("GET", "/v1/money-capital-advance?"+q, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", q, w.Code)
		}
	}
}

func TestGetCirculationSpeedEffect(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("GET", "/v1/circulation-speed-effect?old_lag_minutes_per_km=20&new_lag_minutes_per_km=12&distance_meters=9000000&outlay_pence_per_day=24000", nil)
	w := httptest.NewRecorder()
	h.GetCirculationSpeedEffect(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var got circulation.MoneyCapitalChange
	_ = json.NewDecoder(w.Body).Decode(&got)
	if got.Kind != circulation.MoneyCapitalSetFree || got.AmountPence != 100*24000 {
		t.Errorf("got %+v", got)
	}

	for _, q := range []string{
		"old_lag_minutes_per_km=-1&new_lag_minutes_per_km=1&distance_meters=1&outlay_pence_per_day=1",
		"old_lag_minutes_per_km=1&new_lag_minutes_per_km=1&distance_meters=1",
	} {
		w := httptest.NewRecorder()
		h.GetCirculationSpeedEffect(w, httptest.NewRequest("GET", "/v1/circulation-speed-effect?"+q, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", q, w.Code)
		}
	}
}

// A historical rate entered with effective_at can be superseded by a dated
// improvement; without it the rate holds from now and a historical
// improvement predates it.
func TestDistanceLag_EffectiveAtAllowsHistoricalImprovement(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	post := func(path string, body string, fn func(http.ResponseWriter, *http.Request)) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		fn(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
		return w
	}
	w := post("/v1/distance-lag", `{"market_id":"london-calcutta","distance_meters":9000000,"lag_minutes_per_km":58,"effective_at":"1845-01-01T00:00:00Z"}`, h.CreateDistanceLagRelation)
	if w.Code != http.StatusCreated {
		t.Fatalf("relation: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var rel circulation.DistanceLagRelation
	_ = json.NewDecoder(w.Body).Decode(&rel)
	if rel.CreatedAt.Year() != 1845 {
		t.Errorf("created_at = %v, want 1845", rel.CreatedAt)
	}
	imp := `{"market_id":"london-calcutta","old_lag_minutes_per_km":58,"new_lag_minutes_per_km":1,"reason":"telegraph","effective_at":"1870-01-01T00:00:00Z"}`
	if w := post("/v1/circulation-speed-improvements", imp, h.CreateCirculationSpeedImprovement); w.Code != http.StatusCreated {
		t.Errorf("improvement: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if w := post("/v1/distance-lag", `{"market_id":"x","effective_at":"nope"}`, h.CreateDistanceLagRelation); w.Code != http.StatusBadRequest {
		t.Errorf("bad effective_at: expected 400, got %d", w.Code)
	}
	same := `{"market_id":"london-calcutta","old_lag_minutes_per_km":1,"new_lag_minutes_per_km":1,"reason":"other","effective_at":"1880-01-01T00:00:00Z"}`
	if w := post("/v1/circulation-speed-improvements", same, h.CreateCirculationSpeedImprovement); w.Code != http.StatusBadRequest {
		t.Errorf("equal rates: expected 400, got %d", w.Code)
	}
}
