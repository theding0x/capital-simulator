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

type producedCircuit struct{ circuitReader }

func (producedCircuit) CapitalOf(context.Context, string) (pnode.Capital, error) {
	// £720 c, £180 v, £180 s at 24 minutes to the decimal penny.
	return pnode.Capital{C: 72000 * 24, V: 18000 * 24, S: 18000 * 24}, nil
}

func (producedCircuit) SurplusOf(context.Context, string) (pnode.Surplus, error) {
	return pnode.Surplus{Produced: 18000, Pence: 18000, Closed: true}, nil
}

func post600(h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return w
}

// R-877c4e: the s a merchant shares in is the s produced in P.
func TestCommercialProfit_SurplusFromMoneyCircuit(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	h.PNode = producedCircuit{}
	w := post600(h.CreateCommercialProfit, `{"commercial_capital":10000,"money_circuit_id":"spinner"}`)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"surplus_value":18000`) ||
		!strings.Contains(w.Body.String(), `"productive_capital":90000`) {
		t.Errorf("sourced: %d %s", w.Code, w.Body)
	}
	w = post600(h.CreateCommercialProfit, `{"commercial_capital":10000,"surplus_value":17999,"money_circuit_id":"spinner"}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("asserted s disagrees with the circuit: %d %s", w.Code, w.Body)
	}
}

func TestPriceFormation_FromMoneyCircuit(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	h.PNode = producedCircuit{}
	w := post600(h.ComputeCommercialPriceFormation, `{"merchant_capital":10000,"money_circuit_id":"spinner"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"industrial_price":106200`) {
		t.Errorf("sourced: %d %s", w.Code, w.Body)
	}
	w = post600(h.ComputeCommercialPriceFormation, `{"surplus_value":1,"merchant_capital":10000,"money_circuit_id":"spinner"}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("both sources: %d %s", w.Code, w.Body)
	}
}

// R-511fea: the merchant's annual profit is reckoned at the stored general rate.
func TestMerchantTurnover_FromStoredGeneralRate(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	w := post600(h.CreateGeneralProfitRate, `{"spheres":[{"c":900,"v":180,"s_rate":10000}],"commercial_capital":100}`)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"rate":1800`) {
		t.Fatalf("general rate: %d %s", w.Code, w.Body)
	}
	id := strings.TrimPrefix(w.Header().Get("Location"), "/v1/avgprofit/general-rate/")
	turnover := `{"money_advanced":10000,"turnover_count":1,"units_per_turnover":100,"general_rate_id":"` + id + `"`
	if w := post600(h.CreateMerchantTurnover, turnover+`}`); w.Code != http.StatusCreated ||
		!strings.Contains(w.Body.String(), `"annual_merchant_profit":1800`) {
		t.Errorf("turnover: %d %s", w.Code, w.Body)
	}
	if w := post600(h.CreateMerchantTurnover, turnover+`,"general_rate_bp":1500}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("conflicting rate: %d %s", w.Code, w.Body)
	}
	effect := `{"money_advanced":10000,"units_per_turnover":100,"turnover_counts":[1,5],"general_rate_id":"` + id + `"}`
	if w := post600(h.ComputeTurnoverEffect, effect); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `1800`) {
		t.Errorf("effect: %d %s", w.Code, w.Body)
	}
}

// R-39b301: the API refuses to record storage as commercial capital.
func TestCommercialCapital_RefusesStorage(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	w := post600(h.CreateCommercialCapital, `{"money_advanced":300000,"commodity_description":"linen","function":1}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("storage: %d %s", w.Code, w.Body)
	}
}
