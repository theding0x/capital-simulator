package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
	"github.com/theding0x/capital-simulator/services/market-service/internal/valuation"
)

// stubValuer stands in for commodity-service: value = round(snlt * qty).
// Ch. 1's "20 yards of linen = 1 coat": linen 30 min/yard, coat 600 min.
type stubValuer struct {
	snlt map[market.CommodityID]float64
	err  error
}

func (s stubValuer) ValueOf(_ context.Context, id market.CommodityID, qty float64) (market.RealisedValue, error) {
	if s.err != nil {
		return 0, s.err
	}
	unit, ok := s.snlt[id]
	if !ok {
		return 0, valuation.ErrUnknownCommodity
	}
	return market.RealisedValue(math.Round(unit * qty)), nil
}

func marxValuer() stubValuer {
	return stubValuer{snlt: map[market.CommodityID]float64{"linen": 30, "coat": 600, "money": 600}}
}

func newExchangeHandler(st store.Store) *httpapi.Handler {
	h := httpapi.New(st, nil)
	h.Valuer = marxValuer()
	return h
}

func postExchangeBody(t *testing.T, h *httpapi.Handler, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.CreateExchange(rr, req)
	return rr
}

// linenCoatBody is giverQty yards of linen for one coat, with no values
// asserted: the service derives them.
func linenCoatBody(giverQty float64) map[string]any {
	return map[string]any{
		"giver_id":              "weaver",
		"receiver_id":           "tailor",
		"giver_commodity_id":    "linen",
		"giver_qty":             giverQty,
		"receiver_commodity_id": "coat",
		"receiver_qty":          1.0,
	}
}

// 20 yards of linen (600 min) for 1 coat (600 min): an exchange of equivalents
// is recorded, and its RealisedValue is the value commodity-service computed.
func TestCreateExchange_Equivalents_Created(t *testing.T) {
	t.Parallel()
	h := newExchangeHandler(store.NewMemory())
	rr := postExchangeBody(t, h, linenCoatBody(20))
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rr.Code, rr.Body.String())
	}
	var got struct {
		RealisedValue int64 `json:"realised_value"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.RealisedValue != 600 {
		t.Errorf("realised_value = %d, want 600", got.RealisedValue)
	}
}

// R-9ae730's own example: 40 yards of linen for 1 coat with the caller
// asserting 600 = 600. The values are derived (1,200 vs 600), so the
// assertion is refused and nothing is recorded.
func TestCreateExchange_AssertedValuesCannotOverrideSNLT(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := newExchangeHandler(st)
	stub := &stubNotifier{}
	h.Notifier = stub

	body := linenCoatBody(40)
	body["giver_value"] = 600
	body["receiver_value"] = 600
	rr := postExchangeBody(t, h, body)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body: %s", rr.Code, rr.Body.String())
	}
	list, err := st.ListExchanges(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Errorf("non-equivalent exchange was recorded: %d exchanges", len(list))
	}
	if stub.called != 0 {
		t.Errorf("notifier called %d times for a rejected exchange", stub.called)
	}
}

// 40 yards of linen for 1 coat with no values asserted: still non-equivalent.
func TestCreateExchange_NonEquivalents_Rejected(t *testing.T) {
	t.Parallel()
	h := newExchangeHandler(store.NewMemory())
	rr := postExchangeBody(t, h, linenCoatBody(40))
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body: %s", rr.Code, rr.Body.String())
	}
}

// Supplied side values that agree with the derived ones are accepted (the
// web panel previews them); ones that disagree are refused.
func TestCreateExchange_SuppliedSideValues(t *testing.T) {
	t.Parallel()
	h := newExchangeHandler(store.NewMemory())
	body := linenCoatBody(20)
	body["giver_value"] = 600
	body["receiver_value"] = 600
	if rr := postExchangeBody(t, h, body); rr.Code != http.StatusCreated {
		t.Fatalf("agreeing values: status = %d, want 201; body: %s", rr.Code, rr.Body.String())
	}
	body["giver_value"] = 500
	body["receiver_value"] = 500
	if rr := postExchangeBody(t, h, body); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("disagreeing values: status = %d, want 422; body: %s", rr.Code, rr.Body.String())
	}
}

// A client-asserted realised_value that disagrees with both sides is rejected.
func TestCreateExchange_RealisedValueDisagrees_Rejected(t *testing.T) {
	t.Parallel()
	h := newExchangeHandler(store.NewMemory())
	body := linenCoatBody(20)
	body["realised_value"] = 900
	rr := postExchangeBody(t, h, body)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body: %s", rr.Code, rr.Body.String())
	}
}

// A commodity commodity-service does not know has no value to realise.
func TestCreateExchange_UnknownCommodity_Unprocessable(t *testing.T) {
	t.Parallel()
	h := newExchangeHandler(store.NewMemory())
	body := linenCoatBody(20)
	body["receiver_commodity_id"] = "unicorn"
	rr := postExchangeBody(t, h, body)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body: %s", rr.Code, rr.Body.String())
	}
}

// commodity-service failing is an upstream fault: 502, nothing recorded.
func TestCreateExchange_ValuerDown_BadGateway(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(st, nil)
	h.Valuer = stubValuer{err: errors.New("connection refused")}
	rr := postExchangeBody(t, h, linenCoatBody(20))
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502; body: %s", rr.Code, rr.Body.String())
	}
	if list, _ := st.ListExchanges(t.Context()); len(list) != 0 {
		t.Errorf("exchange recorded without a valuation")
	}
}

// With no valuer the equivalence cannot be checked, so the exchange is
// refused rather than taken on the caller's word.
func TestCreateExchange_NoValuer_Unavailable(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	body := linenCoatBody(20)
	body["giver_value"] = 600
	body["receiver_value"] = 600
	rr := postExchangeBody(t, h, body)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body: %s", rr.Code, rr.Body.String())
	}
}

// Malformed quantities are a bad request, decided before any valuation.
func TestCreateExchange_NonPositiveQty_BadRequest(t *testing.T) {
	t.Parallel()
	h := newExchangeHandler(store.NewMemory())
	rr := postExchangeBody(t, h, linenCoatBody(0))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", rr.Code, rr.Body.String())
	}
}
