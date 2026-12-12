package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circuits"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

// Spinning Mill 1871 (Vol. II Ch. 3): the industrial capital seeded as
// 5eed…0502 throws on the market a C′ of 10,000 lbs of yarn = £500, which is
// 120,000 canonical pence (simulation-engine holds it as 50,000 at 100/£).
const (
	millCapitalID = "5eed000000000000000502"
	millCircuitID = "mill-commodity-circuit"
	millCPrime    = 120000

	// The dairy of the perishability fixtures (#524) sells milk worth £20.
	dairyCapitalID = "dairy"
	dairyCircuitID = "dairy-milk"
	dairyCPrime    = 4800
)

// stubCircuits stands in for simulation-engine: W(C′) per commodity circuit,
// already canonical, and the commodity circuit each industrial capital names.
type stubCircuits struct {
	values   map[circulation.CommodityCircuitID]circulation.Pence
	capitals map[circulation.IndustrialCapitalID]circulation.CommodityCircuitID
}

func (s stubCircuits) CommodityCapitalValue(_ context.Context, id circulation.CommodityCircuitID) (circulation.Pence, error) {
	v, ok := s.values[id]
	if !ok {
		return 0, fmt.Errorf("%w: %q", circuits.ErrUnknownCommodityCircuit, id)
	}
	return v, nil
}

func (s stubCircuits) CommodityCircuitOf(_ context.Context, id circulation.IndustrialCapitalID) (circulation.CommodityCircuitID, error) {
	cc, ok := s.capitals[id]
	if !ok {
		return "", fmt.Errorf("%w: %q", circuits.ErrUnknownIndustrialCapital, id)
	}
	return cc, nil
}

// millCircuits knows the Spinning Mill's and the dairy's capitals and C′,
// plus a circuit that belongs to no capital.
func millCircuits() stubCircuits {
	return stubCircuits{
		values: map[circulation.CommodityCircuitID]circulation.Pence{
			millCircuitID:  millCPrime,
			dairyCircuitID: dairyCPrime,
			"other":        4800,
		},
		capitals: map[circulation.IndustrialCapitalID]circulation.CommodityCircuitID{
			millCapitalID:  millCircuitID,
			dairyCapitalID: dairyCircuitID,
		},
	}
}

func newIdentityHandler(t *testing.T) (*httpapi.Handler, string) {
	t.Helper()
	h := httpapi.New(store.NewMemory(), slog.Default())
	h.Circuits = millCircuits()
	return h, createSpinningMill1871TT(t, h)
}

func openBody(fields string) string {
	return `{` + fields + `,"opened_at":"1871-01-01T00:00:00Z"}`
}

// The selling phase takes the value of C′ from simulation-engine, at the
// canonical scale, when the caller does not state it.
func TestOpenSellingPhase_DerivesCPrimeFromSimulationEngine(t *testing.T) {
	t.Parallel()
	h, tt := newIdentityHandler(t)
	w := postSellingPhase(t, h, tt, openBody(`"industrial_capital_id":"`+millCapitalID+`","commodity_circuit_id":"`+millCircuitID+`"`))
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var sp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&sp)
	if sp["commodity_value_pence"] != float64(millCPrime) {
		t.Fatalf("commodity_value_pence = %v, want %d (£500 canonical)", sp["commodity_value_pence"], millCPrime)
	}
}

