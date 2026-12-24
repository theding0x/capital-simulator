package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
)

// A profit division may take its interest from a stored rate of interest, so
// the figure is not merely asserted by the caller (#596, R-2c527e).
func TestProfitDivisionReadsStoredRateOfInterest(t *testing.T) {
	t.Parallel()
	srv := newReflection596Server(t)
	rec := do596(t, srv, http.MethodPost, "/v1/credit/rate-of-interest",
		`{"rate_bp":500,"average_profit_rate_bp":2000,"cycle_phase":3,"period":"x"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("rate: %d %s", rec.Code, rec.Body)
	}
	var roi struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body, &roi); err != nil {
		t.Fatal(err)
	}
	rec = do596(t, srv, http.MethodPost, "/v1/credit/profit-division",
		`{"total_profit_bp":2000,"rate_of_interest_id":"`+roi.ID+`","ownership_form":2}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("split: %d %s", rec.Code, rec.Body)
	}
	var pd struct {
		InterestBP       int64  `json:"interest_bp"`
		Enterprise       int64  `json:"profit_of_enterprise_bp"`
		RateOfInterestID string `json:"rate_of_interest_id"`
	}
	if err := json.Unmarshal(rec.Body, &pd); err != nil {
		t.Fatal(err)
	}
	if pd.InterestBP != 500 || pd.Enterprise != 1500 || pd.RateOfInterestID != roi.ID {
		t.Errorf("got %+v", pd)
	}
	for body, want := range map[string]int{
		`{"total_profit_bp":2000,"interest_bp":600,"rate_of_interest_id":"` + roi.ID + `","ownership_form":2}`: http.StatusUnprocessableEntity,
		`{"total_profit_bp":2000,"rate_of_interest_id":"nope","ownership_form":2}`:                             http.StatusNotFound,
		`{"total_profit_bp":2000,"ownership_form":2,"mystification_index":10001}`:                              http.StatusUnprocessableEntity,
		`{"total_profit_bp":2000,"ownership_form":2,"wages_labour_minutes":-1}`:                                http.StatusUnprocessableEntity,
	} {
		if rec := do596(t, srv, http.MethodPost, "/v1/credit/profit-division", body); rec.Code != want {
			t.Errorf("%s: %d, want %d (%s)", body, rec.Code, want, rec.Body)
		}
	}
}

func TestCompoundInterestCapacityOfManyWorkingDays(t *testing.T) {
	t.Parallel()
	srv := newReflection596Server(t)
	const base = `{"principal":10000,"rate_bp":1000,"period_years":1,"fetish_form":2,"workday_minutes":720,"necessary_minutes":360,"labourers":10,`
	if rec := do596(t, srv, http.MethodPost, "/v1/credit/compound-interest", base+`"working_days":7}`); rec.Code != http.StatusCreated {
		t.Errorf("7 days: %d %s", rec.Code, rec.Body)
	}
	if rec := do596(t, srv, http.MethodPost, "/v1/credit/compound-interest", base+`"working_days":6}`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("6 days: %d %s", rec.Code, rec.Body)
	}
	if rec := do596(t, srv, http.MethodPost, "/v1/credit/compound-interest", base+`"working_days":-1}`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("negative days: %d %s", rec.Code, rec.Body)
	}
}

func TestRealCapitalAccumulationKeepsReturns(t *testing.T) {
	t.Parallel()
	srv := newReflection596Server(t)
	rec := do596(t, srv, http.MethodPost, "/v1/credit/real-capital-accumulation",
		`{"name":"x","phase":5,"expected_return_days":90,"actual_return_days":180}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var out struct {
		CreditLimit struct {
			Returns struct {
				Expected int64 `json:"expected_days"`
				Actual   int64 `json:"actual_days"`
			} `json:"returns"`
		} `json:"credit_limit"`
	}
	if err := json.Unmarshal(rec.Body, &out); err != nil {
		t.Fatal(err)
	}
	if out.CreditLimit.Returns.Expected != 90 || out.CreditLimit.Returns.Actual != 180 {
		t.Errorf("returns = %+v", out.CreditLimit.Returns)
	}
	if rec := do596(t, srv, http.MethodPost, "/v1/credit/real-capital-accumulation",
		`{"name":"x","phase":5,"actual_return_days":-1}`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("negative days: %d %s", rec.Code, rec.Body)
	}
}

func newReflection596Server(t *testing.T) *httptest.Server {
	t.Helper()
	h := New(store.NewMemory(), slog.Default())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/credit/rate-of-interest", h.CreateRateOfInterest)
	mux.HandleFunc("POST /v1/credit/profit-division", h.CreateProfitDivision)
	mux.HandleFunc("POST /v1/credit/compound-interest", h.CreateCompoundInterestSchedule)
	mux.HandleFunc("POST /v1/credit/real-capital-accumulation", h.CreateRealCapitalAccumulation)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

type reply struct {
	Code int
	Body []byte
}

func do596(t *testing.T, srv *httptest.Server, method, path, body string) reply {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return reply{resp.StatusCode, b}
}
