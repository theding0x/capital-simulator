package circulation_test

import (
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// Milk fixture: the Ch. 5 seed gives milk a 2-day spoilage window.
// §: "The limit of the circulation time of a commodity-capital imposed by
// the spoiling of the body of the commodity is the absolute limit of this
// part of the time of circulation."
var (
	milkOpenedAt = time.Date(1871, 1, 1, 0, 0, 0, 0, time.UTC)
	milkWindow   = circulation.Perishability{
		ID:          "5eed000000000000000506",
		CommodityID: "5eed000000000000000510",
		WindowNanos: twoDayWindowNanos,
	}
)

func openMilkPhase() circulation.SellingPhase {
	return circulation.SellingPhase{
		ID:                  "sp-milk",
		TurnoverTimeID:      "tt-milk",
		IndustrialCapitalID: "dairy",
		CommodityID:         milkWindow.CommodityID,
		CommodityValuePence: 4800, // £20 of milk as commodity-capital C′
		OpenedAt:            milkOpenedAt,
		Outcome:             circulation.OutcomePending,
	}
}

func TestCloseSelling_MilkPastWindowForcedSpoiled(t *testing.T) {
	t.Parallel()
	closedAt := milkOpenedAt.Add(30 * 24 * time.Hour)
	sp, loss := circulation.CloseSelling(openMilkPhase(), closedAt, circulation.OutcomeSold, milkWindow)

	if sp.Outcome != circulation.OutcomeSpoiled {
		t.Errorf("outcome = %q, want %q (absolute limit overrides the claimed sale)", sp.Outcome, circulation.OutcomeSpoiled)
	}
	if sp.ClosedAt == nil || !sp.ClosedAt.Equal(closedAt) {
		t.Errorf("closed_at = %v, want %v", sp.ClosedAt, closedAt)
	}
	if loss == nil {
		t.Fatal("value-loss event = nil, want the whole commodity-capital recorded as lost")
	}
	if loss.ValueLostPence != 4800 {
		t.Errorf("value lost = %d, want 4800 (entire C′)", loss.ValueLostPence)
	}
	if loss.SurplusRealisedPence != 0 {
		t.Errorf("surplus realised = %d, want 0", loss.SurplusRealisedPence)
	}
	if loss.SellingPhaseID != sp.ID || loss.TurnoverTimeID != sp.TurnoverTimeID || loss.CommodityID != sp.CommodityID {
		t.Errorf("value-loss references do not match the selling phase: %+v", loss)
	}
	if loss.ElapsedNanos != sp.ElapsedNanos() || loss.WindowNanos != twoDayWindowNanos {
		t.Errorf("elapsed/window = %d/%d, want %d/%d", loss.ElapsedNanos, loss.WindowNanos, sp.ElapsedNanos(), twoDayWindowNanos)
	}
	if !loss.Forced {
		t.Error("forced = false, want true when the window overrode the requested outcome")
	}
}

func TestCloseSelling_OverridesEveryNonSpoiledOutcome(t *testing.T) {
	t.Parallel()
	closedAt := milkOpenedAt.Add(3 * 24 * time.Hour)
	for _, req := range []circulation.SellingOutcome{circulation.OutcomeSold, circulation.OutcomePartial, circulation.OutcomePending} {
		sp, loss := circulation.CloseSelling(openMilkPhase(), closedAt, req, milkWindow)
		if sp.Outcome != circulation.OutcomeSpoiled || loss == nil {
			t.Errorf("requested %q: outcome = %q, loss = %v; want spoiled with a value-loss", req, sp.Outcome, loss)
		}
	}
}

func TestCloseSelling_WithinWindowKeepsRequestedOutcome(t *testing.T) {
	t.Parallel()
	closedAt := milkOpenedAt.Add(24 * time.Hour)
	sp, loss := circulation.CloseSelling(openMilkPhase(), closedAt, circulation.OutcomeSold, milkWindow)
	if sp.Outcome != circulation.OutcomeSold {
		t.Errorf("outcome = %q, want sold", sp.Outcome)
	}
	if loss != nil {
		t.Errorf("value-loss = %+v, want nil", loss)
	}
}

func TestCloseSelling_ExactlyAtWindowIsNotSpoiled(t *testing.T) {
	t.Parallel()
	// Boundary: Spoiled is strict (elapsed > window).
	closedAt := milkOpenedAt.Add(48 * time.Hour)
	sp, loss := circulation.CloseSelling(openMilkPhase(), closedAt, circulation.OutcomeSold, milkWindow)
	if sp.Outcome != circulation.OutcomeSold || loss != nil {
		t.Errorf("at the window: outcome = %q, loss = %v; want sold, nil", sp.Outcome, loss)
	}
}

func TestCloseSelling_UnconstrainedCommodityNeverForced(t *testing.T) {
	t.Parallel()
	// Yarn (window 0) and a commodity with no perishability row at all.
	closedAt := milkOpenedAt.Add(365 * 24 * time.Hour)
	for _, p := range []circulation.Perishability{
		{CommodityID: "5eed000000000000000512", WindowNanos: 0},
		{},
	} {
		sp, loss := circulation.CloseSelling(openMilkPhase(), closedAt, circulation.OutcomeSold, p)
		if sp.Outcome != circulation.OutcomeSold || loss != nil {
			t.Errorf("window %d: outcome = %q, loss = %v; want sold, nil", p.WindowNanos, sp.Outcome, loss)
		}
	}
}

func TestCloseSelling_RequestedSpoilageRecordsLossUnforced(t *testing.T) {
	t.Parallel()
	// The commodity may spoil before its window by accident; the loss of
	// value is the same, but it was not forced by the absolute limit.
	closedAt := milkOpenedAt.Add(time.Hour)
	sp, loss := circulation.CloseSelling(openMilkPhase(), closedAt, circulation.OutcomeSpoiled, milkWindow)
	if sp.Outcome != circulation.OutcomeSpoiled {
		t.Errorf("outcome = %q, want spoiled", sp.Outcome)
	}
	if loss == nil || loss.ValueLostPence != 4800 || loss.Forced {
		t.Errorf("value-loss = %+v, want 4800 lost, forced=false", loss)
	}
}
