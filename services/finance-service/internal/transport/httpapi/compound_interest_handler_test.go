package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
)

// TestCreateCompoundInterestSchedule_PriceStyle_Illustrative tests POST
// /v1/credit/compound-interest with a scaled illustration of Dr. Price's
// series: 10000 units at 5% (500 bp) for 100 periods. Marx's own figure is a
// penny put out at our Saviour's birth, which integer pence cannot carry.
func TestCreateCompoundInterestSchedule_PriceStyle_Illustrative(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	body := `{"principal":10000,"rate_bp":500,"period_years":100,"fetish_form":2}`
	res, err := http.Post(ts.URL+"/v1/credit/compound-interest", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status: got %d, want 201", res.StatusCode)
	}
	if res.Header.Get("Location") == "" {
		t.Error("expected Location header")
	}

	var sched credit.CompoundInterestSchedule
	if err := json.NewDecoder(res.Body).Decode(&sched); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if sched.ID.IsZero() {
		t.Error("ID must be set")
	}
	if sched.NewValueCreated != 0 {
		t.Errorf("NewValueCreated: got %d, want 0", sched.NewValueCreated)
	}
	if sched.FinalValue <= sched.Principal {
		t.Errorf("FinalValue %d must exceed Principal %d", sched.FinalValue, sched.Principal)
	}
}

// TestCreateCompoundInterestSchedule_BadJSON tests 400 on malformed JSON.
func TestCreateCompoundInterestSchedule_BadJSON(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	res, err := http.Post(ts.URL+"/v1/credit/compound-interest", "application/json", strings.NewReader("{bad"))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status: got %d, want 400", res.StatusCode)
	}
}

// TestCreateCompoundInterestSchedule_ZeroPrincipal tests 422 on principal=0.
func TestCreateCompoundInterestSchedule_ZeroPrincipal(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	body := `{"principal":0,"rate_bp":500,"period_years":10,"fetish_form":2}`
	res, err := http.Post(ts.URL+"/v1/credit/compound-interest", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status: got %d, want 422", res.StatusCode)
	}
}

// TestListCompoundInterestSchedules_NeverNull verifies the list endpoint
// returns {"items":[]} rather than null when the store is empty.
func TestListCompoundInterestSchedules_NeverNull(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	res, err := http.Get(ts.URL + "/v1/credit/compound-interest")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status: got %d, want 200", res.StatusCode)
	}

	var payload struct {
		Items []credit.CompoundInterestSchedule `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Items == nil {
		t.Error("items must not be nil")
	}
}

// TestGetCompoundInterestSchedule_NotFound tests 404 for an unknown ID.
func TestGetCompoundInterestSchedule_NotFound(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	res, err := http.Get(ts.URL + "/v1/credit/compound-interest/doesnotexist")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status: got %d, want 404", res.StatusCode)
	}
}

func postCompound(t *testing.T, url, body string) int {
	t.Helper()
	res, err := http.Post(url+"/v1/credit/compound-interest", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

// TestCreateCompoundInterestSchedule_ProfitRatePresupposed: Ch. 24 note 1,
// "the interest of 5% presupposes a rate of profit of 15%". A profit rate at
// or below the interest rate is refused (422); 15% is accepted.
func TestCreateCompoundInterestSchedule_ProfitRatePresupposed(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	base := `"principal":10000,"rate_bp":500,"period_years":10,"fetish_form":2`
	if got := postCompound(t, ts.URL, `{`+base+`,"profit_rate_bp":1500}`); got != http.StatusCreated {
		t.Errorf("profit 15%%: status = %d, want 201", got)
	}
	if got := postCompound(t, ts.URL, `{`+base+`,"profit_rate_bp":500}`); got != http.StatusUnprocessableEntity {
		t.Errorf("profit = interest: status = %d, want 422", got)
	}
}

// TestCreateCompoundInterestSchedule_WorkdayCapsClaim: the last period's claim
// of the Price-style series (62,625 pence, 1,503,000 labour-minutes) cannot be
// met from a 1,440-minute day (422); a day large enough admits it.
func TestCreateCompoundInterestSchedule_WorkdayCapsClaim(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	base := `"principal":10000,"rate_bp":500,"period_years":100,"fetish_form":2`
	if got := postCompound(t, ts.URL, `{`+base+`,"workday_minutes":1440}`); got != http.StatusUnprocessableEntity {
		t.Errorf("1,440-minute day: status = %d, want 422", got)
	}
	if got := postCompound(t, ts.URL, `{`+base+`,"workday_minutes":2000000}`); got != http.StatusCreated {
		t.Errorf("large day: status = %d, want 201", got)
	}
}

// TestCreateCompoundInterestSchedule_OverflowIs422: a horizon of two thousand
// years leaves int64; the series is reported, not wrapped.
func TestCreateCompoundInterestSchedule_OverflowIs422(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)

	if got := postCompound(t, ts.URL, `{"principal":10000,"rate_bp":500,"period_years":2000,"fetish_form":2}`); got != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", got)
	}
}

// TestCreateCompoundInterestSchedule_InvalidFetishFormIs422 (#581, R-329157):
// a fetish_form outside 1–3, or missing, is refused.
func TestCreateCompoundInterestSchedule_InvalidFetishFormIs422(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	for _, body := range []string{
		`{"principal":10000,"rate_bp":500,"period_years":10,"fetish_form":7}`,
		`{"principal":10000,"rate_bp":500,"period_years":10}`,
	} {
		if got := postCompound(t, ts.URL, body); got != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", body, got)
		}
	}
}
