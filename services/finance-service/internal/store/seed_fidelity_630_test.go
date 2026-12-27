package store

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// 00190 gives the seeded general rate the five spheres it averages (R-7458d8).
func TestMigration00190_SpheresMatchGeneralRate(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00190_v3_ch09_seed_general_rate_spheres.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	_, rest, ok := strings.Cut(string(raw), "spheres_json = '")
	if !ok {
		t.Fatal("no spheres_json")
	}
	body, _, _ := strings.Cut(rest, "'")
	var spheres []avgprofit.ProductionSphere
	if err := json.Unmarshal([]byte(body), &spheres); err != nil {
		t.Fatal(err)
	}
	for _, s := range spheres {
		want := avgprofit.ComputeProductionSphere(s.Name, s.C, s.V, s.SRate)
		want.CreatedAt = s.CreatedAt
		if s != want {
			t.Errorf("%s: stored %+v, domain %+v", s.Name, s, want)
		}
	}
	g := avgprofit.ComputeGeneralProfitRate(spheres)
	if len(spheres) != 5 || g.Rate != 2200 || g.SumSurplusValues != 110 || g.SumTotalCapitals != 500 {
		t.Errorf("%d spheres, rate %d, s %d, C %d", len(spheres), g.Rate, g.SumSurplusValues, g.SumTotalCapitals)
	}
}
