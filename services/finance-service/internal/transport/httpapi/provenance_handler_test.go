package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
)

// fakePNode is a pnode.Reader with fixed, closed circuits: the surplus is both
// produced and realised.
type fakePNode map[string]decpence.Pence

func (f fakePNode) SurplusOf(_ context.Context, id string) (pnode.Surplus, error) {
	p, ok := f[id]
	if !ok {
		return pnode.Surplus{}, pnode.ErrUnknownCircuit
	}
	return pnode.Surplus{Produced: p, Pence: p, Minutes: p.LabourMinutes(), Closed: true}, nil
}

// unrealisedPNode is a reader whose circuits have produced surplus but not sold C′.
type unrealisedPNode map[string]decpence.Pence

func (f unrealisedPNode) SurplusOf(_ context.Context, id string) (pnode.Surplus, error) {
	p, ok := f[id]
	if !ok {
		return pnode.Surplus{}, pnode.ErrUnknownCircuit
	}
	return pnode.Surplus{Produced: p}, nil
}

// failingPNode always fails, to check the cause is wrapped.
type failingPNode struct{ err error }

func (f failingPNode) SurplusOf(context.Context, string) (pnode.Surplus, error) {
	return pnode.Surplus{}, f.err
}

func newProvenanceServer(t *testing.T, reader pnode.Reader) (*httptest.Server, *store.Memory) {
	t.Helper()
	st := store.NewMemory()
	h := New(st, slog.Default())
	h.PNode = reader
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/credit/interest-bearing-capital", h.CreateInterestBearingCapital)
	mux.HandleFunc("GET /v1/credit/interest-bearing-capital/{id}", h.GetInterestBearingCapital)
	mux.HandleFunc("POST /v1/merchant/money-dealing", h.CreateMoneyDealingCapital)
	mux.HandleFunc("POST /v1/credit/fictitious-capital", h.CreateFictitiousCapital)
	mux.HandleFunc("POST /v1/credit/fictitious-capital-valuation", h.CreateFictitiousCapitalValuation)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts, st
}

func postBody(t *testing.T, url, body string) (int, []byte) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := res.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return res.StatusCode, []byte(b.String())
}

const ibcBase = `"money_advanced":10000,"loan_term_days":365`

// Interest of £5 (500 pence) is a deduction from the 7,800 pence of surplus the
// spinning mill produced in P: it passes at 500 and fails at 7,801.
func TestIBC_ClaimBoundedByPNodeSurplus(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, fakePNode{"mc1": 7800})
	url := ts.URL + "/v1/credit/interest-bearing-capital"

	code, body := postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":2000,"money_circuit_id":"mc1"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var ibc credit.InterestBearingCapital
	if err := json.Unmarshal(body, &ibc); err != nil {
		t.Fatal(err)
	}
	if ibc.MoneyCircuitID != "mc1" {
		t.Errorf("MoneyCircuitID = %q, want mc1 (persisted provenance)", ibc.MoneyCircuitID)
	}

	// 7,801 pence of interest on 10,000 pence at 78.01% is beyond the surplus of 7,800.
	code, _ = postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":7801,"average_profit_rate_bp":9000,"money_circuit_id":"mc1"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 (interest 7801 > surplus 7800)", code)
	}
}

func TestIBC_ExactlyTheSurplusPasses(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, fakePNode{"mc1": 7800})
	code, body := postBody(t, ts.URL+"/v1/credit/interest-bearing-capital",
		`{`+ibcBase+`,"interest_rate_bp":7800,"average_profit_rate_bp":9000,"money_circuit_id":"mc1"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
}

func TestIBC_UnknownCircuitIs404(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, fakePNode{})
	code, _ := postBody(t, ts.URL+"/v1/credit/interest-bearing-capital",
		`{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":2000,"money_circuit_id":"ghost"}`)
	if code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", code)
	}
}

func TestIBC_NoReaderIs503OnlyWhenACircuitIsNamed(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, nil)
	url := ts.URL + "/v1/credit/interest-bearing-capital"
	code, _ := postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":2000,"money_circuit_id":"mc1"}`)
	if code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", code)
	}
	code, _ = postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":2000}`)
	if code != http.StatusCreated {
		t.Errorf("without a circuit status = %d, want 201 (feature off, not an error)", code)
	}
}

