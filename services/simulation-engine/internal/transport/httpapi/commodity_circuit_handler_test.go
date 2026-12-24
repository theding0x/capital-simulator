package httpapi_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

func newCCHandler(t *testing.T) *httpapi.Handler {
	t.Helper()
	mem := store.NewMemory()
	return httpapi.New(slog.Default(), httpapi.Deps{
		CommodityCircuits: mem,
	})
}

// createSpinningMill1871 is a helper that POSTs the Spinning Mill 1871 fixture
// and returns the created circuit's id.
func createSpinningMill1871(t *testing.T, h *httpapi.Handler) string {
	t.Helper()
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":7800,"living_labour_minutes":307200,"pounds_total":10000,"mode":"simple"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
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

// TestCreateCommodityCircuit_Created verifies the Spinning Mill 1871 fixture is
// accepted and the response contains computed fields.
func TestCreateCommodityCircuit_Created(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":7800,"living_labour_minutes":307200,"pounds_total":10000,"mode":"simple"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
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
	initial, _ := resp["initial"].(map[string]any)
	if initial == nil {
		t.Fatal("response missing initial")
	}
	if initial["total"] != float64(50000) {
		t.Errorf("initial.total = %v, want 50000 (£500)", initial["total"])
	}
	if initial["value_original_pence"] != float64(42200) {
		t.Errorf("initial.value_original_pence = %v, want 42200 (£422)", initial["value_original_pence"])
	}
	loc := w.Header().Get("Location")
	if !strings.HasPrefix(loc, "/v1/commodity-circuits/") {
		t.Errorf("Location = %q, want /v1/commodity-circuits/<id>", loc)
	}
}

// TestCreateCommodityCircuit_NotCommodityCapital verifies that a zero
// surplus_pence without is_first_investment returns 400.
func TestCreateCommodityCircuit_NotCommodityCapital(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":0,"pounds_total":10000,"mode":"simple"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (ErrNotCommodityCapital)", w.Code)
	}
}

// TestCreateCommodityCircuit_FirstInvestment verifies that is_first_investment=true
// bypasses the surplus_pence check.
func TestCreateCommodityCircuit_FirstInvestment(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":0,"pounds_total":10000,"mode":"simple","is_first_investment":true}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 for first investment; body: %s", w.Code, w.Body.String())
	}
}

