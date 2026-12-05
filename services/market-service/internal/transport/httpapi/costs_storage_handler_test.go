package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

// storageFixture is the Spinning Mill 1871 of seed 00006: a normal supply and
// a stagnant one of 100,000 pence each, and a book-keeping cost of 1,200.
type storageFixture struct {
	mux      *http.ServeMux
	normal   costs.CommoditySupply
	stagnant costs.CommoditySupply
}

func newStorageFixture(t *testing.T) storageFixture {
	t.Helper()
	h := httpapi.New(store.NewMemory(), nil)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/circulation-costs", h.CreateCirculationCost)
	mux.HandleFunc("GET /v1/circulation-costs/aggregate", h.AggregateCirculationCosts)
	mux.HandleFunc("POST /v1/commodity-supplies", h.CreateCommoditySupply)
	mux.HandleFunc("POST /v1/commodity-supplies/{id}/storage-cost", h.AddStorageCost)
	f := storageFixture{mux: mux}
	for _, vol := range []bool{true, false} {
		rr := f.do(t, http.MethodPost, "/v1/commodity-supplies", map[string]any{
			"industrial_capital_id": "ic-spinner-1871", "pence": 100000, "is_voluntary": vol,
		})
		if rr.Code != http.StatusCreated {
			t.Fatalf("supply: %d %s", rr.Code, rr.Body)
		}
		var s costs.CommoditySupply
		_ = json.Unmarshal(rr.Body.Bytes(), &s)
		if vol {
			f.normal = s
		} else {
			f.stagnant = s
		}
	}
	if rr := f.do(t, http.MethodPost, "/v1/circulation-costs", map[string]any{
		"industrial_capital_id": "ic-spinner-1871", "kind": "book_keeping", "pence": 1200,
	}); rr.Code != http.StatusCreated {
		t.Fatalf("book-keeping: %d %s", rr.Code, rr.Body)
	}
	return f
}

func (f storageFixture) do(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	f.mux.ServeHTTP(rr, req)
	return rr
}

// §II(b): the same storage on a stagnant supply is a realisation loss, on a
// normal supply an addition to price (#526, R-b33d3b).
func TestAddStorageCost_NatureFollowsSupply(t *testing.T) {
	t.Parallel()
	f := newStorageFixture(t)
	body := map[string]any{
		"quantitative_loss_pence": 40, "qualitative_loss_pence": 60,
		"building_pence": 500, "labour_pence": 300, "preservation_labour_pence": 200,
	}
	for supply, want := range map[costs.CommoditySupplyID]costs.CostNature{
		f.normal.ID:   costs.NaturePriceAdding,
		f.stagnant.ID: costs.NatureRealisationLoss,
	} {
		rr := f.do(t, http.MethodPost, "/v1/commodity-supplies/"+string(supply)+"/storage-cost", body)
		if rr.Code != http.StatusCreated {
			t.Fatalf("status %d: %s", rr.Code, rr.Body)
		}
		var sc costs.StorageCost
		_ = json.Unmarshal(rr.Body.Bytes(), &sc)
		if sc.Nature != want || sc.QuantitativeLossPence != 40 || sc.QualitativeLossPence != 60 {
			t.Errorf("storage cost = %+v, want nature %s with both losses", sc, want)
		}
	}
	rr := f.do(t, http.MethodPost, "/v1/commodity-supplies/"+string(f.normal.ID)+"/storage-cost",
		map[string]any{"qualitative_loss_pence": -1})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("negative loss: status %d, want 400", rr.Code)
	}
}

