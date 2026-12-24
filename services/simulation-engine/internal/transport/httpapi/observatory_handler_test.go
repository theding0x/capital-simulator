package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/observatory"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// newTestObservatory seeds a memory store with two Marx-faithful capitals, then
// builds a Manager from the seed snapshot (as main.go does at boot).
func newTestObservatory(t *testing.T) *observatory.Manager {
	t.Helper()
	ctx := context.Background()
	m := store.NewMemory()
	a, _ := m.CreateIndustrialCapital(ctx, circulation.IndustrialCapital{TotalPence: 500000, EconomyMode: circulation.EconomyMoney})
	b, _ := m.CreateIndustrialCapital(ctx, circulation.IndustrialCapital{TotalPence: 300000, EconomyMode: circulation.EconomyMoney})
	_, _ = m.Snapshot(ctx, a.ID, circulation.StageDistribution{MoneyPence: 100000, ProductionPence: 300000, CommodityPence: 100000})
	_, _ = m.RecordSupplyDemand(ctx, circulation.SupplyDemandImbalance{IndustrialCapitalID: a.ID, Period: "1871", DemandPence: 400000, SupplyPence: 480000, ExcessPence: 80000})
	_, _ = m.RecordSupplyDemand(ctx, circulation.SupplyDemandImbalance{IndustrialCapitalID: b.ID, Period: "1871", DemandPence: 250000, SupplyPence: 275000, ExcessPence: 25000})
	seedAbode, _ := m.GetAbodeState(ctx)
	seedField, _ := m.FieldSnapshot(ctx)
	return observatory.NewManager(seedAbode, seedField, slog.Default())
}

func snapshot(t *testing.T, h *Handler, sess string, advance int) observatorySnapshotResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/v1/observatory/snapshot?advance=%d", advance), nil)
	if sess != "" {
		req.Header.Set("X-Atlas-Session", sess)
	}
	rec := httptest.NewRecorder()
	h.GetObservatorySnapshot(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("snapshot status = %d; body=%s", rec.Code, rec.Body.String())
	}
	var resp observatorySnapshotResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return resp
}

func TestGetObservatorySnapshotSeed(t *testing.T) {
	t.Parallel()
	h := New(nil, Deps{Observatory: newTestObservatory(t)})
	resp := snapshot(t, h, "seed", 0) // advance=0 → pristine seed

	if resp.Capitals == nil {
		t.Fatal("capitals must never be null")
	}
	if len(resp.Capitals) != 2 {
		t.Fatalf("capitals = %d, want 2", len(resp.Capitals))
	}
	if resp.Aggregate.TotalSocialCapitalPence != 800000 || resp.Aggregate.CostPricePence != 650000 {
		t.Errorf("advanced/cost-price = %d/%d, want 800000/650000",
			resp.Aggregate.TotalSocialCapitalPence, resp.Aggregate.CostPricePence)
	}
	// A worker adds £50 in a period, and the reserve army of 20% presses the wage
	// from £25 to £22.50, so s′ = 27.50 ÷ 22.50 = 12222 bp and v = 105000 yields
	// 128334. p̄′ = 128334 ÷ 800000 = 1604 bp, on the capital advanced and not on
	// the cost-price.
	if resp.Aggregate.SurplusPence != 128334 || resp.Aggregate.AvgRateOfProfitBP != 1604 {
		t.Errorf("s/p̄′ = %d/%d, want 128334/1604", resp.Aggregate.SurplusPence, resp.Aggregate.AvgRateOfProfitBP)
	}
	var c, v, profit int64
	for _, k := range resp.Capitals {
		c, v, profit = c+k.ConstantPence, v+k.VariablePence, profit+k.ProfitPence
		if k.SurplusRateBP != 12222 {
			t.Errorf("s′ = %d, want 12222", k.SurplusRateBP)
		}
	}
	if c+v != 650000 || v != resp.Abode.TotalVariablePence || profit != resp.Aggregate.SurplusPence {
		t.Errorf("Σc/Σv/Σprofit = %d/%d/%d disagree with the aggregate", c, v, profit)
	}
	series := resp.Distribution.DistSeries
	if len(series) != 1 || series[0].PprimeBP != 1604 || resp.Distribution.GeneralRateBP != 1604 {
		t.Errorf("Vol. III shows %d and %+v, want the same 1604", resp.Distribution.GeneralRateBP, series)
	}
	if resp.Abode.TotalVariablePence <= 0 {
		t.Errorf("abode Σv = %d, want > 0", resp.Abode.TotalVariablePence)
	}
	if resp.Abode.LawSeries == nil {
		t.Error("abode.law_series must be non-nil (never null)")
	}
	if resp.Abode.AccumulationRateBP == 0 && resp.Abode.BaseWagePence == 0 {
		t.Error("abode block missing base lever values")
	}
}

