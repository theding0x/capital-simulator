package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
)

// TestCreateRateOfInterest_Created asserts 201 + Location on valid input.
// Fixture: Prosperity 1843, interest 150 bp (Marx, Ch. 22); avg profit 2000 bp is illustrative (the chapter's hypothetical 20%).
func TestCreateRateOfInterest_Created(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"rate_bp":                150,
		"average_profit_rate_bp": 2000,
		"cycle_phase":            int(credit.PhaseProsperity),
		"period":                 "1843",
	})
	resp, err := http.Post(ts.URL+"/v1/credit/rate-of-interest", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want 201", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc == "" {
		t.Error("Location header missing")
	}
}

// TestCreateRateOfInterest_BadJSON asserts 400 on malformed JSON body.
func TestCreateRateOfInterest_BadJSON(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	resp, err := http.Post(ts.URL+"/v1/credit/rate-of-interest", "application/json", bytes.NewReader([]byte(`{bad`)))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

// TestCreateRateOfInterest_ValidationError asserts 422 when rate_bp >= average_profit_rate_bp.
func TestCreateRateOfInterest_ValidationError(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"rate_bp":                2000,
		"average_profit_rate_bp": 2000,
		"cycle_phase":            int(credit.PhaseProsperity),
		"period":                 "test",
	})
	resp, err := http.Post(ts.URL+"/v1/credit/rate-of-interest", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", resp.StatusCode)
	}
}

// TestListRatesOfInterest_NeverNull asserts GET /v1/credit/rate-of-interest
// returns {"items":[...]} with a non-null items array even on an empty store.
func TestListRatesOfInterest_NeverNull(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	resp, err := http.Get(ts.URL + "/v1/credit/rate-of-interest")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	var out map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if string(out["items"]) == "null" {
		t.Error("items is null, want [] for empty store")
	}
}

// TestGetRateOfInterest_NotFound asserts 404 for a missing ID.
func TestGetRateOfInterest_NotFound(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	resp, err := http.Get(ts.URL + "/v1/credit/rate-of-interest/doesnotexist")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

// TestComputeInterestRateAnalysis_MarxFixture covers the canonical Ch. 22 fixture:
// avg 2000 bp, interest 500 bp (¼ of 2000) → profit of enterprise 1500 bp.
func TestComputeInterestRateAnalysis_MarxFixture(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"average_profit_rate_bp": 2000,
		"interest_rate_bp":       500,
	})
	resp, err := http.Post(ts.URL+"/v1/credit/interest-rate-analysis", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}

	var out credit.InterestRateAnalysis
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ProfitOfEnterpriseBP != 1500 {
		t.Errorf("ProfitOfEnterpriseBP = %d, want 1500", out.ProfitOfEnterpriseBP)
	}
	// Invariant: enterprise = avg - interest
	if out.ProfitOfEnterpriseBP != out.AverageProfitRateBP-out.InterestRateBP {
		t.Errorf("invariant violated: %d != %d - %d",
			out.ProfitOfEnterpriseBP, out.AverageProfitRateBP, out.InterestRateBP)
	}
}

// TestComputeInterestRateAnalysis_BadJSON asserts 400 on malformed JSON.
func TestComputeInterestRateAnalysis_BadJSON(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	resp, err := http.Post(ts.URL+"/v1/credit/interest-rate-analysis", "application/json", bytes.NewReader([]byte(`{bad`)))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

// TestComputeInterestRateAnalysis_ValidationError asserts 422 when interest >= avg profit.
func TestComputeInterestRateAnalysis_ValidationError(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"average_profit_rate_bp": 2000,
		"interest_rate_bp":       2000,
	})
	resp, err := http.Post(ts.URL+"/v1/credit/interest-rate-analysis", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", resp.StatusCode)
	}
}

