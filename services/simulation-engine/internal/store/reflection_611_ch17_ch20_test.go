package store

import (
	"context"
	"testing"

	val "github.com/theding0x/capital-simulator/services/simulation-engine/internal/valorisation"
)

// The seeded Ch. 17 records hold Marx's figures: a capital of £5,000 with
// £1,000 of surplus-value, at 240 pence (migration 00135).
func TestMemorySeedSurplusCirculationMarxFigures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	sc, err := m.GetSurplusCirculation(ctx, "5eed0000000000001701")
	if err != nil {
		t.Fatal(err)
	}
	if err := sc.Validate(); err != nil {
		t.Fatal(err)
	}
	agg, err := m.SnapshotAggregate(ctx, "1871")
	if err != nil {
		t.Fatal(err)
	}
	if sc.TotalSurplusPence != 240_000 || agg.TotalAdvancedPence != 1_200_000 ||
		agg.TotalAnnualOutputPence != 1_440_000 || agg.TotalAnnualSurplusPence != 240_000 {
		t.Fatalf("got surplus %d, aggregate %+v", sc.TotalSurplusPence, agg)
	}
}

// The social aggregate takes its surplus-value from the Ch. 16 records:
// Capitals A and B each produce £5,000 a year. A row created only to hold the
// department shares must not hide the total.
func TestMemoryAggregateSurplusFromAnnualRates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	for _, c := range []struct{ pence, annualBP int64 }{{120_000, 100_000}, {1_200_000, 10_000}} {
		a, err := m.CreateAdvance(ctx, val.VariableCapitalAdvance{
			IndustrialCapitalID: "ch16", Pence: val.Pence(c.pence),
			TurnoverPeriodMinutes: 50_400, TurnoversPerYearBasisPoints: 100_000,
		})
		if err != nil {
			t.Fatal(err)
		}
		// Recording the same advance twice counts it once.
		for range 2 {
			if _, err := m.RecordAnnualRate(ctx, val.AnnualSurplusRate{
				VariableCapitalAdvanceID: a.ID, Period: "Year A", AnnualBasisPoints: c.annualBP,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := m.UpsertAggregateShares(ctx, "Year A", 6000, 4000); err != nil {
		t.Fatal(err)
	}
	agg, err := m.SnapshotAggregate(ctx, "Year A")
	if err != nil {
		t.Fatal(err)
	}
	if agg.TotalAnnualSurplusPence != 2_400_000 || agg.DepartmentIShareBP != 6000 {
		t.Fatalf("got %+v", agg)
	}
}
