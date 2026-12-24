package store_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Vol. II Ch. 3, L-CM1: the store, not the caller, decides how much of C′ a
// tranche realises and whether the circuit may close.

func createSpinningMill1871(t *testing.T, st *store.Memory, mode circulation.ReproductionMode) circulation.CommodityCircuit {
	t.Helper()
	cc, err := st.CreateCommodityCircuit(context.Background(), circulation.CommodityCircuit{
		Initial: circulation.OpeningCommodityCapital{
			ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 10000,
		},
		Mode: mode,
	})
	if err != nil {
		t.Fatalf("CreateCommodityCircuit: %v", err)
	}
	return cc
}

// TestMemory_RecordPartialSale_RecomputesDecomposition ignores a
// caller-supplied decomposition: the s-share of 7,440 lbs is the value fixed
// in P (£58.04), not whatever the caller claims.
func TestMemory_RecordPartialSale_RecomputesDecomposition(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := store.NewMemory()
	cc := createSpinningMill1871(t, st, circulation.ReproductionSimple)

	sale, err := st.RecordPartialSale(ctx, cc.ID, circulation.SuccessivePartialSale{
		Quantity:      7440,
		RealisedPence: 37200,
		Decomposition: circulation.ValueComposition{SurplusShare: 37200},
	})
	if err != nil {
		t.Fatalf("RecordPartialSale: %v", err)
	}
	want := circulation.ValueComposition{ConstantShare: 27676, VariableShare: 3720, SurplusShare: 5804}
	if sale.Decomposition != want {
		t.Errorf("decomposition = %+v, want %+v", sale.Decomposition, want)
	}
}

// TestMemory_RecordPartialSale_CannotOversell races twenty 1,000-lb tranches
// against a 10,000-lb C′: exactly ten succeed, and the value they realise is
// W(C′), never more.
func TestMemory_RecordPartialSale_CannotOversell(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := store.NewMemory()
	cc := createSpinningMill1871(t, st, circulation.ReproductionSimple)

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		ok, over int
	)
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := st.RecordPartialSale(ctx, cc.ID, circulation.SuccessivePartialSale{Quantity: 1000, RealisedPence: 5000})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, circulation.ErrSaleExceedsCommodityCapital):
				over++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()
	if ok != 10 || over != 10 {
		t.Errorf("accepted %d, refused %d; want 10 and 10", ok, over)
	}
	got, err := st.GetCommodityCircuit(ctx, cc.ID)
	if err != nil {
		t.Fatalf("GetCommodityCircuit: %v", err)
	}
	r := got.Realisation()
	if r.QuantitySold != 10000 || r.ValueRealisedPence != got.Initial.Total() || !r.WhollyRealised {
		t.Errorf("realisation = %+v, want 10000 lbs realising W(C′) = %d", r, got.Initial.Total())
	}
}

