package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// A move dated before the latest distribution would change the parts while the
// distribution still showed the old forms.
func TestMemoryMoveCapitalPartRefusesBackdating(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	ic, err := m.CreateIndustrialCapital(ctx, circulation.IndustrialCapital{TotalPence: 500000, EconomyMode: circulation.EconomyMoney})
	if err != nil {
		t.Fatal(err)
	}
	part, err := m.RecordCapitalPart(ctx, ic.ID, circulation.CapitalPart{Pence: 500000, Stage: circulation.StageMoney})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(1871, 6, 1, 0, 0, 0, 0, time.UTC)
	mv, _, err := m.MoveCapitalPart(ctx, ic.ID, part.ID, 100000, circulation.StageProduction, now)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = m.MoveCapitalPart(ctx, ic.ID, mv.Moved.ID, 0, circulation.StageCommodity, now.AddDate(-1, 0, 0))
	if !errors.Is(err, circulation.ErrBackdatedMove) {
		t.Fatalf("err = %v, want ErrBackdatedMove", err)
	}
}
