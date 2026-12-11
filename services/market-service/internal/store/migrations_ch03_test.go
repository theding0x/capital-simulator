package store

import (
	"strings"
	"testing"
)

// Migrations 00026–00027 (#559, R-7ef4db): price columns beside the value
// columns, then the seed circuits moved from "200 pence in a labour-minute
// column" to £2 = 480d price and 4,800 labour-minutes value.
func TestMigrations00026to00027_CircuitPriceAndValue(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00026_v1_ch03_circuit_price.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok || strings.Count(up, "ADD COLUMN") != 2 || strings.Count(down, "DROP COLUMN") != 2 {
		t.Error("00026: want two ADD COLUMN up and two DROP COLUMN down")
	}

	raw, err = migrationsFS.ReadFile("migrations/00027_v1_ch03_circuit_seed_units.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok = strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("00027 has no Down")
	}
	for _, want := range []string{
		"SET sale_value = 4800, purchase_value = 4800",
		"sale_price_pence = 480, purchase_price_pence = 480",
		"WHERE id IN ('5eed000000000000000331', '5eed000000000000000332')",
		"AND sale_value = 200 AND purchase_value = 200",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("00027 Up missing %q", want)
		}
	}
	for _, want := range []string{
		"WHERE id IN ('5eed000000000000000331', '5eed000000000000000332')",
		"AND sale_value = 4800 AND purchase_value = 4800",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("00027 Down missing guard %q", want)
		}
	}
	if strings.Contains(up+down, "DELETE") {
		t.Error("00027 must not delete rows")
	}
}
