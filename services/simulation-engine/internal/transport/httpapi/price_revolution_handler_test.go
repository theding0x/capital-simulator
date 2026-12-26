package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

func newPriceRevolutionHandler() *httpapi.Handler {
	mem := store.NewMemory()
	return httpapi.New(nil, httpapi.Deps{PriceRevolutions: mem})
}

func TestCreatePriceRevolution_MPEvent(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	// Spinning Mill 1871: cotton price falls 15%.
	body := `{
		"industrial_capital_id": "test-ic-001",
		"affecting": "means_of_production",
		"direction_pence": -7200,
		"basis_points_change": -1500,
		"old_advance_pence": 48000
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["revalued_capital"] == nil {
		t.Error("expected revalued_capital in response")
	}
	if w.Header().Get("Location") == "" {
		t.Error("expected Location header")
	}
}

func TestCreatePriceRevolution_OutputEvent(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	// 1857 Crisis: output price falls 10%.
	body := `{
		"industrial_capital_id": "test-ic-002",
		"affecting": "output",
		"direction_pence": -6000,
		"basis_points_change": 0,
		"expected_realisation_pence": 60000,
		"actual_realisation_pence": 54000
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["realised_delta"] == nil {
		t.Error("expected realised_delta in response")
	}
}

func TestCreatePriceRevolution_MissingIndustrialCapitalID(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions",
		bytes.NewBufferString(`{"affecting":"output"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreatePriceRevolution_BadJSON(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions",
		bytes.NewBufferString(`not json`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetPriceRevolution_RoundTrip(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	body := `{
		"industrial_capital_id": "test-ic-003",
		"affecting": "means_of_production",
		"direction_pence": -7200,
		"basis_points_change": -1500,
		"old_advance_pence": 48000
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
	}

	var created map[string]any
	_ = json.NewDecoder(w.Body).Decode(&created)
	evt, _ := created["event"].(map[string]any)
	id, _ := evt["id"].(string)

	getReq := httptest.NewRequest(http.MethodGet, "/v1/price-revolutions/"+id, nil)
	getReq.SetPathValue("id", id)
	gw := httptest.NewRecorder()
	h.GetPriceRevolution(gw, getReq)

	if gw.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", gw.Code)
	}
	var got map[string]any
	_ = json.NewDecoder(gw.Body).Decode(&got)
	gotEvt, _ := got["event"].(map[string]any)
	if gotEvt["id"] != id {
		t.Errorf("id mismatch: want %s, got %v", id, gotEvt["id"])
	}
	// inventory_revaluations must be a non-nil slice, never null.
	if got["inventory_revaluations"] == nil {
		t.Error("inventory_revaluations must not be null")
	}
}

func TestGetPriceRevolution_NotFound(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/price-revolutions/nonexistent", nil)
	req.SetPathValue("id", "nonexistent")
	w := httptest.NewRecorder()
	h.GetPriceRevolution(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestRecordPriceRevolutionCase(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	body := `{
		"industrial_capital_id": "test-ic-004",
		"affecting": "means_of_production",
		"direction_pence": -7200,
		"basis_points_change": -1500,
		"old_advance_pence": 48000
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)
	var created map[string]any
	_ = json.NewDecoder(w.Body).Decode(&created)
	evt, _ := created["event"].(map[string]any)
	id, _ := evt["id"].(string)

	caseReq := httptest.NewRequest(http.MethodPost,
		"/v1/price-revolutions/"+id+"/price-case",
		bytes.NewBufferString(`{"fall_case":"same_scale"}`))
	caseReq.Header.Set("Content-Type", "application/json")
	caseReq.SetPathValue("id", id)
	cw := httptest.NewRecorder()
	h.RecordPriceRevolutionCase(cw, caseReq)

	if cw.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", cw.Code, cw.Body.String())
	}
}

func TestRecordInventoryRevaluation(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	// 5000 lbs × (10p − 12p) = −10000p paper loss.
	body := `{
		"industrial_capital_id": "test-ic-005",
		"commodity_id": "raw-cotton-1871",
		"quantity_held": 5000,
		"old_unit_pence": 12,
		"new_unit_pence": 10
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/inventory-revaluations", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.RecordInventoryRevaluation(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["delta_pence"].(float64) != -10000 {
		t.Errorf("expected delta_pence=-10000, got %v", resp["delta_pence"])
	}
}

func TestRecordSpeculativeHold(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	body := `{
		"industrial_capital_id": "test-ic-006",
		"commodity_id": "manchester-cotton-1857",
		"anticipated_direction": 1
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/speculative-holds", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.RecordSpeculativeHold(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetCompoundCapitalAdjustment(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	req := httptest.NewRequest(http.MethodGet,
		"/v1/price-revolutions/compound?industrial_capital_id=test-ic-007&period=1871-Q1", nil)
	w := httptest.NewRecorder()
	h.GetCompoundCapitalAdjustment(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["net_effect_pence"] == nil {
		t.Error("expected net_effect_pence in response")
	}
}

func TestGetCompoundCapitalAdjustment_MissingParams(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/price-revolutions/compound", nil)
	w := httptest.NewRecorder()
	h.GetCompoundCapitalAdjustment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func postPriceRevolution(t *testing.T, h *httpapi.Handler, body string, wantCode int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/price-revolutions", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.CreatePriceRevolution(w, req)
	if w.Code != wantCode {
		t.Fatalf("expected %d, got %d: %s", wantCode, w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// §V: materials alone fall by one half on £900, "A sum of £360 is therefore
// released"; a rise of one half on all £900 ties up £450.
func TestCreatePriceRevolution_EmitsMoneyCapital(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, body, key, absent string
		newAdvance, amount      float64
	}{
		{"materials fall", `{"industrial_capital_id":"ic","affecting":"means_of_production","direction_pence":-36000,
			"basis_points_change":-5000,"old_advance_pence":90000,"affected_advance_pence":72000}`,
			"set_free", "tied_up", 54000, 36000},
		{"prices rise", `{"industrial_capital_id":"ic","affecting":"labour_power","direction_pence":45000,
			"basis_points_change":5000,"old_advance_pence":90000}`,
			"tied_up", "set_free", 135000, 45000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := newPriceRevolutionHandler()
			created := postPriceRevolution(t, h, tc.body, http.StatusCreated)

			id := created["event"].(map[string]any)["id"].(string)
			getReq := httptest.NewRequest(http.MethodGet, "/v1/price-revolutions/"+id, nil)
			getReq.SetPathValue("id", id)
			gw := httptest.NewRecorder()
			h.GetPriceRevolution(gw, getReq)
			var got map[string]any
			if err := json.NewDecoder(gw.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}

			for _, resp := range []map[string]any{created, got} {
				money, ok := resp[tc.key].(map[string]any)
				if !ok {
					t.Fatalf("missing %s: %v", tc.key, resp)
				}
				if money["amount_pence"] != tc.amount || money["value_revolution_event_id"] != id {
					t.Errorf("%s = %v", tc.key, money)
				}
				if resp[tc.absent] != nil {
					t.Errorf("unexpected %s", tc.absent)
				}
				if adv := resp["revalued_capital"].(map[string]any)["new_advance_pence"]; adv != tc.newAdvance {
					t.Errorf("new_advance_pence = %v, want %v", adv, tc.newAdvance)
				}
			}
		})
	}
}

func TestCreatePriceRevolution_BadRevaluation(t *testing.T) {
	t.Parallel()
	postPriceRevolution(t, newPriceRevolutionHandler(), `{"industrial_capital_id":"ic","affecting":"means_of_production",
		"direction_pence":-1,"basis_points_change":-5000,"old_advance_pence":100,"affected_advance_pence":101}`,
		http.StatusBadRequest)
}

func getCompound(t *testing.T, h *httpapi.Handler, period string, wantCode int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet,
		"/v1/price-revolutions/compound?industrial_capital_id=ic&period="+period, nil)
	w := httptest.NewRecorder()
	h.GetCompoundCapitalAdjustment(w, req)
	if w.Code != wantCode {
		t.Fatalf("expected %d, got %d: %s", wantCode, w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestGetCompoundCapitalAdjustment_FiltersByPeriod(t *testing.T) {
	t.Parallel()
	h := newPriceRevolutionHandler()
	// A release of 36000 and a 5000 loss on output in 1871; a 2000 loss on
	// stock in 1871; further movements in 1872 that 1871 must not see.
	for _, body := range []string{
		`{"industrial_capital_id":"ic","affecting":"means_of_production","direction_pence":-36000,
			"basis_points_change":-5000,"old_advance_pence":90000,"affected_advance_pence":72000,"occurred_at":"1871-02-01T00:00:00Z"}`,
		`{"industrial_capital_id":"ic","affecting":"output","direction_pence":-5000,"basis_points_change":-1000,
			"expected_realisation_pence":50000,"actual_realisation_pence":45000,"occurred_at":"1871-05-01T00:00:00Z"}`,
		`{"industrial_capital_id":"ic","affecting":"output","direction_pence":-700,"basis_points_change":-100,
			"expected_realisation_pence":70000,"actual_realisation_pence":69300,"occurred_at":"1872-01-01T00:00:00Z"}`,
	} {
		postPriceRevolution(t, h, body, http.StatusCreated)
	}
	for _, when := range []string{"1871-03-01T00:00:00Z", "1872-03-01T00:00:00Z"} {
		req := httptest.NewRequest(http.MethodPost, "/v1/inventory-revaluations", bytes.NewBufferString(
			`{"industrial_capital_id":"ic","commodity_id":"cotton","quantity_held":1000,"old_unit_pence":10,"new_unit_pence":8,"occurred_at":"`+when+`"}`))
		w := httptest.NewRecorder()
		h.RecordInventoryRevaluation(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("inventory: %d %s", w.Code, w.Body.String())
		}
	}

	tests := []struct {
		period                                     string
		revaluation, realisation, inventory, netEf float64
	}{
		{"1871", -36000, -5000, -2000, -7000},
		{"1871-Q1", -36000, 0, -2000, -2000},
		{"1871-05", 0, -5000, 0, -5000},
		{"1860", 0, 0, 0, 0},
	}
	for _, tc := range tests {
		got := getCompound(t, h, tc.period, http.StatusOK)
		if got["period"] != tc.period || got["revaluation_delta_pence"] != tc.revaluation ||
			got["realisation_delta_pence"] != tc.realisation || got["inventory_delta_pence"] != tc.inventory ||
			got["net_effect_pence"] != tc.netEf {
			t.Errorf("%s: %v", tc.period, got)
		}
	}
	getCompound(t, h, "lifetime", http.StatusBadRequest)
}
