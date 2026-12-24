package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
)

// §III: goods sold after carriage realise their value at origin and the value
// the carriage added; stock never carried does not (#597, R-0016fd). 20 yards
// of linen (600 min) carried for 5d. of added value (50 min) exchange as 650.
func TestExchange_NamesTransportLeg(t *testing.T) {
	t.Parallel()
	mem := store.NewMemory()
	leg, err := mem.CreateTransportLeg(t.Context(), costs.TransportLeg{
		CommodityID: "linen", Quantity: 20, LabourCostPence: 4, MeansOfTransportPence: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := newExchangeHandler(mem)
	body := func(qty, coats string) string {
		return `{"giver_id":"a","receiver_id":"b","giver_commodity_id":"linen","giver_qty":` + qty +
			`,"receiver_commodity_id":"money","receiver_qty":` + coats +
			`,"giver_transport_leg_id":"` + string(leg.ID) + `"}`
	}
	post := func(b string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		h.CreateExchange(rr, httptest.NewRequest(http.MethodPost, "/v1/exchanges", strings.NewReader(b)))
		return rr
	}
	// Part of the consignment is refused.
	if rr := post(body("10", "1")); rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("part consignment: %d %s", rr.Code, rr.Body.String())
	}
	// The origin value alone (600 min) is no longer an equivalent.
	if rr := post(body("20", "1")); rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("origin value: %d %s", rr.Code, rr.Body.String())
	}
	// 650 min of money-commodity (600 min a unit) is.
	quantity := "1.0833333333333333"
	rr := post(body("20", quantity))
	if rr.Code != http.StatusCreated || !strings.Contains(rr.Body.String(), `"realised_value":650`) {
		t.Fatalf("delivered value: %d %s", rr.Code, rr.Body.String())
	}
	// One consignment is sold once.
	if rr := post(body("20", quantity)); rr.Code != http.StatusConflict {
		t.Errorf("second sale: %d %s", rr.Code, rr.Body.String())
	}
}
