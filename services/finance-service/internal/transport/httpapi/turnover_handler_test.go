package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// Marx's Capital A: 100C, 20v, s' = 100%, n = 2 → annual p' = 40% (4000 bp),
// single-turnover p' = 20% (2000 bp), S' = 200% (20000 bp).
func TestCreateTurnoverAnalysis_Marx(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	body := `{"c":100,"v":20,"s_rate":10000,"n_tenths":20}`
	res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); !strings.HasPrefix(loc, "/v1/profit/turnover-analysis/") {
		t.Errorf("Location = %q, want /v1/profit/turnover-analysis/ prefix", loc)
	}
	var a profit.TurnoverAnalysis
	if err := json.NewDecoder(res.Body).Decode(&a); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if a.AnnualProfitRate.BasisPoints != 4000 || a.SingleTurnoverProfitRate != 2000 || a.AnnualSurplusValueRate != 20000 {
		t.Errorf("got annual=%d single=%d S'=%d, want 4000/2000/20000",
			a.AnnualProfitRate.BasisPoints, a.SingleTurnoverProfitRate, a.AnnualSurplusValueRate)
	}
	if a.AnnualWages != 40 {
		t.Errorf("annual wages = %d, want 40", a.AnnualWages)
	}
	if a.ID.IsZero() {
		t.Error("expected an assigned id")
	}
}

func TestCreateTurnoverAnalysis_BadJSON(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json", strings.NewReader("{not json"))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", res.StatusCode)
	}
}

func TestCreateTurnoverAnalysis_Negative(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	body := `{"c":100,"v":20,"s_rate":10000,"n_tenths":-10}`
	res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", res.StatusCode)
	}
}

func TestCreateTurnoverAnalysis_VariableExceedsTotal(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	body := `{"c":100,"v":200,"s_rate":10000,"n_tenths":20}`
	res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", res.StatusCode)
	}
}

func TestGetTurnoverAnalysis_NotFound(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Get(ts.URL + "/v1/profit/turnover-analysis/nonexistent")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", res.StatusCode)
	}
}

func TestCreateThenGetTurnoverAnalysis(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	// Capital B: 200C, 40v, s' = 100%, n = 1 → annual p' = 20%.
	res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json",
		strings.NewReader(`{"c":200,"v":40,"s_rate":10000,"n_tenths":10}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	var created profit.TurnoverAnalysis
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.AnnualProfitRate.BasisPoints != 2000 {
		t.Errorf("annual p' = %d, want 2000", created.AnnualProfitRate.BasisPoints)
	}

	got, err := http.Get(ts.URL + "/v1/profit/turnover-analysis/" + string(created.ID))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer got.Body.Close()
	if got.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d, want 200", got.StatusCode)
	}
	var fetched profit.TurnoverAnalysis
	if err := json.NewDecoder(got.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if fetched.ID != created.ID || fetched.AnnualProfitRate.BasisPoints != created.AnnualProfitRate.BasisPoints {
		t.Errorf("fetched = %+v, want id %s", fetched, created.ID)
	}
}

func TestListTurnoverAnalyses_NeverNull(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Get(ts.URL + "/v1/profit/turnover-analysis")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var body struct {
		Items []profit.TurnoverAnalysis `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Items == nil {
		t.Error("items should be a non-nil array, not null")
	}
}

// Inputs where any product the analysis forms would overflow int64 are refused
// (#526): the triple product, the single-turnover s'·v when n = 0, S' = s'·n
// when v = 0, vn when s' = 0, and the rounding headroom on the triple product.
func TestCreateTurnoverAnalysis_OverflowRefused(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	for _, body := range []string{
		`{"c":9000000000000000000,"v":1,"s_rate":1,"n_tenths":1}`,
		`{"c":10,"v":2,"s_rate":9223372036854775807,"n_tenths":0}`,
		`{"c":0,"v":0,"s_rate":9000000000000000000,"n_tenths":85}`,
		`{"c":400000000000000000,"v":400000000000000000,"s_rate":0,"n_tenths":85}`,
		`{"c":100000000000000000,"v":100000000000000000,"s_rate":92,"n_tenths":1}`,
	} {
		res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", body, res.StatusCode)
		}
	}
}

// n can come from Vol. II (#526, R-0ff316): Manchester's 8½ as a Vol. II
// n in basis points, or Capital A's two turnovers as a 25-week turnover in
// Ch. 16's 50-week year. A disagreeing pair of sources, or a time without a
// named year, is refused.
func TestCreateTurnoverAnalysis_NFromVolumeTwo(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	post := func(body string) (*http.Response, profit.TurnoverAnalysis) {
		t.Helper()
		res, err := http.Post(ts.URL+"/v1/profit/turnover-analysis", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		defer res.Body.Close()
		var a profit.TurnoverAnalysis
		_ = json.NewDecoder(res.Body).Decode(&a)
		return res, a
	}
	res, a := post(`{"c":100,"v":20,"s_rate":10000,"n_basis_points":85000}`)
	if res.StatusCode != http.StatusCreated || a.NTenths != 85 {
		t.Errorf("from bp: status %d, n %d; want 201, 85", res.StatusCode, a.NTenths)
	}
	res, a = post(`{"c":100,"v":20,"s_rate":10000,"turnover_time_minutes":252000,"year_minutes":504000}`)
	if res.StatusCode != http.StatusCreated || a.NTenths != 20 || a.AnnualProfitRate.BasisPoints != 4000 {
		t.Errorf("from time: status %d, n %d, p' %d; want 201, 20, 4000", res.StatusCode, a.NTenths, a.AnnualProfitRate.BasisPoints)
	}
	for name, body := range map[string]string{
		"disagree":      `{"c":100,"v":20,"s_rate":10000,"n_tenths":20,"n_basis_points":85000}`,
		"no year":       `{"c":100,"v":20,"s_rate":10000,"turnover_time_minutes":252000}`,
		"unnamed year":  `{"c":100,"v":20,"s_rate":10000,"turnover_time_minutes":252000,"year_minutes":500000}`,
		"negative bp":   `{"c":100,"v":20,"s_rate":10000,"n_basis_points":-1}`,
		"explicit zero": `{"c":100,"v":20,"s_rate":10000,"n_tenths":0,"n_basis_points":85000}`,
		"tiny bp":       `{"c":100,"v":20,"s_rate":10000,"n_basis_points":300}`,
		"zero turnover": `{"c":100,"v":20,"s_rate":10000,"turnover_time_minutes":0,"year_minutes":504000}`,
	} {
		if res, _ := post(body); res.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, res.StatusCode)
		}
	}
	// Agreeing sources are accepted.
	if res, a := post(`{"c":100,"v":20,"s_rate":10000,"n_tenths":20,"n_basis_points":20000}`); res.StatusCode != http.StatusCreated || a.NTenths != 20 {
		t.Errorf("agreeing sources: status %d, n %d", res.StatusCode, a.NTenths)
	}
}
