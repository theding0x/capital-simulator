package httpapi_test

// Vol. II Ch. 10 — Theories of Fixed and Circulating Capital:
// The Physiocrats and Adam Smith.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/transport/httpapi"
)

func TestListEconomistAttributions_All(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EconomistAttributions: store.NewMemory()})

	req := httptest.NewRequest(http.MethodGet, "/v1/circulation/economist-attributions", nil)
	rec := httptest.NewRecorder()
	h.ListEconomistAttributions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var attrs []circulation.EconomistAttribution
	if err := json.NewDecoder(rec.Body).Decode(&attrs); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	// Ch. 10 (2 Quesnay + Smith), Ch. 11 (Ricardo) and Ch. 19 (Tableau, Ricardo).
	if len(attrs) != 6 {
		t.Fatalf("expected 6 attributions, got %d", len(attrs))
	}
}

func TestListEconomistAttributions_FilterQuesnay(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EconomistAttributions: store.NewMemory()})

	req := httptest.NewRequest(http.MethodGet, "/v1/circulation/economist-attributions?theorist=Quesnay", nil)
	rec := httptest.NewRecorder()
	h.ListEconomistAttributions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var attrs []circulation.EconomistAttribution
	if err := json.NewDecoder(rec.Body).Decode(&attrs); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(attrs) != 3 {
		t.Fatalf("expected 3 Quesnay attributions, got %d", len(attrs))
	}
	for _, a := range attrs {
		if a.Theorist != "Quesnay" {
			t.Errorf("expected theorist Quesnay, got %q", a.Theorist)
		}
		if a.ID != "5eed000000000000001901" {
			if len(a.Errors) != 0 {
				t.Errorf("Ch. 10 Quesnay rows carry no errors; got %v", a.Errors)
			}
			continue
		}
		if len(a.Errors) != 1 || a.Errors[0] != circulation.ErrorQuesnayProductiveSterileDivision {
			t.Errorf("Tableau row errors = %v", a.Errors)
		}
	}
}

func TestListEconomistAttributions_FilterSmith(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EconomistAttributions: store.NewMemory()})

	req := httptest.NewRequest(http.MethodGet, "/v1/circulation/economist-attributions?theorist=Smith", nil)
	rec := httptest.NewRecorder()
	h.ListEconomistAttributions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var attrs []circulation.EconomistAttribution
	if err := json.NewDecoder(rec.Body).Decode(&attrs); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(attrs) != 1 {
		t.Fatalf("expected 1 Smith attribution, got %d", len(attrs))
	}
	smith := attrs[0]
	if smith.EditionYear != 1776 {
		t.Errorf("expected Smith edition 1776, got %d", smith.EditionYear)
	}
	// Three from Ch. 10-11 rows plus four Ch. 19 charges.
	if len(smith.Errors) != 7 {
		t.Errorf("expected 7 errors for Smith, got %d: %v", len(smith.Errors), smith.Errors)
	}
}

func TestListEconomistAttributions_UnknownTheorist_ReturnsEmpty(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EconomistAttributions: store.NewMemory()})

	req := httptest.NewRequest(http.MethodGet, "/v1/circulation/economist-attributions?theorist=Ramsay", nil)
	rec := httptest.NewRecorder()
	h.ListEconomistAttributions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for unknown theorist, got %d", rec.Code)
	}
	var attrs []circulation.EconomistAttribution
	if err := json.NewDecoder(rec.Body).Decode(&attrs); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if attrs == nil {
		t.Fatal("response must be non-nil empty slice, not null")
	}
	if len(attrs) != 0 {
		t.Fatalf("expected 0 attributions for Ramsay, got %d", len(attrs))
	}
}

func TestListEconomistAttributions_ResponseIsNonNull(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EconomistAttributions: store.NewMemory()})

	req := httptest.NewRequest(http.MethodGet, "/v1/circulation/economist-attributions?theorist=NoOne", nil)
	rec := httptest.NewRecorder()
	h.ListEconomistAttributions(rec, req)

	body := rec.Body.String()
	// JSON null would be "null\n"; an empty array is "[]\n".
	if body == "null\n" || body == "null" {
		t.Fatalf("response body must not be null; got %q", body)
	}
}

// TestListEconomistAttributions_FilterRicardo: the Ch. 11 row and the Ch. 19
// reproduction row.
func TestListEconomistAttributions_FilterRicardo(t *testing.T) {
	t.Parallel()
	h := httpapi.New(nil, httpapi.Deps{EconomistAttributions: store.NewMemory()})

	req := httptest.NewRequest(http.MethodGet, "/v1/circulation/economist-attributions?theorist=Ricardo", nil)
	rec := httptest.NewRecorder()
	h.ListEconomistAttributions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var attrs []circulation.EconomistAttribution
	if err := json.NewDecoder(rec.Body).Decode(&attrs); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("expected 2 Ricardo attributions, got %d", len(attrs))
	}
	last := attrs[1]
	if last.ID != "5eed000000000000001902" || len(last.Errors) != 1 ||
		last.Errors[0] != circulation.ErrorRicardoIncompleteReproduction {
		t.Errorf("reproduction row = %+v", last)
	}
}
