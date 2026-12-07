package httpapi

// Vol. I Ch. 6–7, Ch. 19 — the purchase of labour-power spends money capital
// and answers to the wage-form (#526, R-a9ca47).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

func TestCreatePurchase_DebitsMoneyCapital(t *testing.T) {
	t.Parallel()
	f := newLabourPowerFixture(t) // mill owner holds 1,800 min
	body := fmt.Sprintf(`{"seller_id":%q,"buyer_id":%q,"wage_minutes":360,"contract_days":3}`, f.mary, f.millOwner)
	if rec := postJSON(t, f.h.CreatePurchase, "/v1/labour-power/purchases", body); rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}
	c, err := f.h.LabourPowerStore.GetCapitalist(context.Background(), f.millOwner)
	if err != nil || c.MoneyCapital != 720 {
		t.Fatalf("money capital = %d, %v; want 720 (1,800 − 3 × 360)", c.MoneyCapital, err)
	}

	body = fmt.Sprintf(`{"seller_id":%q,"buyer_id":%q,"wage_minutes":360,"contract_days":3}`, f.mary, f.millOwner)
	rec := postJSON(t, f.h.CreatePurchase, "/v1/labour-power/purchases", body)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), agent.ErrInsufficientMoneyCapital.Error()) {
		t.Fatalf("status = %d, body %s; want 400 naming insufficient money capital", rec.Code, rec.Body.String())
	}
}

func TestCreatePurchase_WageForm(t *testing.T) {
	t.Parallel()
	f := newLabourPowerFixture(t)
	ctx := context.Background()
	wf, err := f.h.WageFormStore.CreateWageForm(ctx, agent.WageForm{
		AgentID:          f.mary,
		Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A second free labourer, so the wrong-owner case passes the party check.
	jane, err := f.h.LabourPowerStore.CreateWorker(ctx, agent.Worker{
		OwnsLabourPower:         true,
		LabourPower:             agent.LabourPower{CapacityMinutesPerDay: 720},
		LabourPowerValueMinutes: 360,
		SubsistenceBasket:       agent.SubsistenceBasket{{Name: "means of subsistence for the average day", SNLTMinutes: 360, Essential: true}},
	})
	if err != nil {
		t.Fatal(err)
	}

	body := fmt.Sprintf(`{"seller_id":%q,"buyer_id":%q,"wage_minutes":360,"contract_days":1,"wage_form_id":%q}`, f.mary, f.millOwner, wf.ID)
	rec := postJSON(t, f.h.CreatePurchase, "/v1/labour-power/purchases", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}
	var got purchaseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.WageFormID != wf.ID {
		t.Fatalf("wage_form_id = %q, want %q", got.WageFormID, wf.ID)
	}

	for name, tc := range map[string]struct {
		body string
		code int
		want string
	}{
		"wage differs from the wage-form": {
			fmt.Sprintf(`{"seller_id":%q,"buyer_id":%q,"wage_minutes":300,"contract_days":1,"wage_form_id":%q}`, f.mary, f.millOwner, wf.ID),
			http.StatusBadRequest, agent.ErrWageFormMismatch.Error(),
		},
		"another worker's wage-form": {
			fmt.Sprintf(`{"seller_id":%q,"buyer_id":%q,"wage_minutes":360,"contract_days":1,"wage_form_id":%q}`, jane.ID, f.millOwner, wf.ID),
			http.StatusBadRequest, agent.ErrWageFormNotSellers.Error(),
		},
		"unknown wage-form": {
			fmt.Sprintf(`{"seller_id":%q,"buyer_id":%q,"wage_minutes":360,"contract_days":1,"wage_form_id":"missing"}`, f.mary, f.millOwner),
			http.StatusBadRequest, "wage_form",
		},
	} {
		rec := postJSON(t, f.h.CreatePurchase, "/v1/labour-power/purchases", tc.body)
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: status = %d, body %s; want %d containing %q", name, rec.Code, rec.Body.String(), tc.code, tc.want)
		}
	}
	// None of the refused purchases spent anything: 1,800 − 360.
	c, _ := f.h.LabourPowerStore.GetCapitalist(ctx, f.millOwner)
	if c.MoneyCapital != 1440 {
		t.Fatalf("money capital = %d, want 1440", c.MoneyCapital)
	}
}
