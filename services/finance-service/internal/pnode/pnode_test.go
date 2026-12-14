package pnode

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serve(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return New(ts.URL)
}

// Marx's spinning mill (Vol. I Ch. 9): C′ = 50,000 pence carrying 7,800 of surplus.
func TestClient_SurplusOf_SpinningMillSeventyEight(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/money-circuits/mc1" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"id":"mc1","commodity":{"value_original":42200,"value_surplus":7800}}`))
	})
	s, err := c.SurplusOf(context.Background(), "mc1")
	if err != nil {
		t.Fatalf("SurplusOf: %v", err)
	}
	if s.Produced != 7800 || s.Closed || s.Pence != 0 || s.Minutes != 0 {
		t.Errorf("got %+v, want 7800 produced, nothing realised, not closed", s)
	}
}

// A body shaped as simulation-engine's GET /v1/money-circuits/{id} returns it
// once C' has been sold in full: M' = 50,000 against M = 42,200.
func TestClient_SurplusOf_ClosedCircuit(t *testing.T) {
	t.Parallel()
	const body = `{"id":"mc1","advance":{"amount":42200,"agent_id":"a1","advanced_at":"2026-01-01T00:00:00Z"},
		"moment":"M_PRIME",
		"commodity":{"money_circuit_id":"mc1","value_original":42200,"value_surplus":7800,"total":50000},
		"realisation":{"money_circuit_id":"mc1","sold_at":"2026-01-02T00:00:00Z","realised_pence":50000,
			"surplus_realised":7800,"unrealised_pence":0,"closed":true},
		"created_at":"2026-01-01T00:00:00Z"}`
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
	s, err := c.SurplusOf(context.Background(), "mc1")
	if err != nil {
		t.Fatalf("SurplusOf: %v", err)
	}
	if !s.Closed || s.Produced != 7800 || s.Pence != 7800 {
		t.Errorf("got %+v, want closed with 7800 produced and realised", s)
	}
	if s.Minutes != 187200 {
		t.Errorf("Minutes = %d, want 187200 (7,800 x 24 at the MELT)", s.Minutes)
	}
}

// Part-sold: the realisation exists but the circuit has not closed, so nothing
// is yet distributable.
func TestClient_SurplusOf_PartRealisedIsNotDistributable(t *testing.T) {
	t.Parallel()
	const body = `{"id":"mc1","commodity":{"value_surplus":7800},
		"realisation":{"realised_pence":30000,"surplus_realised":0,"unrealised_pence":20000,"closed":false}}`
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
	s, err := c.SurplusOf(context.Background(), "mc1")
	if err != nil {
		t.Fatal(err)
	}
	if s.Closed || s.Pence != 0 || s.Produced != 7800 {
		t.Errorf("got %+v, want unrealised with 7800 produced", s)
	}
}

// A request that outlives the client's timeout fails; it is not retried.
func TestClient_Timeout(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	c := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
	t.Cleanup(func() { close(release) })
	c.HTTP.Timeout = 50 * time.Millisecond
	if _, err := c.SurplusOf(context.Background(), "mc1"); err == nil {
		t.Fatal("expected a timeout error")
	}
}

func TestClient_NotFound(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) })
	if _, err := c.SurplusOf(context.Background(), "nope"); !errors.Is(err, ErrUnknownCircuit) {
		t.Fatalf("err = %v, want ErrUnknownCircuit", err)
	}
}

func TestClient_NoCommodity(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"id":"mc1"}`)) })
	if _, err := c.SurplusOf(context.Background(), "mc1"); !errors.Is(err, ErrNoCommodity) {
		t.Fatalf("err = %v, want ErrNoCommodity", err)
	}
}

func TestClient_NoRedirects(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:1/elsewhere", http.StatusFound)
	})
	_, err := c.SurplusOf(context.Background(), "mc1")
	if err == nil || errors.Is(err, ErrUnknownCircuit) {
		t.Fatalf("err = %v, want a non-200 failure", err)
	}
}

func TestClient_RejectsEmptyID(t *testing.T) {
	t.Parallel()
	if _, err := New("http://x").SurplusOf(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty id")
	}
}