// The shares of the surplus-value sum to it on the wire, and an absent rate or price
// is null, never 0.
func TestGetObservatorySnapshotCredit(t *testing.T) {
	t.Parallel()
	h := New(nil, Deps{Observatory: newTestObservatory(t)})
	resp := snapshot(t, h, "credit", 5)
	d := resp.Distribution
	if d.Rent.TotalRentPence+d.InterestPence+d.EnterprisePence != resp.Aggregate.SurplusPence {
		t.Errorf("rent %d + interest %d + enterprise %d ≠ s = %d",
			d.Rent.TotalRentPence, d.InterestPence, d.EnterprisePence, resp.Aggregate.SurplusPence)
	}
	if d.InterestRateBP == nil || d.InterestShareBP == nil || d.AverageInterestPPM == nil {
		t.Errorf("a run that accumulates has a rate of interest: %+v", d)
	}
	if n := len(d.CreditSeries); n != 6 || d.CreditSeries[n-1].Period != resp.Tick {
		t.Errorf("credit series = %+v, want years 0 to 5", d.CreditSeries)
	}

	run := h.Observatory.GetOrCreate("idle")
	zero := int64(0)
	run.ApplyLevers(observatory.Levers{LeverUpdate: simulation.LeverUpdate{AccumulationRateBP: &zero}})
	req := httptest.NewRequest(http.MethodGet, "/v1/observatory/snapshot?advance=0", nil)
	req.Header.Set("X-Atlas-Session", "idle")
	rec := httptest.NewRecorder()
	h.GetObservatorySnapshot(rec, req)
	for _, field := range []string{"interest_share_bp", "interest_rate_bp", "average_interest_ppm",
		"share_price_pence", "stock_price_pence", "fictitious_pence", "land_price_pence"} {
		if !strings.Contains(rec.Body.String(), `"`+field+`":null`) {
			t.Errorf("%s must be null without idle money", field)
		}
	}
}

func TestGetObservatorySnapshotAdvanceAccumulates(t *testing.T) {
	t.Parallel()
	h := New(nil, Deps{Observatory: newTestObservatory(t)})
	base := snapshot(t, h, "grow", 0)
	after := snapshot(t, h, "grow", 3) // same session advances 3 periods
	if after.Tick != 3 {
		t.Fatalf("tick = %d, want 3", after.Tick)
	}
	if after.Aggregate.TotalSocialCapitalPence <= base.Aggregate.TotalSocialCapitalPence {
		t.Fatalf("capital did not accumulate: %d <= %d", after.Aggregate.TotalSocialCapitalPence, base.Aggregate.TotalSocialCapitalPence)
	}
}

func TestGetObservatorySnapshotSessionsIndependent(t *testing.T) {
	t.Parallel()
	h := New(nil, Deps{Observatory: newTestObservatory(t)})
	_ = snapshot(t, h, "A", 5)
	b := snapshot(t, h, "B", 0)
	if b.Tick != 0 {
		t.Fatalf("session B tick = %d, want 0 (independent of A)", b.Tick)
	}
}

