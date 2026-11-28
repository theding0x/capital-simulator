package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/surplus"
)

// postThirdLaw posts body to a handler built with no store at all: the
// endpoint is stateless, so it must work (and stay guest-safe) without one.
func postThirdLaw(t *testing.T, body string) (int, string) {
	t.Helper()
	h := New(nil, Deps{})
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/surplus/third-law", h.ProduceByCapitals)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	res, err := http.Post(ts.URL+"/v1/surplus/third-law", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res.StatusCode, string(raw)
}

// Ch.11 §3: 100 spinners and 1,000 spinners at 100% — ten times the variable
// capital, ten times the surplus-value, whatever the constant capital.
func TestProduceByCapitals_Ch11SpinnersTenTimesTheSurplus(t *testing.T) {
	t.Parallel()
	body := `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[` +
		`{"label":"100 spinners","constant":150,"variable":300},` +
		`{"label":"1,000 spinners","constant":9000,"variable":3000}]}`
	status, raw := postThirdLaw(t, body)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	var got surplus.ThirdLaw
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Capitals) != 2 || got.Capitals[0].Surplus != 300 || got.Capitals[1].Surplus != 3000 {
		t.Fatalf("capitals = %+v, want surplus 300 and 3000", got.Capitals)
	}
	if got.TotalSurplus != 3300 || got.TotalNewValue != 6600 {
		t.Errorf("totals = s %d, new value %d; want 3300 and 6600", got.TotalSurplus, got.TotalNewValue)
	}
}

// The wire format is snake_case and every key the React card reads is present.
func TestProduceByCapitals_WireShape(t *testing.T) {
	t.Parallel()
	body := `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[{"label":"a","constant":1,"variable":2}]}`
	status, raw := postThirdLaw(t, body)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	for _, key := range []string{
		`"rate"`, `"capitals"`, `"total_variable"`, `"total_surplus"`, `"total_new_value"`,
		`"label"`, `"constant"`, `"variable"`, `"surplus"`, `"new_value"`,
		`"surplus_labour"`, `"necessary_labour"`,
	} {
		if !strings.Contains(raw, key) {
			t.Errorf("response is missing %s: %s", key, raw)
		}
	}
}

// A zero is a real answer, a missing field is not: an omitted variable part
// must be a 400, never read as "no variable capital".
func TestProduceByCapitals_RejectsMissingFields(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"no rate":              `{"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"null rate":            `{"rate":null,"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"no surplus labour":    `{"rate":{"necessary_labour":6},"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"no necessary labour":  `{"rate":{"surplus_labour":6},"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"capital lacks v":      `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[{"label":"a","constant":1}]}`,
		"capital lacks c":      `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[{"label":"a","variable":1}]}`,
		"capital variable nil": `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[{"label":"a","constant":1,"variable":null}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if status, raw := postThirdLaw(t, body); status != http.StatusBadRequest {
				t.Fatalf("status = %d (%s), want 400", status, raw)
			}
		})
	}
}

// The error names the capital the way the card numbers its rows: from 1.
func TestProduceByCapitals_MissingFieldNamesTheCapitalFromOne(t *testing.T) {
	t.Parallel()
	body := `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[` +
		`{"label":"a","constant":1,"variable":1},{"label":"b","constant":1}]}`
	status, raw := postThirdLaw(t, body)
	if status != http.StatusBadRequest || !strings.Contains(raw, "capital 2") {
		t.Fatalf("status = %d, body %q; want 400 naming capital 2", status, raw)
	}
}

// The endpoint is open to guests, so a request body has a ceiling: an oversized
// one is refused rather than decoded.
func TestProduceByCapitals_RejectsAnOversizedBody(t *testing.T) {
	t.Parallel()
	body := `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[{"label":"` +
		strings.Repeat("x", 2<<20) + `","constant":1,"variable":1}]}`
	status, raw := postThirdLaw(t, body)
	if status != http.StatusBadRequest || !strings.Contains(raw, "too large") {
		t.Fatalf("status = %d, body %.120q; want 400 \"too large\"", status, raw)
	}
}

// Invalid input of every kind is a 400.
func TestProduceByCapitals_RejectsInvalidInput(t *testing.T) {
	t.Parallel()
	const rate = `"rate":{"surplus_labour":6,"necessary_labour":6}`
	cases := map[string]string{
		"no capitals":          `{` + rate + `,"capitals":[]}`,
		"capitals omitted":     `{` + rate + `}`,
		"negative variable":    `{` + rate + `,"capitals":[{"label":"a","constant":1,"variable":-1}]}`,
		"negative constant":    `{` + rate + `,"capitals":[{"label":"a","constant":-1,"variable":1}]}`,
		"zero necessary":       `{"rate":{"surplus_labour":6,"necessary_labour":0},"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"negative surplus":     `{"rate":{"surplus_labour":-1,"necessary_labour":6},"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"day at 24 hours":      `{"rate":{"surplus_labour":1080,"necessary_labour":360},"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"huge variable":        `{` + rate + `,"capitals":[{"label":"a","constant":1,"variable":9223372036854775807}]}`,
		"rate labours wrap":    `{"rate":{"surplus_labour":9223372036854775807,"necessary_labour":1},"capitals":[{"label":"a","constant":1,"variable":1}]}`,
		"unknown field":        `{` + rate + `,"capitals":[{"label":"a","constant":1,"variable":1}],"extra":1}`,
		"malformed JSON":       `{"rate":`,
		"string for a number":  `{` + rate + `,"capitals":[{"label":"a","constant":"1","variable":1}]}`,
		"fraction for integer": `{` + rate + `,"capitals":[{"label":"a","constant":1,"variable":1.5}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if status, raw := postThirdLaw(t, body); status != http.StatusBadRequest {
				t.Fatalf("status = %d (%s), want 400", status, raw)
			}
		})
	}
}

// A capital with no variable part is valid and produces nothing; the total
// is still reported.
func TestProduceByCapitals_ZeroVariableIsValid(t *testing.T) {
	t.Parallel()
	body := `{"rate":{"surplus_labour":6,"necessary_labour":6},"capitals":[{"label":"all machinery","constant":1000,"variable":0}]}`
	status, raw := postThirdLaw(t, body)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	var got surplus.ThirdLaw
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Capitals[0].Surplus != 0 || got.TotalSurplus != 0 {
		t.Errorf("surplus = %d, total %d; want 0", got.Capitals[0].Surplus, got.TotalSurplus)
	}
}
