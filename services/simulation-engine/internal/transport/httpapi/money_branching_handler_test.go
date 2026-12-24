package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

// Vol. II Ch. 3: "Not until its transformation into money has been
// accomplished does the movement branch out into movements of capital and of
// revenue." The fork is reachable over HTTP (#596, R-242e40).
func TestBranchCommodityMoney(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)

	if w := branch(h, id, `{"revenue_pence":7800}`); w.Code != http.StatusConflict {
		t.Fatalf("unsold C′: %d %s", w.Code, w.Body)
	}
	sale := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/partial-sales",
		strings.NewReader(`{"quantity":10000,"realised_pence":50000}`))
	sale.SetPathValue("id", id)
	sw := httptest.NewRecorder()
	h.RecordCommodityPartialSale(sw, sale)
	if sw.Code != http.StatusCreated {
		t.Fatalf("sale: %d %s", sw.Code, sw.Body)
	}

	w := branch(h, id, `{"revenue_pence":7800}`)
	if w.Code != http.StatusOK {
		t.Fatalf("branch: %d %s", w.Code, w.Body)
	}
	var got struct {
		Realised  int64 `json:"realised_pence"`
		Fund      int64 `json:"reproduction_fund_pence"`
		Revenue   int64 `json:"revenue_pence"`
		Capitalis int64 `json:"capitalised_pence"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Realised != 50000 || got.Fund != 42200 || got.Revenue != 7800 || got.Capitalis != 0 {
		t.Errorf("got %+v", got)
	}
	// Simple reproduction consumes the whole surplus fund.
	if w := branch(h, id, `{"revenue_pence":3000}`); w.Code != http.StatusBadRequest {
		t.Errorf("mode mismatch: %d %s", w.Code, w.Body)
	}
	if w := branch(h, "nope", `{"revenue_pence":0}`); w.Code != http.StatusNotFound {
		t.Errorf("unknown: %d", w.Code)
	}
	if w := branch(h, id, `{`); w.Code != http.StatusBadRequest {
		t.Errorf("bad json: %d", w.Code)
	}
}

func branch(h *httpapi.Handler, id, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/money-branching", strings.NewReader(body))
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.BranchCommodityMoney(w, req)
	return w
}
