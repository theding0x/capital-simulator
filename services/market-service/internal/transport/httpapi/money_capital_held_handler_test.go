package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
