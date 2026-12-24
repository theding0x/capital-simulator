package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/transport/httpapi"
)

type circuitReader struct{ pnode.Reader }

func (circuitReader) CapitalOf(context.Context, string) (pnode.Capital, error) {
	return pnode.Capital{C: 2880, V: 360, S: 360}, nil
}

// R-dee7fc: p' = s/(c+v) is reckoned on the circuit's own c, v and s:
// 360 / 3240 = 11.11 per cent.
func TestProfitRate_FromMoneyCircuit(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	h.PNode = circuitReader{}
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.CreateProfitRate(w, httptest.NewRequest(http.MethodPost, "/v1/profit/rate", strings.NewReader(body)))
		return w
	}
	if w := post(`{"money_circuit_id":"spinner"}`); w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), "1111") {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
	if w := post(`{"money_circuit_id":"spinner","constant":1}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("both sources: %d", w.Code)
	}
}
