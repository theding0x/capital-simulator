package store

import (
	"fmt"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
)

// 00151 (#622) moves the Ipswich seed to the source that grows without real
// accumulation; its Down restores exactly what 00136 left.
func TestMigration00151_IpswichWithoutAccumulation(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00151_v3_ch31_ipswich_relation.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	const row = "WHERE `id` = '5eed000000000000003100'\n      AND `source` = %d;"
	if !strings.Contains(up, fmt.Sprintf("SET `source` = %d,", credit.SourceBankingTechnique)) ||
		!strings.Contains(up, fmt.Sprintf(row, credit.SourceCapitalRevenueConversion)) {
		t.Error("Up must move seed 3100 from source 2 to source 3")
	}
	if !strings.Contains(up, "without real accumulation") || strings.Contains(up, "manufacturing centres; accompanies") {
		t.Error("Up must describe the row as growth without real accumulation")
	}
	if !strings.Contains(down, fmt.Sprintf("SET `source` = %d,", credit.SourceCapitalRevenueConversion)) ||
		!strings.Contains(down, fmt.Sprintf(row, credit.SourceBankingTechnique)) {
		t.Error("Down must move seed 3100 back to source 2")
	}

	prev, err := migrationsFS.ReadFile("migrations/00136_v3_ch31_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read 00136: %v", err)
	}
	_, rest, ok := strings.Cut(down, "`description` = ")
	if !ok {
		t.Fatal("Down does not restore the description")
	}
	desc, _, _ := strings.Cut(rest, "\n")
	if !strings.Contains(string(prev), desc) {
		t.Error("Down must restore the description written by 00136")
	}
}