// TestMemory_CloseCommodityCircuit_RequiresRealisation refuses to close the
// Spinning Mill before its C′ is sold, then closes it once Marx's three
// tranches have realised W(C′).
func TestMemory_CloseCommodityCircuit_RequiresRealisation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := store.NewMemory()
	cc := createSpinningMill1871(t, st, circulation.ReproductionSimple)
	terminal := circulation.CommodityAugmented{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 10000}

	if _, err := st.CloseCommodityCircuit(ctx, cc.ID, terminal); !errors.Is(err, circulation.ErrCommodityCapitalUnrealised) {
		t.Fatalf("unsold close: err = %v, want ErrCommodityCapitalUnrealised", err)
	}
	for _, s := range []circulation.SuccessivePartialSale{
		{Quantity: 7440, RealisedPence: 37200},
		{Quantity: 1000, RealisedPence: 5000},
		{Quantity: 1560, RealisedPence: 7800},
	} {
		if _, err := st.RecordPartialSale(ctx, cc.ID, s); err != nil {
			t.Fatalf("RecordPartialSale(%d): %v", s.Quantity, err)
		}
	}
	if _, err := st.CloseCommodityCircuit(ctx, cc.ID, circulation.CommodityAugmented{ConstantPence: 44076, VariablePence: 5924, SurplusPence: 9241, LivingLabourMinutes: 363960}); !errors.Is(err, circulation.ErrTerminalModeMismatch) {
		t.Fatalf("enlarged simple close: err = %v, want ErrTerminalModeMismatch", err)
	}
	closed, err := st.CloseCommodityCircuit(ctx, cc.ID, terminal)
	if err != nil {
		t.Fatalf("CloseCommodityCircuit: %v", err)
	}
	if closed.Terminal == nil || closed.Terminal.ClosedAt.IsZero() {
		t.Fatalf("terminal = %+v, want a stamped terminal record", closed.Terminal)
	}
	if r := closed.Realisation(); r.RealisedMoneyPence != closed.Initial.Total() {
		t.Errorf("realised money = %d, want W(C′) = %d", r.RealisedMoneyPence, closed.Initial.Total())
	}
	if _, err := st.CloseCommodityCircuit(ctx, "missing", terminal); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("missing close: err = %v, want ErrNotFound", err)
	}
}

// TestMemory_LinkMPSource_ProducerMustExist (#559, R-39f5a6): "for
// SourceProducerCircuit, SourceCommodityCircuitID must reference an existing
// circuit"; a refused link leaves the circuit's sources unchanged.
func TestMemory_LinkMPSource_ProducerMustExist(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := store.NewMemory()
	mill, err := m.CreateCommodityCircuit(ctx, circulation.CommodityCircuit{
		Initial: circulation.OpeningCommodityCapital{ConstantPence: 37200, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 10000},
		Mode:    circulation.ReproductionExtended,
	})
	if err != nil {
		t.Fatalf("create mill: %v", err)
	}
	colliery, err := m.CreateCommodityCircuit(ctx, circulation.CommodityCircuit{
		Initial: circulation.OpeningCommodityCapital{ConstantPence: 10000, VariablePence: 5000, SurplusPence: 7800, LivingLabourMinutes: 307200, PoundsTotal: 1000},
		Mode:    circulation.ReproductionSimple,
	})
	if err != nil {
		t.Fatalf("create colliery: %v", err)
	}
	producer := func(id circulation.CommodityCircuitID, extra circulation.Pence) circulation.MeansOfProductionSource {
		return circulation.MeansOfProductionSource{SourceKind: circulation.SourceProducerCircuit, SourceCommodityCircuitID: string(id), AdditionalMeansPence: extra}
	}
	if _, err := m.LinkMPSource(ctx, mill.ID, producer("5eed00000000000000ffffff", 0)); !errors.Is(err, circulation.ErrUnsourcedMeansOfProduction) {
		t.Errorf("dangling: got %v, want ErrUnsourcedMeansOfProduction", err)
	}
	if _, err := m.LinkMPSource(ctx, mill.ID, producer(mill.ID, 0)); !errors.Is(err, circulation.ErrUnsourcedMeansOfProduction) {
		t.Errorf("self: got %v, want ErrUnsourcedMeansOfProduction", err)
	}
	if _, err := m.LinkMPSource(ctx, mill.ID, producer(colliery.ID, 7801)); !errors.Is(err, circulation.ErrMaterialExceedsSurplusProduct) {
		t.Errorf("beyond s: got %v, want ErrMaterialExceedsSurplusProduct", err)
	}
	got, err := m.GetCommodityCircuit(ctx, mill.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.MPSources) != 0 {
		t.Errorf("refused links were recorded: %+v", got.MPSources)
	}
	linked, err := m.LinkMPSource(ctx, mill.ID, producer(colliery.ID, 7800))
	if err != nil {
		t.Fatalf("link colliery: %v", err)
	}
	if linked.AdditionalMeansPence != 7800 || linked.CommodityCircuitID != mill.ID {
		t.Errorf("linked = %+v", linked)
	}
}
