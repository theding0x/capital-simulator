package pnode_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
)

// R-dee7fc: c, v and s come from the circuit. Ch. 7's spinner advances 27s.,
// 24s. constant and 3s. variable (120 and 15 pence at 100 to the £), with 3s.
// of surplus-value: in labour-time 2,880c, 360v and 360s.
func TestCapitalOf(t *testing.T) {
	t.Parallel()
	body := `{"productive":{"constant_pence":120,"variable_pence":15},"commodity":{"value_surplus":15}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/money-circuits/m-only" {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := pnode.New(srv.URL)
	got, err := c.CapitalOf(t.Context(), "spinner")
	if err != nil || got != (pnode.Capital{C: 2880, V: 360, S: 360}) {
		t.Errorf("CapitalOf = %+v, %v", got, err)
	}
	if _, err := c.CapitalOf(t.Context(), "m-only"); !errors.Is(err, pnode.ErrNoProduction) {
		t.Errorf("err = %v, want ErrNoProduction", err)
	}
}
