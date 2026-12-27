package store

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Ch. 32 (#614, R-1f734f): the corrected Lancashire final_firms equals
// initial_firms less the firms its seeded steps absorb.
func TestMigration00162_LancashireFinalFirms(t *testing.T) {
	t.Parallel()
	seed, err := migrationsFS.ReadFile("migrations/00023_v1_ch32_seed.sql")
	if err != nil {
		t.Fatalf("read seed: %v", err)
	}
	fix, err := migrationsFS.ReadFile("migrations/00162_v1_ch32_lancashire_final_firms.sql")
	if err != nil {
		t.Fatalf("read fix: %v", err)
	}
	steps := regexp.MustCompile(`'5eed00000000000000321\d', '5eed000000000000003201', \d, (\d+),`)
	matches := steps.FindAllStringSubmatch(string(seed), -1)
	if len(matches) != 6 {
		t.Fatalf("want 6 Lancashire steps, got %d", len(matches))
	}
	remaining := 1000
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("firms_absorbed: %v", err)
		}
		remaining -= n
	}
	up, _, _ := strings.Cut(string(fix), "-- +goose Down")
	if want := "SET final_firms = " + strconv.Itoa(remaining); !strings.Contains(up, want) {
		t.Errorf("00162 up does not contain %q", want)
	}
}