// A stated value is accepted only when it is the same C′: £500 canonical.
// The raw 50,000 from simulation-engine's scale is a different magnitude.
func TestOpenSellingPhase_StatedValueMustBeTheSameCPrime(t *testing.T) {
	t.Parallel()
	ids := `"industrial_capital_id":"` + millCapitalID + `","commodity_circuit_id":"` + millCircuitID + `"`

	h, tt := newIdentityHandler(t)
	if w := postSellingPhase(t, h, tt, openBody(ids+`,"commodity_value_pence":50000`)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("legacy-scale value: status = %d, want 422; body: %s", w.Code, w.Body.String())
	}
	if w := postSellingPhase(t, h, tt, openBody(ids+`,"commodity_value_pence":120000`)); w.Code != http.StatusCreated {
		t.Fatalf("canonical value: status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
}

func TestOpenSellingPhase_RefusesBrokenIdentity(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		body string
		want int
	}{
		{"no commodity circuit", `"industrial_capital_id":"` + millCapitalID + `"`, http.StatusBadRequest},
		{"circuit unknown to simulation-engine", `"industrial_capital_id":"` + millCapitalID + `","commodity_circuit_id":"ghost"`, http.StatusUnprocessableEntity},
		{"circuit of another capital", `"industrial_capital_id":"` + millCapitalID + `","commodity_circuit_id":"other"`, http.StatusUnprocessableEntity},
		{"capital other than the turnover's", `"industrial_capital_id":"dairy","commodity_circuit_id":"dairy-milk"`, http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, tt := newIdentityHandler(t)
			if w := postSellingPhase(t, h, tt, openBody(tc.body)); w.Code != tc.want {
				t.Fatalf("status = %d, want %d; body: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

// The selling phase defaults to the turnover's own industrial capital.
func TestOpenSellingPhase_DefaultsToTurnoverCapital(t *testing.T) {
	t.Parallel()
	h, tt := newIdentityHandler(t)
	w := postSellingPhase(t, h, tt, openBody(`"commodity_circuit_id":"`+millCircuitID+`"`))
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var sp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&sp)
	if sp["industrial_capital_id"] != millCapitalID {
		t.Fatalf("industrial_capital_id = %v, want %s", sp["industrial_capital_id"], millCapitalID)
	}
}

// Without simulation-engine the identity of C′ cannot be checked, so the
// phase is refused rather than opened on the caller's word.
func TestOpenSellingPhase_NoResolverIsUnavailable(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), slog.Default())
	tt := createSpinningMill1871TT(t, h)
	w := postSellingPhase(t, h, tt, openBody(`"commodity_circuit_id":"`+millCircuitID+`"`))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body: %s", w.Code, w.Body.String())
	}
}

func getValueLossesByCircuit(h *httpapi.Handler, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/v1/value-losses"+query, nil)
	w := httptest.NewRecorder()
	h.ListValueLossesByCircuit(w, req)
	return w
}

// A spoiled sale is visible by the commodity circuit whose C′ it destroyed,
// so that simulation-engine can refuse to realise that C′ (#564).
func TestListValueLossesByCircuit(t *testing.T) {
	t.Parallel()
	h, tt := newIdentityHandler(t)
	w := postSellingPhase(t, h, tt, openBody(`"commodity_circuit_id":"`+millCircuitID+`"`))
	if w.Code != http.StatusCreated {
		t.Fatalf("open: status = %d; body: %s", w.Code, w.Body.String())
	}
	var sp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&sp)

	if w := getValueLossesByCircuit(h, "?commodity_circuit_id="+millCircuitID); w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("before spoilage: status = %d, body %s; want 200 []", w.Code, w.Body.String())
	}

	if w := postSellingPhase(t, h, tt, `{"selling_phase_id":"`+sp["id"].(string)+`","outcome":"spoiled"}`); w.Code != http.StatusOK {
		t.Fatalf("close spoiled: status = %d; body: %s", w.Code, w.Body.String())
	}

	w = getValueLossesByCircuit(h, "?commodity_circuit_id="+millCircuitID)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body: %s", w.Code, w.Body.String())
	}
	var losses []map[string]any
	_ = json.NewDecoder(w.Body).Decode(&losses)
	if len(losses) != 1 || losses[0]["value_lost_pence"] != float64(millCPrime) || losses[0]["surplus_realised_pence"] != float64(0) {
		t.Fatalf("losses = %v, want one loss of %d with no surplus realised", losses, millCPrime)
	}
	if got := getValueLossesByCircuit(h, "?commodity_circuit_id=other"); strings.TrimSpace(got.Body.String()) != "[]" {
		t.Fatalf("other circuit: body %s, want []", got.Body.String())
	}
	if got := getValueLossesByCircuit(h, ""); got.Code != http.StatusBadRequest {
		t.Fatalf("missing commodity_circuit_id: status = %d, want 400", got.Code)
	}
}
