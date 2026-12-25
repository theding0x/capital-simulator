package httpapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/commodityvalue"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/labourpower"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

type fakeValues map[string]value.ConstantCapital

func (f fakeValues) ValueOf(_ context.Context, id string, qty float64) (value.ConstantCapital, error) {
	v, ok := f[id]
	if !ok {
		return 0, commodityvalue.ErrUnknownCommodity
	}
	return v * value.ConstantCapital(qty), nil
}

func sourcedBoth(p labourpower.Purchase) *httpapi.Handler {
	return httpapi.New(slog.Default(), httpapi.Deps{
		MoneyCircuits:        store.NewMemory(),
		LabourPowerPurchases: fakePurchases{p.ID: p},
		CommodityValues:      fakeValues{"cotton": 1440, "odd": 25},
	})
}

const pur597 = "5eed00000000000000060597"

// R-0a8cac and R-f0b766: c is the value of the means bought, v what the
// purchase paid, and a purchase below value stays visible on the circuit.
func TestRecordMoneyPurchase_BothLegsSourced(t *testing.T) {
	t.Parallel()
	h := sourcedBoth(labourpower.Purchase{ID: pur597, WageMinutes: 360, ContractDays: 1, CapacityMinutesPerDay: 720, SellerValueMinutes: 480, Exchange: "below_value"})
	id := openSpinnerCircuit(t, h)
	w := recordPurchase(h, id, `{"labour_power_purchase_id":"`+pur597+`","labour_power_hours":12,"means_commodity_id":"cotton","means_quantity":2,"means_capacity_hours":12}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; %s", w.Code, w.Body.String())
	}
	for _, want := range []string{`"amount":120`, `"constant_minutes":2880`, `"means_commodity_id":"cotton"`, `"exchange":"below_value"`, `"seller_value_minutes":480`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("missing %s in %s", want, w.Body.String())
		}
	}
}

// R-83fc1f: 350 minutes is not a whole number of pence, so it is refused
// rather than sent into P as some other v. The same holds of c.
func TestRecordMoneyPurchase_RefusesRounding(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		wage int64
		body string
	}{
		"v": {350, `{"labour_power_purchase_id":"` + pur597 + `","labour_power_hours":12,"means_amount":120,"means_capacity_hours":12}`},
		"c": {360, `{"labour_power_purchase_id":"` + pur597 + `","labour_power_hours":12,"means_commodity_id":"odd","means_quantity":1,"means_capacity_hours":12}`},
	} {
		h := sourcedBoth(labourpower.Purchase{ID: pur597, WageMinutes: value.LabourMinutes(tc.wage), ContractDays: 1, CapacityMinutesPerDay: 720})
		id := openSpinnerCircuit(t, h)
		if w := recordPurchase(h, id, tc.body); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "whole number of pence") {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
}
