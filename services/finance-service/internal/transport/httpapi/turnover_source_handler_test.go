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

type turnoverReader struct{ pnode.Reader }

// Vol. III Ch. 4: n = 8½ on the year of 50 weeks.
func (turnoverReader) TurnoverNumberOf(_ context.Context, id string) (pnode.TurnoverNumber, error) {
	if id != "manchester" {
		return pnode.TurnoverNumber{}, pnode.ErrNoTurnoverNumber
	}
	return pnode.TurnoverNumber{YearMinutes: 504000, TurnoverTimeMinutes: 59294}, nil
}

// R-dee7fc: n comes from the recorded turnover, not from the caller.
func TestTurnoverAnalysis_NFromTurnover(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	h.PNode = turnoverReader{}
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.CreateTurnoverAnalysis(w, httptest.NewRequest(http.MethodPost, "/v1/profit/turnover-analysis", strings.NewReader(body)))
		return w
	}
	if w := post(`{"c":12500,"v":2500,"s_rate":10000,"turnover_id":"manchester"}`); w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"n_tenths":85`) {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
	if w := post(`{"c":12500,"v":2500,"s_rate":10000,"turnover_id":"manchester","n_tenths":10}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("disagreeing n: %d", w.Code)
	}
	if w := post(`{"c":12500,"v":2500,"s_rate":10000,"turnover_id":"none"}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("no number: %d", w.Code)
	}
}
