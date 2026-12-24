package labourpower_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/commodity-service/internal/labourpower"
)

func TestGetPurchase(t *testing.T) {
	t.Parallel()
	const whole, bare = "aaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbb"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/labour-power/purchases/"+whole {
			_, _ = w.Write([]byte(`{"wage_minutes":360}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c := labourpower.New(srv.URL)
	if p, err := c.GetPurchase(t.Context(), whole); err != nil || *p.WageMinutes != 360 {
		t.Errorf("%+v, %v", p, err)
	}
	// A reply without a wage is not a wage of nothing.
	if _, err := c.GetPurchase(t.Context(), bare); err == nil {
		t.Error("want an error for a purchase with no wage_minutes")
	}
}
