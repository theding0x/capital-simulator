package auth

import (
	"os"
	"regexp"
	"sort"
	"testing"
)

// The web client keeps its own copy of computePaths (COMPUTE_PATHS in
// web/src/api.ts) and refuses a guest's POST to any path outside it before the
// request is sent. A path added here but not there is silently dead for
// guests, which has happened (product-parts, working-day-revision,
// surplus/third-law), so the two lists must agree.
func TestComputePaths_MatchWebClient(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../../../web/src/api.ts")
	if err != nil {
		t.Fatalf("read web client: %v", err)
	}
	block := regexp.MustCompile(`(?s)const COMPUTE_PATHS: string\[\] = \[(.*?)\];`).FindSubmatch(src)
	if block == nil {
		t.Fatal("COMPUTE_PATHS array not found in web/src/api.ts")
	}
	web := map[string]bool{}
	for _, m := range regexp.MustCompile(`"(/v1/[^"]*)"`).FindAllSubmatch(block[1], -1) {
		web[string(m[1])] = true
	}
	gateway := map[string]bool{}
	for _, p := range computePaths {
		gateway[p] = true
	}
	var missingInWeb, missingInGateway []string
	for p := range gateway {
		if !web[p] {
			missingInWeb = append(missingInWeb, p)
		}
	}
	for p := range web {
		if !gateway[p] {
			missingInGateway = append(missingInGateway, p)
		}
	}
	sort.Strings(missingInWeb)
	sort.Strings(missingInGateway)
	if len(missingInWeb) > 0 {
		t.Errorf("on the gateway allowlist but missing from COMPUTE_PATHS in web/src/api.ts: %v", missingInWeb)
	}
	if len(missingInGateway) > 0 {
		t.Errorf("in COMPUTE_PATHS in web/src/api.ts but missing from the gateway allowlist: %v", missingInGateway)
	}
}

func TestIsComputePath(t *testing.T) {
	t.Parallel()
	cases := []struct {
		path string
		want bool
	}{
		// Basic exact match.
		{"/v1/observatory/levers", true},
		// Extra segment — no such endpoint; exact-length rejects it.
		{"/v1/observatory/levers/extra", false},
		// Persisting CRUD roots — always blocked.
		{"/v1/commodities", false},
		{"/v1/owners", false},
		// GET-only path, not a write allowlist entry.
		{"/v1/observatory/snapshot", false},
		// Templated entries — positive: ID segment matches wildcard.
		{"/v1/cooperations/abc123/collective-working-day", true},
		{"/v1/cooperations/abc123/average-social-labour", true},
		{"/v1/manufactures/xyz/scale", true},
		{"/v1/manufactures/xyz/proportional-group-size", true},
		{"/v1/colonial-markets/abc123/independence", true},
		// Templated entries — negative: persisting siblings and roots must stay blocked.
		{"/v1/cooperations", false},
		{"/v1/cooperations/abc123", false},
		{"/v1/manufactures", false},
		{"/v1/manufactures/xyz", false},
		{"/v1/colonial-markets", false},
		{"/v1/colonial-markets/abc123", false},
		// Wildcard must not match empty segment.
		{"/v1/cooperations//collective-working-day", false},
		// Exact-length matching: the surplus root and an extra segment stay blocked.
		{"/v1/surplus", false},
		{"/v1/surplus/third-law/extra", false},
		// Ch. 17 comparison: the exact path is allowed; an extra segment and a
		// sibling under the same prefix are not.
		{"/v1/labour-scenarios/compare", true},
		{"/v1/labour-scenarios/compare/extra", false},
		{"/v1/labour-scenarios/other", false},
	}
	for _, c := range cases {
		if got := IsComputePath(c.path); got != c.want {
			t.Errorf("IsComputePath(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

// TestComputeAllowlistAudited locks in the full Task 8 audit result.
// mustAllow: confirmed compute (no store mutation) paths from the audit.
// mustBlock: persisting CRUD roots that must stay owner-only.
func TestComputeAllowlistAudited(t *testing.T) {
	t.Parallel()
	mustAllow := []string{
		// commodity-service — stateless calculators
		"/v1/product-parts",
		"/v1/working-day-revision",
		// simulation-engine — stateless calculators
		"/v1/production/extra-surplus-value",
		"/v1/production/working-day",
		"/v1/production/working-day/shorten",
		"/v1/production/relative-surplus",
		"/v1/production/relative-surplus-from-productivity",
		"/v1/surplus-value/absolute",
		"/v1/surplus-value/relative",
		"/v1/surplus-value/rates",
		"/v1/surplus/mass",
		"/v1/surplus/third-law",
		"/v1/reproductions/simple",
		"/v1/reproductions/repayment-period",
		"/v1/reproductions/extended",
		"/v1/reproductions/split-surplus",
		"/v1/accumulation/organic-composition",
		"/v1/accumulation/labour-demand",
		"/v1/accumulation/reserve-army",
		"/v1/accumulation/centralisation",
		"/v1/statutory-wages/compare",
		"/v1/farm-tenures/real-rent",
		"/v1/market-formation",
		// agent-service — stateless calculators
		"/v1/labour-scenarios",
		"/v1/labour-scenarios/compare",
		"/v1/cooperations/minimum-capital",
		"/v1/cooperations/common-use-economy",
		"/v1/circuit-probes",
		"/v1/exchange-simulations",
		"/v1/piece-price",
		"/v1/time-wages/hourly-price",
		"/v1/time-wages/nominal-wage",
		// agent-service — templated compute (read+compute, no mutation)
		"/v1/cooperations/abc123/collective-working-day",
		"/v1/cooperations/abc123/average-social-labour",
		"/v1/manufactures/abc123/proportional-group-size",
		"/v1/manufactures/abc123/scale",
		"/v1/colonial-markets/abc123/independence",
		// finance-service — stateless calculators
		"/v1/profit/profit-form",
		"/v1/profit/compare",
		"/v1/avgprofit/social-aggregate",
		"/v1/avgprofit/social-equalisation",
		"/v1/avgprofit/compensation-ground",
		"/v1/merchant/turnover-effect",
		"/v1/merchant/price-formation",
		"/v1/credit/interest-rate-analysis",
		// simulation-engine — observatory
		"/v1/observatory/levers",
	}
	mustBlock := []string{
		// persisting CRUD — must stay owner-only
		"/v1/commodities",
		"/v1/owners",
		"/v1/agents",
		"/v1/profit/rate",
		"/v1/profit/variation",
		"/v1/avgprofit/spheres",
		"/v1/avgprofit/general-rate",
		"/v1/credit/bills-of-exchange",
		"/v1/rent/parcels",
		"/v1/tendency/trajectory",
		"/v1/merchant/commercial-capital",
		"/v1/engine/start",
		"/v1/engine/stop",
		// templated roots and bare ID paths must stay blocked
		"/v1/cooperations",
		"/v1/cooperations/abc123",
		"/v1/manufactures",
		"/v1/manufactures/abc123",
		"/v1/colonial-markets",
		"/v1/colonial-markets/abc123",
	}
	for _, p := range mustAllow {
		if !IsComputePath(p) {
			t.Errorf("expected compute path on allowlist: %s", p)
		}
	}
	for _, p := range mustBlock {
		if IsComputePath(p) {
			t.Errorf("persisting path must NOT be on compute allowlist: %s", p)
		}
	}
}
