package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/pkg/httpx"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

const (
	compareSingleRoute = "/v1/labour-scenarios"
	compareRoute       = "/v1/labour-scenarios/compare"
	// compareFourThirds is 4/3 as the shortest decimal that round-trips to the
	// float64 the web client sends for the JS expression 4/3.
	compareFourThirds = "1.3333333333333333"
)

// postCompareRoute posts body to a handler built with no store at all: both
// endpoints are stateless calculators open to guests. Both routes are
// registered on one mux, as agent-service does, so a pattern conflict between
// them panics here rather than at deploy.
func postCompareRoute(t *testing.T, route, body string) (int, string) {
	t.Helper()
	h := New(nil, slog.Default())
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+compareSingleRoute, h.ComputeLabourScenario)
	mux.HandleFunc("POST "+compareRoute, h.CompareLabourScenarios)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return postJSONTo(t, ts.URL+route, body)
}

func postJSONTo(t *testing.T, url, body string) (int, string) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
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

func postLabourScenarioCompare(t *testing.T, body string) (int, string) {
	t.Helper()
	return postCompareRoute(t, compareRoute, body)
}

func compareScenarioJSON(day, necessary int64, intensity, productivity string) string {
	return fmt.Sprintf(
		`{"working_day_minutes":%d,"necessary_labour_minutes":%d,"intensity_factor":%s,"productivity_factor":%s}`,
		day, necessary, intensity, productivity)
}

func compareRequestJSON(before, after string) string {
	return `{"before":` + before + `,"after":` + after + `}`
}

// compareOK posts a comparison, requires a 200 and returns the decoded result
// with the raw body.
func compareOK(t *testing.T, body string) (agent.ChangeAttribution, string) {
	t.Helper()
	status, raw := postLabourScenarioCompare(t, body)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	var got agent.ChangeAttribution
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	return got, raw
}

// compareRefused posts a comparison and requires a 400 whose {"error": ...}
// message contains every fragment in wants. It returns the message.
func compareRefused(t *testing.T, body string, wants ...string) string {
	t.Helper()
	status, raw := postLabourScenarioCompare(t, body)
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, body %.200q; want 400", status, raw)
	}
	var e struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &e); err != nil || e.Error == "" {
		t.Fatalf("body %.200q is not an {\"error\": ...} object (err %v)", raw, err)
	}
	for _, want := range wants {
		if !strings.Contains(e.Error, want) {
			t.Errorf("error %q should contain %q", e.Error, want)
		}
	}
	return e.Error
}

