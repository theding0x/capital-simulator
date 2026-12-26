package httpapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/store"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/transport/httpapi"
)

// Ch. 4: the miser "sticks to his £100 instead of exposing it to the dangers of
// circulation". No circuit is recorded for him and his balance stays.
func TestCreateCircuit_MiserKeepsHisMoney(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := store.NewMemory()
	m, err := st.Create(ctx, agent.Agent{Name: "Miser", Class: agent.Miser, MoneyBalance: 10000})
	if err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(st, slog.Default())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/agents/{id}/circuits", h.CreateCircuit)
	for _, kind := range []string{"M-C-M-prime", "C-M-C"} {
		w := httptest.NewRecorder()
		body := `{"m_advanced":10000,"m_returned":5000,"commodity_id":"cotton","circuit_type":"` + kind + `"}`
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/agents/"+string(m.ID)+"/circuits", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d %s, want 400", kind, w.Code, w.Body)
		}
	}
	got, err := st.Get(ctx, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MoneyBalance != 10000 {
		t.Errorf("balance = %d, want 10000", got.MoneyBalance)
	}
}
