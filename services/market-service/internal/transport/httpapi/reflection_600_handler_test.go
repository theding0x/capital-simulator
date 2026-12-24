package httpapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

func priceHandler(t *testing.T) *httpapi.Handler {
	t.Helper()
	st := store.NewMemory()
	if _, err := st.SetMoneyCommodity(context.Background(), market.MoneyCommodity{CommodityID: "money", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(st, slog.Default())
	h.Valuer = marxValuer() // linen 30, coat 600, money 600 min
	return h
}

func postPrice(h *httpapi.Handler, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ComputePrice(w, httptest.NewRequest(http.MethodPost, "/v1/prices", strings.NewReader(body)))
	return w
}

// R-cac328: a price expresses the value the commodity has, in the commodity
// that is money. Neither magnitude is the caller's to assert.
func TestComputePrice_DerivesBothValues(t *testing.T) {
	t.Parallel()
	h := priceHandler(t)
	// 40 yards × 30 min = 1,200 min; money 600 min a unit: 2 units.
	w := postPrice(h, `{"commodity_id":"linen","money_commodity_id":"money","unit_qty":40}`)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"amount":2`) {
		t.Errorf("derived: %d %s", w.Code, w.Body)
	}
	for name, tt := range map[string]struct {
		body string
		want int
	}{
		"asserted value agrees":    {`{"commodity_id":"linen","money_commodity_id":"money","commodity_snlt":30,"money_snlt":600,"unit_qty":40}`, http.StatusCreated},
		"asserted value disagrees": {`{"commodity_id":"linen","money_commodity_id":"money","commodity_snlt":31}`, http.StatusUnprocessableEntity},
		"asserted money disagrees": {`{"commodity_id":"linen","money_commodity_id":"money","money_snlt":1}`, http.StatusUnprocessableEntity},
		"not the money-commodity":  {`{"commodity_id":"linen","money_commodity_id":"coat"}`, http.StatusConflict},
		"unknown commodity":        {`{"commodity_id":"iron","money_commodity_id":"money"}`, http.StatusUnprocessableEntity},
	} {
		if w := postPrice(h, tt.body); w.Code != tt.want {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
}

func TestComputePrice_NeedsMoneyAndValuer(t *testing.T) {
	t.Parallel()
	body := `{"commodity_id":"linen","money_commodity_id":"money"}`
	noMoney := httpapi.New(store.NewMemory(), slog.Default())
	noMoney.Valuer = marxValuer()
	if w := postPrice(noMoney, body); w.Code != http.StatusConflict {
		t.Errorf("no money: %d %s", w.Code, w.Body)
	}
	h := priceHandler(t)
	h.Valuer = nil
	if w := postPrice(h, body); w.Code != http.StatusServiceUnavailable {
		t.Errorf("no valuer: %d %s", w.Code, w.Body)
	}
}

type surplusCircuits struct{ stubCircuits }

func (surplusCircuits) CommodityCircuitOf(context.Context, circulation.IndustrialCapitalID) (circulation.CommodityCircuitID, error) {
	return "mill", nil
}

// Spinning Mill 1871: s = £78 = 7,800 decimal pence = 18,720 pence at 240.
func (surplusCircuits) SurplusValueOf(context.Context, circulation.CommodityCircuitID) (circulation.Pence, error) {
	return 18720, nil
}

// R-1e2fdc: s is read from the capital's own C′, converted at the boundary.
func TestAggregate_SurplusFromCircuit(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), slog.Default())
	get := func(query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.AggregateCirculationCosts(w, httptest.NewRequest(http.MethodGet,
			"/v1/circulation-costs/aggregate?industrial_capital_id=mill"+query, nil))
		return w
	}
	if w := get("&surplus_source=circuit"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("unconfigured: %d %s", w.Code, w.Body)
	}
	h.Circuits = surplusCircuits{}
	if w := get("&surplus_source=circuit"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"surplus_value_pence":18720`) {
		t.Errorf("sourced: %d %s", w.Code, w.Body)
	}
	if w := get("&surplus_source=circuit&surplus_value_pence=1"); w.Code != http.StatusBadRequest {
		t.Errorf("both sources: %d %s", w.Code, w.Body)
	}
	if w := get("&surplus_source=guess"); w.Code != http.StatusBadRequest {
		t.Errorf("unknown source: %d %s", w.Code, w.Body)
	}
}

// A quantity too large to value is refused here, not passed to commodity-service.
func TestComputePrice_BoundsUnitQty(t *testing.T) {
	t.Parallel()
	w := postPrice(priceHandler(t), `{"commodity_id":"linen","money_commodity_id":"money","unit_qty":1000000001}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}
