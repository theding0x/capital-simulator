package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// Migrations 00024–00025 (#526, R-f03bc3): one DDL statement, then a seed
// fix that closes the relations the seeded improvements replaced.
func TestMigrations00024to00025_Ch14Supersession(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00024_v2_ch14_relation_superseded_at.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok || !strings.Contains(up, "ALTER TABLE distance_lag_relations ADD COLUMN superseded_at DATETIME(6) NULL;") ||
		strings.Count(up, "ALTER TABLE") != 1 || strings.Count(down, "DROP COLUMN") != 1 {
		t.Error("00024: want one ADD COLUMN superseded_at up and one DROP COLUMN down")
	}

	raw, err = migrationsFS.ReadFile("migrations/00025_v2_ch14_seed_supersession.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok = strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("00025 has no Down")
	}
	for _, want := range []string{
		"SET superseded_at = '1870-01-01 00:00:00.000000'",
		"WHERE id = '5eed000000000000001404'",
		"AND lag_minutes_per_km = 58 AND superseded_at IS NULL",
		"SET superseded_at = '1876-01-01 00:00:00.000000'",
		"WHERE id = '5eed000000000000001403'",
		"AND lag_minutes_per_km = 3 AND superseded_at IS NULL",
		"'5eed000000000000001418', 'london-manchester', 320000, 0, '1876-01-01 00:00:00.000000'",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("00025 Up missing %q", want)
		}
	}
	for _, want := range []string{
		"WHERE id = '5eed000000000000001418' AND superseded_at IS NULL;",
		"WHERE id = '5eed000000000000001403'\n      AND superseded_at = '1876-01-01 00:00:00.000000'",
		"WHERE id = '5eed000000000000001404'\n      AND superseded_at = '1870-01-01 00:00:00.000000'",
		"AND id <> '5eed000000000000001405'",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("00025 Down missing guard %q", want)
		}
	}
	if strings.Count(down, "DELETE") != 1 {
		t.Error("00025 Down must delete only the seeded row")
	}
}

func TestMemory_ApplyCirculationSpeedImprovement(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	rel, err := m.CreateDistanceLagRelation(ctx, circulation.DistanceLagRelation{MarketID: "london-bombay", DistanceMeters: 9_000_000, LagMinutesPerKm: 58})
	if err != nil {
		t.Fatal(err)
	}
	at := rel.CreatedAt.Add(time.Hour)
	imp := circulation.CirculationSpeedImprovement{MarketID: "london-bombay", OldLagMinutesPerKm: 58, NewLagMinutesPerKm: 1, Reason: circulation.ReasonTelegraph, EffectiveAt: at}
	applied, err := m.ApplyCirculationSpeedImprovement(ctx, imp)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if applied.Improvement.ID.IsZero() || len(applied.Created) != 1 || len(applied.Superseded) != 1 {
		t.Fatalf("applied = %+v", applied)
	}
	old, err := m.GetDistanceLagRelation(ctx, rel.ID)
	if err != nil || old.SupersededAt == nil || !old.SupersededAt.Equal(at) {
		t.Errorf("old relation not closed: %+v, %v", old, err)
	}
	next, err := m.GetDistanceLagRelation(ctx, applied.Created[0].ID)
	if err != nil || next.LagMinutesPerKm != 1 || next.SupersededAt != nil {
		t.Errorf("new relation = %+v, %v", next, err)
	}
	list, _ := m.ListCirculationSpeedImprovements(ctx, "london-bombay")
	if len(list) != 1 {
		t.Errorf("improvements = %d, want 1", len(list))
	}

	// The same old rate again now matches nothing open at 58: refused, and
	// nothing is recorded.
	if _, err := m.ApplyCirculationSpeedImprovement(ctx, imp); !errors.Is(err, circulation.ErrSpeedImprovementMismatch) {
		t.Errorf("second apply: err = %v", err)
	}
	list, _ = m.ListCirculationSpeedImprovements(ctx, "london-bombay")
	if len(list) != 1 {
		t.Errorf("a refused improvement was recorded: %d", len(list))
	}
	rels, _ := m.ListDistanceLagRelations(ctx)
	if len(rels) != 2 {
		t.Errorf("relations = %d, want the old row kept and one new", len(rels))
	}
}

// Ch. 5, cited by the Ch. 14 spec: circulation time cannot raise the annual rate of
// surplus-value, so the store refuses such a record instead of persisting it
// with a zero penalty (#559, R-fd8472).
func TestMemory_CreateAnnualSurplusPenalty_RefusesCirculationRaisingRate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	bad := circulation.AnnualSurplusPenalty{
		IndustrialCapitalID:         "5eed000000000000001414",
		Period:                      "1850",
		IdealAnnualRateBasisPoints:  5000,
		ActualAnnualRateBasisPoints: 7000,
	}
	if _, err := m.CreateAnnualSurplusPenalty(ctx, bad); !errors.Is(err, circulation.ErrInvalidAnnualSurplusPenalty) {
		t.Fatalf("CreateAnnualSurplusPenalty = %v, want ErrInvalidAnnualSurplusPenalty", err)
	}
	if _, err := m.GetAnnualSurplusPenalty(ctx, bad.IndustrialCapitalID, bad.Period); !errors.Is(err, ErrNotFound) {
		t.Fatalf("refused record was stored: Get = %v, want ErrNotFound", err)
	}

	ok := bad
	ok.ActualAnnualRateBasisPoints = 2500
	got, err := m.CreateAnnualSurplusPenalty(ctx, ok)
	if err != nil {
		t.Fatalf("CreateAnnualSurplusPenalty(valid): %v", err)
	}
	if got.PenaltyBasisPoints != 2500 {
		t.Fatalf("PenaltyBasisPoints = %d, want 2500", got.PenaltyBasisPoints)
	}
}
