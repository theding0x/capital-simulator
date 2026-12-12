package httpapi_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

const milkCommodityID = "5eed000000000000000510"

// newMilkHandler returns a handler whose store knows the 2-day milk window
// from the Ch. 5 seed, plus a TurnoverTime to sell milk under.
func newMilkHandler(t *testing.T) (*httpapi.Handler, string) {
	t.Helper()
	s := store.NewMemory()
	if _, err := s.SetPerishability(context.Background(), circulation.Perishability{
		CommodityID: milkCommodityID,
		WindowNanos: 172800000000000,
	}); err != nil {
		t.Fatalf("seed perishability: %v", err)
	}
	h := httpapi.New(s, slog.Default())
	h.Circuits = millCircuits()
	return h, createTT(t, h, dairyCapitalID)
}

func postSellingPhase(t *testing.T, h *httpapi.Handler, ttID, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/turnover-time/"+ttID+"/selling-phase", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", ttID)
	w := httptest.NewRecorder()
	h.RecordSellingPhase(w, req)
	return w
}

func getValueLosses(t *testing.T, h *httpapi.Handler, ttID string) []map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/"+ttID+"/value-losses", nil)
	req.SetPathValue("id", ttID)
	w := httptest.NewRecorder()
	h.ListValueLosses(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list value-losses status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	if strings.TrimSpace(w.Body.String()) == "null" {
		t.Fatal("value-losses list must be [], never null")
	}
	var out []map[string]any
	if err := json.NewDecoder(w.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

// TestCloseSellingPhase_MilkHeldPastWindowIsSpoiled reproduces #524: a milk
// selling phase opened in 1871 and closed now, with the client claiming
// "sold", must be forced to "spoiled" and record the whole C′ as lost.
// §: "the spoiling of the body of the commodity is the absolute limit of
// this part of the time of circulation."
func TestCloseSellingPhase_MilkHeldPastWindowIsSpoiled(t *testing.T) {
	t.Parallel()
	h, ttID := newMilkHandler(t)

	open := postSellingPhase(t, h, ttID,
		`{"industrial_capital_id":"dairy","commodity_circuit_id":"dairy-milk","commodity_id":"`+milkCommodityID+`","commodity_value_pence":4800,"opened_at":"1871-01-01T00:00:00Z"}`)
	if open.Code != http.StatusCreated {
		t.Fatalf("open status = %d, want 201; body: %s", open.Code, open.Body.String())
	}
	var opened map[string]any
	if err := json.NewDecoder(open.Body).Decode(&opened); err != nil {
		t.Fatalf("decode open: %v", err)
	}
	if opened["commodity_id"] != milkCommodityID || opened["commodity_value_pence"] != float64(4800) {
		t.Fatalf("open response lost commodity fields: %v", opened)
	}
	spID, _ := opened["id"].(string)

	closeResp := postSellingPhase(t, h, ttID, `{"selling_phase_id":"`+spID+`","outcome":"sold"}`)
	if closeResp.Code != http.StatusOK {
		t.Fatalf("close status = %d, want 200; body: %s", closeResp.Code, closeResp.Body.String())
	}
	var closed map[string]any
	if err := json.NewDecoder(closeResp.Body).Decode(&closed); err != nil {
		t.Fatalf("decode close: %v", err)
	}
	if closed["outcome"] != string(circulation.OutcomeSpoiled) {
		t.Errorf("outcome = %v, want spoiled", closed["outcome"])
	}

	losses := getValueLosses(t, h, ttID)
	if len(losses) != 1 {
		t.Fatalf("value-losses = %d, want 1", len(losses))
	}
	l := losses[0]
	if l["selling_phase_id"] != spID || l["commodity_id"] != milkCommodityID {
		t.Errorf("value-loss references = %v", l)
	}
	if l["value_lost_pence"] != float64(4800) || l["surplus_realised_pence"] != float64(0) || l["forced"] != true {
		t.Errorf("value-loss magnitudes = %v, want 4800 lost, 0 surplus, forced", l)
	}
}

func TestCloseSellingPhase_UnconstrainedCommodityKeepsSale(t *testing.T) {
	t.Parallel()
	h, _ := newMilkHandler(t)
	ttID := createSpinningMill1871TT(t, h)

	open := postSellingPhase(t, h, ttID,
		`{"industrial_capital_id":"5eed000000000000000502","commodity_circuit_id":"mill-commodity-circuit","commodity_id":"5eed000000000000000512","opened_at":"1871-01-01T00:00:00Z"}`)
	if open.Code != http.StatusCreated {
		t.Fatalf("open status = %d; body: %s", open.Code, open.Body.String())
	}
	var opened map[string]any
	_ = json.NewDecoder(open.Body).Decode(&opened)
	spID, _ := opened["id"].(string)

	closeResp := postSellingPhase(t, h, ttID, `{"selling_phase_id":"`+spID+`","outcome":"sold"}`)
	var closed map[string]any
	_ = json.NewDecoder(closeResp.Body).Decode(&closed)
	if closed["outcome"] != string(circulation.OutcomeSold) {
		t.Errorf("yarn has no window: outcome = %v, want sold", closed["outcome"])
	}
	if got := getValueLosses(t, h, ttID); len(got) != 0 {
		t.Errorf("value-losses = %v, want none", got)
	}
}

func TestListValueLosses_NotFound(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/missing/value-losses", nil)
	req.SetPathValue("id", "missing")
	w := httptest.NewRecorder()
	h.ListValueLosses(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

// TestOpenSellingPhase_FutureOpenedAtRejected: a future opened_at would make
// the elapsed selling time negative and so slip under any spoilage window.
func TestOpenSellingPhase_FutureOpenedAtRejected(t *testing.T) {
	t.Parallel()
	h, ttID := newMilkHandler(t)
	future := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	w := postSellingPhase(t, h, ttID,
		`{"industrial_capital_id":"dairy","commodity_circuit_id":"dairy-milk","commodity_id":"`+milkCommodityID+`","commodity_value_pence":4800,"opened_at":"`+future+`"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

func TestSetPerishability_NegativeWindowRejected(t *testing.T) {
	t.Parallel()
	h := newTTHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/perishability",
		strings.NewReader(`{"commodity_id":"`+milkCommodityID+`","window_nanos":-1}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SetPerishability(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}
