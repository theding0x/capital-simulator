package httpapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/moneycircuit"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/store"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/transport/httpapi"
)

type fakeMoneyCircuits map[string]agent.CompletedMoneyCircuit

func (f fakeMoneyCircuits) GetCompleted(_ context.Context, id string) (agent.CompletedMoneyCircuit, error) {
	m, ok := f[id]
	if !ok {
		return agent.CompletedMoneyCircuit{}, moneycircuit.ErrNotFound
	}
	return m, nil
}

// #601 (R-ea04d6): a gain that no production explains is recorded and named as
// such; a gain read from a completed money circuit is marked from production,
// once.
func TestCreateCircuit_SurplusOrigin(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	a, err := st.Create(context.Background(), agent.Agent{Name: "Mill", Class: agent.CapitalistClass, MoneyBalance: 100000})
	if err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(st, slog.Default())
	h.MoneyCircuits = fakeMoneyCircuits{
		"mine":   {ID: "mine", AgentID: a.ID, MAdvanced: 42200, MReturned: 50000},
		"theirs": {ID: "theirs", AgentID: "other", MAdvanced: 42200, MReturned: 50000},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/agents/{id}/circuits", h.CreateCircuit)
	post := func(body string) (int, string) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/agents/"+string(a.ID)+"/circuits", strings.NewReader(body)))
		return w.Code, w.Body.String()
	}
	for _, tc := range []struct {
		name, body string
		code       int
		want       string
	}{
		{"bare gain", `{"m_advanced":10000,"m_returned":11000,"commodity_id":"cotton","circuit_type":"M-C-M-prime"}`, 201, `"surplus_origin":"unexplained"`},
		{"equivalents", `{"m_advanced":10000,"m_returned":10000,"commodity_id":"cotton","circuit_type":"M-C-M-prime"}`, 201, `"surplus_origin":"none"`},
		{"another's circuit", `{"money_circuit_id":"theirs","commodity_id":"yarn","circuit_type":"M-C-M-prime"}`, 422, ""},
		{"contradicting M′", `{"money_circuit_id":"mine","m_returned":60000,"commodity_id":"yarn","circuit_type":"M-C-M-prime"}`, 422, ""},
		{"unknown circuit", `{"money_circuit_id":"none","commodity_id":"yarn","circuit_type":"M-C-M-prime"}`, 404, ""},
		{"from production", `{"money_circuit_id":"mine","commodity_id":"yarn","circuit_type":"M-C-M-prime"}`, 201, `"surplus_value":7800`},
		{"recorded twice", `{"money_circuit_id":"mine","commodity_id":"yarn","circuit_type":"M-C-M-prime"}`, 409, ""},
	} {
		code, body := post(tc.body)
		if code != tc.code || !strings.Contains(body, tc.want) {
			t.Errorf("%s: %d %s; want %d %s", tc.name, code, body, tc.code, tc.want)
		}
	}
}
