package spoilage_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/spoilage"
)

// fakeMarketService answers GET /v1/value-losses?commodity_circuit_id= the
// way market-service does: the losses of selling phases that sold that C′.
func fakeMarketService(t *testing.T, losses map[string]string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/value-losses", func(w http.ResponseWriter, r *http.Request) {
		cc := r.URL.Query().Get("commodity_circuit_id")
		if cc == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body, ok := losses[cc]
		if !ok {
			body = `[]`
		}
		_, _ = w.Write([]byte(body))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// Milk held past its window (Vol. II Ch. 5): market-service records the whole
// C′ as lost, so the circuit's C′ is spoiled; the yarn circuit's is not.
func TestClient_Spoiled(t *testing.T) {
	t.Parallel()
	srv := fakeMarketService(t, map[string]string{
		"milk": `[{"id":"vl","value_lost_pence":4800,"surplus_realised_pence":0}]`,
	})
	c := spoilage.New(srv.URL)
	for id, want := range map[circulation.CommodityCircuitID]bool{"milk": true, "yarn": false} {
		got, err := c.Spoiled(t.Context(), id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if got != want {
			t.Errorf("Spoiled(%s) = %v, want %v", id, got, want)
		}
	}
}

func TestClient_FailsClosed(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/value-losses", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	if _, err := spoilage.New(srv.URL).Spoiled(t.Context(), "milk"); err == nil {
		t.Fatal("a 500 from market-service must be an error, not 'not spoiled'")
	}
	if _, err := spoilage.New(srv.URL).Spoiled(t.Context(), ""); err == nil {
		t.Fatal("an empty circuit id must be an error")
	}
}
