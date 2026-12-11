package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

// stubSpoilage stands in for market-service: which commodity circuits' C′
// spoiled in circulation (a ValueLoss on a selling phase naming the circuit).
type stubSpoilage struct {
	spoiled map[circulation.CommodityCircuitID]bool
	err     error
	asked   *[]circulation.CommodityCircuitID
}

func (s stubSpoilage) Spoiled(_ context.Context, id circulation.CommodityCircuitID) (bool, error) {
	if s.asked != nil {
		*s.asked = append(*s.asked, id)
	}
	if s.err != nil {
		return false, s.err
	}
	return s.spoiled[id], nil
}

// spoilageFixture is the Spinning Mill 1871 as one industrial capital present
// in all three circuits (Vol. II Ch. 4): its money circuit, its productive
// circuit with C′ recorded (£422 + £78), and its commodity circuit.
type spoilageFixture struct {
	h                     *httpapi.Handler
	money, productive, cc string
}

func newSpoilageFixture(t *testing.T, src httpapi.SpoilageSource) spoilageFixture {
	t.Helper()
	mem := store.NewMemory()
	h := httpapi.New(slog.Default(), httpapi.Deps{
		ProductiveCircuits: mem,
		CommodityCircuits:  mem,
		MoneyCircuits:      mem,
		IndustrialCapitals: mem,
		Spoilage:           src,
	})
	f := spoilageFixture{h: h}
	f.money = createSpinningMill1871MC(t, h)
	f.productive = createMill(t, h)
	if w := postExitCommodity(h, f.productive, exitCommodityBody); w.Code != http.StatusCreated {
		t.Fatalf("exit commodity: status = %d; body: %s", w.Code, w.Body.String())
	}
	f.cc = createSpinningMill1871(t, h)
	body := `{"money_circuit_id":"` + f.money + `","productive_circuit_id":"` + f.productive +
		`","commodity_circuit_id":"` + f.cc + `","total_pence":42200,"economy_mode":"money"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/industrial-capitals", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateIndustrialCapital(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create industrial capital: status = %d; body: %s", w.Code, w.Body.String())
	}
	return f
}

func postTo(handler http.HandlerFunc, path, id, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	handler(w, req)
	return w
}

// "The limit of the circulation time of a commodity-capital imposed by the
// spoiling of the body of the commodity is the absolute limit of this part of
// the time of circulation" (Vol. II Ch. 5). A C′ that spoiled in
// market-service was never turned into money, so no circuit of the capital
// that threw it on the market may record its realisation (#564).
func TestRealisation_SpoiledCPrimeIsRefusedInEveryCircuit(t *testing.T) {
	t.Parallel()
	src := stubSpoilage{spoiled: map[circulation.CommodityCircuitID]bool{}}
	f := newSpoilageFixture(t, src)
	src.spoiled[circulation.CommodityCircuitID(f.cc)] = true

	if w := postExitRealisation(f.h, f.productive, fullRealisation); w.Code != http.StatusConflict {
		t.Errorf("productive C′—M′: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
	if pc := getCircuit(t, f.h, f.productive); pc["exit_realisation"] != nil {
		t.Errorf("exit_realisation = %v, want none recorded", pc["exit_realisation"])
	}
	if w := postTo(f.h.RecordCommodityPartialSale, "/v1/commodity-circuits/"+f.cc+"/partial-sales", f.cc,
		`{"quantity":7440,"realised_pence":37200}`); w.Code != http.StatusConflict {
		t.Errorf("commodity partial sale: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
	if w := postClose(t, f.h, f.cc, simpleTerminalBody); w.Code != http.StatusConflict {
		t.Errorf("commodity close: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
	if w := postTo(f.h.RecordMoneyRealise, "/v1/money-circuits/"+f.money+"/realise", f.money,
		`{"realised_pence":50000}`); w.Code != http.StatusConflict {
		t.Errorf("money C′—M′: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
}

// A C′ that did not spoil is realised as before, and the check asks
// market-service about the capital's own commodity circuit.
func TestRealisation_UnspoiledCPrimeIsRealised(t *testing.T) {
	t.Parallel()
	var asked []circulation.CommodityCircuitID
	f := newSpoilageFixture(t, stubSpoilage{asked: &asked})

	if w := postExitRealisation(f.h, f.productive, fullRealisation); w.Code != http.StatusCreated {
		t.Fatalf("productive C′—M′: status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	if len(asked) != 1 || string(asked[0]) != f.cc {
		t.Fatalf("asked market-service about %v, want [%s]", asked, f.cc)
	}
	sellMarxTranches(t, f.h, f.cc, [3]int64{37200, 5000, 7800})
}

// Where the capital's C′ is in circulation in market-service and
// market-service cannot be asked, the realisation is refused rather than
// recorded on trust.
func TestRealisation_SpoilageUnknowable(t *testing.T) {
	t.Parallel()
	f := newSpoilageFixture(t, nil)
	if w := postExitRealisation(f.h, f.productive, fullRealisation); w.Code != http.StatusServiceUnavailable {
		t.Errorf("no market-service: status = %d, want 503; body: %s", w.Code, w.Body.String())
	}
	g := newSpoilageFixture(t, stubSpoilage{err: errors.New("connection refused")})
	if w := postExitRealisation(g.h, g.productive, fullRealisation); w.Code != http.StatusBadGateway {
		t.Errorf("market-service down: status = %d, want 502; body: %s", w.Code, w.Body.String())
	}
}

// A circuit that belongs to no industrial capital has no C′ in market-service
// (a selling phase must name its capital's circuit), so nothing is asked.
func TestRealisation_CircuitOutsideAnyCapitalIsNotChecked(t *testing.T) {
	t.Parallel()
	var asked []circulation.CommodityCircuitID
	mem := store.NewMemory()
	h := httpapi.New(slog.Default(), httpapi.Deps{
		ProductiveCircuits: mem,
		IndustrialCapitals: mem,
		Spoilage:           stubSpoilage{asked: &asked},
	})
	id := createMill(t, h)
	if w := postExitCommodity(h, id, exitCommodityBody); w.Code != http.StatusCreated {
		t.Fatalf("exit commodity: status = %d", w.Code)
	}
	if w := postExitRealisation(h, id, fullRealisation); w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	if len(asked) != 0 {
		t.Fatalf("asked market-service about %v, want nothing", asked)
	}
}