// TestCreateCommodityCircuit_FirstInvestmentStillNonNegative: the first-
// investment flag permits s == 0, not a negative s or an opening
// c + v + s that overflows (#580, R-5a3543, R-b407ed).
func TestCreateCommodityCircuit_FirstInvestmentStillNonNegative(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	for name, body := range map[string]string{
		"negative s": `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":-7800,"pounds_total":10000,"mode":"simple","is_first_investment":true}`,
		"overflow":   `{"constant_pence":9223372036854775807,"variable_pence":0,"surplus_pence":1,"living_labour_minutes":24,"pounds_total":10000,"mode":"simple","is_first_investment":true}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.CreateCommodityCircuit(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400; body: %s", name, w.Code, w.Body.String())
		}
	}
}

// TestCreateCommodityCircuit_BadJSON verifies 400 on malformed body.
func TestCreateCommodityCircuit_BadJSON(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

// TestGetCommodityCircuit_RoundTrip verifies that a created circuit is
// retrievable with its original magnitudes intact.
func TestGetCommodityCircuit_RoundTrip(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)

	req := httptest.NewRequest(http.MethodGet, "/v1/commodity-circuits/"+id, nil)
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.GetCommodityCircuit(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["id"] != id {
		t.Errorf("id = %v, want %s", resp["id"], id)
	}
}

// TestGetCommodityCircuit_NotFound returns 404 for a missing id.
func TestGetCommodityCircuit_NotFound(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/commodity-circuits/nonexistent", nil)
	req.SetPathValue("id", "nonexistent")
	w := httptest.NewRecorder()
	h.GetCommodityCircuit(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// TestListCommodityCircuits_Empty verifies the list endpoint returns a non-nil
// slice (never JSON null) when no circuits exist.
func TestListCommodityCircuits_Empty(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/commodity-circuits", nil)
	w := httptest.NewRecorder()
	h.ListCommodityCircuits(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp []any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp == nil {
		t.Error("list response must be non-nil slice, got null")
	}
}

// TestRecordPartialSale_DecompositionCorrect verifies that the server computes
// the aliquot decomposition for the first tranche of the Spinning Mill fixture:
// 7,440 lbs realised at £372 → decomposition must sum to 37200 pence.
func TestRecordPartialSale_DecompositionCorrect(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)

	saleBody := `{"quantity":7440,"realised_pence":37200}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/partial-sales", strings.NewReader(saleBody))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordCommodityPartialSale(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var sale map[string]any
	_ = json.NewDecoder(w.Body).Decode(&sale)
	decomp, _ := sale["decomposition"].(map[string]any)
	if decomp == nil {
		t.Fatal("response missing decomposition")
	}
	if decomp["total"] != float64(37200) {
		t.Errorf("decomposition.total = %v, want 37200", decomp["total"])
	}
}

// recordSale posts a partial sale against circuit id and returns the recorder.
func recordSale(t *testing.T, h *httpapi.Handler, id, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/partial-sales", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordCommodityPartialSale(w, req)
	return w
}

// TestRecordPartialSale_AboveValueIsNotSurplusValue sells Marx's second tranche
// (1,000 lbs, value £50) for £100. The s-share must stay the 780p produced in P;
// the 5000p excess is reported as price_value_divergence, not booked as
// surplus-value arising in C′—M′ (issue #557, L-CM2).
func TestRecordPartialSale_AboveValueIsNotSurplusValue(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)
	if w := recordSale(t, h, id, `{"quantity":7440,"realised_pence":37200}`); w.Code != http.StatusCreated {
		t.Fatalf("first tranche: status = %d; body: %s", w.Code, w.Body.String())
	}

	w := recordSale(t, h, id, `{"quantity":1000,"realised_pence":10000}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var sale struct {
		RealisedPence int64 `json:"realised_pence"`
		Decomposition struct {
			ConstantShare int64 `json:"constant_share"`
			VariableShare int64 `json:"variable_share"`
			SurplusShare  int64 `json:"surplus_share"`
			Total         int64 `json:"total"`
		} `json:"decomposition"`
		PriceValueDivergence int64 `json:"price_value_divergence"`
	}
	if err := json.NewDecoder(w.Body).Decode(&sale); err != nil {
		t.Fatalf("decode: %v", err)
	}
	d := sale.Decomposition
	if d.ConstantShare != 3720 || d.VariableShare != 500 || d.SurplusShare != 780 || d.Total != 5000 {
		t.Errorf("decomposition = %+v, want c=3720 v=500 s=780 total=5000", d)
	}
	if sale.PriceValueDivergence != 5000 {
		t.Errorf("price_value_divergence = %d, want 5000", sale.PriceValueDivergence)
	}
}

// TestRecordPartialSale_ExceedsCommodityCapital returns 400 when a sale would
// realise more pounds than the C′ contains.
func TestRecordPartialSale_ExceedsCommodityCapital(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)
	if w := recordSale(t, h, id, `{"quantity":10001,"realised_pence":50005}`); w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

// TestRecordPartialSale_IndivisibleCommodityCapital returns 400 when the C′ has
// no pounds_total to divide into aliquot parts.
func TestRecordPartialSale_IndivisibleCommodityCapital(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":7800,"living_labour_minutes":307200,"pounds_total":0,"mode":"simple"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: status = %d; body: %s", w.Code, w.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(w.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if w := recordSale(t, h, created.ID, `{"quantity":100,"realised_pence":500}`); w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

// TestRecordPartialSale_NotFound returns 404 for a missing circuit.
func TestRecordPartialSale_NotFound(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	body := `{"quantity":100,"realised_pence":500}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/ghost/partial-sales", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", "ghost")
	w := httptest.NewRecorder()
	h.RecordCommodityPartialSale(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// TestLinkMPSource_Created verifies an import source is accepted.
func TestLinkMPSource_Created(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)

	srcBody := `{"source_kind":"import"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/mp-source", strings.NewReader(srcBody))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.LinkCommodityMPSource(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var src map[string]any
	_ = json.NewDecoder(w.Body).Decode(&src)
	if src["source_kind"] != "import" {
		t.Errorf("source_kind = %v, want import", src["source_kind"])
	}
}

// postMPSource POSTs body to /v1/commodity-circuits/{id}/mp-source.
func postMPSource(h *httpapi.Handler, id, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/mp-source", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.LinkCommodityMPSource(w, req)
	return w
}

// createColliery opens the mine-owner's circuit whose coal is the Spinning
// Mill's means of production ("coal, machinery, etc., represent the
// commodity-capital of the mine-owner"). Marx gives no figures for it; these
// are illustrative, with s = £78.
func createColliery(t *testing.T, h *httpapi.Handler) string {
	t.Helper()
	body := `{"constant_pence":10000,"variable_pence":5000,"surplus_pence":7800,"living_labour_minutes":307200,"pounds_total":1000,"mode":"simple"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create colliery status = %d; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	id, _ := resp["id"].(string)
	return id
}

// TestLinkMPSource_ProducerCircuit (#559, R-39f5a6): a producer source names
// an existing circuit other than this one, and furnishes additional means
// only out of that circuit's surplus-product.
func TestLinkMPSource_ProducerCircuit(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	mill := createSpinningMill1871(t, h)
	colliery := createColliery(t, h)

	tests := []struct {
		name string
		body string
		want int
	}{
		{"names the colliery", `{"source_kind":"producer_circuit","source_commodity_circuit_id":"` + colliery + `","additional_means_pence":7800}`, http.StatusCreated},
		{"no circuit named", `{"source_kind":"producer_circuit"}`, http.StatusBadRequest},
		{"dangling circuit", `{"source_kind":"producer_circuit","source_commodity_circuit_id":"5eed00000000000000ffffff"}`, http.StatusBadRequest},
		{"supplies itself", `{"source_kind":"producer_circuit","source_commodity_circuit_id":"` + mill + `"}`, http.StatusBadRequest},
		{"beyond the colliery's s", `{"source_kind":"producer_circuit","source_commodity_circuit_id":"` + colliery + `","additional_means_pence":7801}`, http.StatusBadRequest},
		{"negative additional means", `{"source_kind":"import","additional_means_pence":-1}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		w := postMPSource(h, mill, tt.body)
		if w.Code != tt.want {
			t.Errorf("%s: status = %d, want %d; body: %s", tt.name, w.Code, tt.want, w.Body.String())
		}
	}
	var got map[string]any
	_ = json.NewDecoder(postMPSource(h, mill, `{"source_kind":"import","additional_means_pence":2800}`).Body).Decode(&got)
	if got["additional_means_pence"] != float64(2800) {
		t.Errorf("additional_means_pence = %v, want 2800", got["additional_means_pence"])
	}
}

// TestLinkMPSource_InvalidKind returns 400 for an unrecognised source_kind.
func TestLinkMPSource_InvalidKind(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)

	srcBody := `{"source_kind":"fantasy_source"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/mp-source", strings.NewReader(srcBody))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.LinkCommodityMPSource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (ErrUnsourcedMeansOfProduction)", w.Code)
	}
}

// sellTranche POSTs one partial sale and fails the test unless it is accepted.
func sellTranche(t *testing.T, h *httpapi.Handler, id string, quantity, realised int64) {
	t.Helper()
	body := fmt.Sprintf(`{"quantity":%d,"realised_pence":%d}`, quantity, realised)
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/partial-sales", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.RecordCommodityPartialSale(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("partial sale %d lbs: status = %d, want 201; body: %s", quantity, w.Code, w.Body.String())
	}
}

// sellMarxTranches sells the Spinning Mill 1871 C′ in Marx's three tranches.
func sellMarxTranches(t *testing.T, h *httpapi.Handler, id string, prices [3]int64) {
	t.Helper()
	for i, qty := range []int64{7440, 1000, 1560} {
		sellTranche(t, h, id, qty, prices[i])
	}
}

func postClose(t *testing.T, h *httpapi.Handler, id, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits/"+id+"/close", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", id)
	w := httptest.NewRecorder()
	h.CloseCommodityCircuit(w, req)
	return w
}

const simpleTerminalBody = `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":7800,"living_labour_minutes":307200,"capitalised_pence":0,"pounds_total":10000}`

// TestCloseCommodityCircuit_SimpleReproduction sells the Spinning Mill 1871
// C′ at value in Marx's three tranches, then closes it with the same C′:
// IsExtended is false and the realised money, summed from the sales, is W(C′).
func TestCloseCommodityCircuit_SimpleReproduction(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)
	sellMarxTranches(t, h, id, [3]int64{37200, 5000, 7800})

	w := postClose(t, h, id, simpleTerminalBody)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	terminal, _ := resp["terminal"].(map[string]any)
	if terminal == nil {
		t.Fatal("response missing terminal")
	}
	if terminal["is_extended"] != false {
		t.Errorf("terminal.is_extended = %v, want false (simple reproduction)", terminal["is_extended"])
	}
	r, _ := resp["realisation"].(map[string]any)
	if r == nil {
		t.Fatal("response missing realisation")
	}
	if r["realised_money_pence"] != float64(50000) || r["commodity_value_pence"] != float64(50000) {
		t.Errorf("realised money = %v, W(C′) = %v; want both 50000", r["realised_money_pence"], r["commodity_value_pence"])
	}
	if r["wholly_realised"] != true || r["equivalent_exchange"] != true {
		t.Errorf("wholly_realised = %v, equivalent_exchange = %v; want true, true", r["wholly_realised"], r["equivalent_exchange"])
	}
	if w := postClose(t, h, id, simpleTerminalBody); w.Code != http.StatusConflict {
		t.Errorf("second close: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
}

// TestCloseCommodityCircuit_Unrealised refuses with 409 to close a circuit
// whose C′ is unsold or only partly sold (L-CM1).
func TestCloseCommodityCircuit_Unrealised(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)

	if w := postClose(t, h, id, simpleTerminalBody); w.Code != http.StatusConflict {
		t.Fatalf("unsold: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
	sellTranche(t, h, id, 7440, 37200)
	sellTranche(t, h, id, 1000, 5000)
	if w := postClose(t, h, id, simpleTerminalBody); w.Code != http.StatusConflict {
		t.Fatalf("two of three tranches: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
}

// TestCloseCommodityCircuit_SimpleModeMismatch refuses with 400 a simple
// circuit that tries to close on an enlarged C″.
func TestCloseCommodityCircuit_SimpleModeMismatch(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)
	sellMarxTranches(t, h, id, [3]int64{37200, 5000, 7800})

	body := `{"constant_pence":44076,"variable_pence":5924,"surplus_pence":9241,"living_labour_minutes":363960,"capitalised_pence":7800,"pounds_total":11848}`
	if w := postClose(t, h, id, body); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

// TestCloseCommodityCircuit_ExtendedReproduction closes the extended Spinning
// Mill on C″ = £592.41 with the whole £78 of surplus capitalised (seed 030b), and
// refuses a terminal no larger than C′ or capitalising more than s.
func TestCloseCommodityCircuit_ExtendedReproduction(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	body := `{"constant_pence":37200,"variable_pence":5000,"surplus_pence":7800,"living_labour_minutes":307200,"pounds_total":10000,"mode":"extended"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/commodity-circuits", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateCommodityCircuit(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var created map[string]any
	_ = json.NewDecoder(w.Body).Decode(&created)
	id, _ := created["id"].(string)
	sellMarxTranches(t, h, id, [3]int64{37200, 5000, 7800})

	if w := postClose(t, h, id, simpleTerminalBody); w.Code != http.StatusBadRequest {
		t.Errorf("not enlarged: status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
	enlarged := `{"constant_pence":44076,"variable_pence":5924,"surplus_pence":9241,"living_labour_minutes":363960,"capitalised_pence":7800,"pounds_total":11848}`
	// #559 R-39f5a6: the £78 has no material elements yet (409).
	if w := postClose(t, h, id, enlarged); w.Code != http.StatusConflict {
		t.Errorf("no additional means: status = %d, want 409; body: %s", w.Code, w.Body.String())
	}
	colliery := createColliery(t, h)
	if w := postMPSource(h, id, `{"source_kind":"producer_circuit","source_commodity_circuit_id":"`+colliery+`","additional_means_pence":7800}`); w.Code != http.StatusCreated {
		t.Fatalf("link colliery: status = %d; body: %s", w.Code, w.Body.String())
	}
	over := `{"constant_pence":44076,"variable_pence":5924,"surplus_pence":9241,"living_labour_minutes":363960,"capitalised_pence":7801,"pounds_total":11848}`
	if w := postClose(t, h, id, over); w.Code != http.StatusBadRequest {
		t.Errorf("capitalised > s: status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
	w = postClose(t, h, id, enlarged)
	if w.Code != http.StatusOK {
		t.Fatalf("C″: status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	terminal, _ := resp["terminal"].(map[string]any)
	if terminal == nil || terminal["is_extended"] != true {
		t.Errorf("terminal = %v, want is_extended true", terminal)
	}
}

// TestCloseCommodityCircuit_PriceDivergence closes a circuit whose tranches
// sold off value. The value realised is W(C′), so the close is allowed; the
// realised money differs from it by the reported divergence, a transfer
// between buyer and seller (L-CM2), not new value.
func TestCloseCommodityCircuit_PriceDivergence(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	id := createSpinningMill1871(t, h)
	sellMarxTranches(t, h, id, [3]int64{38000, 5000, 7500})

	w := postClose(t, h, id, simpleTerminalBody)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	r, _ := resp["realisation"].(map[string]any)
	if r["value_realised_pence"] != float64(50000) {
		t.Errorf("value realised = %v, want 50000", r["value_realised_pence"])
	}
	if r["realised_money_pence"] != float64(50500) || r["price_value_divergence_pence"] != float64(500) {
		t.Errorf("realised money = %v, divergence = %v; want 50500, 500", r["realised_money_pence"], r["price_value_divergence_pence"])
	}
	if r["equivalent_exchange"] != false {
		t.Errorf("equivalent_exchange = %v, want false", r["equivalent_exchange"])
	}
}

// TestCloseCommodityCircuit_NotFound maps store.ErrNotFound to 404.
func TestCloseCommodityCircuit_NotFound(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	if w := postClose(t, h, "missing", simpleTerminalBody); w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body: %s", w.Code, w.Body.String())
	}
}

// TestGetCommodityCircuitAggregate_Empty returns zero counts on a fresh store.
func TestGetCommodityCircuitAggregate_Empty(t *testing.T) {
	t.Parallel()
	h := newCCHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/commodity-circuits/aggregate", nil)
	w := httptest.NewRecorder()
	h.GetCommodityCircuitAggregate(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if resp["circuit_count"] != float64(0) {
		t.Errorf("circuit_count = %v, want 0", resp["circuit_count"])
	}
}