// TestCreateRateOfInterest_GeneralRateProvenance asserts that when general_rate_id
// is supplied, the average profit rate is sourced from the stored general rate
// (ΣS/ΣC) — Marx's ceiling for the rate of interest — and any caller-supplied
// average_profit_rate_bp that differs is refused (see
// TestGeneralRateConflictRefused).
func TestCreateRateOfInterest_GeneralRateProvenance(t *testing.T) {
	t.Parallel()

	ts, st := newFinanceTestServer(t)
	gr, err := st.CreateGeneralProfitRate(t.Context(), avgprofit.GeneralProfitRate{Rate: 2000})
	if err != nil {
		t.Fatalf("seed general rate: %v", err)
	}

	body, _ := json.Marshal(map[string]any{
		"rate_bp":         150,
		"general_rate_id": string(gr.ID),
		"cycle_phase":     int(credit.PhaseProsperity),
		"period":          "1843",
	})
	resp, err := http.Post(ts.URL+"/v1/credit/rate-of-interest", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", resp.StatusCode)
	}
	var roi credit.RateOfInterest
	if err := json.NewDecoder(resp.Body).Decode(&roi); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if roi.AverageProfitRateBP != 2000 {
		t.Errorf("AverageProfitRateBP = %d, want 2000 (from the stored general rate)", roi.AverageProfitRateBP)
	}
	if roi.GeneralRateID != string(gr.ID) {
		t.Errorf("GeneralRateID = %q, want %q", roi.GeneralRateID, gr.ID)
	}
}

// TestCreateRateOfInterest_UnknownGeneralRate asserts a general_rate_id that names
// no stored record yields 404 rather than silently falling back.
func TestCreateRateOfInterest_UnknownGeneralRate(t *testing.T) {
	t.Parallel()

	ts, _ := newFinanceTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"rate_bp":         150,
		"general_rate_id": "doesnotexist",
		"cycle_phase":     int(credit.PhaseProsperity),
		"period":          "1843",
	})
	resp, err := http.Post(ts.URL+"/v1/credit/rate-of-interest", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

// #601 (R-d1b45e): Ch. 22 and Ch. 23 follow Ch. 21's sourcing rule. A stored
// general rate and a different explicit number cannot both stand.
func TestGeneralRateConflictRefused(t *testing.T) {
	t.Parallel()

	ts, st := newFinanceTestServer(t)
	gr, err := st.CreateGeneralProfitRate(t.Context(), avgprofit.GeneralProfitRate{Rate: 2000})
	if err != nil {
		t.Fatalf("seed general rate: %v", err)
	}
	cases := []struct {
		name, path string
		body       map[string]any
		want       int
	}{
		{"rate of interest conflict", "/v1/credit/rate-of-interest",
			map[string]any{"rate_bp": 150, "average_profit_rate_bp": 9999, "cycle_phase": 3}, http.StatusUnprocessableEntity},
		{"analysis conflict", "/v1/credit/interest-rate-analysis",
			map[string]any{"interest_rate_bp": 150, "average_profit_rate_bp": 9999}, http.StatusUnprocessableEntity},
		{"profit division conflict", "/v1/credit/profit-division",
			map[string]any{"total_profit_bp": 9999, "interest_bp": 500, "ownership_form": 1}, http.StatusUnprocessableEntity},
		{"profit division agreeing", "/v1/credit/profit-division",
			map[string]any{"total_profit_bp": 2000, "interest_bp": 500, "ownership_form": 1}, http.StatusCreated},
	}
	for _, tc := range cases {
		tc.body["general_rate_id"] = string(gr.ID)
		body, _ := json.Marshal(tc.body)
		resp, err := http.Post(ts.URL+tc.path, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%s: POST: %v", tc.name, err)
		}
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.name, resp.StatusCode, tc.want)
		}
		if tc.want == http.StatusCreated {
			var pd credit.ProfitDivision
			if err := json.NewDecoder(resp.Body).Decode(&pd); err != nil {
				t.Fatalf("%s: decode: %v", tc.name, err)
			}
			if pd.GeneralRateID != string(gr.ID) || pd.TotalProfitBP != 2000 {
				t.Errorf("%s: got %+v", tc.name, pd)
			}
		}
		_ = resp.Body.Close()
	}
}
