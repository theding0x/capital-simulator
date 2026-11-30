package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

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

func linenCoatBody(giverValue, receiverValue, realised int64) map[string]any {
	body := map[string]any{
		"giver_id":              "weaver",
		"receiver_id":           "tailor",
		"giver_commodity_id":    "linen",
		"giver_qty":             20.0,
		"receiver_commodity_id": "coat",
		"receiver_qty":          1.0,
		"giver_value":           giverValue,
		"receiver_value":        receiverValue,
	}
	if realised != 0 {
		body["realised_value"] = realised
	}
	return body
}

// 20 yards of linen (600 min) for 1 coat (600 min): an exchange of equivalents
// is recorded, and its RealisedValue is the common value of both sides.
func TestCreateExchange_Equivalents_Created(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	rr := postExchangeBody(t, h, linenCoatBody(600, 600, 0))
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

// 40 yards of linen (1200 min) for 1 coat (600 min) is an exchange of
// non-equivalents: 422, and nothing is recorded.
func TestCreateExchange_NonEquivalents_Rejected(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(st, nil)
	stub := &stubNotifier{}
	h.Notifier = stub

	rr := postExchangeBody(t, h, linenCoatBody(1200, 600, 0))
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

// A client-asserted realised_value that disagrees with both sides is rejected.
func TestCreateExchange_RealisedValueDisagrees_Rejected(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	rr := postExchangeBody(t, h, linenCoatBody(600, 600, 900))
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422; body: %s", rr.Code, rr.Body.String())
	}
}

// Without the value of each side the equivalence cannot be checked; the
// request is malformed rather than silently accepted.
func TestCreateExchange_MissingSideValues_BadRequest(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	body := linenCoatBody(600, 600, 600)
	delete(body, "giver_value")
	delete(body, "receiver_value")
	rr := postExchangeBody(t, h, body)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", rr.Code, rr.Body.String())
	}
}
