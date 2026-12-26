package store

import (
	"context"
	"strings"
	"testing"

	comp "github.com/theding0x/capital-simulator/services/simulation-engine/internal/composition"
)

// Migrations 00115-00120 restate Vol. II seeds from the chapter texts. Each Up
// sets the text's figures and each has a Down.
func TestMigrations00115To00120(t *testing.T) {
	t.Parallel()
	for file, want := range map[string][]string{
		"00115_v2_ch04_seed_annual_supply_demand.sql": {"demand_pence = 500000, supply_pence = 600000, excess_pence = 100000"},
		"00116_v2_ch07_seed_weekly_mill_unlinked.sql": {"SET industrial_capital_id = ''"},
		"00117_v2_ch08_piecemeal_materials.sql":       {"ADD COLUMN transfers_value_piecemeal"},
		"00118_v2_ch08_seed_railway_lives.sql":        {"10512000", "6570000", "52560000", "22075200", "5781600"},
		"00119_v2_ch09_seed_scrope_components.sql":    {"annual_return_pence = 250000", "annual_return_pence = 625000", "annual_return_pence = 2500000"},
		"00120_v2_ch09_seed_crisis_phases.sql":        {"phase = 'depression'"},
	} {
		raw, err := migrationsFS.ReadFile("migrations/" + file)
		if err != nil {
			t.Fatal(err)
		}
		up, down, ok := strings.Cut(string(raw), "-- +goose Down")
		if !ok || strings.TrimSpace(down) == "" {
			t.Errorf("%s: no Down", file)
		}
		for _, w := range want {
			if !strings.Contains(up, w) {
				t.Errorf("%s: Up lacks %q", file, w)
			}
		}
	}
}

// A large repair raises the item's advanced value and the fund's target.
func TestRecordRepair_CapitalisesIntoItemAndFund(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	item, err := m.RegisterFixedItem(ctx, comp.FixedCapitalItem{PencePurchased: 1_000_000, ServiceLifeMinutes: 100})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.RecordRepair(ctx, comp.Repair{FixedCapitalItemID: item.ID, Kind: comp.RepairLarge, Pence: 200_000, ServiceLifeExtensionMinutes: 20}); err != nil {
		t.Fatal(err)
	}
	got, _ := m.GetFixedItem(ctx, item.ID)
	sf, _ := m.GetSinkingFund(ctx, item.ID)
	if got.PencePurchased != 1_200_000 || sf.TargetPence != 1_200_000 {
		t.Errorf("purchased %d, target %d; want 1200000", got.PencePurchased, sf.TargetPence)
	}
}
