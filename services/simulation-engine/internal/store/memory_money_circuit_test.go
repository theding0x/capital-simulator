package store_test

// Vol. II Ch. 1 — negative-path tests for the money-circuit store guards.
//
// Guard 1 (ErrNoProductionPhase):  recording C′ after M—C without an
//   intervening P must be rejected.
// Guard 2 (ErrMagnitudeNotPreserved): recording P with a magnitude that
//   differs from the opening advance must be rejected.

import (
	"context"
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// newMoneyCircuitStore returns a fresh in-memory store for money-circuit tests.
func newMoneyCircuitStore(t *testing.T) *store.Memory {
	t.Helper()
	return store.NewMemory()
}

// openSpinningMillCircuit creates a MoneyCircuit whose advance is the Spinning
// Mill 1871 total: £372 MP + £50 wages = £422 = 42200p.
func openSpinningMillCircuit(t *testing.T, mem *store.Memory) circulation.MoneyCircuit {
	t.Helper()
	ctx := context.Background()
	mc, err := mem.CreateMoneyCircuit(ctx, circulation.MoneyCircuit{
		Advance: circulation.MoneyAdvance{Amount: 42200},
	})
	if err != nil {
		t.Fatalf("CreateMoneyCircuit: %v", err)
	}
	return mc
}

// advanceToPurchase records the M—C purchase phase on the given circuit.
func advanceToPurchase(t *testing.T, mem *store.Memory, id circulation.MoneyCircuitID) {
	t.Helper()
	ctx := context.Background()
	pp := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 3000},
	}
	if _, err := mem.RecordPurchase(ctx, id, pp); err != nil {
		t.Fatalf("RecordPurchase: %v", err)
	}
}

// TestRecordCommodity_ErrNoProductionPhase drives guard 1:
// attempting to record C′ immediately after M—C (skipping P) must return
// ErrNoProductionPhase (Vol. II Ch. 1, §I: surplus-value arises only in P).
func TestRecordCommodity_ErrNoProductionPhase(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()

	mc := openSpinningMillCircuit(t, mem)
	advanceToPurchase(t, mem, mc.ID)

	// Attempt to record C′ without an intervening P phase.
	// The circuit is at M-C; the next legal moment would be P, not C-prime.
	cc := circulation.CommodityCapital{
		ValueOriginal: 42200,
		ValueSurplus:  7800,
	}
	_, err := mem.RecordCommodity(ctx, mc.ID, cc)
	if !errors.Is(err, circulation.ErrNoProductionPhase) && !errors.Is(err, circulation.ErrInvalidPhaseTransition) {
		t.Fatalf("expected ErrNoProductionPhase or ErrInvalidPhaseTransition, got %v", err)
	}
}

// TestRecordProductive_ErrMagnitudeNotPreserved drives guard 2:
// recording P with c+v != opening advance must return ErrMagnitudeNotPreserved
// (Vol. II Ch. 1, §I: "M is the same capital-value as P, only it has a
// different mode of existence.").
func TestRecordProductive_ErrMagnitudeNotPreserved(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()

	mc := openSpinningMillCircuit(t, mem)
	advanceToPurchase(t, mem, mc.ID)

	// Productive state with c+v = 40000 ≠ 42200 advance.
	ps := circulation.ProductiveState{
		ConstantPence: 35000, // wrong: total 35000+5000=40000 ≠ 42200
		VariablePence: 5000,
	}
	_, err := mem.RecordProductive(ctx, mc.ID, ps)
	if !errors.Is(err, circulation.ErrMagnitudeNotPreserved) {
		t.Fatalf("expected ErrMagnitudeNotPreserved, got %v", err)
	}
}

// TestRecordProductive_HappyPath verifies the guards do not fire for a valid P
// recording (regression guard: the negative tests above must not block the
// well-formed path).
func TestRecordProductive_HappyPath(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()

	mc := openSpinningMillCircuit(t, mem)
	advanceToPurchase(t, mem, mc.ID)

	// c + v = 37200 + 5000 = 42200 == advance; magnitude preserved.
	ps := circulation.ProductiveState{
		ConstantPence: 37200,
		VariablePence: 5000,
	}
	updated, err := mem.RecordProductive(ctx, mc.ID, ps)
	if err != nil {
		t.Fatalf("RecordProductive valid: %v", err)
	}
	if updated.Moment != circulation.MomentP {
		t.Errorf("moment = %q, want %q", updated.Moment, circulation.MomentP)
	}
}