// Stored general rate 2000 bp and a stored interest rate of 500 bp: the
// request supplies only the two ids, and both numbers come from the records.
func TestIBC_RatesSourcedFromStoredRecords(t *testing.T) {
	t.Parallel()
	ts, st := newProvenanceServer(t, nil)
	gr, err := st.CreateGeneralProfitRate(t.Context(), avgprofit.GeneralProfitRate{Rate: 2000})
	if err != nil {
		t.Fatal(err)
	}
	roi, err := st.CreateRateOfInterest(t.Context(), credit.RateOfInterest{RateBP: 500, AverageProfitRateBP: 2000, CyclePhase: credit.PhaseProsperity, Period: "1843"})
	if err != nil {
		t.Fatal(err)
	}
	code, body := postBody(t, ts.URL+"/v1/credit/interest-bearing-capital",
		`{`+ibcBase+`,"general_rate_id":"`+string(gr.ID)+`","rate_of_interest_id":"`+string(roi.ID)+`"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var ibc credit.InterestBearingCapital
	if err := json.Unmarshal(body, &ibc); err != nil {
		t.Fatal(err)
	}
	if ibc.InterestRateBP != 500 || ibc.AverageProfitRateBP != 2000 || ibc.InterestEarned != 500 {
		t.Errorf("got rate %d avg %d interest %d, want 500 / 2000 / 500", ibc.InterestRateBP, ibc.AverageProfitRateBP, ibc.InterestEarned)
	}
	if ibc.GeneralRateID != string(gr.ID) || ibc.RateOfInterestID != string(roi.ID) {
		t.Errorf("provenance not persisted: %+v", ibc)
	}
}

func TestIBC_ExplicitRateConflictingWithRecordIs422(t *testing.T) {
	t.Parallel()
	ts, st := newProvenanceServer(t, nil)
	gr, _ := st.CreateGeneralProfitRate(t.Context(), avgprofit.GeneralProfitRate{Rate: 2000})
	roi, _ := st.CreateRateOfInterest(t.Context(), credit.RateOfInterest{RateBP: 500, AverageProfitRateBP: 2000, CyclePhase: credit.PhaseProsperity, Period: "1843"})
	url := ts.URL + "/v1/credit/interest-bearing-capital"

	code, _ := postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":600,"rate_of_interest_id":"`+string(roi.ID)+`","average_profit_rate_bp":2000}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("interest conflict: status = %d, want 422", code)
	}
	code, _ = postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":3000,"general_rate_id":"`+string(gr.ID)+`"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("average-profit conflict: status = %d, want 422", code)
	}
	// An explicit value that agrees with its record is not a conflict.
	code, _ = postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":2000,"general_rate_id":"`+string(gr.ID)+`","rate_of_interest_id":"`+string(roi.ID)+`"}`)
	if code != http.StatusCreated {
		t.Errorf("agreeing explicit values: status = %d, want 201", code)
	}
}

func TestIBC_MissingRecordsAre404(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, nil)
	url := ts.URL + "/v1/credit/interest-bearing-capital"
	code, _ := postBody(t, url, `{`+ibcBase+`,"interest_rate_bp":500,"general_rate_id":"missing"}`)
	if code != http.StatusNotFound {
		t.Errorf("missing general rate: status = %d, want 404", code)
	}
	code, _ = postBody(t, url, `{`+ibcBase+`,"average_profit_rate_bp":2000,"rate_of_interest_id":"missing"}`)
	if code != http.StatusNotFound {
		t.Errorf("missing rate of interest: status = %d, want 404", code)
	}
}

func TestIBC_CallerSuppliedRatesStillAllowedWithoutIDs(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, nil)
	code, _ := postBody(t, ts.URL+"/v1/credit/interest-bearing-capital", `{`+ibcBase+`,"interest_rate_bp":500,"average_profit_rate_bp":2000}`)
	if code != http.StatusCreated {
		t.Errorf("status = %d, want 201", code)
	}
}

