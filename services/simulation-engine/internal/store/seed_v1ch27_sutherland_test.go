package store

import (
	"strings"
	"testing"
)

// Migration 00156 unlinks the Sutherland clearances from the England stage and
// removes the proletarian count the Ch. 27 text does not give.
func TestMigration00156SutherlandUnlink(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00156_v1_ch27_sutherland_unlink.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("no Down")
	}
	for _, w := range []string{"historical_stage_id = NULL", "new_proletarians = 0", "WHERE id = '5eed000000000000002703'"} {
		if !strings.Contains(up, w) {
			t.Errorf("Up lacks %q", w)
		}
	}
	if !strings.Contains(down, "WHERE id = '5eed000000000000002703'") {
		t.Error("Down must touch only the seeded event")
	}
}
