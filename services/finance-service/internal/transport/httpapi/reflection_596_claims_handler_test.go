package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
)

type fixedSurplus struct{ s pnode.Surplus }

func (f fixedSurplus) SurplusOf(context.Context, string) (pnode.Surplus, error) { return f.s, nil }

// CapitalOf is the same circuit read as c, v and s (#600): £720, £180, £180.
func (f fixedSurplus) CapitalOf(context.Context, string) (pnode.Capital, error) {
	return pnode.Capital{C: 72_000 * 24, V: 18_000 * 24, S: 18_000 * 24}, nil
}

// Commercial profit and ground rent are shares of the same realised s as
// interest (Vol. III Ch. 17, Ch. 37): together they cannot exceed it (#596,
// R-2c527e).
func TestCommercialProfitAndRentShareTheRealisedSurplus(t *testing.T) {
	t.Parallel()
	h := New(store.NewMemory(), slog.Default())
	h.PNode = fixedSurplus{pnode.Surplus{Produced: 18_000, Pence: 18_000, Closed: true}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/merchant/commercial-profit", h.CreateCommercialProfit)
	mux.HandleFunc("POST /v1/rent/rents", h.CreateGroundRent)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	// Ch. 17: s = £180 on 900 + 100, the merchant's share is £18.
	profit := `{"productive_capital":90000,"commercial_capital":10000,"surplus_value":18000,"money_circuit_id":"c1"}`
	if r := do596(t, srv, http.MethodPost, "/v1/merchant/commercial-profit", profit); r.Code != http.StatusCreated {
		t.Fatalf("profit: %d %s", r.Code, r.Body)
	}
	rent := func(minutes string) string {
		return `{"parcel_id":"p","capitalist_id":"a","land_owner_id":"b","form":1,"period_years":1,"money_circuit_id":"c1","amount_labour_minutes":` + minutes + `}`
	}
	// 16,200 pence remain: 388,800 minutes.
	if r := do596(t, srv, http.MethodPost, "/v1/rent/rents", rent("388801")); r.Code != http.StatusUnprocessableEntity {
		t.Errorf("rent above the remainder: %d %s", r.Code, r.Body)
	}
	if r := do596(t, srv, http.MethodPost, "/v1/rent/rents", rent("388800")); r.Code != http.StatusCreated {
		t.Errorf("rent within the remainder: %d %s", r.Code, r.Body)
	}
	if r := do596(t, srv, http.MethodPost, "/v1/merchant/commercial-profit", profit); r.Code != http.StatusUnprocessableEntity {
		t.Errorf("surplus already distributed: %d %s", r.Code, r.Body)
	}
}
