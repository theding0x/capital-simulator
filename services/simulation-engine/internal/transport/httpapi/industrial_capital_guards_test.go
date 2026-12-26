package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

func call(t *testing.T, fn http.HandlerFunc, target, body string, path map[string]string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	for k, v := range path {
		req.SetPathValue(k, v)
	}
	rec := httptest.NewRecorder()
	fn(rec, req)
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// A block on the money stage defers new parts there, halts the capital once it
// has outlasted the tolerance, and releases it when closed.
func TestStageBlock_DefersAndHalts(t *testing.T) {
	t.Parallel()
	h := spinningMillHandler(t)
	id := createTestIC(t, h)
	ic := map[string]string{"id": id}

	old := time.Now().Add(-10 * 24 * time.Hour).UTC().Format(time.RFC3339)
	code, block := call(t, h.OpenStageBlock, "/", `{"stage":"money","reason":"unsold_commodity","opened_at":"`+old+`"}`, ic)
	if code != http.StatusCreated {
		t.Fatalf("open: %d", code)
	}
	if _, got := call(t, h.GetIndustrialCapital, "/", "", ic); got["status"] != "halted" {
		t.Errorf("one block ten days old: status %v, want halted", got["status"])
	}
	if code, _ := call(t, h.RecordCapitalPart, "/", `{"pence":100,"stage":"money"}`, ic); code != http.StatusConflict {
		t.Errorf("part into blocked stage: %d, want 409", code)
	}
	if code, _ := call(t, h.RecordCapitalPart, "/", `{"pence":100,"stage":"commodity"}`, ic); code != http.StatusCreated {
		t.Errorf("part into open stage: %d, want 201", code)
	}
	ic["block_id"] = block["id"].(string)
	if code, _ := call(t, h.CloseStageBlock, "/", "", ic); code != http.StatusOK {
		t.Fatalf("close: %d", code)
	}
	if _, got := call(t, h.GetIndustrialCapital, "/", "", ic); got["status"] != "active" {
		t.Errorf("after close: status %v, want active", got["status"])
	}
}

func TestSnapshot_ComputedFromParts(t *testing.T) {
	t.Parallel()
	h := spinningMillHandler(t)
	ic := map[string]string{"id": createTestIC(t, h)}
	if code, _ := call(t, h.SnapshotStageDistribution, "/", `{}`, ic); code != http.StatusBadRequest {
		t.Errorf("no parts, no amounts: %d, want 400", code)
	}
	for _, body := range []string{`{"pence":80000,"stage":"money"}`, `{"pence":240000,"stage":"production"}`, `{"pence":80000,"stage":"commodity"}`} {
		if code, _ := call(t, h.RecordCapitalPart, "/", body, ic); code != http.StatusCreated {
			t.Fatalf("part: %d", code)
		}
	}
	if code, _ := call(t, h.RecordCapitalPart, "/", `{"pence":1,"stage":"money"}`, ic); code != http.StatusConflict {
		t.Errorf("part beyond total: %d, want 409", code)
	}
	code, got := call(t, h.SnapshotStageDistribution, "/", `{}`, ic)
	if code != http.StatusCreated || got["production_pence"] != float64(240000) {
		t.Errorf("computed snapshot: %d %v", code, got)
	}
}

// The counterparty of an interlock is another recorded capital.
func TestInterlock_NeedsAnotherCapital(t *testing.T) {
	t.Parallel()
	h := spinningMillHandler(t)
	mill, coal := createTestIC(t, h), createTestIC(t, h)
	for _, tc := range []struct {
		seller string
		want   int
	}{{"", 400}, {"nosuch", 400}, {mill, 400}, {coal, 201}} {
		body := `{"seller_industrial_capital_id":"` + tc.seller + `","seller_mp_source_origin":"capitalist","pence":3700}`
		if code, _ := call(t, h.RecordInterlock, "/", body, map[string]string{"id": mill}); code != tc.want {
			t.Errorf("seller %q: %d, want %d", tc.seller, code, tc.want)
		}
	}
}

func TestSupplyDemand_NegativeSurplusRefused(t *testing.T) {
	t.Parallel()
	h := spinningMillHandler(t)
	ic := map[string]string{"id": createTestIC(t, h)}
	body := `{"constant_pence":80,"variable_pence":20,"surplus_pence":-20,"period":"1871"}`
	if code, _ := call(t, h.ComputeAndRecordSupplyDemand, "/", body, ic); code != http.StatusBadRequest {
		t.Errorf("negative surplus: %d, want 400", code)
	}
}

func TestSinkingFund_EleventhTick(t *testing.T) {
	t.Parallel()
	h := spinningMillHandler(t)
	ic := map[string]string{"id": createTestIC(t, h)}
	call(t, h.SetSinkingFund, "/", `{"fixed_capital_pence":400000,"lifetime_years":10,"annual_payment_pence":40000}`, ic)
	var last map[string]any
	for range 10 {
		_, last = call(t, h.TickSinkingFund, "/", "", ic)
	}
	if last["accumulated_pence"] != float64(400000) || last["undepreciated_pence"] != float64(0) {
		t.Errorf("after ten years: %v", last)
	}
	if code, _ := call(t, h.TickSinkingFund, "/", "", ic); code != http.StatusConflict {
		t.Errorf("11th tick: %d, want 409", code)
	}
}

func TestRecordCycle_ReturnedForm(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{Turnovers: store.NewMemory()})
	code, tn := call(t, h.CreateTurnover, "/", `{"lens":"money","turnover_time_minutes":10080}`, nil)
	if code != http.StatusCreated {
		t.Fatalf("create: %d", code)
	}
	path := map[string]string{"id": tn["id"].(string)}
	const cycle = `{"advance_pence":100,"returned_pence":120,"production_minutes":1,"circulation_minutes":1,"returned_form":`
	if code, _ := call(t, h.RecordCycle, "/", cycle+`"productive"}`, path); code != http.StatusBadRequest {
		t.Errorf("money lens, returned as elements of production: %d, want 400", code)
	}
	if code, _ := call(t, h.RecordCycle, "/", cycle+`"money"}`, path); code != http.StatusCreated {
		t.Errorf("returned in money: %d, want 201", code)
	}
}

