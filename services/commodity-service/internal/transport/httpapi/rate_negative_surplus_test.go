package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/commodity-service/internal/store"
)

// L-P2: s >= 0. The stateless probe refuses a negative surplus-value rather
// than answering it with a negative rate.
func TestHTTP_RateOfSurplusValue_NegativeSurplus(t *testing.T) {
	t.Parallel()
	mem := store.NewMemory()
	h := New(mem, mem, nil)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/rate-of-surplus-value", h.RateOfSurplusValue)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)

	resp := postRaw(t, ts.URL+"/v1/rate-of-surplus-value", `{"surplus":-90,"variable":90}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}
