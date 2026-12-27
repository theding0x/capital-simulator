package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The multi-period endpoint projects length_cycles new years from an opening
// scheme and leaves that scheme as it was (#630, R-43cbf0).
func TestHandleCreateMultiPeriodScheme_Projects(t *testing.T) {
	t.Parallel()
	h := newExtendedHandler(t)
	id, _ := createExtendedSchemeInner(t, h, `{"period":"Year I","accumulation_rate_i_bps":5000}`)
	for _, body := range []string{
		`{"department":"department_i","constant_pence":4000,"variable_pence":1000,"surplus_pence":1000,"total_pence":6000}`,
		`{"department":"department_ii","constant_pence":1500,"variable_pence":750,"surplus_pence":750,"total_pence":3000}`,
	} {
		if code := addExtendedDeptInner(t, h, id, body); code != http.StatusCreated {
			t.Fatalf("add department: %d", code)
		}
	}
	post := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.handleCreateMultiPeriodScheme(w, httptest.NewRequest(http.MethodPost,
			"/v1/reproduction/extended/multi-period", bytes.NewBufferString(body)))
		return w
	}

	w := post(fmt.Sprintf(`{"label":"five years","initial_scheme_id":%q,"length_cycles":5}`, id))
	if w.Code != http.StatusCreated {
		t.Fatalf("project: %d: %s", w.Code, w.Body.String())
	}
	var mp multiPeriodSchemeResponse
	if err := json.NewDecoder(w.Body).Decode(&mp); err != nil {
		t.Fatal(err)
	}
	if len(mp.SchemeIDs) != 6 || mp.SchemeIDs[0] != id {
		t.Fatalf("scheme_ids = %v, want the opening scheme and five years", mp.SchemeIDs)
	}
	for schemeID, wantC := range map[string]int64{id: 4000, mp.SchemeIDs[5]: 6443} {
		req := httptest.NewRequest(http.MethodGet, "/v1/reproduction/extended/schemes/"+schemeID, nil)
		req.SetPathValue("id", schemeID)
		rec := httptest.NewRecorder()
		h.handleGetExtendedReproductionScheme(rec, req)
		var got extendedReproductionSchemeResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got.DepartmentI == nil || got.DepartmentI.ConstantPence != wantC {
			t.Fatalf("scheme %s: %+v, want I constant %d", schemeID, got, wantC)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/reproduction/extended/multi-period/"+mp.ID+"/growth-lead", nil)
	req.SetPathValue("id", mp.ID)
	rec := httptest.NewRecorder()
	h.handleGetGrowthLead(rec, req)
	var leads []departmentIGrowthLeadResponse
	if err := json.NewDecoder(rec.Body).Decode(&leads); err != nil || len(leads) != 5 {
		t.Fatalf("leads: %v, %v", leads, err)
	}

	for body, want := range map[string]int{
		fmt.Sprintf(`{"label":"x","initial_scheme_id":%q}`, id):                                         http.StatusBadRequest,
		fmt.Sprintf(`{"label":"x","initial_scheme_id":%q,"length_cycles":51}`, id):                      http.StatusBadRequest,
		fmt.Sprintf(`{"label":"x","initial_scheme_id":%q,"length_cycles":1,"scheme_ids":[%q]}`, id, id): http.StatusBadRequest,
		`{"label":"x","initial_scheme_id":"missing","length_cycles":1}`:                                 http.StatusNotFound,
	} {
		if got := post(body).Code; got != want {
			t.Errorf("%s: %d, want %d", body, got, want)
		}
	}
}
