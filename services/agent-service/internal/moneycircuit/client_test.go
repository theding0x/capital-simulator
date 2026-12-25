package moneycircuit_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/moneycircuit"
)

// The Spinning Mill of 1871: £422 advanced, £500 returned.
func TestClient_GetCompleted(t *testing.T) {
	t.Parallel()
	const closed = "a00000000000000000000001"
	const open = "a00000000000000000000002"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/money-circuits/" + closed:
			_, _ = w.Write([]byte(`{"id":"` + closed + `","moment":"M-prime","advance":{"amount":42200,"agent_id":"mill"},"realisation":{"realised_pence":50000}}`))
		case "/v1/money-circuits/" + open:
			_, _ = w.Write([]byte(`{"id":"` + open + `","moment":"C-prime-M-prime","advance":{"amount":42200,"agent_id":"mill"},"realisation":{"realised_pence":37200}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(ts.Close)
	c := moneycircuit.New(ts.URL)

	got, err := c.GetCompleted(context.Background(), closed)
	want := agent.CompletedMoneyCircuit{ID: closed, AgentID: "mill", MAdvanced: 42200, MReturned: 50000}
	if err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	for id, wantErr := range map[string]error{
		open:                       agent.ErrMoneyCircuitOpen,
		"a00000000000000000000003": moneycircuit.ErrNotFound,
		"../agents":                moneycircuit.ErrInvalidID,
	} {
		if _, err := c.GetCompleted(context.Background(), id); !errors.Is(err, wantErr) {
			t.Errorf("%s: err = %v, want %v", id, err, wantErr)
		}
	}
}