// Ch. 17 on the wire: 12 h = 720 labour-minutes, 1 s = 120 labour-minutes.
func TestCompareLabourScenarios_Ch17Fixtures(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		before, after string
		want          agent.ChangeAttribution
	}{
		// §1: productiveness rises by 4/3, so necessary labour falls 480 -> 360 and
		// surplus-value follows it; the day's value is untouched (laws 1 to 3).
		"§1 productivity 4/3": {
			compareScenarioJSON(720, 480, "1", "1"), compareScenarioJSON(720, 480, "1", compareFourThirds),
			agent.ChangeAttribution{
				Drivers: []agent.ChangeDriver{agent.DriverProductivity},
				Chain:   [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}},

				DailyValueDelta: 0, LabourPowerDelta: -120, SurplusDelta: 120,
				Before: agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 480, SurplusLabourMinutes: 240, LabourPowerValueMinutes: 480, RateOfSurplusValue: 0.5},
				After:  agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 360, LabourPowerValueMinutes: 360, RateOfSurplusValue: 1},
			},
		},
		// §2: intensity 4/3 packs 960 minutes of value into the same day, and both
		// parts rise together (3s -> 4s and 3s -> 4s).
		"§2 intensity 4/3": {
			compareScenarioJSON(720, 360, "1", "1"), compareScenarioJSON(720, 360, compareFourThirds, "1"),
			agent.ChangeAttribution{
				Drivers: []agent.ChangeDriver{agent.DriverIntensity},
				Chain:   [][]agent.ChangeEffect{{agent.EffectValueCreated}, {agent.EffectLabourPowerValue, agent.EffectSurplusValue}},

				DailyValueDelta: 240, LabourPowerDelta: 120, SurplusDelta: 120,
				Before: agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 360, LabourPowerValueMinutes: 360, RateOfSurplusValue: 1},
				After:  agent.ScenarioOutcome{DailyValueMinutes: 960, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 480, LabourPowerValueMinutes: 480, RateOfSurplusValue: 1},
			},
		},
		// §3: the day grows 12 h -> 14 h; all of it falls to surplus-value and the
		// value of labour-power does not move. Wear and tear is not modelled.
		"§3 working day +2 h": {
			compareScenarioJSON(720, 360, "1", "1"), compareScenarioJSON(840, 360, "1", "1"),
			agent.ChangeAttribution{
				Drivers: []agent.ChangeDriver{agent.DriverWorkingDay},
				Chain:   [][]agent.ChangeEffect{{agent.EffectValueCreated}, {agent.EffectSurplusValue}},

				DailyValueDelta: 120, LabourPowerDelta: 0, SurplusDelta: 120,
				WearAndTearNotModelled: true,
				Before:                 agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 360, LabourPowerValueMinutes: 360, RateOfSurplusValue: 1},
				After:                  agent.ScenarioOutcome{DailyValueMinutes: 840, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 480, LabourPowerValueMinutes: 360, RateOfSurplusValue: 4.0 / 3.0},
			},
		},
		// §4A: productiveness falls, so the baseline necessary labour rises 6 h -> 8 h
		// while the day stays at 12 h. A baseline change is read as productivity.
		"§4A necessary 6 h to 8 h": {
			compareScenarioJSON(720, 360, "1", "1"), compareScenarioJSON(720, 480, "1", "1"),
			agent.ChangeAttribution{
				Drivers: []agent.ChangeDriver{agent.DriverProductivity},
				Chain:   [][]agent.ChangeEffect{{agent.EffectLabourPowerValue}, {agent.EffectSurplusValue}},

				DailyValueDelta: 0, LabourPowerDelta: 120, SurplusDelta: -120,
				NecessaryLabourBaselineChanged: true,
				Before:                         agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 360, LabourPowerValueMinutes: 360, RateOfSurplusValue: 1},
				After:                          agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 480, SurplusLabourMinutes: 240, LabourPowerValueMinutes: 480, RateOfSurplusValue: 0.5},
			},
		},
		// §4A with the day lengthened 4 h as well: two magnitudes moved, so there is
		// no single order of dependence and the chain is empty.
		"§4A day +4 h and necessary 6 h to 8 h": {
			compareScenarioJSON(720, 360, "1", "1"), compareScenarioJSON(960, 480, "1", "1"),
			agent.ChangeAttribution{
				Drivers: []agent.ChangeDriver{agent.DriverProductivity, agent.DriverWorkingDay},
				Chain:   [][]agent.ChangeEffect{},

				DailyValueDelta: 240, LabourPowerDelta: 120, SurplusDelta: 120,
				NecessaryLabourBaselineChanged: true, WearAndTearNotModelled: true,
				Before: agent.ScenarioOutcome{DailyValueMinutes: 720, NecessaryLabourMinutes: 360, SurplusLabourMinutes: 360, LabourPowerValueMinutes: 360, RateOfSurplusValue: 1},
				After:  agent.ScenarioOutcome{DailyValueMinutes: 960, NecessaryLabourMinutes: 480, SurplusLabourMinutes: 480, LabourPowerValueMinutes: 480, RateOfSurplusValue: 1},
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, _ := compareOK(t, compareRequestJSON(tc.before, tc.after))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

// Empty lists are written as [], never null, so the React card can map over
// them without a guard; the +4 h case has two drivers and so no chain.
func TestCompareLabourScenarios_EmptyListsAreNotNull(t *testing.T) {
	t.Parallel()
	same := compareScenarioJSON(720, 480, "1", "1")
	_, raw := compareOK(t, compareRequestJSON(same, same))
	for _, want := range []string{`"drivers":[]`, `"chain":[]`} {
		if !strings.Contains(raw, want) {
			t.Errorf("identical scenarios: body should contain %s: %s", want, raw)
		}
	}
	got, raw := compareOK(t, compareRequestJSON(compareScenarioJSON(720, 360, "1", "1"), compareScenarioJSON(960, 480, "1", "1")))
	if !strings.Contains(raw, `"chain":[]`) || !got.NecessaryLabourBaselineChanged {
		t.Errorf("+4 h with a new baseline: want \"chain\":[] and the baseline flag set: %s", raw)
	}
}

func TestCompareLabourScenarios_IdenticalScenariosChangeNothing(t *testing.T) {
	t.Parallel()
	same := compareScenarioJSON(720, 480, "1", "1")
	got, raw := compareOK(t, compareRequestJSON(same, same))
	if got.DailyValueDelta != 0 || got.LabourPowerDelta != 0 || got.SurplusDelta != 0 ||
		got.NecessaryLabourBaselineChanged || got.WearAndTearNotModelled || got.Before != got.After {
		t.Errorf("identical scenarios should change nothing: %s", raw)
	}
}

// The wire format is snake_case and every key the React card reads is present,
// inside before and after too; the reserve-army fields are never sent.
func TestCompareLabourScenarios_WireShape(t *testing.T) {
	t.Parallel()
	_, raw := compareOK(t, compareRequestJSON(compareScenarioJSON(720, 480, "1", "1"), compareScenarioJSON(720, 480, "1", compareFourThirds)))
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &top); err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireKeys(t, "response", top,
		"drivers", "chain", "daily_value_delta_minutes", "labour_power_delta_minutes", "surplus_delta_minutes",
		"necessary_labour_baseline_changed", "wear_and_tear_not_modelled", "before", "after")
	for _, side := range []string{"before", "after"} {
		var outcome map[string]json.RawMessage
		if err := json.Unmarshal(top[side], &outcome); err != nil {
			t.Fatalf("decode %s: %v", side, err)
		}
		requireKeys(t, side, outcome,
			"daily_value_minutes", "necessary_labour_minutes", "surplus_labour_minutes", "labour_power_value_minutes", "rate_of_surplus_value")
		for _, absent := range []string{"reserve_army_pressure_bp", "compressed_wage_minutes"} {
			if _, ok := outcome[absent]; ok {
				t.Errorf("%s should not carry the reserve-army field %s", side, absent)
			}
		}
	}
}

func requireKeys(t *testing.T, where string, got map[string]json.RawMessage, keys ...string) {
	t.Helper()
	for _, key := range keys {
		if _, ok := got[key]; !ok {
			t.Errorf("%s is missing %q", where, key)
		}
	}
}

// compareSideFields are the four fields each side must carry.
var compareSideFields = []struct{ name, value string }{
	{"working_day_minutes", "720"},
	{"necessary_labour_minutes", "480"},
	{"intensity_factor", "1"},
	{"productivity_factor", "1"},
}

func compareSideWithout(omit string) string {
	var parts []string
	for _, f := range compareSideFields {
		if f.name != omit {
			parts = append(parts, fmt.Sprintf("%q:%s", f.name, f.value))
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// A missing field is not a default: all four per side are required, and the
// message names the side so the card can point at the right fieldset.
func TestCompareLabourScenarios_RejectsMissingFields(t *testing.T) {
	t.Parallel()
	full := compareSideWithout("")
	cases := map[string]struct{ body, side string }{
		"empty body":           {`{}`, "before scenario"},
		"no before":            {`{"after":` + full + `}`, "before scenario"},
		"null before":          {`{"before":null,"after":` + full + `}`, "before scenario"},
		"empty before":         {`{"before":{},"after":` + full + `}`, "before scenario"},
		"no after":             {`{"before":` + full + `}`, "after scenario"},
		"null after":           {`{"before":` + full + `,"after":null}`, "after scenario"},
		"null before factor":   {compareRequestJSON(strings.Replace(full, `"intensity_factor":1`, `"intensity_factor":null`, 1), full), "before scenario"},
		"null after in a pair": {compareRequestJSON(full, strings.Replace(full, `"working_day_minutes":720`, `"working_day_minutes":null`, 1)), "after scenario"},
	}
	for _, f := range compareSideFields {
		cases["before lacks "+f.name] = struct{ body, side string }{compareRequestJSON(compareSideWithout(f.name), full), "before scenario"}
		cases["after lacks "+f.name] = struct{ body, side string }{compareRequestJSON(full, compareSideWithout(f.name)), "after scenario"}
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compareRefused(t, tc.body, tc.side, "required")
		})
	}
}

// POST /v1/labour-scenarios reads an omitted or zero factor as 1 (normal). The
// comparison does not: a zero it was sent is the caller's number, and it is
// refused by the domain, never defaulted. The same pair is accepted by the
// single-scenario endpoint, which is the difference this test pins.
func TestCompareLabourScenarios_ExplicitZeroFactorIsRefused(t *testing.T) {
	t.Parallel()
	normal := compareScenarioJSON(720, 480, "1", "1")
	cases := map[string]struct{ body, side string }{
		"before intensity 0":    {compareRequestJSON(compareScenarioJSON(720, 480, "0", "1"), normal), "before scenario"},
		"before productivity 0": {compareRequestJSON(compareScenarioJSON(720, 480, "1", "0"), normal), "before scenario"},
		"after intensity 0":     {compareRequestJSON(normal, compareScenarioJSON(720, 480, "0", "1")), "after scenario"},
		"after productivity 0":  {compareRequestJSON(normal, compareScenarioJSON(720, 480, "1", "0")), "after scenario"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compareRefused(t, tc.body, tc.side, "factor must be positive")
		})
	}
	t.Run("the single-scenario endpoint defaults the same zero", func(t *testing.T) {
		t.Parallel()
		status, raw := postCompareRoute(t, compareSingleRoute, compareScenarioJSON(720, 480, "0", "0"))
		if status != http.StatusOK {
			t.Fatalf("status = %d (%s), want 200", status, raw)
		}
	})
}

// The endpoint is open to guests, so an oversized body is refused rather than
// buffered. Without a cap the decoder reads all 64 KiB and then refuses the
// padding field as unknown, so the 400 alone proves nothing; the "request body
// too large" message is what shows the cap fired before the body was buffered.
func TestCompareLabourScenarios_RejectsAnOversizedBody(t *testing.T) {
	t.Parallel()
	valid := compareRequestJSON(compareScenarioJSON(720, 480, "1", "1"), compareScenarioJSON(720, 480, "1", compareFourThirds))
	body := valid[:len(valid)-1] + `,"padding":"` + strings.Repeat("x", 64<<10) + `"}`
	compareRefused(t, body, "request body too large")
}

// The cap is 4 KiB exactly. Leading whitespace, unlike trailing, must be read
// before the value starts, so it counts against the cap whatever the decoder
// buffers.
func TestCompareLabourScenarios_BodyCapIsFourKiB(t *testing.T) {
	t.Parallel()
	valid := compareRequestJSON(compareScenarioJSON(720, 480, "1", "1"), compareScenarioJSON(720, 480, "1", compareFourThirds))
	atCap := strings.Repeat(" ", 4096-len(valid)) + valid
	if status, raw := postLabourScenarioCompare(t, atCap); status != http.StatusOK {
		t.Errorf("4096-byte body: status = %d (%s), want 200", status, raw)
	}
	compareRefused(t, " "+atCap, "request body too large")
}

// Every domain error, and malformed input, is a 400 carrying the reason, and
// the reason names the side it concerns where there is one.
func TestCompareLabourScenarios_RejectsInvalidInput(t *testing.T) {
	t.Parallel()
	normal := compareScenarioJSON(720, 480, "1", "1")
	withBefore := func(s string) string { return compareRequestJSON(s, normal) }
	withAfter := func(s string) string { return compareRequestJSON(normal, s) }
	const maxInt64 = math.MaxInt64
	cases := map[string]struct {
		body string
		want []string
	}{
		"malformed JSON":          {`{"before":`, []string{"invalid json"}},
		"no body at all":          {``, []string{"invalid json"}},
		"string for a number":     {withBefore(strings.Replace(normal, `"working_day_minutes":720`, `"working_day_minutes":"720"`, 1)), []string{"invalid json"}},
		"fraction of a minute":    {withAfter(strings.Replace(normal, `"working_day_minutes":720`, `"working_day_minutes":720.5`, 1)), []string{"invalid json"}},
		"unknown top-level field": {`{"before":` + normal + `,"after":` + normal + `,"extra":1}`, []string{"unknown field", "extra"}},
		"reserve-army field in before": {withBefore(normal[:len(normal)-1] + `,"reserve_army_magnitude":250000}`),
			[]string{"unknown field", "reserve_army_magnitude"}},
		"reserve-army field in after": {withAfter(normal[:len(normal)-1] + `,"reserve_army_workforce_total":1000000}`),
			[]string{"unknown field", "reserve_army_workforce_total"}},

		"before: necessary exceeds the day": {withBefore(compareScenarioJSON(720, 800, "1", "1")),
			[]string{"before scenario", "necessary_labour_minutes must be <= working_day_minutes"}},
		"after: necessary exceeds the day": {withAfter(compareScenarioJSON(720, 800, "1", "1")),
			[]string{"after scenario", "necessary_labour_minutes must be <= working_day_minutes"}},
		"before: zero working day": {withBefore(compareScenarioJSON(0, 480, "1", "1")),
			[]string{"before scenario", "working_day_minutes must be positive"}},
		"after: negative working day": {withAfter(compareScenarioJSON(-720, 480, "1", "1")),
			[]string{"after scenario", "working_day_minutes must be positive"}},
		"before: zero necessary labour": {withBefore(compareScenarioJSON(720, 0, "1", "1")),
			[]string{"before scenario", "necessary_labour_minutes must be positive"}},
		"after: negative necessary labour": {withAfter(compareScenarioJSON(720, -1, "1", "1")),
			[]string{"after scenario", "necessary_labour_minutes must be positive"}},
		"after: day over 24 h": {withAfter(compareScenarioJSON(1441, 480, "1", "1")),
			[]string{"after scenario", "exceeds physical maximum"}},
		// The surplus is working - necessary, so these would overflow it if the
		// pre-checks did not run first. They must be a 400, never a 500 or a panic.
		"before: working and necessary both MaxInt64": {withBefore(compareScenarioJSON(maxInt64, maxInt64, "1", "1")),
			[]string{"before scenario", "exceeds physical maximum"}},
		"after: working MaxInt64, necessary 1": {withAfter(compareScenarioJSON(maxInt64, 1, "1", "1")),
			[]string{"after scenario", "exceeds physical maximum"}},

		"before: negative intensity": {withBefore(compareScenarioJSON(720, 480, "-1", "1")),
			[]string{"before scenario", "factor must be positive"}},
		"before: intensity 1e300": {withBefore(compareScenarioJSON(720, 480, "1e300", "1")),
			[]string{"before scenario", "too large to evaluate"}},
		"after: productivity 5e-324": {withAfter(compareScenarioJSON(720, 480, "1", "5e-324")),
			[]string{"after scenario", "too large to evaluate"}},
		"after: surplus-value would be negative": {withAfter(compareScenarioJSON(720, 480, "1", "0.5")),
			[]string{"after scenario", "negative"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compareRefused(t, tc.body, tc.want...)
		})
	}
}

// Shape errors come before domain errors, the before side first. Here the before
// side is domain-invalid (an intensity of 0) and the after side is missing a
// field: the answer is the after side's "required", not the before side's
// refusal, because the whole request is checked for shape before any scenario is
// validated.
func TestCompareLabourScenarios_ShapeErrorsComeBeforeDomainErrors(t *testing.T) {
	t.Parallel()
	body := compareRequestJSON(compareScenarioJSON(720, 480, "0", "1"), compareSideWithout("productivity_factor"))
	msg := compareRefused(t, body, "after scenario", "required")
	if strings.Contains(msg, "before scenario") {
		t.Errorf("error %q reports the before side's domain error ahead of the after side's missing field", msg)
	}
}

// startRegisteredService serves the handlers through Register on a real
// httpx.Server, as cmd/agent-service does, and returns its base URL. httpx.Server
// does not expose its mux, so it is run on a free loopback port rather than
// served by httptest. The port is probed and released before Run binds it, so a
// bind that loses that race is retried on another port.
func startRegisteredService(t *testing.T) string {
	t.Helper()
	for attempt := 0; attempt < 5; attempt++ {
		if base, ok := tryStartRegisteredService(t); ok {
			return base
		}
	}
	t.Fatal("could not bind the registered service to a free loopback port")
	return ""
}

func tryStartRegisteredService(t *testing.T) (string, bool) {
	t.Helper()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}
	addr := probe.Addr().String()
	_ = probe.Close()

	srv := httpx.New(httpx.Config{Addr: addr}, slog.Default())
	Register(srv, New(nil, slog.Default()))
	srv.MarkReady(true)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		defer close(done)
		done <- srv.Run(ctx)
	}()
	stop := func() {
		cancel()
		for range done {
		}
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		select {
		case <-done: // Run could not bind
			cancel()
			return "", false
		default:
		}
		if registeredServiceReady("http://" + addr) {
			t.Cleanup(stop)
			return "http://" + addr, true
		}
	}
	stop()
	t.Fatalf("service at %s never became ready", addr)
	return "", false
}

