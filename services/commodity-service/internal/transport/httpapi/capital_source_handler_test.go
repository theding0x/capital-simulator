package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/commodity-service/internal/commodity"
	"github.com/theding0x/capital-simulator/services/commodity-service/internal/labourpower"
	"github.com/theding0x/capital-simulator/services/commodity-service/internal/store"
)

type stubPurchases struct{}

func (stubPurchases) GetPurchase(_ context.Context, id string) (labourpower.Purchase, error) {
	if id != "aaaaaaaaaaaaaaaaaaaaaaaa" {
		return labourpower.Purchase{}, labourpower.ErrPurchaseNotFound
	}
	wage := value.LabourMinutes(360)
	return labourpower.Purchase{WageMinutes: &wage}, nil
}

// R-0a8cac: c is valued from the commodity consumed and v read from the
// purchase of labour-power. Ch. 7: 10 lbs of cotton (120 min a lb) and a day's
// labour-power of 6 hours, working 12: c = 1200, v = 360, s = 360.
func TestDecomposeCapital_Sourced(t *testing.T) {
	t.Parallel()
	mem := store.NewMemory()
	cotton := mustCreate(t, mem, "cotton", "raw", commodity.LabourMinutes(120))
	h := New(mem, mem, nil)
	h.Purchases = stubPurchases{}
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.DecomposeCapital(w, httptest.NewRequest(http.MethodPost, "/v1/capital/decompose", strings.NewReader(body)))
		return w
	}
	means := `"constant_capitals":[{"commodity_id":"` + string(cotton.ID) + `","quantity":10,"kind":"raw_material"}]`
	labour := `"variable_capital":{"labour_power_purchase_id":"aaaaaaaaaaaaaaaaaaaaaaaa","working_day":720}`
	w := post(`{` + means + `,` + labour + `}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"product_value":{"constant":1200,"variable":360,"surplus":360}`) {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
	both := `{` + means + `,"variable_capital":{"labour_power_purchase_id":"aaaaaaaaaaaaaaaaaaaaaaaa","wage_value":1,"working_day":720}}`
	if w := post(both); w.Code != http.StatusBadRequest {
		t.Errorf("two sources of v: %d", w.Code)
	}
	unknown := `{` + means + `,"variable_capital":{"labour_power_purchase_id":"bbbbbbbbbbbbbbbbbbbbbbbb","working_day":720}}`
	if w := post(unknown); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("unknown purchase: %d", w.Code)
	}
}
