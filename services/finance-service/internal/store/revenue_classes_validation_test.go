package store

import (
	"context"
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/revenue"
)

// Stored rows obey the Ch. 52 invariants: wages carry no surplus-value.
func TestMemoryClassRecords_AreValidated(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	_, err := m.CreateClassIncomeSource(ctx, revenue.ClassIncomeSource{RevenueForm: "wages", SurplusValueComponentBP: 1})
	if !errors.Is(err, revenue.ErrWagesCarrySurplus) {
		t.Errorf("source err = %v, want ErrWagesCarrySurplus", err)
	}
	_, err = m.CreateClassTendency(ctx, revenue.ClassTendency{Direction: "sideways"})
	if !errors.Is(err, revenue.ErrUnknownTendencyDirection) {
		t.Errorf("tendency err = %v, want ErrUnknownTendencyDirection", err)
	}
}
