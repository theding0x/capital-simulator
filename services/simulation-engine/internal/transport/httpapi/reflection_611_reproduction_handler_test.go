package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repro "github.com/theding0x/capital-simulator/services/simulation-engine/internal/reproduction"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
	val "github.com/theding0x/capital-simulator/services/simulation-engine/internal/valorisation"
)

func post611(handle http.HandlerFunc, id, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	handle(w, req)
	return w
}

// Without total_surplus_pence the server takes it from the Ch. 16 records:
// Capital A, £500 at an annual rate of 1,000 %, produces £5,000.
func TestCreateSurplusCirculation_TotalFromAnnualRates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mem := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{SurplusCirculations: mem})

	if w := post611(h.CreateSurplusCirculation, "", `{"period":"Year A"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("no records: got %d %s", w.Code, w.Body)
	}
	a, err := mem.CreateAdvance(ctx, val.VariableCapitalAdvance{
		IndustrialCapitalID: "a", Pence: 120_000, TurnoverPeriodMinutes: 50_400, TurnoversPerYearBasisPoints: 100_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mem.RecordAnnualRate(ctx, val.AnnualSurplusRate{
		VariableCapitalAdvanceID: a.ID, Period: "Year A", AnnualBasisPoints: 100_000,
	}); err != nil {
		t.Fatal(err)
	}
	w := post611(h.CreateSurplusCirculation, "", `{"period":"Year A"}`)
	var got struct {
		Total int64 `json:"total_surplus_pence"`
	}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil || w.Code != http.StatusCreated || got.Total != 1_200_000 {
		t.Fatalf("got %d, total %d, %v", w.Code, got.Total, err)
	}
}

// The server derives the closed loop from the recorded exchanges and ignores
// what the client claims.
func TestRecordMoneyClosedLoop_Verifies(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mem := store.NewMemory()
	h := httpapi.New(nil, httpapi.Deps{SimpleReproduction: mem})
	s, err := mem.CreateSimpleReproductionScheme(ctx, repro.SimpleReproductionScheme{Period: "1865"})
	if err != nil {
		t.Fatal(err)
	}
	record := func(from, to repro.CapitalDepartment, pence int64) {
		t.Helper()
		if _, err := mem.RecordInterDepartmentExchange(ctx, s.ID, repro.InterDepartmentExchange{
			FromDepartment: from, ToDepartment: to, Pence: pence, Kind: repro.ExchangeMoneyForGoods,
		}); err != nil {
			t.Fatal(err)
		}
	}
	claim := `{"period":"1865","is_closed":true,"net_flow_pence":0}`

	if w := post611(h.RecordMoneyClosedLoop, "missing", claim); w.Code != http.StatusNotFound {
		t.Fatalf("unknown scheme: got %d", w.Code)
	}
	record(repro.DepartmentI, repro.DepartmentI, 4_000_000)
	if w := post611(h.RecordMoneyClosedLoop, string(s.ID), claim); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("nothing crosses: got %d %s", w.Code, w.Body)
	}

	check := func(closed bool, net int64) {
		t.Helper()
		w := post611(h.RecordMoneyClosedLoop, string(s.ID), claim)
		var got struct {
			IsClosed bool  `json:"is_closed"`
			Net      int64 `json:"net_flow_pence"`
		}
		if err := json.NewDecoder(w.Body).Decode(&got); err != nil || w.Code != http.StatusCreated {
			t.Fatalf("got %d, %v", w.Code, err)
		}
		if got.IsClosed != closed || got.Net != net {
			t.Fatalf("got closed=%v net=%d, want %v %d", got.IsClosed, got.Net, closed, net)
		}
	}
	record(repro.DepartmentI, repro.DepartmentII, 2_000_000)
	check(false, 2_000_000)
	record(repro.DepartmentII, repro.DepartmentI, 2_000_000)
	check(true, 0)
}
