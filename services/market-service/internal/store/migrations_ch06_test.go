package store

import (
	"strings"
	"testing"
)

// Migrations 00019–00023 (#526, R-b33d3b, R-5a7842): one DDL statement per
// file (MySQL DDL commits implicitly), and a backfill that gives pre-existing
// storage costs, which name no supply, the normal-case nature.
func TestMigrations00019to00023_Ch6Storage(t *testing.T) {
	t.Parallel()
	ddl := map[string]string{
		"migrations/00019_v2_ch06_storage_quantitative_loss.sql": "ALTER TABLE storage_costs ADD COLUMN quantitative_loss_pence BIGINT NOT NULL DEFAULT 0;",
		"migrations/00020_v2_ch06_storage_qualitative_loss.sql":  "ALTER TABLE storage_costs ADD COLUMN qualitative_loss_pence BIGINT NOT NULL DEFAULT 0;",
		"migrations/00021_v2_ch06_cost_supply_link.sql":          "ALTER TABLE circulation_costs ADD COLUMN commodity_supply_id CHAR(24) NOT NULL DEFAULT '';",
		"migrations/00022_v2_ch06_supply_stage_block.sql":        "ALTER TABLE commodity_supplies ADD COLUMN stage_block_id VARCHAR(64) NOT NULL DEFAULT '';",
	}
	for path, want := range ddl {
		raw, err := migrationsFS.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		up, down, ok := strings.Cut(string(raw), "-- +goose Down")
		if !ok || !strings.Contains(up, want) || strings.Count(up, "ALTER TABLE") != 1 || strings.Count(down, "DROP COLUMN") != 1 {
			t.Errorf("%s: want exactly %q up and one DROP COLUMN down", path, want)
		}
	}
	raw, err := migrationsFS.ReadFile("migrations/00023_v2_ch06_storage_nature_backfill.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("00023 has no Down")
	}
	for _, want := range []string{
		"SET nature = 'price_adding'",
		"WHERE kind IN ('supply_formation', 'commodity_supply')",
		"AND commodity_supply_id = ''",
		"AND nature = 'value_preserving'",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("00023 Up missing %q", want)
		}
	}
	if !strings.Contains(down, "SET nature = 'value_preserving'") || strings.Contains(down, "DELETE") {
		t.Error("00023 Down must restore value_preserving and delete nothing")
	}
}