func TestGetObservatorySnapshotEmptyFieldNeverNull(t *testing.T) {
	t.Parallel()
	empty := observatory.NewManager(simulation.NewAbodeState(), nil, slog.Default())
	h := New(nil, Deps{Observatory: empty})
	resp := snapshot(t, h, "e", 0)
	if resp.Capitals == nil {
		t.Fatal("empty field: capitals must be [] not null")
	}
	if resp.Aggregate.AvgRateOfProfitBP != 0 {
		t.Errorf("empty field p̄′ = %d, want 0 (no divide-by-zero)", resp.Aggregate.AvgRateOfProfitBP)
	}
}

func TestSetObservatoryLevers(t *testing.T) {
	t.Parallel()
	h := New(nil, Deps{Observatory: newTestObservatory(t)})

	body := `{"accumulation_rate_bp": 0, "surplus_rate_base_bp": 30000, "capital_mobility_bp": 2500, "landed_power_bp": 12000, "yield_fall_bp": 300}`
	req := httptest.NewRequest(http.MethodPost, "/v1/observatory/levers", strings.NewReader(body))
	req.Header.Set("X-Atlas-Session", "lev")
	rec := httptest.NewRecorder()
	h.SetObservatoryLevers(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		SurplusRateBaseBP  int64 `json:"surplus_rate_base_bp"`
		BaseWagePence      int64 `json:"base_wage_pence"`
		AccumulationRateBP int64 `json:"accumulation_rate_bp"`
		CapitalMobilityBP  int64 `json:"capital_mobility_bp"`
		LandedPowerBP      int64 `json:"landed_power_bp"`
		YieldFallBP        int64 `json:"yield_fall_bp"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AccumulationRateBP != 0 || resp.SurplusRateBaseBP != 30000 || resp.CapitalMobilityBP != 2500 || resp.LandedPowerBP != 10000 || resp.YieldFallBP != 300 {
		t.Errorf("levers not applied: %+v", resp)
	}
	if resp.BaseWagePence != 2500 {
		t.Errorf("untouched wage = %d, want 2500 (seed default)", resp.BaseWagePence)
	}

	// reflected in the SAME session's snapshot
	same := snapshot(t, h, "lev", 0)
	if same.Abode.SurplusRateBaseBP != 30000 || same.Abode.AccumulationRateBP != 0 || same.Aggregate.CapitalMobilityBP != 2500 || same.Distribution.Rent.LandedPowerBP != 10000 || same.Distribution.Rent.YieldFallBP != 300 {
		t.Errorf("levers not reflected in session snapshot: %+v", same.Abode)
	}

	// a DIFFERENT session still sees the seed default (10000)
	other := snapshot(t, h, "other", 0)
	if other.Abode.SurplusRateBaseBP == 30000 || other.Aggregate.CapitalMobilityBP != 10000 {
		t.Error("levers leaked across sessions")
	}

	// malformed body → 400
	bad := httptest.NewRequest(http.MethodPost, "/v1/observatory/levers", strings.NewReader("{"))
	bad.Header.Set("X-Atlas-Session", "lev")
	badRec := httptest.NewRecorder()
	h.SetObservatoryLevers(badRec, bad)
	if badRec.Code != http.StatusBadRequest {
		t.Errorf("malformed code = %d, want 400", badRec.Code)
	}
}

// The turnover fields reach the wire, and no list is ever null.
func TestGetObservatorySnapshotTurnover(t *testing.T) {
	t.Parallel()
	resp := snapshot(t, New(nil, Deps{Observatory: newTestObservatory(t)}), "turnover", 0)
	for _, k := range resp.Capitals {
		if k.FixedPence+k.CirculatingPence != k.TotalPence || k.AnnualSurplusRateBP != k.SurplusRateBP*k.TurnoverNumber {
			t.Errorf("%s: plant %d + %d of %d, s′ %d × %d = %d", k.ID, k.FixedPence, k.CirculatingPence, k.TotalPence,
				k.SurplusRateBP, k.TurnoverNumber, k.AnnualSurplusRateBP)
		}
	}
	if c := resp.Circulation; len(c.PlantByAge) != 10 || len(c.CycleSeries) != 1 {
		t.Errorf("%d ages and %d years, want 10 and 1", len(c.PlantByAge), len(c.CycleSeries))
	}
	checkMarket(t, resp)
	if resp.Distribution.Crises == nil {
		t.Error("crises must be an empty list, not null")
	}
}

// With farming in the field: rent and profits sum to the surplus-value on the wire, the
// two rates differ by it, and every list is there.
func TestGetObservatorySnapshotRent(t *testing.T) {
	t.Parallel()
	field := []circulation.FieldCapital{
		{ID: "5eed000000000000009011", TotalPence: 600000, CostPricePence: 480000, SurplusPence: 24000, TurnoverNumber: 2},
		{ID: "5eed000000000000009191", TotalPence: 400000, CostPricePence: 320000, SurplusPence: 80000, TurnoverNumber: 1},
	}
	h := New(nil, Deps{Observatory: observatory.NewManager(simulation.NewAbodeState(), field, slog.Default())})
	resp := snapshot(t, h, "rent", 3)
	rent, agg := resp.Distribution.Rent, resp.Aggregate
	profit, paid := int64(0), int64(0)
	for _, k := range resp.Capitals {
		profit, paid = profit+k.ProfitPence, paid+k.RentPence
	}
	if paid != rent.TotalRentPence || paid <= 0 || profit+paid != agg.SurplusPence {
		t.Errorf("profit %d + rent %d of s = %d; the terrain has %d", profit, paid, agg.SurplusPence, rent.TotalRentPence)
	}
	if agg.AvgRateOfProfitBP >= agg.SurplusRateOnCapitalBP || agg.AvgRateOfProfitBP != resp.Distribution.GeneralRateBP {
		t.Errorf("rates %d after rent and %d before", agg.AvgRateOfProfitBP, agg.SurplusRateOnCapitalBP)
	}
	tr := resp.Distribution.Trinity
	if tr.InterestPence+tr.EnterprisePence != tr.ProfitPence || tr.ProfitPence+tr.RentPence != agg.SurplusPence {
		t.Errorf("trinity %+v of s = %d", tr, agg.SurplusPence)
	}
	if len(rent.Soils) != 5 || len(rent.Investments) == 0 || len(rent.Series) != 4 || len(resp.Circulation.MoneySeries) != 4 {
		t.Errorf("%d soils, %d investments, %d and %d years", len(rent.Soils), len(rent.Investments), len(rent.Series), len(resp.Circulation.MoneySeries))
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/observatory/snapshot?advance=0", nil)
	rec := httptest.NewRecorder()
	New(nil, Deps{Observatory: newTestObservatory(t)}).GetObservatorySnapshot(rec, req)
	if !strings.Contains(rec.Body.String(), `"soils":[],"investments":[]`) {
		t.Error("without farming the lists of soils and investments must be empty, not null")
	}
}

// The two departments on the wire: every capital has one, the shares sum to the whole, what
// is made and not bought is a stock, and the ledger of what is put aside closes.
func checkMarket(t *testing.T, resp observatorySnapshotResponse) {
	t.Helper()
	opening, share := int64(0), int64(0)
	for _, k := range resp.Capitals {
		if k.Department != "I" && k.Department != "II" {
			t.Errorf("%s has department %q", k.ID, k.Department)
		}
		opening, share = opening+k.OpeningShareBP, share+k.ShareBP
	}
	n := int64(len(resp.Capitals))
	for _, sum := range []int64{opening, share} {
		if sum < 10000-n || sum > 10000+n {
			t.Errorf("shares sum to %d bp", sum)
		}
	}
	c := resp.Circulation
	if len(c.MarketSeries) == 0 {
		t.Fatal("no market series")
	}
	now := c.MarketSeries[len(c.MarketSeries)-1]
	if now.CrashedDepartments == nil {
		t.Error("crashed departments must be an empty list, not null")
	}
	if got := c.ReservesPence + c.UnspentPence - now.I.UnsoldPence - now.II.UnsoldPence; got != c.MoneyPutAsidePence {
		t.Errorf("money put aside %d, the ledger gives %d", c.MoneyPutAsidePence, got)
	}
}