// The lifetime cycle is set by the longest fixed-capital life, and wear/auto
// sums the subcomponents each at its own rate.
func TestComposition_LifetimeAndAutoWear(t *testing.T) {
	t.Parallel()
	mem := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{Composition: mem, AggregateTurnovers: mem})
	_, c := call(t, h.CreateComponent, "/", `{"industrial_capital_id":"rly","role":"instrument_of_labour","pence":300}`, nil)
	_, item := call(t, h.RegisterFixedItem, "/", `{"capital_component_id":"`+c["id"].(string)+`","pence_purchased":300,"service_life_minutes":100}`, nil)
	path := map[string]string{"id": item["id"].(string)}
	call(t, h.RecordSubcomponent, "/", `{"name":"rails","pence":100,"service_life_minutes":20,"wear_model":"quadratic"}`, path)
	call(t, h.RecordSubcomponent, "/", `{"name":"earthworks","pence":200,"service_life_minutes":100}`, path)

	code, wear := call(t, h.RecordAutoWear, "/?period_minutes=10", "", path)
	if code != http.StatusCreated || wear["pence"] != float64(70) { // 50 + 20
		t.Errorf("auto wear: %d %v, want 70", code, wear)
	}
	if _, wear := call(t, h.RecordAutoWear, "/?period_minutes=10&speed_bp=20000", "", path); wear["pence"] != float64(220) { // 4x50 + 20
		t.Errorf("doubled speed: %v, want 220", wear["pence"])
	}

	_, at := call(t, h.CreateAggregateTurnover, "/", `{"industrial_capital_id":"rly","contributions":[{"kind":"fixed","advanced_pence":300,"turnover_number_basis_points":1000}]}`, nil)
	atPath := map[string]string{"id": at["id"].(string)}
	if code, _ := call(t, h.RecordAggregateTurnoverLifetimeCycle, "/", `{"duration_minutes":20}`, atPath); code != http.StatusBadRequest {
		t.Errorf("wrong duration: %d, want 400", code)
	}
	if code, lc := call(t, h.RecordAggregateTurnoverLifetimeCycle, "/", `{}`, atPath); code != http.StatusCreated || lc["duration_minutes"] != float64(100) {
		t.Errorf("derived duration: %d %v, want 100", code, lc)
	}
}