func TestMoneyDealing_GeneralRateSourcedFromStore(t *testing.T) {
	t.Parallel()
	ts, st := newProvenanceServer(t, nil)
	gr, _ := st.CreateGeneralProfitRate(t.Context(), avgprofit.GeneralProfitRate{Rate: 1500})
	code, body := postBody(t, ts.URL+"/v1/merchant/money-dealing",
		`{"money_advanced":500000,"operation_kinds":[1],"general_rate_id":"`+string(gr.ID)+`"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var md merchant.MoneyDealingCapital
	if err := json.Unmarshal(body, &md); err != nil {
		t.Fatal(err)
	}
	if md.GeneralRateBP != 1500 || md.MoneyDealingProfit != 75000 || md.GeneralRateID != string(gr.ID) {
		t.Errorf("got %+v, want rate 1500, profit 75000, provenance kept", md)
	}
	code, _ = postBody(t, ts.URL+"/v1/merchant/money-dealing",
		`{"money_advanced":500000,"operation_kinds":[1],"general_rate_bp":1000,"general_rate_id":"`+string(gr.ID)+`"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("conflict: status = %d, want 422", code)
	}
	code, _ = postBody(t, ts.URL+"/v1/merchant/money-dealing",
		`{"money_advanced":500000,"operation_kinds":[1],"general_rate_id":"missing"}`)
	if code != http.StatusNotFound {
		t.Errorf("missing record: status = %d, want 404", code)
	}
}

// The money-dealer's profit is a deduction from s produced in P: 75,000 pence
// of profit cannot be drawn from a circuit that produced 7,800.
func TestMoneyDealing_ProfitBoundedByPNodeSurplus(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, fakePNode{"small": 7800, "big": 75000})
	url := ts.URL + "/v1/merchant/money-dealing"
	req := func(c string) string {
		return `{"money_advanced":500000,"general_rate_bp":1500,"operation_kinds":[1],"money_circuit_id":"` + c + `"}`
	}
	if code, _ := postBody(t, url, req("small")); code != http.StatusUnprocessableEntity {
		t.Errorf("small: status = %d, want 422", code)
	}
	if code, _ := postBody(t, url, req("big")); code != http.StatusCreated {
		t.Errorf("big: status = %d, want 201", code)
	}
}