// registeredServiceReady is true when the httpx server (not something else that
// took the port) answers /readyz.
func registeredServiceReady(base string) bool {
	res, err := http.Get(base + "/readyz")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode == http.StatusOK && strings.Contains(string(raw), `"ready"`)
}

// The other tests build their own mux, so they would stay green if routes.go
// dropped, misspelled or mis-pointed the compare route. This one goes through
// Register, as the service does, and expects the §1 comparison from the route.
func TestCompareLabourScenarios_IsRegisteredOnTheService(t *testing.T) {
	t.Parallel()
	base := startRegisteredService(t)
	body := compareRequestJSON(compareScenarioJSON(720, 480, "1", "1"), compareScenarioJSON(720, 480, "1", compareFourThirds))
	status, raw := postJSONTo(t, base+compareRoute, body)
	if status != http.StatusOK {
		t.Fatalf("status = %d (%s), want 200", status, raw)
	}
	var got agent.ChangeAttribution
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	if want := []agent.ChangeDriver{agent.DriverProductivity}; !reflect.DeepEqual(got.Drivers, want) {
		t.Errorf("drivers = %v, want %v", got.Drivers, want)
	}
	if got.DailyValueDelta != 0 || got.LabourPowerDelta != -120 || got.SurplusDelta != 120 {
		t.Errorf("deltas = %d/%d/%d, want 0/-120/120", got.DailyValueDelta, got.LabourPowerDelta, got.SurplusDelta)
	}
}