// TestRecordPurchase_ErrPurchaseNotEquivalent drives law L-MC3 (issue #522):
// a purchase whose legs total 50000p against a 42200p advance must be refused
// at M—C, and the circuit must remain at M.
func TestRecordPurchase_ErrPurchaseNotEquivalent(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()

	mc := openSpinningMillCircuit(t, mem)
	pp := circulation.PurchasePhase{
		// Illustrative: a 12800 wage bill is not Marx's (his is £50, or £64 in
		// the 100% variant); the weekly labour is his 3,000 hours (§I).
		LabourLeg: circulation.LabourLeg{Amount: 12800, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 3000},
	}
	_, err := mem.RecordPurchase(ctx, mc.ID, pp)
	if !errors.Is(err, circulation.ErrPurchaseNotEquivalent) {
		t.Fatalf("expected ErrPurchaseNotEquivalent, got %v", err)
	}
	got, err := mem.GetMoneyCircuit(ctx, mc.ID)
	if err != nil {
		t.Fatalf("GetMoneyCircuit: %v", err)
	}
	if got.Moment != circulation.MomentM || got.Purchase != nil {
		t.Fatalf("refused purchase mutated circuit: moment=%q purchase=%v", got.Moment, got.Purchase)
	}
}

// TestRecordProductive_ErrCompositionNotPreserved covers issue #526
// (R-3eebad): with M—C at £50 labour + £372 means, entering P as v = £372,
// c = £50 keeps c + v == M but contradicts the purchase. It must be refused
// and the circuit must stay at M—C.
func TestRecordProductive_ErrCompositionNotPreserved(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()

	mc := openSpinningMillCircuit(t, mem)
	advanceToPurchase(t, mem, mc.ID)

	ps := circulation.ProductiveState{ConstantPence: 5000, VariablePence: 37200}
	_, err := mem.RecordProductive(ctx, mc.ID, ps)
	if !errors.Is(err, circulation.ErrCompositionNotPreserved) {
		t.Fatalf("expected ErrCompositionNotPreserved, got %v", err)
	}
	got, err := mem.GetMoneyCircuit(ctx, mc.ID)
	if err != nil {
		t.Fatalf("GetMoneyCircuit: %v", err)
	}
	if got.Moment != circulation.MomentMC || got.Productive != nil {
		t.Fatalf("refused P mutated circuit: moment=%q productive=%v", got.Moment, got.Productive)
	}
}

// advanceToP records M—C and P (c = £372, v = £50) on the circuit.
func advanceToP(t *testing.T, mem *store.Memory, id circulation.MoneyCircuitID) {
	t.Helper()
	advanceToPurchase(t, mem, id)
	ps := circulation.ProductiveState{ConstantPence: 37200, VariablePence: 5000}
	if _, err := mem.RecordProductive(context.Background(), id, ps); err != nil {
		t.Fatalf("RecordProductive: %v", err)
	}
}

// TestRecordCommodity_CapitalValueNotCarried (#559, R-276921): C′ must carry
// P's c + v = £422 as its capital-value; a C′ claiming £500 of capital-value
// is refused and the circuit stays at P.
func TestRecordCommodity_CapitalValueNotCarried(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()
	mc := openSpinningMillCircuit(t, mem)
	advanceToP(t, mem, mc.ID)

	cc := circulation.CommodityCapital{ValueOriginal: 50000, ValueSurplus: 7800}
	if _, err := mem.RecordCommodity(ctx, mc.ID, cc); !errors.Is(err, circulation.ErrCapitalValueNotCarried) {
		t.Fatalf("expected ErrCapitalValueNotCarried, got %v", err)
	}
	got, err := mem.GetMoneyCircuit(ctx, mc.ID)
	if err != nil {
		t.Fatalf("GetMoneyCircuit: %v", err)
	}
	if got.Moment != circulation.MomentP || got.Commodity != nil {
		t.Errorf("rejected C′ moved the circuit: moment %q, commodity %+v", got.Moment, got.Commodity)
	}
}

