package httpapi_test

// Vol. II Ch. 1 with Vol. I Ch. 6 — the labour leg of M—C is the v that
// agent-service's labour-power purchase advanced (#526, R-60a603).

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/labourpower"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

type fakePurchases map[string]labourpower.Purchase

func (f fakePurchases) GetPurchase(_ context.Context, id string) (labourpower.Purchase, error) {
	p, ok := f[id]
	if !ok {
		return labourpower.Purchase{}, labourpower.ErrPurchaseNotFound
	}
	return p, nil
}

// Ch. 7's spinner: 27s. advanced = 135 pence (100 to the £), Mary's day at
// 3s. (15) and 24s. (120) of cotton and spindle, 12 hours each.
func openSpinnerCircuit(t *testing.T, h *httpapi.Handler) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits", strings.NewReader(`{"amount":135}`))
	w := httptest.NewRecorder()
	h.CreateMoneyCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return resp.ID
}

func recordPurchase(h *httpapi.Handler, id, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/purchase", strings.NewReader(body))
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordMoneyPurchase(w, req)
	return w
}

func newSourcedHandler(src httpapi.LabourPowerPurchaseSource) *httpapi.Handler {
	return httpapi.New(slog.Default(), httpapi.Deps{MoneyCircuits: store.NewMemory(), LabourPowerPurchases: src})
}

var marysDay = fakePurchases{
	"5eed00000000000000060020": {ID: "5eed00000000000000060020", SellerID: "mary", BuyerID: "mill", WageMinutes: 360, ContractDays: 1, CapacityMinutesPerDay: 720},
}

func TestRecordMoneyPurchase_LabourLegFromPurchase(t *testing.T) {
	t.Parallel()
	h := newSourcedHandler(marysDay)
	id := openSpinnerCircuit(t, h)
	body := `{"labour_power_purchase_id":"5eed00000000000000060020","labour_power_hours":12,"means_amount":120,"means_capacity_hours":12}`
	w := recordPurchase(h, id, body)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", w.Code, w.Body.String())
	}
	var resp struct {
		Purchase struct {
			LabourLeg struct {
				Amount                int64  `json:"amount"`
				LabourPowerPurchaseID string `json:"labour_power_purchase_id"`
				VariableMinutes       int64  `json:"variable_minutes"`
			} `json:"labour_leg"`
		} `json:"purchase"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	leg := resp.Purchase.LabourLeg
	if leg.Amount != 15 || leg.LabourPowerPurchaseID != "5eed00000000000000060020" || leg.VariableMinutes != 360 {
		t.Fatalf("labour leg = %+v; want 15 pence from purchase 0020, v = 360 min", leg)
	}

	// The same purchase cannot be spent on a second circuit.
	id2 := openSpinnerCircuit(t, h)
	if w := recordPurchase(h, id2, body); w.Code != http.StatusConflict {
		t.Fatalf("second use: status = %d, want 409; body %s", w.Code, w.Body.String())
	}
}

func TestRecordMoneyPurchase_LabourLegFromPurchase_Refusals(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		src  httpapi.LabourPowerPurchaseSource
		body string
		code int
	}{
		"stated amount is not the wage bill": {
			marysDay, `{"labour_power_purchase_id":"5eed00000000000000060020","labour_amount":20,"labour_power_hours":12,"means_amount":115,"means_capacity_hours":12}`,
			http.StatusBadRequest,
		},
		"unknown purchase": {
			marysDay, `{"labour_power_purchase_id":"missing","labour_power_hours":12,"means_amount":120,"means_capacity_hours":12}`,
			http.StatusBadRequest,
		},
		"agent-service not wired": {
			nil, `{"labour_power_purchase_id":"5eed00000000000000060020","labour_power_hours":12,"means_amount":120,"means_capacity_hours":12}`,
			http.StatusServiceUnavailable,
		},
	} {
		h := newSourcedHandler(tc.src)
		id := openSpinnerCircuit(t, h)
		if w := recordPurchase(h, id, tc.body); w.Code != tc.code {
			t.Errorf("%s: status = %d, want %d; body %s", name, w.Code, tc.code, w.Body.String())
		}
	}
}

// Without a purchase id the caller-stated leg is still accepted, as before.
func TestRecordMoneyPurchase_StatedLegStillAccepted(t *testing.T) {
	t.Parallel()
	h := newSourcedHandler(marysDay)
	id := openSpinnerCircuit(t, h)
	body := fmt.Sprintf(`{"labour_amount":%d,"labour_power_hours":12,"means_amount":120,"means_capacity_hours":12}`, 15)
	if w := recordPurchase(h, id, body); w.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", w.Code, w.Body.String())
	}
}

// #601 (R-0905ef): a caller cannot state more hours for the same v, and may
// leave them to the purchase.
func TestRecordMoneyPurchase_HoursComeFromThePurchase(t *testing.T) {
	t.Parallel()
	h := newSourcedHandler(marysDay)
	id := openSpinnerCircuit(t, h)
	over := `{"labour_power_purchase_id":"5eed00000000000000060020","labour_power_hours":18,"means_amount":120,"means_capacity_hours":18}`
	if w := recordPurchase(h, id, over); w.Code != http.StatusBadRequest {
		t.Fatalf("18 hours on a 12-hour purchase: status = %d; body %s", w.Code, w.Body.String())
	}
	omitted := `{"labour_power_purchase_id":"5eed00000000000000060020","means_amount":120,"means_capacity_hours":12}`
	w := recordPurchase(h, id, omitted)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"labour_power_hours":12`) {
		t.Fatalf("omitted hours: status = %d; body %s", w.Code, w.Body.String())
	}
}
