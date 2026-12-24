package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/transport/httpapi"
)

// R-c82fc7, R-711772: the general rate takes s from the circuits that produced
// it and merchant's capital from the records that advanced it. Ch. 17: 720c +
// 180v + 180s beside £100 of merchant's capital gives 18 per cent.
func TestGeneralRate_FromStoredRecords(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := store.NewMemory()
	cc, err := st.CreateCommercialCapital(ctx, merchant.CommercialCapital{MoneyAdvanced: 10000})
	if err != nil {
		t.Fatal(err)
	}
	mt, err := merchant.NewMerchantTurnover(10000, 1500, 5, 100)
	if err != nil {
		t.Fatal(err)
	}
	mt, err = st.CreateMerchantTurnover(ctx, mt)
	if err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(st, nil)
	h.PNode = producedCircuit{}
	circuit := `"spheres":[{"money_circuit_id":"spinner"}]`
	for name, body := range map[string]string{
		"commercial capital": `{` + circuit + `,"commercial_capital_ids":["` + string(cc.ID) + `"]}`,
		// £500 of goods a year turned five times needs £100.
		"merchant turnover": `{` + circuit + `,"merchant_turnover_id":"` + string(mt.ID) + `","annual_purchases":50000}`,
	} {
		w := post600(h.CreateGeneralProfitRate, body)
		for _, want := range []string{`"rate":1800`, `"commercial_capital":10000`, `"sum_surplus_values":18000`} {
			if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), want) {
				t.Errorf("%s: want %s: %d %s", name, want, w.Code, w.Body)
			}
		}
	}
	if w := post600(h.ComputeSocialAggregate, `{`+circuit+`,"commercial_capital_ids":["`+string(cc.ID)+`"]}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"merchant_profit":1800`) {
		t.Errorf("aggregate: %d %s", w.Code, w.Body)
	}
	for name, body := range map[string]string{
		"stated s beside a circuit": `{"spheres":[{"money_circuit_id":"spinner","s_rate":1}]}`,
		"circuit counted twice":     `{"spheres":[{"money_circuit_id":"spinner"},{"money_circuit_id":"spinner"}]}`,
		"circuit twice, padded":     `{"spheres":[{"money_circuit_id":"spinner"},{"money_circuit_id":"spinner "}]}`,
		"circuit twice, full width": `{"spheres":[{"money_circuit_id":"spinner"},{"money_circuit_id":"ｓpinner"}]}`,
		"two sources of B":          `{` + circuit + `,"commercial_capital":1,"commercial_capital_ids":["` + string(cc.ID) + `"]}`,
		"record counted twice":      `{` + circuit + `,"commercial_capital_ids":["` + string(cc.ID) + `","` + string(cc.ID) + `"]}`,
		"purchases without record":  `{` + circuit + `,"annual_purchases":50000}`,
		"record without purchases":  `{` + circuit + `,"merchant_turnover_id":"` + string(mt.ID) + `"}`,
		"unknown record":            `{` + circuit + `,"commercial_capital_ids":["nope"]}`,
	} {
		if w := post600(h.CreateGeneralProfitRate, body); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
}
