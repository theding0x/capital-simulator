package store

import (
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// #630: rows that are not Marx's figures say so, the Clearing House row carries
// Bosanquet's £3,000,000, and each change is undone by its Down.
func TestMigrations00198To00201(t *testing.T) {
	t.Parallel()

	for file, want := range map[string]struct{ up, down []string }{
		"00198_v3_ch16_seed_illustrative_advance.sql": {
			up:   []string{"'Illustrative (not a Ch. 16 figure): £1,500 advanced"},
			down: []string{"SET commodity_description = '£1,500 advanced to buy linen for resale'"},
		},
		"00199_v3_ch25_seed_clearing_house_scale.sql": {
			up:   []string{"SET `face_value` = 300000000,", "AND `face_value` = 300000;"},
			down: []string{"SET `face_value` = 300000,", "AND `face_value` = 300000000;"},
		},
		"00201_v3_ch27_seed_illustrative.sql": {
			up:   []string{"'Illustrative railway company'", "`annual_dividend` = 40000000", "'Illustrative co-operative factory A'", "'Illustrative co-operative factory B'"},
			down: []string{"SET `name` = 'South Eastern Railway'", "SET `name` = 'Rochdale Pioneers Cooperative'", "SET `name` = 'Paisley Thread Works Cooperative'"},
		},
	} {
		raw, err := migrationsFS.ReadFile("migrations/" + file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		up, down, ok := strings.Cut(string(raw), "-- +goose Down")
		if !ok {
			t.Fatalf("%s has no Down section", file)
		}
		for _, s := range want.up {
			if !strings.Contains(up, s) {
				t.Errorf("%s Up lacks %q", file, s)
			}
		}
		for _, s := range want.down {
			if !strings.Contains(down, s) {
				t.Errorf("%s Down lacks %q", file, s)
			}
		}
	}

	// The seeded dividend rate the API derives for the railway: 4%.
	sc, err := credit.StockCompany{TotalCapital: decpence.Pence(1_000_000_000)}.WithAnnualDividend(40_000_000)
	if err != nil || sc.DividendRateBP != 400 {
		t.Errorf("rate = %d bp, err %v; want 400", sc.DividendRateBP, err)
	}
}
