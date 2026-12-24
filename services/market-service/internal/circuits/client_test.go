package circuits_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circuits"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// fakeSimulationEngine answers GET /v1/commodity-circuits/{id} and
// GET /v1/industrial-capitals/{id} the way simulation-engine does, with W(C′)
// in its legacy decimal pence (100 per £1).
func fakeSimulationEngine(t *testing.T, circuitValues map[string]int64, capitals map[string]string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/commodity-circuits/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := circuitValues[r.PathValue("id")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"commodity circuit not found"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":          r.PathValue("id"),
			"realisation": map[string]any{"commodity_value_pence": v},
		})
	})
	mux.HandleFunc("GET /v1/industrial-capitals/{id}", func(w http.ResponseWriter, r *http.Request) {
		cc, ok := capitals[r.PathValue("id")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"industrial capital not found"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": r.PathValue("id"), "commodity_circuit_id": cc})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// Spinning Mill 1871 (Vol. II Ch. 3): C′ = 10,000 lbs of yarn = £500, which
// simulation-engine holds as 50,000 decimal pence. Across the hand-off it is
// 120,000 canonical pence (240 per £1), never the raw 50,000.
func TestClient_CommodityCapitalValue_SpinningMillIsCanonical(t *testing.T) {
	t.Parallel()
	srv := fakeSimulationEngine(t, map[string]int64{"mill": 50000}, nil)
	got, err := circuits.New(srv.URL).CommodityCapitalValue(t.Context(), "mill")
	if err != nil {
		t.Fatal(err)
	}
	if got != circulation.Pence(120000) {
		t.Fatalf("W(C′) = %d canonical pence, want 120000 (£500 at 240/£)", got)
	}
}

func TestClient_CommodityCapitalValue_UnknownCircuit(t *testing.T) {
	t.Parallel()
	srv := fakeSimulationEngine(t, map[string]int64{}, nil)
	_, err := circuits.New(srv.URL).CommodityCapitalValue(t.Context(), "ghost")
	if !errors.Is(err, circuits.ErrUnknownCommodityCircuit) {
		t.Fatalf("err = %v, want ErrUnknownCommodityCircuit", err)
	}
}

// A W(C′) that cannot be rescaled without overflow, or a negative one, is a
// malformed answer, not a value.
func TestClient_CommodityCapitalValue_RefusesUnrepresentableValue(t *testing.T) {
	t.Parallel()
	srv := fakeSimulationEngine(t, map[string]int64{"neg": -1, "huge": 1 << 62}, nil)
	c := circuits.New(srv.URL)
	for _, id := range []circulation.CommodityCircuitID{"neg", "huge"} {
		if _, err := c.CommodityCapitalValue(t.Context(), id); err == nil || errors.Is(err, circuits.ErrUnknownCommodityCircuit) {
			t.Errorf("%s: err = %v, want a malformed-response error", id, err)
		}
	}
}

func TestClient_RefusesDotSegmentIDs(t *testing.T) {
	t.Parallel()
	c := circuits.New("http://127.0.0.1:0")
	for _, id := range []string{"", ".", ".."} {
		if _, err := c.CommodityCapitalValue(t.Context(), circulation.CommodityCircuitID(id)); err == nil {
			t.Errorf("CommodityCapitalValue(%q): want an error", id)
		}
		if _, err := c.CommodityCircuitOf(t.Context(), circulation.IndustrialCapitalID(id)); err == nil {
			t.Errorf("CommodityCircuitOf(%q): want an error", id)
		}
	}
}

// "Every individual industrial capital is present simultaneously in all three
// circuits" (Vol. II Ch. 4): the industrial capital names the one commodity
// circuit whose C′ it throws on the market.
func TestClient_CommodityCircuitOf(t *testing.T) {
	t.Parallel()
	srv := fakeSimulationEngine(t, nil, map[string]string{"ic": "mill"})
	c := circuits.New(srv.URL)
	got, err := c.CommodityCircuitOf(t.Context(), "ic")
	if err != nil {
		t.Fatal(err)
	}
	if got != "mill" {
		t.Fatalf("commodity circuit = %q, want mill", got)
	}
	if _, err := c.CommodityCircuitOf(t.Context(), "ghost"); !errors.Is(err, circuits.ErrUnknownIndustrialCapital) {
		t.Fatalf("ghost: err = %v, want ErrUnknownIndustrialCapital", err)
	}
}

// The surplus-value of C′ crosses the boundary at the same scale as W(C′):
// £78 is 7,800 pence at 100 to the pound and 18,720 at 240 (#600, R-1e2fdc).
func TestSurplusValueOf(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"initial": map[string]any{"surplus_pence": 7800}})
	}))
	t.Cleanup(srv.Close)
	got, err := circuits.New(srv.URL).SurplusValueOf(t.Context(), "mill")
	if err != nil || got != 18720 {
		t.Fatalf("SurplusValueOf = %d, %v", got, err)
	}
}
