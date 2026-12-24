package httpapi_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	applog "github.com/theding0x/capital-simulator/pkg/log"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

// R-b4b7cf: an exchange whose notification failed is sent again until
// agent-service takes it, and not after.
func TestSettlePending_RetriesUntilTaken(t *testing.T) {
	t.Parallel()
	mem := store.NewMemory()
	n := &stubNotifier{failErr: errors.New("agent-service down")}
	h := httpapi.New(mem, applog.New("test"))
	h.Notifier = n
	e, err := mem.CreateExchange(t.Context(), market.Exchange{
		GiverID: "a", ReceiverID: "b", GiverCommodityID: "linen", GiverQty: 20,
		ReceiverCommodityID: "coat", ReceiverQty: 1, RealisedValue: 1200,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.SettlePending(t.Context())
	n.failErr = nil
	h.SettlePending(t.Context())
	h.SettlePending(t.Context())
	if n.called != 2 || n.lastEx.ID != e.ID {
		t.Errorf("notified %d times (last %s), want 2 of %s", n.called, n.lastEx.ID, e.ID)
	}
}

// R-2d306e: the penalty is derived from the turnover's own times.
func TestAnnualSurplusPenalty_DerivedFromTurnover(t *testing.T) {
	t.Parallel()
	const day = int64(86_400_000_000_000)
	mem := store.NewMemory()
	h := httpapi.New(mem, applog.New("test"))
	tt, err := mem.CreateTurnoverTime(t.Context(), circulation.TurnoverTime{
		IndustrialCapitalID: "5eed000000000000001414",
		Production:          circulation.ProductionTime{LabourTimeNanos: 240 * day},
		Circulation:         circulation.CirculationTime{SellingTimeNanos: 120 * day, BuyingTimeNanos: 120 * day},
	})
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/turnover-time/x/annual-surplus-penalty?period=1850", nil)
	req.SetPathValue("id", string(tt.ID))
	h.GetAnnualSurplusPenalty(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"actual_annual_rate_basis_points":5000`) {
		t.Errorf("%d %s", rr.Code, rr.Body.String())
	}
}

// R-0016fd: §III, transport's added value enters the carried product. £2 of
// glass carried the 50 miles is worth £2 and the value of the carriage.
func TestTransportLeg_DeliveredValue(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{OriginValuePence: 480, LabourCostPence: 100, MeansOfTransportPence: 20}
	if got := leg.DeliveredValuePence(); got != 600 {
		t.Errorf("delivered = %d, want 600", got)
	}
	if got := (costs.TransportLeg{LabourCostPence: 100}).DeliveredValuePence(); got != 0 {
		t.Errorf("unknown origin: delivered = %d, want 0", got)
	}
}

// An exchange agent-service never takes is not sent for ever.
func TestSettlePending_GivesUp(t *testing.T) {
	t.Parallel()
	mem := store.NewMemory()
	n := &stubNotifier{failErr: errors.New("rejected")}
	h := httpapi.New(mem, applog.New("test"))
	h.Notifier = n
	if _, err := mem.CreateExchange(t.Context(), market.Exchange{
		GiverID: "a", ReceiverID: "b", GiverCommodityID: "linen", GiverQty: 20,
		ReceiverCommodityID: "coat", ReceiverQty: 1, RealisedValue: 1200,
	}); err != nil {
		t.Fatal(err)
	}
	for range store.MaxSettlementAttempts + 5 {
		h.SettlePending(t.Context())
	}
	if n.called != store.MaxSettlementAttempts {
		t.Errorf("notified %d times, want %d", n.called, store.MaxSettlementAttempts)
	}
}

// A leg with no quantity is bad input, not a commodity-service failure.
func TestCreateTransportLeg_RejectsNonPositiveQuantity(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), applog.New("test"))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/transport-legs",
		strings.NewReader(`{"commodity_id":"glass","quantity":0}`))
	h.CreateTransportLeg(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("%d %s, want 400", rr.Code, rr.Body.String())
	}
}