func TestCreateCirculationCost_OnSupply(t *testing.T) {
	t.Parallel()
	f := newStorageFixture(t)
	rr := f.do(t, http.MethodPost, "/v1/circulation-costs", map[string]any{
		"kind": "commodity_supply", "pence": 1000, "commodity_supply_id": f.stagnant.ID,
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rr.Code, rr.Body)
	}
	var c costs.CirculationCost
	_ = json.Unmarshal(rr.Body.Bytes(), &c)
	if c.Nature != costs.NatureRealisationLoss || c.IndustrialCapitalID != "ic-spinner-1871" {
		t.Errorf("cost = %+v, want a realisation loss of the supply's capital", c)
	}
	for name, tc := range map[string]struct {
		body map[string]any
		want int
	}{
		"non-storage kind on a supply": {map[string]any{"kind": "book_keeping", "pence": 1, "commodity_supply_id": f.normal.ID}, http.StatusBadRequest},
		"another capital's supply":     {map[string]any{"industrial_capital_id": "ic-other", "kind": "supply_formation", "pence": 1, "commodity_supply_id": f.normal.ID}, http.StatusBadRequest},
		"unknown supply":               {map[string]any{"kind": "supply_formation", "pence": 1, "commodity_supply_id": "nope"}, http.StatusNotFound},
		"unknown kind":                 {map[string]any{"industrial_capital_id": "ic-001", "kind": "tea", "pence": 1}, http.StatusBadRequest},
	} {
		if rr := f.do(t, http.MethodPost, "/v1/circulation-costs", tc.body); rr.Code != tc.want {
			t.Errorf("%s: status %d, want %d (%s)", name, rr.Code, tc.want, rr.Body)
		}
	}
}

func TestCreateCommoditySupply_StageBlock(t *testing.T) {
	t.Parallel()
	f := newStorageFixture(t)
	rr := f.do(t, http.MethodPost, "/v1/commodity-supplies", map[string]any{
		"industrial_capital_id": "ic-spinner-1871", "pence": 100000, "is_voluntary": false,
		"stage_block_id": "5eed00000000000000004b01",
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rr.Code, rr.Body)
	}
	var s costs.CommoditySupply
	_ = json.Unmarshal(rr.Body.Bytes(), &s)
	if s.StageBlockID != "5eed00000000000000004b01" {
		t.Errorf("stage_block_id = %q", s.StageBlockID)
	}
	rr = f.do(t, http.MethodPost, "/v1/commodity-supplies", map[string]any{
		"industrial_capital_id": "ic-spinner-1871", "pence": 1, "is_voluntary": true, "stage_block_id": "x",
	})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("voluntary with block: status %d, want 400", rr.Code)
	}
}

// R-87dab0: the aggregate deducts §I and stagnant storage from surplus-value,
// and the normal storage enters price.
func TestAggregate_NetSurplusValue(t *testing.T) {
	t.Parallel()
	f := newStorageFixture(t)
	for _, id := range []costs.CommoditySupplyID{f.normal.ID, f.stagnant.ID} {
		if rr := f.do(t, http.MethodPost, "/v1/commodity-supplies/"+string(id)+"/storage-cost", map[string]any{
			"building_pence": 500, "labour_pence": 300, "preservation_labour_pence": 200,
		}); rr.Code != http.StatusCreated {
			t.Fatalf("storage: %d %s", rr.Code, rr.Body)
		}
	}
	rr := f.do(t, http.MethodGet, "/v1/circulation-costs/aggregate?industrial_capital_id=ic-spinner-1871&surplus_value_pence=10000", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body)
	}
	var agg costs.AggregateResult
	_ = json.Unmarshal(rr.Body.Bytes(), &agg)
	if agg.DeductionFromSurplusValuePence != 2200 || agg.PriceAdditionPence != 1000 || len(agg.StorageCosts) != 2 {
		t.Errorf("aggregate = %+v", agg)
	}
	if agg.NetSurplusValuePence == nil || *agg.NetSurplusValuePence != 7800 {
		t.Errorf("net surplus-value = %v, want 7800", agg.NetSurplusValuePence)
	}
	if rr := f.do(t, http.MethodGet, "/v1/circulation-costs/aggregate", nil); rr.Code != http.StatusBadRequest {
		t.Errorf("no capital: status %d, want 400", rr.Code)
	}
	for _, q := range []string{"surplus_value_pence=-1", "surplus_value_pence=abc"} {
		rr := f.do(t, http.MethodGet, "/v1/circulation-costs/aggregate?industrial_capital_id=ic-spinner-1871&"+q, nil)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", q, rr.Code)
		}
	}
}