// TestRecordRealisation_BoundedByValue (#559, R-276921): the Spinning Mill's
// £500 of yarn realises at most £500. A partial sale (§III, £372) is
// recorded and leaves the circuit at C′—M′; £600 is refused and the circuit
// stays at C′.
func TestRecordRealisation_BoundedByValue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	setup := func(t *testing.T) (*store.Memory, circulation.MoneyCircuitID) {
		mem := newMoneyCircuitStore(t)
		mc := openSpinningMillCircuit(t, mem)
		advanceToP(t, mem, mc.ID)
		if _, err := mem.RecordCommodity(ctx, mc.ID, circulation.CommodityCapital{ValueOriginal: 42200, ValueSurplus: 7800}); err != nil {
			t.Fatalf("RecordCommodity: %v", err)
		}
		return mem, mc.ID
	}

	t.Run("above value refused", func(t *testing.T) {
		t.Parallel()
		mem, id := setup(t)
		if _, err := mem.RecordRealisation(ctx, id, circulation.Realisation{RealisedPence: 60000}); !errors.Is(err, circulation.ErrRealisationExceedsValue) {
			t.Fatalf("expected ErrRealisationExceedsValue, got %v", err)
		}
		got, _ := mem.GetMoneyCircuit(ctx, id)
		if got.Moment != circulation.MomentCPrime || got.Realisation != nil {
			t.Errorf("rejected sale moved the circuit: moment %q", got.Moment)
		}
	})
	t.Run("partial sale recorded", func(t *testing.T) {
		t.Parallel()
		mem, id := setup(t)
		got, err := mem.RecordRealisation(ctx, id, circulation.Realisation{RealisedPence: 37200})
		if err != nil {
			t.Fatalf("partial sale: %v", err)
		}
		if got.Moment != circulation.MomentCMPrime {
			t.Errorf("moment = %q, want C-M-prime: a partial sale does not close the circuit", got.Moment)
		}
		if s := got.SurplusRealised(); s != 0 {
			t.Errorf("SurplusRealised = %d, want 0 until M′", s)
		}
		if u := got.UnrealisedPence(); u != 12800 {
			t.Errorf("UnrealisedPence = %d, want 12800", u)
		}
	})
	t.Run("whole C′ at value", func(t *testing.T) {
		t.Parallel()
		mem, id := setup(t)
		got, err := mem.RecordRealisation(ctx, id, circulation.Realisation{RealisedPence: 50000})
		if err != nil {
			t.Fatalf("full sale: %v", err)
		}
		if s := got.SurplusRealised(); s != got.Commodity.ValueSurplus {
			t.Errorf("SurplusRealised = %d, want s = %d", s, got.Commodity.ValueSurplus)
		}
	})
}

// TestMemoryRecordRealisation_PartialThenRemainder (R-3e7159): 7,440 lbs at
// £372, then the remaining 2,560 lbs (£128). The first sale leaves the circuit
// at C′—M′ with 12800 unrealised; the second accumulates to W(C′), closes the
// circuit at M′ and realises Marx's £78; a further sale is refused.
func TestMemoryRecordRealisation_PartialThenRemainder(t *testing.T) {
	t.Parallel()
	mem := newMoneyCircuitStore(t)
	ctx := context.Background()
	mc := openSpinningMillCircuit(t, mem)
	advanceToP(t, mem, mc.ID)
	if _, err := mem.RecordCommodity(ctx, mc.ID, circulation.CommodityCapital{ValueOriginal: 42200, ValueSurplus: 7800}); err != nil {
		t.Fatalf("RecordCommodity: %v", err)
	}
	got, err := mem.RecordRealisation(ctx, mc.ID, circulation.Realisation{RealisedPence: 37200})
	if err != nil {
		t.Fatalf("first sale: %v", err)
	}
	if got.Moment != circulation.MomentCMPrime || got.UnrealisedPence() != 12800 {
		t.Fatalf("after the first sale: moment %q, unrealised %d", got.Moment, got.UnrealisedPence())
	}
	got, err = mem.RecordRealisation(ctx, mc.ID, circulation.Realisation{RealisedPence: 12800})
	if err != nil {
		t.Fatalf("second sale: %v", err)
	}
	if got.Moment != circulation.MomentMPrime || got.Realisation.RealisedPence != 50000 {
		t.Fatalf("after the second sale: moment %q, realised %d", got.Moment, got.Realisation.RealisedPence)
	}
	if s := got.SurplusRealised(); s != 7800 {
		t.Errorf("SurplusRealised = %d, want 7800 (£78)", s)
	}
	_, err = mem.RecordRealisation(ctx, mc.ID, circulation.Realisation{RealisedPence: 1})
	if !errors.Is(err, circulation.ErrInvalidPhaseTransition) {
		t.Errorf("sale after M′ = %v, want ErrInvalidPhaseTransition", err)
	}
}
