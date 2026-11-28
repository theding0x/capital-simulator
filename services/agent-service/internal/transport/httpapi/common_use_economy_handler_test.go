package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// postCommonUseEconomy posts body to a handler built with no store at all: the
// endpoint is a stateless calculator open to guests, so it must work without one.
func postCommonUseEconomy(t *testing.T, body string) (int, string) {
	t.Helper()
	h := New(nil, slog.Default())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/cooperations/common-use-economy", h.ComputeCommonUseEconomy)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	res, err := http.Post(ts.URL+"/v1/cooperations/common-use-economy", "application/json", strings.NewReader(body))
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

// Ch.13 §1: one workshop for twenty weavers against ten for two each. Marx gives
// the counts only; the labour-minute costs are illustrative.
const weaversBody = `{"isolated":{"workers":2,"means_value":7200},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`

func TestComputeCommonUseEconomy_Ch13Weavers(t *testing.T) {
	t.Parallel()
	status, raw := postCommonUseEconomy(t, weaversBody)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	var got agent.CommonUseSaving
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := agent.CommonUseSaving{
		IsolatedTotal: 72_000, CommonTotal: 36_000, Saving: 36_000,
		IsolatedPerWorker: 3_600, CommonPerWorker: 1_800, FallPerWorker: 1_800, FallBasisPoints: 5_000,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The wire format is snake_case and every key the React card reads is present.
func TestComputeCommonUseEconomy_WireShape(t *testing.T) {
	t.Parallel()
	status, raw := postCommonUseEconomy(t, weaversBody)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	for _, key := range []string{
		`"isolated_total"`, `"common_total"`, `"saving"`, `"isolated_per_worker"`,
		`"common_per_worker"`, `"fall_per_worker"`, `"fall_basis_points"`,
	} {
		if !strings.Contains(raw, key) {
			t.Errorf("response is missing %s: %s", key, raw)
		}
	}
}

// A missing field is not a zero: each must be a 400 naming what is required.
func TestComputeCommonUseEconomy_RejectsMissingFields(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"no isolated":            `{"isolated_count":10,"common":{"workers":20,"means_value":36000}}`,
		"null isolated":          `{"isolated":null,"isolated_count":10,"common":{"workers":20,"means_value":36000}}`,
		"isolated lacks workers": `{"isolated":{"means_value":7200},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`,
		"isolated lacks value":   `{"isolated":{"workers":2},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`,
		"no isolated count":      `{"isolated":{"workers":2,"means_value":7200},"common":{"workers":20,"means_value":36000}}`,
		"no common":              `{"isolated":{"workers":2,"means_value":7200},"isolated_count":10}`,
		"common lacks workers":   `{"isolated":{"workers":2,"means_value":7200},"isolated_count":10,"common":{"means_value":36000}}`,
		"common lacks value":     `{"isolated":{"workers":2,"means_value":7200},"isolated_count":10,"common":{"workers":20}}`,
		"empty body":             `{}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if status, raw := postCommonUseEconomy(t, body); status != http.StatusBadRequest {
				t.Fatalf("status = %d (%s), want 400", status, raw)
			}
		})
	}
}

// The endpoint is open to guests, so an oversized body is refused rather than
// buffered. Without a cap the decoder reads all 64 KiB and then refuses the
// padding field as unknown, so the 400 alone proves nothing; the "too large"
// message is what shows the cap fired before the body was buffered.
func TestComputeCommonUseEconomy_RejectsAnOversizedBody(t *testing.T) {
	t.Parallel()
	body := weaversBody[:len(weaversBody)-1] + `,"padding":"` + strings.Repeat("x", 64<<10) + `"}`
	status, raw := postCommonUseEconomy(t, body)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body %.120q; want 400", status, raw)
	}
	if !strings.Contains(raw, "too large") {
		t.Errorf("body %.120q should say the request body is too large", raw)
	}
}

// Every domain error, and malformed input, is a 400 carrying the reason.
func TestComputeCommonUseEconomy_RejectsInvalidInput(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ body, wantInMessage string }{
		// The three invalid-workplace cases share one sentinel, so they share one
		// message; each is a separate case because each is a separate guard.
		"no isolated workplaces": {`{"isolated":{"workers":2,"means_value":7200},"isolated_count":0,"common":{"workers":20,"means_value":36000}}`, "each workplace needs"},
		"zero workers":           {`{"isolated":{"workers":0,"means_value":7200},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`, "each workplace needs"},
		"negative value":         {`{"isolated":{"workers":2,"means_value":-1},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`, "each workplace needs"},
		"not the same workers":   {`{"isolated":{"workers":2,"means_value":7200},"isolated_count":10,"common":{"workers":19,"means_value":36000}}`, "same number of workers"},
		"no economy":             {`{"isolated":{"workers":2,"means_value":7200},"isolated_count":10,"common":{"workers":20,"means_value":72000}}`, "no economy"},
		"overflow":               {`{"isolated":{"workers":1,"means_value":9223372036854775807},"isolated_count":2,"common":{"workers":2,"means_value":1}}`, "too large"},
		"unknown field":          {`{"isolated":{"workers":2,"means_value":7200},"isolated_count":10,"common":{"workers":20,"means_value":36000},"extra":1}`, "unknown field"},
		"unknown nested field":   {`{"isolated":{"workers":2,"means_value":7200,"extra":1},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`, "unknown field"},
		"malformed JSON":         {`{"isolated":`, "invalid json"},
		"string for a number":    {`{"isolated":{"workers":"2","means_value":7200},"isolated_count":10,"common":{"workers":20,"means_value":36000}}`, "invalid json"},
		"fraction for a count":   {`{"isolated":{"workers":2,"means_value":7200},"isolated_count":1.5,"common":{"workers":20,"means_value":36000}}`, "invalid json"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			status, raw := postCommonUseEconomy(t, tc.body)
			if status != http.StatusBadRequest || !strings.Contains(raw, tc.wantInMessage) {
				t.Fatalf("status = %d, body %q; want 400 containing %q", status, raw, tc.wantInMessage)
			}
		})
	}
}
