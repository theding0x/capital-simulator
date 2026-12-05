package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// §I rising branch on Marx's §II capital, 2,000c + 400v + 600s (#526,
// R-b8d68d): £1,200 fixed + £800 raw material, the price up by half (d = £400),
// drops p' from 25% (2500 bp) to 600/2,800 = 21.43% (2143 bp).
func TestCreatePriceFluctuationAnalysis_Marx(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	body := `{"fixed":1200,"original_material":800,"price_factor":150,"variable":400,"surplus_value":600}`
	res, err := http.Post(ts.URL+"/v1/profit/price-fluctuation", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); !strings.HasPrefix(loc, "/v1/profit/price-fluctuation/") {
		t.Errorf("Location = %q, want /v1/profit/price-fluctuation/ prefix", loc)
	}
	var a profit.PriceFluctuationAnalysis
	if err := json.NewDecoder(res.Body).Decode(&a); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if a.OldProfitRate != 2500 || a.NewProfitRate != 2143 {
		t.Errorf("got old=%d new=%d, want 2500/2143", a.OldProfitRate, a.NewProfitRate)
	}
	if a.Kind != profit.KindRise {
		t.Errorf("kind = %q, want rise", a.Kind)
	}
	if a.ID.IsZero() {
		t.Error("expected an assigned id")
	}
}

func TestCreatePriceFluctuationAnalysis_BadJSON(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Post(ts.URL+"/v1/profit/price-fluctuation", "application/json", strings.NewReader("{not json"))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", res.StatusCode)
	}
}

func TestCreatePriceFluctuationAnalysis_NonPositiveFactor(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	body := `{"fixed":320,"original_material":80,"price_factor":0,"variable":100,"surplus_value":100}`
	res, err := http.Post(ts.URL+"/v1/profit/price-fluctuation", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", res.StatusCode)
	}
}

func TestCreatePriceFluctuationAnalysis_Negative(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	body := `{"fixed":-1,"original_material":80,"price_factor":200,"variable":100,"surplus_value":100}`
	res, err := http.Post(ts.URL+"/v1/profit/price-fluctuation", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", res.StatusCode)
	}
}

func TestGetPriceFluctuationAnalysis_NotFound(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Get(ts.URL + "/v1/profit/price-fluctuation/nonexistent")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", res.StatusCode)
	}
}

// §I falling branch on the same capital: the price halved (d = £400) raises p'
// from 25% (2500 bp) to 600/2,000 = 30% (3000 bp).
func TestCreateThenGetPriceFluctuationAnalysis(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Post(ts.URL+"/v1/profit/price-fluctuation", "application/json",
		strings.NewReader(`{"fixed":1200,"original_material":800,"price_factor":50,"variable":400,"surplus_value":600}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	var created profit.PriceFluctuationAnalysis
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.OldProfitRate != 2500 || created.NewProfitRate != 3000 {
		t.Errorf("got old=%d new=%d, want 2500/3000", created.OldProfitRate, created.NewProfitRate)
	}
	if created.Kind != profit.KindFall {
		t.Errorf("kind = %q, want fall", created.Kind)
	}

	got, err := http.Get(ts.URL + "/v1/profit/price-fluctuation/" + string(created.ID))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer got.Body.Close()
	if got.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d, want 200", got.StatusCode)
	}
	var fetched profit.PriceFluctuationAnalysis
	if err := json.NewDecoder(got.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if fetched.ID != created.ID || fetched.NewProfitRate != created.NewProfitRate {
		t.Errorf("fetched = %+v, want id %s", fetched, created.ID)
	}
}

func TestListPriceFluctuationAnalyses_NeverNull(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Get(ts.URL + "/v1/profit/price-fluctuation")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var body struct {
		Items []profit.PriceFluctuationAnalysis `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Items == nil {
		t.Error("items should be a non-nil array, not null")
	}
}
