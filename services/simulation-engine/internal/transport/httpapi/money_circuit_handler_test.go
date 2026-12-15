package httpapi_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

func newMoneyCircuitHandler(t *testing.T) *httpapi.Handler {
	t.Helper()
	mem := store.NewMemory()
	return httpapi.New(slog.Default(), httpapi.Deps{
		MoneyCircuits: mem,
	})
}

// createSpinningMill1871MC creates a SpinningMill1871 money circuit (advance=£422, 156% rate).
func createSpinningMill1871MC(t *testing.T, h *httpapi.Handler) string {
	t.Helper()
	body := `{"amount":42200}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateMoneyCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	id, _ := resp["id"].(string)
	if id == "" {
		t.Fatal("create response missing id")
	}
	return id
}

func TestCreateMoneyCircuit_Created(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	body := `{"amount":42200}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateMoneyCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["id"] == nil || resp["id"] == "" {
		t.Error("response missing id")
	}
	if resp["moment"] != "M" {
		t.Errorf("moment = %v, want M", resp["moment"])
	}
	advance, _ := resp["advance"].(map[string]any)
	if advance == nil {
		t.Fatal("response missing advance")
	}
	if advance["amount"] != float64(42200) {
		t.Errorf("advance.amount = %v, want 42200", advance["amount"])
	}
	loc := w.Header().Get("Location")
	if !strings.HasPrefix(loc, "/v1/money-circuits/") {
		t.Errorf("Location = %q, want /v1/money-circuits/<id>", loc)
	}
}

func TestCreateMoneyCircuit_BadRequest(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)

	cases := []struct {
		name string
		body string
	}{
		{"malformed json", `{not json`},
		{"zero amount", `{"amount":0}`},
		{"negative amount", `{"amount":-1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.CreateMoneyCircuit(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
		})
	}
}

func TestGetMoneyCircuit_NotFound(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/money-circuits/doesnotexist", nil)
	req.SetPathValue("id", "doesnotexist")
	w := httptest.NewRecorder()
	h.GetMoneyCircuit(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestGetMoneyCircuit_RoundTrip(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := createSpinningMill1871MC(t, h)

	req := httptest.NewRequest(http.MethodGet, "/v1/money-circuits/"+id, nil)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.GetMoneyCircuit(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["id"] != id {
		t.Errorf("id = %v, want %s", resp["id"], id)
	}
}

func TestListMoneyCircuits_NonNull(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/money-circuits", nil)
	w := httptest.NewRecorder()
	h.ListMoneyCircuits(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp []any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp == nil {
		t.Error("list response must not be null")
	}
}

func TestRecordMoneyPurchase_AdvancesToMC(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := createSpinningMill1871MC(t, h)

	// Illustrative split of the £422 advance (Lp=£265.40, Mp=£156.60; hours
	// illustrative too): only the total is Marx's. His own legs are £50 and
	// £372 over 3,000 hours (Vol. II Ch. 1 §I).
	body := `{"labour_amount":26540,"labour_power_hours":1440,"means_amount":15660,"means_capacity_hours":1440}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/purchase", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordMoneyPurchase(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["moment"] != "M-C" {
		t.Errorf("moment = %v, want M-C", resp["moment"])
	}
	purchase, _ := resp["purchase"].(map[string]any)
	if purchase == nil {
		t.Fatal("response missing purchase")
	}
	if purchase["total"] != float64(42200) {
		t.Errorf("purchase.total = %v, want 42200", purchase["total"])
	}
}

func TestRecordMoneyPurchase_NotFound(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	body := `{"labour_amount":26540,"labour_power_hours":1440,"means_amount":15660,"means_capacity_hours":1440}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/missing/purchase", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", "missing")
	w := httptest.NewRecorder()
	h.RecordMoneyPurchase(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestRecordMoneyProduce_AdvancesToP(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := createSpinningMill1871MC(t, h)

	// advance to M-C first (illustrative split of the £422; see above)
	purchaseBody := `{"labour_amount":26540,"labour_power_hours":1440,"means_amount":15660,"means_capacity_hours":1440}`
	pr := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/purchase", strings.NewReader(purchaseBody))
	pr.Header.Set("Content-Type", "application/json")
	pr.SetPathValue("id", id)
	h.RecordMoneyPurchase(httptest.NewRecorder(), pr)

	body := `{"constant_pence":15660,"variable_pence":26540}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/produce", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordMoneyProduce(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["moment"] != "P" {
		t.Errorf("moment = %v, want P", resp["moment"])
	}
}

