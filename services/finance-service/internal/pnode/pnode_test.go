package pnode

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
	if s.Pence != 7800 {
		t.Errorf("Pence = %d, want 7800", s.Pence)
	}
	if s.Minutes != 187200 {
		t.Errorf("Minutes = %d, want 187200 (7,800 x 24 at the MELT)", s.Minutes)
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