// Marx's consol: £5 at 5% capitalises to £100. The rate comes from a stored RateOfInterest.
func TestFictitiousCapital_RateSourcedFromRateOfInterest(t *testing.T) {
	t.Parallel()
	ts, st := newProvenanceServer(t, nil)
	roi, _ := st.CreateRateOfInterest(t.Context(), credit.RateOfInterest{RateBP: 500, AverageProfitRateBP: 2000, CyclePhase: credit.PhaseProsperity, Period: "consol"})
	code, body := postBody(t, ts.URL+"/v1/credit/fictitious-capital",
		`{"kind":3,"name":"consol","annual_income":500,"rate_of_interest_id":"`+string(roi.ID)+`"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var fc credit.FictitiousCapital
	if err := json.Unmarshal(body, &fc); err != nil {
		t.Fatal(err)
	}
	if fc.RateBP != 500 || fc.CapitalisedValue != 10000 || fc.RateOfInterestID != string(roi.ID) {
		t.Errorf("got %+v, want rate 500, value 10000, provenance kept", fc)
	}
	code, _ = postBody(t, ts.URL+"/v1/credit/fictitious-capital",
		`{"kind":3,"name":"consol","annual_income":500,"rate_bp":400,"rate_of_interest_id":"`+string(roi.ID)+`"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("conflict: status = %d, want 422", code)
	}
	code, _ = postBody(t, ts.URL+"/v1/credit/fictitious-capital",
		`{"kind":3,"name":"consol","annual_income":500,"rate_of_interest_id":"missing"}`)
	if code != http.StatusNotFound {
		t.Errorf("missing: status = %d, want 404", code)
	}
}

func TestFictitiousCapitalValuation_RateSourcedFromRateOfInterest(t *testing.T) {
	t.Parallel()
	ts, st := newProvenanceServer(t, nil)
	roi, _ := st.CreateRateOfInterest(t.Context(), credit.RateOfInterest{RateBP: 500, AverageProfitRateBP: 2000, CyclePhase: credit.PhaseProsperity, Period: "bond"})
	url := ts.URL + "/v1/credit/fictitious-capital-valuation"
	code, body := postBody(t, url,
		`{"name":"bond","nominal_value":10000,"annual_income":500,"rate_of_interest_id":"`+string(roi.ID)+`"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var v credit.FictitiousCapitalValuation
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatal(err)
	}
	if v.InterestRateBP != 500 || v.MarketValue != 10000 || v.RateOfInterestID != string(roi.ID) {
		t.Errorf("got %+v, want rate 500, market value 10000, provenance kept", v)
	}
	code, _ = postBody(t, url, `{"name":"bond","nominal_value":10000,"annual_income":500,"interest_rate_bp":300,"rate_of_interest_id":"`+string(roi.ID)+`"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("conflict: status = %d, want 422", code)
	}
	code, _ = postBody(t, url, `{"name":"bond","nominal_value":10000,"annual_income":500,"rate_of_interest_id":"missing"}`)
	if code != http.StatusNotFound {
		t.Errorf("missing: status = %d, want 404", code)
	}
}

func TestPNodeSurplusCarriesTheMELT(t *testing.T) {
	t.Parallel()
	s, _ := fakePNode{"mc": 7800}.SurplusOf(t.Context(), "mc")
	if s.Minutes != value.LabourMinutes(187200) {
		t.Errorf("Minutes = %d, want 187200", s.Minutes)
	}
}

// Interest and the money-dealer's profit are deductions from one realised
// surplus: of the 7,800 pence the mill realised, 500 of interest and 7,000 of
// dealer's profit fit, but a further 500 does not.
func TestClaims_CumulativeOnOneCircuit(t *testing.T) {
	t.Parallel()
	ts, _ := newProvenanceServer(t, fakePNode{"mc1": 7800})
	ibc := func() string {
		return `{"money_advanced":10000,"interest_rate_bp":500,"loan_term_days":365,"average_profit_rate_bp":2000,"money_circuit_id":"mc1"}`
	}
	url := ts.URL + "/v1/credit/interest-bearing-capital"
	// 10000 at 5% for a year = 500 pence of interest each time.
	for i := 1; i <= 15; i++ {
		if code, body := postBody(t, url, ibc()); code != http.StatusCreated {
			t.Fatalf("claim %d: status = %d, body %s", i, code, body)
		}
	}
	// 15 x 500 = 7,500 recorded; one more 500 would make 8,000 > 7,800.
	if code, _ := postBody(t, url, ibc()); code != http.StatusUnprocessableEntity {
		t.Errorf("16th claim: status = %d, want 422", code)
	}
	// The money-dealer draws on the same surplus: 7,500 + 75,000 is far beyond it.
	md := `{"money_advanced":500000,"general_rate_bp":1500,"operation_kinds":[1],"money_circuit_id":"mc1"}`
	if code, _ := postBody(t, ts.URL+"/v1/merchant/money-dealing", md); code != http.StatusUnprocessableEntity {
		t.Errorf("money-dealing on a used circuit: status = %d, want 422", code)
	}
	// A circuit not yet drawn upon is unaffected by mc1's claims.
	ts2, _ := newProvenanceServer(t, fakePNode{"mc1": 7800, "mc2": 7800})
	if code, _ := postBody(t, ts2.URL+"/v1/credit/interest-bearing-capital", strings.Replace(ibc(), "mc1", "mc2", 1)); code != http.StatusCreated {
		t.Errorf("fresh circuit: status = %d, want 201", code)
	}
}

// Surplus-value is distributable only once C' has been sold: a circuit that
// has produced 7,800 pence but not completed C'-M' cannot bear interest.
func TestClaims_RejectedWhileSurplusUnrealised(t *testing.T) {
	t.Parallel()
	ts, st := newProvenanceServer(t, unrealisedPNode{"mc1": 7800})
	code, body := postBody(t, ts.URL+"/v1/credit/interest-bearing-capital",
		`{"money_advanced":10000,"interest_rate_bp":500,"loan_term_days":365,"average_profit_rate_bp":2000,"money_circuit_id":"mc1"}`)
	if code != http.StatusUnprocessableEntity || !strings.Contains(string(body), "C′—M′") {
		t.Errorf("ibc: status = %d, body %s; want 422 explaining C′—M′", code, body)
	}
	code, _ = postBody(t, ts.URL+"/v1/merchant/money-dealing",
		`{"money_advanced":1000,"general_rate_bp":1500,"operation_kinds":[1],"money_circuit_id":"mc1"}`)
	if code != http.StatusUnprocessableEntity {
		t.Errorf("money-dealing: status = %d, want 422", code)
	}
	if n, _ := st.ClaimsOnCircuit(t.Context(), "mc1"); n != 0 {
		t.Errorf("claims recorded = %d, want 0", n)
	}
}

func TestClaims_ReaderFailureKeepsItsCause(t *testing.T) {
	t.Parallel()
	cause := errors.New("connection refused")
	st := store.NewMemory()
	h := New(st, slog.Default())
	h.PNode = failingPNode{err: cause}
	err := h.checkClaimAgainstSurplus(t.Context(), "mc1", 1)
	if !errors.Is(err, ErrPNodeFailed) || !errors.Is(err, cause) {
		t.Errorf("err = %v, want both ErrPNodeFailed and the cause", err)
	}
}
