package httpapi

// Vol. I Ch. 6 — the double freedom as a precondition of M—C(Lp)
// (issue #526, R-d6bf9e).

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/store"
)

type labourPowerFixture struct {
	h         *Handler
	mary      agent.AgentID // free in both senses
	slave     agent.AgentID // does not own his labour-power
	producer  agent.AgentID // owns commodities to sell
	millOwner agent.AgentID
}

func newLabourPowerFixture(t *testing.T) labourPowerFixture {
	t.Helper()
	ctx := context.Background()
	st := store.NewMemory()
	mk := func(ownsLP, ownsC bool) agent.AgentID {
		w, err := st.CreateWorker(ctx, agent.Worker{
			OwnsLabourPower:         ownsLP,
			OwnsCommoditiesToSell:   ownsC,
			LabourPower:             agent.LabourPower{CapacityMinutesPerDay: 720},
			LabourPowerValueMinutes: 360,
		})
		if err != nil {
			t.Fatalf("CreateWorker: %v", err)
		}
		return w.ID
	}
	c, err := st.CreateCapitalist(ctx, agent.Capitalist{MoneyCapital: 1800})
	if err != nil {
		t.Fatalf("CreateCapitalist: %v", err)
	}
	return labourPowerFixture{
		h:         New(st, slog.Default()),
		mary:      mk(true, false),
		slave:     mk(false, false),
		producer:  mk(true, true),
		millOwner: c.ID,
	}
}

func postJSON(t *testing.T, fn http.HandlerFunc, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	fn(w, req)
	return w
}

func TestCreatePurchase_FreeLabourer(t *testing.T) {
	t.Parallel()
	f := newLabourPowerFixture(t)
	body := `{"seller_id":"` + string(f.mary) + `","buyer_id":"` + string(f.millOwner) + `","wage_minutes":360,"contract_days":1}`
	w := postJSON(t, f.h.CreatePurchase, "/v1/labour-power/purchases", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
}

func TestCreatePurchase_NotFreeLabourer(t *testing.T) {
	t.Parallel()
	f := newLabourPowerFixture(t)
	for name, seller := range map[string]agent.AgentID{"slave": f.slave, "independent producer": f.producer} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body := `{"seller_id":"` + string(seller) + `","buyer_id":"` + string(f.millOwner) + `","wage_minutes":360,"contract_days":1}`
			w := postJSON(t, f.h.CreatePurchase, "/v1/labour-power/purchases", body)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), agent.ErrNotFreeLabourer.Error()) {
				t.Fatalf("body %s does not name the double freedom", w.Body.String())
			}
		})
	}
}

func TestCreateOffering_NotFreeLabourer(t *testing.T) {
	t.Parallel()
	f := newLabourPowerFixture(t)
	cases := map[string]struct {
		owner agent.AgentID
		want  int
		msg   string
	}{
		"Mary":                 {f.mary, http.StatusCreated, ""},
		"slave":                {f.slave, http.StatusBadRequest, agent.ErrNotFreeLabourer.Error()},
		"independent producer": {f.producer, http.StatusBadRequest, agent.ErrNotFreeLabourer.Error()},
		"unknown owner":        {agent.NewAgentID(), http.StatusBadRequest, agent.ErrUnknownParty.Error()},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body := `{"owner_id":"` + string(tc.owner) + `","capacity_minutes_per_day":720,"contract_days":5,"asking_wage":360}`
			w := postJSON(t, f.h.CreateOffering, "/v1/labour-power/offerings", body)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d; body: %s", w.Code, tc.want, w.Body.String())
			}
			if tc.msg != "" && !strings.Contains(w.Body.String(), tc.msg) {
				t.Fatalf("body %s does not contain %q", w.Body.String(), tc.msg)
			}
		})
	}
}
