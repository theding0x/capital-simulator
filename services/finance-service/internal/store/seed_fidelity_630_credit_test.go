package store

import (
	"strings"
	"testing"
)

// #630: the Vol. III Ch. 28-33 seed corrections and their reversal.
func TestMigrations630CreditSeeds(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]struct{ up, down []string }{
		"00208_v3_ch28_seed_reattribution.sql": {
			up:   []string{"Ch. 29 reserve example", "Marx quotes in Ch. 27"},
			down: []string{"Illustrative bank of issue (reserve after the 1847 evidence)", "is not Marx''s"},
		},
		"00209_v3_ch29_seed_illustrative.sql": {
			up:   []string{"Illustrative bank (not Ch. 29 figures)", "Illustrative national bank (not Ch. 29 figures)"},
			down: []string{"name = 'Scottish Bank'", "name = 'Bank of England'"},
		},
		"00210_v3_ch31_seed_1857_relation.sql": {
			up:   []string{"SET source = 3", "5eed000000000000003102"},
			down: []string{"SET source = 2"},
		},
		"00211_v3_ch33_seed_drop_velocity_row.sql": {
			up:   []string{"DELETE FROM clearing_house_settlements", "5eed000000000000003301"},
			down: []string{"INSERT IGNORE INTO clearing_house_settlements", "900000,\n     100000,\n     100000"},
		},
	} {
		up, down := readMigration(t, name)
		for _, w := range want.up {
			if !strings.Contains(up, w) {
				t.Errorf("%s: Up must contain %q", name, w)
			}
		}
		for _, w := range want.down {
			if !strings.Contains(down, w) {
				t.Errorf("%s: Down must contain %q", name, w)
			}
		}
	}
}