// TestRecordMoneyPurchase_NotEquivalent maps law L-MC3 (issue #522) to 400:
// legs totalling 50000p against a 42200p advance are not a form-change.
func TestRecordMoneyPurchase_NotEquivalent(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := createSpinningMill1871MC(t, h)

	body := `{"labour_amount":12800,"labour_power_hours":1440,"means_amount":37200,"means_capacity_hours":1440}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/purchase", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordMoneyPurchase(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

// TestRecordMoneyProduce_CompositionNotPreserved maps issue #526 (R-3eebad)
// to 400 on the Spinning Mill 1871 legs (Vol. II Ch. 1 §I): M—C bought £50
// of labour-power and £372 of means, so P cannot enter as c = £50, v = £372.
func TestRecordMoneyProduce_CompositionNotPreserved(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := createSpinningMill1871MC(t, h)

	purchaseBody := `{"labour_amount":5000,"labour_power_hours":5120,"means_amount":37200,"means_capacity_hours":5120}`
	pr := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/purchase", strings.NewReader(purchaseBody))
	pr.Header.Set("Content-Type", "application/json")
	pr.SetPathValue("id", id)
	pw := httptest.NewRecorder()
	h.RecordMoneyPurchase(pw, pr)
	if pw.Code != http.StatusOK {
		t.Fatalf("purchase status = %d; body: %s", pw.Code, pw.Body.String())
	}

	body := `{"constant_pence":5000,"variable_pence":37200}`
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/produce", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordMoneyProduce(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

// postMoneyStep posts body to /v1/money-circuits/{id}/<step> and returns the
// recorder.
func postMoneyStep(h *httpapi.Handler, id, step, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/money-circuits/"+id+"/"+step, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	switch step {
	case "purchase":
		h.RecordMoneyPurchase(w, req)
	case "produce":
		h.RecordMoneyProduce(w, req)
	case "commodity":
		h.RecordMoneyCommodity(w, req)
	case "realise":
		h.RecordMoneyRealise(w, req)
	}
	return w
}

// spinningMillMCAtP drives the Vol. II Ch. 1 §II circuit to P: M = £422,
// c = £372, v = £50.
func spinningMillMCAtP(t *testing.T, h *httpapi.Handler) string {
	t.Helper()
	id := createSpinningMill1871MC(t, h)
	if w := postMoneyStep(h, id, "purchase", `{"labour_amount":5000,"labour_power_hours":5120,"means_amount":37200,"means_capacity_hours":5120}`); w.Code != http.StatusOK {
		t.Fatalf("purchase status = %d; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "produce", `{"constant_pence":37200,"variable_pence":5000}`); w.Code != http.StatusOK {
		t.Fatalf("produce status = %d; body: %s", w.Code, w.Body.String())
	}
	return id
}

// TestRecordMoneyCommodity_CapitalValueNotCarried (#559, R-276921): the
// yarn's capital-value is P's £422, so a C′ claiming £500 is a 400.
func TestRecordMoneyCommodity_CapitalValueNotCarried(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := spinningMillMCAtP(t, h)
	if w := postMoneyStep(h, id, "commodity", `{"value_original":50000,"value_surplus":7800}`); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "commodity", `{"value_original":42200,"value_surplus":7800}`); w.Code != http.StatusOK {
		t.Fatalf("Spinning Mill C′ status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
}

// TestRecordMoneyCommodity_SurplusNotFromLabour (#581, R-6d54cd): s is the
// value the 5,120 hours of P add less v = £50, i.e. £78. A C′ asserting £200
// of surplus-value from that labour is a 400, and nothing is recorded.
func TestRecordMoneyCommodity_SurplusNotFromLabour(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := spinningMillMCAtP(t, h)
	if w := postMoneyStep(h, id, "commodity", `{"value_original":42200,"value_surplus":20000}`); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "commodity", `{"value_original":42200,"value_surplus":7800}`); w.Code != http.StatusOK {
		t.Fatalf("Spinning Mill C′ status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
}

// TestRecordMoneyRealise_AboveValue (#559, R-276921): £500 of yarn cannot
// realise £600; a partial £372 (§III) is accepted and leaves the circuit at
// C′—M′, unclosed.
func TestRecordMoneyRealise_AboveValue(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := spinningMillMCAtP(t, h)
	if w := postMoneyStep(h, id, "commodity", `{"value_original":42200,"value_surplus":7800}`); w.Code != http.StatusOK {
		t.Fatalf("commodity status = %d; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "realise", `{"realised_pence":60000}`); w.Code != http.StatusBadRequest {
		t.Fatalf("above value status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "realise", `{"realised_pence":37200}`); w.Code != http.StatusOK {
		t.Fatalf("partial status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
}

// realiseResponse is the part of the money-circuit response the realisation
// tests read.
type realiseResponse struct {
	Moment      string `json:"moment"`
	Realisation *struct {
		RealisedPence   int64 `json:"realised_pence"`
		SurplusRealised int64 `json:"surplus_realised"`
		UnrealisedPence int64 `json:"unrealised_pence"`
		Closed          bool  `json:"closed"`
	} `json:"realisation"`
}

func decodeRealise(t *testing.T, w *httptest.ResponseRecorder) realiseResponse {
	t.Helper()
	var resp realiseResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Realisation == nil {
		t.Fatalf("response missing realisation; body: %s", w.Body.String())
	}
	return resp
}

// TestRecordMoneyRealise_PartialThenRemainder (R-3e7159, Vol. II Ch. 1 §III):
// 7,440 lbs at £372 leaves C′—M′ with 12800 unrealised (the unsold 2,560 lbs,
// still commodity-capital) and no surplus realised; the remaining 12800
// closes the circuit at M′ with Marx's £78; a further sale is a 400.
func TestRecordMoneyRealise_PartialThenRemainder(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := spinningMillMCAtP(t, h)
	if w := postMoneyStep(h, id, "commodity", `{"value_original":42200,"value_surplus":7800}`); w.Code != http.StatusOK {
		t.Fatalf("commodity status = %d; body: %s", w.Code, w.Body.String())
	}

	w := postMoneyStep(h, id, "realise", `{"realised_pence":37200}`)
	if w.Code != http.StatusOK {
		t.Fatalf("first sale status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	got := decodeRealise(t, w)
	if got.Moment != "C-M-prime" || got.Realisation.UnrealisedPence != 12800 ||
		got.Realisation.SurplusRealised != 0 || got.Realisation.Closed {
		t.Errorf("after the first sale: %+v / %+v", got, *got.Realisation)
	}

	w = postMoneyStep(h, id, "realise", `{"realised_pence":12800}`)
	if w.Code != http.StatusOK {
		t.Fatalf("second sale status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	got = decodeRealise(t, w)
	if got.Moment != "M-prime" || got.Realisation.RealisedPence != 50000 ||
		got.Realisation.SurplusRealised != 7800 || got.Realisation.UnrealisedPence != 0 || !got.Realisation.Closed {
		t.Errorf("after the second sale: %+v / %+v", got, *got.Realisation)
	}

	if w := postMoneyStep(h, id, "realise", `{"realised_pence":1}`); w.Code != http.StatusBadRequest {
		t.Errorf("sale after M′ status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

// TestRecordMoneyRealise_CumulativeExceedsValue: 37200 already realised, a
// further 12801 would pass W(C′) = 50000 and is refused, leaving 12800 open.
func TestRecordMoneyRealise_CumulativeExceedsValue(t *testing.T) {
	t.Parallel()
	h := newMoneyCircuitHandler(t)
	id := spinningMillMCAtP(t, h)
	if w := postMoneyStep(h, id, "commodity", `{"value_original":42200,"value_surplus":7800}`); w.Code != http.StatusOK {
		t.Fatalf("commodity status = %d; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "realise", `{"realised_pence":37200}`); w.Code != http.StatusOK {
		t.Fatalf("first sale status = %d; body: %s", w.Code, w.Body.String())
	}
	if w := postMoneyStep(h, id, "realise", `{"realised_pence":12801}`); w.Code != http.StatusBadRequest {
		t.Fatalf("over-sale status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}
