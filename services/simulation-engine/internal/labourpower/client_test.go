package labourpower_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/labourpower"
)

func TestClient_GetPurchase(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/labour-power/purchases/5eed00000000000000060020":
			_, _ = w.Write([]byte(`{"id":"5eed00000000000000060020","seller_id":"mary","buyer_id":"mill","wage_minutes":360,"contract_days":6,"exchange":"at_value"}`))
		case "/v1/labour-power/purchases/b00b00000000000000000000":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := labourpower.New(srv.URL)

	p, err := c.GetPurchase(context.Background(), "5eed00000000000000060020")
	if err != nil {
		t.Fatalf("GetPurchase: %v", err)
	}
	if p.SellerID != "mary" || p.BuyerID != "mill" || p.WageMinutes != 360 || p.ContractDays != 6 {
		t.Fatalf("purchase = %+v", p)
	}
	v, err := p.VariableCapital()
	if err != nil || v != 2160 {
		t.Fatalf("VariableCapital = %d, %v; want 2160", v, err)
	}

	if _, err := c.GetPurchase(context.Background(), "aaaa00000000000000000000"); !errors.Is(err, labourpower.ErrPurchaseNotFound) {
		t.Fatalf("missing: err = %v, want ErrPurchaseNotFound", err)
	}
	if _, err := c.GetPurchase(context.Background(), "b00b00000000000000000000"); err == nil || errors.Is(err, labourpower.ErrPurchaseNotFound) {
		t.Fatalf("server error: err = %v, want a non-not-found error", err)
	}
	if _, err := c.GetPurchase(context.Background(), "../workers"); !errors.Is(err, labourpower.ErrInvalidPurchaseID) {
		t.Fatalf("bad id: err = %v, want ErrInvalidPurchaseID", err)
	}
}

func TestPurchase_VariableCapitalBounds(t *testing.T) {
	t.Parallel()
	for _, p := range []labourpower.Purchase{
		{WageMinutes: math.MaxInt64 / 2, ContractDays: 3},
		{WageMinutes: -1, ContractDays: 1},
		{WageMinutes: 360, ContractDays: 0},
	} {
		if _, err := p.VariableCapital(); !errors.Is(err, labourpower.ErrInvalidPurchase) {
			t.Errorf("%+v: err = %v, want ErrInvalidPurchase", p, err)
		}
	}
}

// #601 (R-0905ef): the hours behind s follow from the purchase.
func TestPurchase_LabourPowerHours(t *testing.T) {
	t.Parallel()
	if h, err := (labourpower.Purchase{CapacityMinutesPerDay: 720, ContractDays: 6}).LabourPowerHours(); err != nil || h != 72 {
		t.Fatalf("six twelve-hour days: %d, %v; want 72", h, err)
	}
	for _, p := range []labourpower.Purchase{
		{ContractDays: 1},
		{CapacityMinutesPerDay: 725, ContractDays: 1},
		{CapacityMinutesPerDay: 720},
		{CapacityMinutesPerDay: math.MaxInt64 / 2, ContractDays: 3},
	} {
		if _, err := p.LabourPowerHours(); !errors.Is(err, labourpower.ErrNoLabourHours) {
			t.Errorf("%+v: err = %v, want ErrNoLabourHours", p, err)
		}
	}
}
