package valuation_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/valuation"
)

// fakeCommodityService answers POST /v1/commodities/{id}/value the way
// commodity-service does: value = round(snlt_per_unit * quantity).
func fakeCommodityService(t *testing.T, snlt map[string]float64) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/commodities/{id}/value", func(w http.ResponseWriter, r *http.Request) {
		unit, ok := snlt[r.PathValue("id")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
			return
		}
		var req struct {
			Quantity float64 `json:"quantity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"quantity": req.Quantity, "value": int64(unit*req.Quantity + 0.5)})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// 20 yards of linen at 30 min/yard and 1 coat at 600 min are both worth 600
// labour-minutes: the value is computed by commodity-service, not asserted.
func TestClient_ValueOf_LinenAndCoat(t *testing.T) {
	t.Parallel()
	srv := fakeCommodityService(t, map[string]float64{"linen": 30, "coat": 600})
	c := valuation.New(srv.URL)
	linen, err := c.ValueOf(t.Context(), "linen", 20)
	if err != nil {
		t.Fatal(err)
	}
	coat, err := c.ValueOf(t.Context(), "coat", 1)
	if err != nil {
		t.Fatal(err)
	}
	if linen != 600 || coat != 600 {
		t.Fatalf("linen %d, coat %d; want 600 and 600", linen, coat)
	}
}

func TestClient_ValueOf_UnknownCommodity(t *testing.T) {
	t.Parallel()
	srv := fakeCommodityService(t, map[string]float64{})
	_, err := valuation.New(srv.URL).ValueOf(t.Context(), market.CommodityID("ghost"), 1)
	if !errors.Is(err, valuation.ErrUnknownCommodity) {
		t.Fatalf("want ErrUnknownCommodity, got %v", err)
	}
}

func TestClient_ValueOf_ServerError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	_, err := valuation.New(srv.URL).ValueOf(t.Context(), "linen", 20)
	if err == nil || errors.Is(err, valuation.ErrUnknownCommodity) {
		t.Fatalf("want a non-404 error, got %v", err)
	}
}

// The commodity ID is path-escaped, so an ID cannot steer the request to
// another commodity-service route.
func TestClient_ValueOf_EscapesID(t *testing.T) {
	t.Parallel()
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	_, _ = valuation.New(srv.URL).ValueOf(t.Context(), "../capital/decompose?x", 1)
	if gotPath != "/v1/commodities/..%2Fcapital%2Fdecompose%3Fx/value" {
		t.Fatalf("path = %q", gotPath)
	}
}

func TestClient_ValueOf_RejectsNonPositiveQuantity(t *testing.T) {
	t.Parallel()
	srv := fakeCommodityService(t, map[string]float64{"linen": 30})
	if _, err := valuation.New(srv.URL).ValueOf(t.Context(), "linen", 0); err == nil {
		t.Fatal("expected an error for zero quantity")
	}
}

// A redirect from commodity-service is a failed valuation, never followed.
func TestClient_ValueOf_DoesNotFollowRedirects(t *testing.T) {
	t.Parallel()
	followed := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		followed = true
		_, _ = w.Write([]byte(`{"value":600}`))
	}))
	t.Cleanup(target.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(srv.Close)
	if _, err := valuation.New(srv.URL).ValueOf(t.Context(), "linen", 20); err == nil {
		t.Fatal("expected an error on redirect")
	}
	if followed {
		t.Fatal("redirect was followed")
	}
}

func TestClient_ValueOf_RejectsDotIDs(t *testing.T) {
	t.Parallel()
	for _, id := range []market.CommodityID{".", ".."} {
		if _, err := valuation.New("http://127.0.0.1:1").ValueOf(t.Context(), id, 1); err == nil {
			t.Fatalf("expected an error for id %q", id)
		}
	}
}
