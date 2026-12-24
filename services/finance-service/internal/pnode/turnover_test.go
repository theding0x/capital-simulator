package pnode_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
)

func TestTurnoverNumberOf(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/turnovers/t1/number" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"year_reference_minutes":504000,"turnover_time_minutes":59294,"basis_points":85000}`))
	}))
	t.Cleanup(srv.Close)
	c := pnode.New(srv.URL)
	got, err := c.TurnoverNumberOf(t.Context(), "t1")
	if err != nil || got != (pnode.TurnoverNumber{YearMinutes: 504000, TurnoverTimeMinutes: 59294}) {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := c.TurnoverNumberOf(t.Context(), "t2"); !errors.Is(err, pnode.ErrNoTurnoverNumber) {
		t.Errorf("err = %v", err)
	}
}
