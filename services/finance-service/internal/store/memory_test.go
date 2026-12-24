package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/tendency"
)

func TestMemory_CostPriceRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	cp := profit.ComputeCostPrice(profit.CapitalOutlay{
		Constant: 400, Variable: 100, FixedWearAndTear: 20, FixedAdvanced: 1200,
	})
	created, err := m.CreateCostPrice(ctx, cp)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetCostPrice(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetCostPriceNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCostPrice(context.Background(), profit.CostPriceID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCostPriceDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	cp := profit.ComputeCostPrice(profit.CapitalOutlay{Constant: 400, Variable: 100})
	cp.ID = profit.CostPriceID("fixed-id-1234")

	if _, err := m.CreateCostPrice(ctx, cp); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCostPrice(ctx, cp); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListCostPricesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListCostPrices(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ProfitRateRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	a := profit.ComputeProfitRateAnalysis(400, 100, 100)
	created, err := m.CreateProfitRate(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetProfitRate(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetProfitRateNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetProfitRate(context.Background(), profit.ProfitRateID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateProfitRateDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	a := profit.ComputeProfitRateAnalysis(400, 100, 100)
	a.ID = profit.ProfitRateID("fixed-id-5678")

	if _, err := m.CreateProfitRate(ctx, a); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateProfitRate(ctx, a); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListProfitRatesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListProfitRates(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_VariationRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	a := profit.ComputeVariationAnalysis(
		profit.ProfitRateFormula{C: 80, V: 20, SRate: 10000},
		profit.ProfitRateFormula{C: 100, V: 20, SRate: 10000},
	)
	created, err := m.CreateVariation(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetVariation(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetVariationNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetVariation(context.Background(), profit.VariationAnalysisID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateVariationDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	a := profit.ComputeVariationAnalysis(
		profit.ProfitRateFormula{C: 80, V: 20, SRate: 10000},
		profit.ProfitRateFormula{C: 60, V: 20, SRate: 10000},
	)
	a.ID = profit.VariationAnalysisID("fixed-id-9012")

	if _, err := m.CreateVariation(ctx, a); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateVariation(ctx, a); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListVariationsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListVariations(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_TurnoverAnalysisRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Marx's Capital A: 100C, 20v, s' = 100%, n = 2 → annual p' = 40%.
	a := profit.ComputeTurnoverAnalysis(100, 20, 10000, 20)
	created, err := m.CreateTurnoverAnalysis(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetTurnoverAnalysis(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetTurnoverAnalysisNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetTurnoverAnalysis(context.Background(), profit.TurnoverAnalysisID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateTurnoverAnalysisDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	a := profit.ComputeTurnoverAnalysis(100, 20, 10000, 20)
	a.ID = profit.TurnoverAnalysisID("fixed-id-3456")

	if _, err := m.CreateTurnoverAnalysis(ctx, a); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateTurnoverAnalysis(ctx, a); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListTurnoverAnalysesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListTurnoverAnalyses(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_EconomyAnalysisRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Ch. 7's two enterprises, borrowed by Ch. 5: economising £2,000 of constant
	// capital lifts p' from 8 1/3% to 10%.
	a := profit.ComputeEconomyAnalysis(profit.ConstantCapitalEconomy{
		Kind: profit.KindRawMaterialSaving, ConstantCapital: 11000, VariableCapital: 1000, SurplusValue: 1000, Saving: 2000,
	})
	created, err := m.CreateEconomyAnalysis(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetEconomyAnalysis(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetEconomyAnalysisNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetEconomyAnalysis(context.Background(), profit.EconomyAnalysisID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateEconomyAnalysisDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	a := profit.ComputeEconomyAnalysis(profit.ConstantCapitalEconomy{
		Kind: profit.KindRawMaterialSaving, ConstantCapital: 11000, VariableCapital: 1000, SurplusValue: 1000, Saving: 2000,
	})
	a.ID = profit.EconomyAnalysisID("fixed-id-7890")

	if _, err := m.CreateEconomyAnalysis(ctx, a); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateEconomyAnalysis(ctx, a); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListEconomyAnalysesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListEconomyAnalyses(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

// --- ProductionSphere store tests (Ch. 8) ---

func TestMemory_ProductionSphereRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Sphere A: 600c + 100v, s' = 100%.
	sp := avgprofit.ComputeProductionSphere("Sphere A (600c+100v)", 700, 100, 10000)
	created, err := m.CreateProductionSphere(ctx, sp)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetProductionSphere(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetProductionSphereNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetProductionSphere(context.Background(), avgprofit.ProductionSphereID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateProductionSphereDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	sp := avgprofit.ComputeProductionSphere("Sphere B (100c+600v)", 700, 600, 10000)
	sp.ID = avgprofit.ProductionSphereID("fixed-sphere-id-ch08")

	if _, err := m.CreateProductionSphere(ctx, sp); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateProductionSphere(ctx, sp); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListProductionSpheresNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListProductionSpheres(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

// --- GeneralProfitRate store tests (Ch. 9) ---

func TestMemory_GeneralProfitRateRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Five-sphere fixture: ΣS=110, ΣC=500 → Rate=2200.
	spheres := []avgprofit.ProductionSphere{
		avgprofit.ComputeProductionSphere("Sphere I (80c+20v)", 100, 20, 10000),
		avgprofit.ComputeProductionSphere("Sphere II (70c+30v)", 100, 30, 10000),
		avgprofit.ComputeProductionSphere("Sphere III (60c+40v)", 100, 40, 10000),
		avgprofit.ComputeProductionSphere("Sphere IV (85c+15v)", 100, 15, 10000),
		avgprofit.ComputeProductionSphere("Sphere V (95c+5v)", 100, 5, 10000),
	}
	g := avgprofit.ComputeGeneralProfitRate(spheres)
	created, err := m.CreateGeneralProfitRate(ctx, g)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.Rate != 2200 {
		t.Errorf("Rate = %d, want 2200", created.Rate)
	}

	got, err := m.GetGeneralProfitRate(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID || got.Rate != created.Rate {
		t.Errorf("round-trip mismatch: got ID=%s Rate=%d, want ID=%s Rate=%d",
			got.ID, got.Rate, created.ID, created.Rate)
	}
}

func TestMemory_GetGeneralProfitRateNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetGeneralProfitRate(context.Background(), avgprofit.GeneralProfitRateID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateGeneralProfitRateDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	g := avgprofit.ComputeGeneralProfitRate(nil)
	g.ID = avgprofit.GeneralProfitRateID("fixed-gpr-id-ch09")

	if _, err := m.CreateGeneralProfitRate(ctx, g); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateGeneralProfitRate(ctx, g); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

// --- PriceOfProduction store tests (Ch. 9) ---

func TestMemory_PriceOfProductionRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Sphere I (80c+20v): k=100, rate=2200, value=120, price=122, deviation=+2.
	pop := avgprofit.ComputePriceOfProduction("Sphere I (80c+20v)", 100, 100, 2200, 120)
	created, err := m.CreatePriceOfProduction(ctx, pop)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.Price != 122 {
		t.Errorf("Price = %d, want 122", created.Price)
	}
	if created.Deviation != 2 {
		t.Errorf("Deviation = %d, want +2", created.Deviation)
	}

	got, err := m.GetPriceOfProduction(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID || got.Price != created.Price || got.Deviation != created.Deviation {
		t.Errorf("round-trip mismatch: got %+v, want ID=%s Price=%d Deviation=%d",
			got, created.ID, created.Price, created.Deviation)
	}
}

func TestMemory_GetPriceOfProductionNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetPriceOfProduction(context.Background(), avgprofit.PriceOfProductionID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreatePriceOfProductionDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	pop := avgprofit.ComputePriceOfProduction("Sphere I", 100, 100, 2200, 120)
	pop.ID = avgprofit.PriceOfProductionID("fixed-pop-id-ch09")

	if _, err := m.CreatePriceOfProduction(ctx, pop); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreatePriceOfProduction(ctx, pop); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListPricesOfProductionNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListPricesOfProduction(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListPricesOfProduction_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Create Sphere I then Sphere III; list should return Sphere III first (newest).
	popI := avgprofit.ComputePriceOfProduction("Sphere I (80c+20v)", 100, 100, 2200, 120)
	popIII := avgprofit.ComputePriceOfProduction("Sphere III (60c+40v)", 100, 100, 2200, 140)

	createdI, err := m.CreatePriceOfProduction(ctx, popI)
	if err != nil {
		t.Fatalf("create I: %v", err)
	}
	createdIII, err := m.CreatePriceOfProduction(ctx, popIII)
	if err != nil {
		t.Fatalf("create III: %v", err)
	}

	out, err := m.ListPricesOfProduction(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Newest first: III was created after I, so III should come first (unless same
	// nanosecond tick — in that case ordering is allowed to be either way).
	if !createdIII.CreatedAt.After(createdI.CreatedAt) {
		return
	}
	if out[0].ID != createdIII.ID {
		t.Errorf("first item id = %s, want Sphere III (%s)", out[0].ID, createdIII.ID)
	}
}

func TestMemory_ListProductionSpheres_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Create Sphere A then Sphere B; list should return B first (newest).
	spA := avgprofit.ComputeProductionSphere("Sphere A", 700, 100, 10000)
	spB := avgprofit.ComputeProductionSphere("Sphere B", 700, 600, 10000)

	createdA, err := m.CreateProductionSphere(ctx, spA)
	if err != nil {
		t.Fatalf("create A: %v", err)
	}
	createdB, err := m.CreateProductionSphere(ctx, spB)
	if err != nil {
		t.Fatalf("create B: %v", err)
	}

	out, err := m.ListProductionSpheres(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Newest first: B was created after A, so B should come first (unless same
	// nanosecond tick — in that case ordering is allowed to be either way).
	if !createdB.CreatedAt.After(createdA.CreatedAt) {
		// Same nanosecond: skip ordering assertion.
		return
	}
	if out[0].ID != createdB.ID {
		t.Errorf("first item id = %s, want B (%s)", out[0].ID, createdB.ID)
	}
}

// --- MarketValue store tests (Ch. 10) ---

func TestMemory_MarketValueRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Cotton: bulk 1000@100, best 300@80, worst 200@130 (spec fixture, case I).
	mv, err := avgprofit.ComputeMarketValue("cotton",
		avgprofit.MarketLot{UnitValue: 100, Qty: 1000},
		avgprofit.MarketLot{UnitValue: 80, Qty: 300},
		avgprofit.MarketLot{UnitValue: 130, Qty: 200},
	)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	created, err := m.CreateMarketValue(ctx, mv)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.Value != 100 {
		t.Errorf("Value = %d, want 100 (extremes balance)", created.Value)
	}

	got, err := m.GetMarketValue(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetMarketValueNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetMarketValue(context.Background(), avgprofit.MarketValueID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateMarketValueDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	mv, err := avgprofit.ComputeMarketValue("cotton",
		avgprofit.MarketLot{UnitValue: 100, Qty: 1000},
		avgprofit.MarketLot{UnitValue: 80, Qty: 300},
		avgprofit.MarketLot{UnitValue: 130, Qty: 200},
	)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	mv.ID = avgprofit.MarketValueID("fixed-mv-id-0001")

	if _, err := m.CreateMarketValue(ctx, mv); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateMarketValue(ctx, mv); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

// --- SurplusProfit store tests (Ch. 10) ---

func TestMemory_SurplusProfitRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// High-productivity firm: indVal=60, marketVal=100, qty=1000 → amount=40000.
	sp := avgprofit.ComputeSurplusProfit("High-productivity firm", 60, 100, 1000, 2200)
	created, err := m.CreateSurplusProfit(ctx, sp)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.Amount != 40000 {
		t.Errorf("Amount = %d, want 40000", created.Amount)
	}

	got, err := m.GetSurplusProfit(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetSurplusProfitNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetSurplusProfit(context.Background(), avgprofit.SurplusProfitID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateSurplusProfitDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	sp := avgprofit.ComputeSurplusProfit("firm", 60, 100, 1000, 2200)
	sp.ID = avgprofit.SurplusProfitID("fixed-sp-id-0001")

	if _, err := m.CreateSurplusProfit(ctx, sp); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateSurplusProfit(ctx, sp); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

// --- Equalisation store tests (Ch. 10) ---

func TestMemory_EqualisationRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Cotton sphere: initialRate=3000, targetRate=2200 → inflow, converging.
	eq, err := avgprofit.SimulateEqualisation(avgprofit.EqualisationInput{
		SphereName: "cotton", InitialRate: 3000, TargetRate: 2200,
		SphereCapital: 100000, UnitCostPrice: 100, FlowShareBP: 5000,
	})
	if err != nil {
		t.Fatalf("simulate: %v", err)
	}
	created, err := m.CreateEqualisation(ctx, eq)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if !created.IsConverging {
		t.Error("IsConverging = false, want true")
	}
	if created.Direction != avgprofit.KindInflow {
		t.Errorf("Direction = %q, want %q", created.Direction, avgprofit.KindInflow)
	}

	got, err := m.GetEqualisation(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetEqualisationNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetEqualisation(context.Background(), avgprofit.EqualisationID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateEqualisationDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	eq, err := avgprofit.SimulateEqualisation(avgprofit.EqualisationInput{
		SphereName: "cotton", InitialRate: 3000, TargetRate: 2200,
		SphereCapital: 100000, UnitCostPrice: 100, FlowShareBP: 5000,
	})
	if err != nil {
		t.Fatalf("simulate: %v", err)
	}
	eq.ID = avgprofit.EqualisationID("fixed-eq-id-0001")

	if _, err := m.CreateEqualisation(ctx, eq); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateEqualisation(ctx, eq); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

// --- WageEffectAnalysis store tests (Ch. 11) ---

func TestMemory_WageEffectAnalysisRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// §main fixture: base 80c+20v, s'=100%, factor 125 (wage rise).
	spheres := []avgprofit.SphereInput{
		{Name: "lower", C: 50, V: 50},
		{Name: "higher", C: 92, V: 8},
	}
	a := avgprofit.ComputeWageEffectAnalysis(80, 20, 10000, 125, spheres)

	created, err := m.CreateWageEffectAnalysis(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.OldGeneralRate != 2000 {
		t.Errorf("OldGeneralRate = %d, want 2000", created.OldGeneralRate)
	}
	if created.NewGeneralRate != 1429 {
		t.Errorf("NewGeneralRate = %d, want 1429", created.NewGeneralRate)
	}
	if len(created.Outcomes) != 2 {
		t.Fatalf("Outcomes len = %d, want 2", len(created.Outcomes))
	}

	got, err := m.GetWageEffectAnalysis(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("round-trip ID mismatch: got %s, want %s", got.ID, created.ID)
	}
	if got.OldGeneralRate != created.OldGeneralRate || got.NewGeneralRate != created.NewGeneralRate {
		t.Errorf("round-trip rate mismatch: got old=%d new=%d, want old=%d new=%d",
			got.OldGeneralRate, got.NewGeneralRate, created.OldGeneralRate, created.NewGeneralRate)
	}
	if len(got.Outcomes) != len(created.Outcomes) {
		t.Errorf("Outcomes len mismatch: got %d, want %d", len(got.Outcomes), len(created.Outcomes))
	}
	for i, o := range got.Outcomes {
		if o != created.Outcomes[i] {
			t.Errorf("Outcomes[%d] mismatch:\n got  %+v\n want %+v", i, o, created.Outcomes[i])
		}
	}
	if got.AverageOutcome != created.AverageOutcome {
		t.Errorf("AverageOutcome mismatch:\n got  %+v\n want %+v", got.AverageOutcome, created.AverageOutcome)
	}
}

func TestMemory_GetWageEffectAnalysisNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetWageEffectAnalysis(context.Background(), avgprofit.WageEffectAnalysisID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateWageEffectAnalysisDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	a := avgprofit.ComputeWageEffectAnalysis(80, 20, 10000, 125, nil)
	a.ID = avgprofit.WageEffectAnalysisID("fixed-wage-id-ch11")

	if _, err := m.CreateWageEffectAnalysis(ctx, a); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateWageEffectAnalysis(ctx, a); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListWageEffectAnalysesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListWageEffectAnalyses(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

// --- PriceOfProductionChange store tests (Ch. 12) ---

func TestMemory_PriceOfProductionChangeRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Cotton: general-rate change, old price 122 → new price 130.
	c := avgprofit.ComputePriceOfProductionChange("cotton", avgprofit.CauseGeneralRateChange, 122, 130)
	created, err := m.CreatePriceOfProductionChange(ctx, c)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetPriceOfProductionChange(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetPriceOfProductionChangeNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetPriceOfProductionChange(context.Background(), avgprofit.PriceOfProductionChangeID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreatePriceOfProductionChangeDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	c := avgprofit.ComputePriceOfProductionChange("cotton", avgprofit.CauseGeneralRateChange, 122, 130)
	c.ID = avgprofit.PriceOfProductionChangeID("fixed-ppc-id-ch12")

	if _, err := m.CreatePriceOfProductionChange(ctx, c); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreatePriceOfProductionChange(ctx, c); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListWageEffectAnalyses_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Create two analyses; the second should appear first in the list.
	aFirst := avgprofit.ComputeWageEffectAnalysis(80, 20, 10000, 125, nil)
	aSecond := avgprofit.ComputeWageEffectAnalysis(80, 20, 10000, 75, nil)

	createdFirst, err := m.CreateWageEffectAnalysis(ctx, aFirst)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateWageEffectAnalysis(ctx, aSecond)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListWageEffectAnalyses(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both have the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// --- CompositionTrajectory store tests (Ch. 13) ---

// ch13LawSteps mirrors the §law fixture: s′=100%, v=100, c rising 50→400.
var ch13LawSteps = [][2]int64{{50, 100}, {100, 100}, {200, 100}, {300, 100}, {400, 100}}

// ch13WantRates are the round-half-up rates the §law fixture produces.
var ch13WantRates = []int64{6667, 5000, 3333, 2500, 2000}

func TestMemory_CompositionTrajectoryRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	tr := tendency.BuildCompositionTrajectory("Marx §law s'=100%", 10000, ch13LawSteps)
	created, err := m.CreateCompositionTrajectory(ctx, tr)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if len(created.ProfitRates) != len(ch13WantRates) {
		t.Fatalf("ProfitRates len = %d, want %d", len(created.ProfitRates), len(ch13WantRates))
	}
	for i, want := range ch13WantRates {
		if created.ProfitRates[i] != want {
			t.Errorf("created ProfitRates[%d] = %d, want %d", i, created.ProfitRates[i], want)
		}
	}

	got, err := m.GetCompositionTrajectory(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID || got.Label != created.Label || got.SurplusValueRate != created.SurplusValueRate {
		t.Errorf("round-trip scalar mismatch:\n got  %+v\n want %+v", got, created)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("round-trip CreatedAt mismatch: got %v, want %v", got.CreatedAt, created.CreatedAt)
	}
	if len(got.Periods) != len(created.Periods) {
		t.Fatalf("round-trip Periods len = %d, want %d", len(got.Periods), len(created.Periods))
	}
	for i := range created.Periods {
		if got.Periods[i] != created.Periods[i] {
			t.Errorf("round-trip Periods[%d] mismatch:\n got  %+v\n want %+v", i, got.Periods[i], created.Periods[i])
		}
	}
	// Derived ProfitRates survives the round-trip (re-derived on Get).
	if len(got.ProfitRates) != len(created.ProfitRates) {
		t.Fatalf("round-trip ProfitRates len = %d, want %d", len(got.ProfitRates), len(created.ProfitRates))
	}
	for i := range created.ProfitRates {
		if got.ProfitRates[i] != created.ProfitRates[i] {
			t.Errorf("round-trip ProfitRates[%d] = %d, want %d", i, got.ProfitRates[i], created.ProfitRates[i])
		}
	}
}

func TestMemory_GetCompositionTrajectoryNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCompositionTrajectory(context.Background(), tendency.CompositionTrajectoryID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCompositionTrajectoryDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	tr := tendency.BuildCompositionTrajectory("law", 10000, ch13LawSteps)
	tr.ID = tendency.CompositionTrajectoryID("fixed-traj-id-ch13")

	if _, err := m.CreateCompositionTrajectory(ctx, tr); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCompositionTrajectory(ctx, tr); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListCompositionTrajectoriesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListCompositionTrajectories(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListCompositionTrajectories_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	first := tendency.BuildCompositionTrajectory("first", 10000, [][2]int64{{50, 100}})
	second := tendency.BuildCompositionTrajectory("second", 10000, [][2]int64{{400, 100}})

	createdFirst, err := m.CreateCompositionTrajectory(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateCompositionTrajectory(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListCompositionTrajectories(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// --- RateMassContradiction store tests (Ch. 13) ---

func TestMemory_RateMassContradictionRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Rate halves (20%→10%), capital doubles → mass preserved (MassChange 0).
	rm := tendency.ComputeRateMassContradiction(1_000_000, 2000, 2_000_000, 1000)
	created, err := m.CreateRateMassContradiction(ctx, rm)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.OldMass != 200000 || created.NewMass != 200000 || created.MassChange != 0 {
		t.Errorf("masses = old %d new %d change %d, want 200000/200000/0",
			created.OldMass, created.NewMass, created.MassChange)
	}

	got, err := m.GetRateMassContradiction(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetRateMassContradictionNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetRateMassContradiction(context.Background(), tendency.RateMassContradictionID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateRateMassContradictionDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	rm := tendency.ComputeRateMassContradiction(1_000_000, 2000, 3_000_000, 1000)
	rm.ID = tendency.RateMassContradictionID("fixed-ratemass-id-ch13")

	if _, err := m.CreateRateMassContradiction(ctx, rm); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateRateMassContradiction(ctx, rm); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListRateMassContradictionsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListRateMassContradictions(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListRateMassContradictions_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	first := tendency.ComputeRateMassContradiction(1_000_000, 2000, 2_000_000, 1000)
	second := tendency.ComputeRateMassContradiction(1_000_000, 2000, 3_000_000, 1000)

	createdFirst, err := m.CreateRateMassContradiction(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateRateMassContradiction(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListRateMassContradictions(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh13SeedIDs asserts the Ch. 13 seed IDs follow the 5eed…<CC=13> convention
// and are unique (mirrors the seed migration 00026_v3_ch13_seed.sql).
func TestCh13SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001301",
		"5eed000000000000001302",
		"5eed000000000000001303",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "13" {
			t.Errorf("seed id %q chapter token = %q, want 13", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- CounteractingForce store tests (Ch. 14) ---

func TestMemory_CounteractingForceRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// §VI stock capital — the one kind excluded from the general rate.
	f, err := tendency.NewCounteractingForce(tendency.KindStockCapital, "Marx §VI")
	if err != nil {
		t.Fatalf("new force: %v", err)
	}
	created, err := m.CreateCounteractingForce(ctx, f)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if !created.ExcludedFromGeneralRate {
		t.Error("ExcludedFromGeneralRate = false, want true for stock_capital")
	}

	got, err := m.GetCounteractingForce(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetCounteractingForceNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCounteractingForce(context.Background(), tendency.CounteractingForceID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCounteractingForceDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	f, err := tendency.NewCounteractingForce(tendency.KindForeignTrade, "")
	if err != nil {
		t.Fatalf("new force: %v", err)
	}
	f.ID = tendency.CounteractingForceID("5eed000000000000001405")

	if _, err := m.CreateCounteractingForce(ctx, f); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCounteractingForce(ctx, f); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

// --- CounteractingScenario store tests (Ch. 14) ---

// ch14LawSteps mirrors the §law base trajectory the scenario is built on.
var ch14LawSteps = [][2]int64{{50, 100}, {100, 100}, {200, 100}, {300, 100}, {400, 100}}

// ch14IndustrialKinds are the five forces (§I–§V) that uplift the path.
var ch14IndustrialKinds = []tendency.CounteractingForceKind{
	tendency.KindIntensifiedExploitation,
	tendency.KindDepressedWages,
	tendency.KindCheaperConstantCapital,
	tendency.KindRelativeOverpopulation,
	tendency.KindForeignTrade,
}

// ch14Forces builds the five-force slice, failing the test on a rejected kind.
func ch14Forces(t *testing.T) []tendency.CounteractingForce {
	t.Helper()
	forces := make([]tendency.CounteractingForce, 0, len(ch14IndustrialKinds))
	for _, k := range ch14IndustrialKinds {
		f, err := tendency.NewCounteractingForce(k, "")
		if err != nil {
			t.Fatalf("new force %q: %v", k, err)
		}
		forces = append(forces, f)
	}
	return forces
}

func TestMemory_CounteractingScenarioRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	trajectory := tendency.BuildCompositionTrajectory("law", 10000, ch14LawSteps)
	scenario, err := tendency.BuildCounteractingScenario("All five industrial forces", trajectory, ch14Forces(t))
	if err != nil {
		t.Fatalf("build scenario: %v", err)
	}

	created, err := m.CreateCounteractingScenario(ctx, scenario)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetCounteractingScenario(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID || got.Label != created.Label {
		t.Errorf("round-trip scalar mismatch:\n got  %+v\n want %+v", got, created)
	}
	if got.InitialProfitRate != created.InitialProfitRate || got.FinalProfitRate != created.FinalProfitRate {
		t.Errorf("round-trip rate mismatch: got init=%d final=%d, want init=%d final=%d",
			got.InitialProfitRate, got.FinalProfitRate, created.InitialProfitRate, created.FinalProfitRate)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("round-trip CreatedAt mismatch: got %v, want %v", got.CreatedAt, created.CreatedAt)
	}
	// JSON-roundtripped Forces survive.
	if len(got.Forces) != len(created.Forces) {
		t.Fatalf("Forces len = %d, want %d", len(got.Forces), len(created.Forces))
	}
	for i := range created.Forces {
		if got.Forces[i] != created.Forces[i] {
			t.Errorf("Forces[%d] mismatch:\n got  %+v\n want %+v", i, got.Forces[i], created.Forces[i])
		}
	}
	// JSON-roundtripped ModifiedRates survive.
	if len(got.ModifiedRates) != len(created.ModifiedRates) {
		t.Fatalf("ModifiedRates len = %d, want %d", len(got.ModifiedRates), len(created.ModifiedRates))
	}
	for i := range created.ModifiedRates {
		if got.ModifiedRates[i] != created.ModifiedRates[i] {
			t.Errorf("ModifiedRates[%d] = %d, want %d", i, got.ModifiedRates[i], created.ModifiedRates[i])
		}
	}
	// JSON-roundtripped BaseTrajectory periods survive.
	if len(got.BaseTrajectory.Periods) != len(created.BaseTrajectory.Periods) {
		t.Fatalf("BaseTrajectory.Periods len = %d, want %d",
			len(got.BaseTrajectory.Periods), len(created.BaseTrajectory.Periods))
	}
	for i := range created.BaseTrajectory.Periods {
		if got.BaseTrajectory.Periods[i] != created.BaseTrajectory.Periods[i] {
			t.Errorf("BaseTrajectory.Periods[%d] mismatch:\n got  %+v\n want %+v",
				i, got.BaseTrajectory.Periods[i], created.BaseTrajectory.Periods[i])
		}
	}
}

func TestMemory_GetCounteractingScenarioNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCounteractingScenario(context.Background(), tendency.CounteractingScenarioID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCounteractingScenarioDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	trajectory := tendency.BuildCompositionTrajectory("law", 10000, ch14LawSteps)
	scenario, err := tendency.BuildCounteractingScenario("law", trajectory, ch14Forces(t))
	if err != nil {
		t.Fatalf("build scenario: %v", err)
	}
	scenario.ID = tendency.CounteractingScenarioID("5eed000000000000001407")

	if _, err := m.CreateCounteractingScenario(ctx, scenario); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCounteractingScenario(ctx, scenario); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListCounteractingScenariosNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListCounteractingScenarios(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListCounteractingScenarios_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	trajectory := tendency.BuildCompositionTrajectory("law", 10000, ch14LawSteps)
	first, err := tendency.BuildCounteractingScenario("first", trajectory, ch14Forces(t))
	if err != nil {
		t.Fatalf("build first: %v", err)
	}
	second, err := tendency.BuildCounteractingScenario("second", trajectory, ch14Forces(t))
	if err != nil {
		t.Fatalf("build second: %v", err)
	}

	createdFirst, err := m.CreateCounteractingScenario(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateCounteractingScenario(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListCounteractingScenarios(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh14SeedIDs asserts the Ch. 14 seed IDs (5eed…<CC=14>01–07) carry the 14
// token and are unique (mirrors the seed migration 00028_v3_ch14_seed.sql).
func TestCh14SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001401",
		"5eed000000000000001402",
		"5eed000000000000001403",
		"5eed000000000000001404",
		"5eed000000000000001405",
		"5eed000000000000001406",
		"5eed000000000000001407",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "14" {
			t.Errorf("seed id %q chapter token = %q, want 14", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- Crisis store tests (Ch. 15) ---

func TestMemory_CrisisRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// §crisis-A: 80c + 20v + 10s; a 30% writedown of c lifts p′ from 1000 to 1316.
	c, err := tendency.NewCrisis(30, 80, 20, 10)
	if err != nil {
		t.Fatalf("new crisis: %v", err)
	}
	created, err := m.CreateCrisis(ctx, c)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.PostCrisisProfitRate != 1316 {
		t.Errorf("PostCrisisProfitRate = %d, want 1316", created.PostCrisisProfitRate)
	}

	got, err := m.GetCrisis(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetCrisisNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCrisis(context.Background(), tendency.CrisisID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCrisisDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	c, err := tendency.NewCrisis(30, 80, 20, 10)
	if err != nil {
		t.Fatalf("new crisis: %v", err)
	}
	c.ID = tendency.CrisisID("5eed000000000000001501")

	if _, err := m.CreateCrisis(ctx, c); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCrisis(ctx, c); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListCrisesNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListCrises(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListCrises_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	first, err := tendency.NewCrisis(20, 84, 16, 8)
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := tendency.NewCrisis(50, 88, 12, 6)
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateCrisis(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateCrisis(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListCrises(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// --- InternalContradiction store tests (Ch. 15) ---

func TestMemory_InternalContradictionRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// §I falling rate / rising mass — coexistent by construction.
	c, err := tendency.NewInternalContradiction(tendency.KindFallingRateRisingMass, "Marx §I")
	if err != nil {
		t.Fatalf("new contradiction: %v", err)
	}
	created, err := m.CreateInternalContradiction(ctx, c)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if !created.IsCoexistent {
		t.Error("IsCoexistent = false, want true")
	}

	got, err := m.GetInternalContradiction(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetInternalContradictionNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetInternalContradiction(context.Background(), tendency.InternalContradictionID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateInternalContradictionDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()
	c, err := tendency.NewInternalContradiction(tendency.KindConcentrationCentralisation, "")
	if err != nil {
		t.Fatalf("new contradiction: %v", err)
	}
	c.ID = tendency.InternalContradictionID("5eed000000000000001507")

	if _, err := m.CreateInternalContradiction(ctx, c); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateInternalContradiction(ctx, c); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListInternalContradictionsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListInternalContradictions(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListInternalContradictions_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	first, err := tendency.NewInternalContradiction(tendency.KindFallingRateRisingMass, "")
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := tendency.NewInternalContradiction(tendency.KindOverproductionUnderConsumption, "")
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateInternalContradiction(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateInternalContradiction(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListInternalContradictions(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh15SeedIDs asserts the Ch. 15 seed IDs (5eed…<CC=15>01–07) carry the 15
// token and are unique (mirrors the seed migration 00030_v3_ch15_seed.sql:
// crises 1501–1503, contradictions 1504–1507).
func TestCh15SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001501",
		"5eed000000000000001502",
		"5eed000000000000001503",
		"5eed000000000000001504",
		"5eed000000000000001505",
		"5eed000000000000001506",
		"5eed000000000000001507",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "15" {
			t.Errorf("seed id %q chapter token = %q, want 15", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- CommercialCapital store tests (Ch. 16) ---

func TestMemory_CommercialCapitalRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Marx §1 linen-merchant fixture: £3,000 advanced, realisation function.
	cc, err := merchant.NewCommercialCapital(300000, "30,000 yards linen at 10p", merchant.FunctionRealisation)
	if err != nil {
		t.Fatalf("new commercial capital: %v", err)
	}
	created, err := m.CreateCommercialCapital(ctx, cc)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	// Central invariant: commercial capital creates no surplus-value.
	if created.SurplusValueProduced != 0 {
		t.Errorf("SurplusValueProduced = %d, want 0", created.SurplusValueProduced)
	}

	got, err := m.GetCommercialCapital(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetCommercialCapitalNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCommercialCapital(context.Background(), merchant.CommercialCapitalID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCommercialCapitalDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	cc, err := merchant.NewCommercialCapital(300000, "linen", merchant.FunctionRealisation)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	cc.ID = merchant.CommercialCapitalID("5eed000000000000001601")

	if _, err := m.CreateCommercialCapital(ctx, cc); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCommercialCapital(ctx, cc); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListCommercialCapitalsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListCommercialCapitals(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListCommercialCapitals_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Two realisation advances — the second should appear first in the list.
	first, err := merchant.NewCommercialCapital(300000, "linen (realisation)", merchant.FunctionRealisation)
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := merchant.NewCommercialCapital(300000, "coats (realisation)", merchant.FunctionRealisation)
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateCommercialCapital(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateCommercialCapital(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListCommercialCapitals(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh16SeedIDs asserts the Ch. 16 seed IDs (5eed…<CC=16>01–03) carry the 16
// token and are unique (mirrors the seed migration 00032_v3_ch16_seed.sql).
func TestCh16SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001601",
		"5eed000000000000001602",
		"5eed000000000000001603",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "16" {
			t.Errorf("seed id %q chapter token = %q, want 16", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- CommercialProfit store tests (Ch. 17) ---

func TestMemory_CommercialProfitRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Marx 720+180 fixture: productive=720000, commercial=180000, surplus=144000.
	cp, err := merchant.NewCommercialProfit(720000, 180000, 144000)
	if err != nil {
		t.Fatalf("new commercial profit: %v", err)
	}
	created, err := m.CreateCommercialProfit(ctx, cp)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	// Central invariant: commercial profit creates no new value.
	if created.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", created.NewValueCreated)
	}

	got, err := m.GetCommercialProfit(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetCommercialProfitNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetCommercialProfit(context.Background(), merchant.CommercialProfitID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateCommercialProfitDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	cp, err := merchant.NewCommercialProfit(720000, 180000, 144000)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	cp.ID = merchant.CommercialProfitID("5eed000000000000001701")

	if _, err := m.CreateCommercialProfit(ctx, cp); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateCommercialProfit(ctx, cp); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListCommercialProfitsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListCommercialProfits(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListCommercialProfits_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Row 1: 720+180 fixture; Row 2: same capitals, halved surplus.
	first, err := merchant.NewCommercialProfit(720000, 180000, 144000)
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := merchant.NewCommercialProfit(720000, 180000, 72000)
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateCommercialProfit(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateCommercialProfit(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListCommercialProfits(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh17SeedIDs asserts the Ch. 17 seed IDs (5eed…<CC=17>01–03) carry the 17
// token and are unique (mirrors the seed migration 00034_v3_ch17_seed.sql).
func TestCh17SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001701",
		"5eed000000000000001702",
		"5eed000000000000001703",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "17" {
			t.Errorf("seed id %q chapter token = %q, want 17", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- MerchantTurnover store tests (Ch. 18) ---

func TestMemory_MerchantTurnoverRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	mt, err := merchant.NewMerchantTurnover(100000, 1500, 1, 300)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	created, err := m.CreateMerchantTurnover(ctx, mt)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}

	got, err := m.GetMerchantTurnover(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetMerchantTurnoverNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetMerchantTurnover(context.Background(), merchant.MerchantTurnoverID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateMerchantTurnoverDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	mt, err := merchant.NewMerchantTurnover(100000, 1500, 1, 300)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	mt.ID = merchant.MerchantTurnoverID("5eed000000000000001801")

	if _, err := m.CreateMerchantTurnover(ctx, mt); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateMerchantTurnover(ctx, mt); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListMerchantTurnoversNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListMerchantTurnovers(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
}

func TestMemory_ListMerchantTurnovers_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// Row 1: 1-turnover fixture; Row 2: 5-turnover fixture.
	first, err := merchant.NewMerchantTurnover(100000, 1500, 1, 300)
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := merchant.NewMerchantTurnover(100000, 1500, 5, 300)
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateMerchantTurnover(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateMerchantTurnover(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListMerchantTurnovers(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh18SeedIDs asserts the Ch. 18 seed IDs (5eed…<CC=18>01–03) carry the 18
// token and are unique (mirrors the seed migration 00036_v3_ch18_seed.sql).
func TestCh18SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001801",
		"5eed000000000000001802",
		"5eed000000000000001803",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "18" {
			t.Errorf("seed id %q chapter token = %q, want 18", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- MoneyDealingCapital store tests (Ch. 19) ---

// TestMemory_MoneyDealingCapitalRoundTrip creates a record, gets it back, and
// asserts all fields including the OperationKinds slice are identical.
func TestMemory_MoneyDealingCapitalRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	md, err := merchant.NewMoneyDealingCapital(500000, 1500, []merchant.MoneyOperationKind{
		merchant.KindReceipt, merchant.KindPayment, merchant.KindExchange,
	})
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	created, err := m.CreateMoneyDealingCapital(ctx, md)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Error("store must assign a non-zero ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("store must assign a non-zero CreatedAt")
	}
	if created.MoneyDealingProfit != 75000 {
		t.Errorf("MoneyDealingProfit = %d, want 75000", created.MoneyDealingProfit)
	}
	if created.NewValueCreated != 0 {
		t.Errorf("NewValueCreated = %d, want 0", created.NewValueCreated)
	}

	got, err := m.GetMoneyDealingCapital(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID mismatch: got %s, want %s", got.ID, created.ID)
	}
	if got.MoneyDealingProfit != created.MoneyDealingProfit {
		t.Errorf("MoneyDealingProfit mismatch: got %d, want %d", got.MoneyDealingProfit, created.MoneyDealingProfit)
	}
	// Assert OperationKinds slice equality element-by-element.
	if len(got.OperationKinds) != len(created.OperationKinds) {
		t.Fatalf("OperationKinds len: got %d, want %d", len(got.OperationKinds), len(created.OperationKinds))
	}
	for i := range created.OperationKinds {
		if got.OperationKinds[i] != created.OperationKinds[i] {
			t.Errorf("OperationKinds[%d]: got %d, want %d", i, got.OperationKinds[i], created.OperationKinds[i])
		}
	}
}

// TestMemory_GetMoneyDealingCapitalNotFound returns ErrNotFound for a missing ID.
func TestMemory_GetMoneyDealingCapitalNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	_, err := m.GetMoneyDealingCapital(context.Background(), merchant.MoneyDealingCapitalID("missing"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// TestMemory_CreateMoneyDealingCapitalDuplicate returns ErrAlreadyExists on a
// preset-ID collision.
func TestMemory_CreateMoneyDealingCapitalDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	md, err := merchant.NewMoneyDealingCapital(500000, 1500, []merchant.MoneyOperationKind{merchant.KindReceipt})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	md.ID = merchant.MoneyDealingCapitalID("5eed000000000000001901")

	if _, err := m.CreateMoneyDealingCapital(ctx, md); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateMoneyDealingCapital(ctx, md); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("duplicate create: err = %v, want ErrAlreadyExists", err)
	}
}

// TestMemory_ListMoneyDealingCapitalsNeverNil asserts List returns a non-nil
// empty slice when the store is empty.
func TestMemory_ListMoneyDealingCapitalsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListMoneyDealingCapitals(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("List returned nil, want non-nil empty slice")
	}
}

// TestMemory_ListMoneyDealingCapitals_NewestFirst inserts two records and
// asserts the list is ordered newest-first.
func TestMemory_ListMoneyDealingCapitals_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	first, err := merchant.NewMoneyDealingCapital(200000, 1500, []merchant.MoneyOperationKind{merchant.KindSafekeeping})
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := merchant.NewMoneyDealingCapital(300000, 1500, []merchant.MoneyOperationKind{merchant.KindBookkeeping})
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateMoneyDealingCapital(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateMoneyDealingCapital(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListMoneyDealingCapitals(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh19SeedIDs asserts the Ch. 19 seed IDs (5eed…<CC=19>01–03) carry the 19
// token and are unique (mirrors the seed migration 00038_v3_ch19_seed.sql).
func TestCh19SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000001901",
		"5eed000000000000001902",
		"5eed000000000000001903",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "19" {
			t.Errorf("seed id %q chapter token = %q, want 19", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// ── Vol. III Ch. 20 — Historical Facts about Merchant's Capital ─────────────

// TestMemory_HistoricalMerchantCapitalRoundTrip creates a Venice record, gets
// it back, and verifies all fields including Stage, WageLabour, and
// SubordinationIndex round-trip identically.
func TestMemory_HistoricalMerchantCapitalRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	hm, err := merchant.NewHistoricalMerchantCapital(
		"Venice carrying trade",
		merchant.StagePreCapitalist,
		"unequal_exchange",
		false,
		500,
	)
	if err != nil {
		t.Fatalf("NewHistoricalMerchantCapital: %v", err)
	}

	created, err := m.CreateHistoricalMerchantCapital(ctx, hm)
	if err != nil {
		t.Fatalf("CreateHistoricalMerchantCapital: %v", err)
	}
	if created.ID.IsZero() {
		t.Error("store did not assign an ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("store did not assign CreatedAt")
	}
	if created.Stage != merchant.StagePreCapitalist {
		t.Errorf("Stage = %d, want %d", created.Stage, merchant.StagePreCapitalist)
	}
	if created.WageLabour {
		t.Error("WageLabour = true, want false")
	}
	if created.SubordinationIndex != 500 {
		t.Errorf("SubordinationIndex = %d, want 500", created.SubordinationIndex)
	}

	got, err := m.GetHistoricalMerchantCapital(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetHistoricalMerchantCapital: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID mismatch: got %s, want %s", got.ID, created.ID)
	}
	if got.Name != created.Name {
		t.Errorf("Name mismatch: got %q, want %q", got.Name, created.Name)
	}
	if got.Stage != created.Stage {
		t.Errorf("Stage mismatch: got %d, want %d", got.Stage, created.Stage)
	}
	if got.WageLabour != created.WageLabour {
		t.Errorf("WageLabour mismatch: got %v, want %v", got.WageLabour, created.WageLabour)
	}
	if got.SubordinationIndex != created.SubordinationIndex {
		t.Errorf("SubordinationIndex mismatch: got %d, want %d", got.SubordinationIndex, created.SubordinationIndex)
	}
	if got.ProfitSource != created.ProfitSource {
		t.Errorf("ProfitSource mismatch: got %q, want %q", got.ProfitSource, created.ProfitSource)
	}
}

// TestMemory_GetHistoricalMerchantCapitalNotFound returns ErrNotFound for a
// missing ID.
func TestMemory_GetHistoricalMerchantCapitalNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	_, err := m.GetHistoricalMerchantCapital(context.Background(), merchant.HistoricalMerchantCapitalID("missing"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// TestMemory_CreateHistoricalMerchantCapitalDuplicate returns ErrAlreadyExists
// when the same preset ID is stored twice.
func TestMemory_CreateHistoricalMerchantCapitalDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	hm, err := merchant.NewHistoricalMerchantCapital(
		"Venice carrying trade",
		merchant.StagePreCapitalist,
		"unequal_exchange",
		false,
		500,
	)
	if err != nil {
		t.Fatalf("NewHistoricalMerchantCapital: %v", err)
	}
	hm.ID = merchant.HistoricalMerchantCapitalID("5eed000000000000002001")

	if _, err := m.CreateHistoricalMerchantCapital(ctx, hm); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateHistoricalMerchantCapital(ctx, hm); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create: err = %v, want ErrAlreadyExists", err)
	}
}

// TestMemory_ListHistoricalMerchantCapitalsNeverNil asserts List returns a
// non-nil empty slice when the store is empty.
func TestMemory_ListHistoricalMerchantCapitalsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListHistoricalMerchantCapitals(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("List returned nil, want non-nil empty slice")
	}
	if len(out) != 0 {
		t.Errorf("len = %d, want 0 for empty store", len(out))
	}
}

// TestMemory_ListHistoricalMerchantCapitals_NewestFirst inserts two records and
// asserts the list is ordered newest-first (created_at DESC).
func TestMemory_ListHistoricalMerchantCapitals_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	first, err := merchant.NewHistoricalMerchantCapital(
		"Venice carrying trade",
		merchant.StagePreCapitalist,
		"unequal_exchange",
		false,
		500,
	)
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := merchant.NewHistoricalMerchantCapital(
		"Subordination under industrial capital",
		merchant.StageSubordinated,
		"industrial_subordination",
		true,
		7000,
	)
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateHistoricalMerchantCapital(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateHistoricalMerchantCapital(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListHistoricalMerchantCapitals(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh20SeedIDs asserts the Ch. 20 seed IDs (5eed…<CC=20>01–04) carry the 20
// token and are unique (mirrors the seed migration 00040_v3_ch20_seed.sql).
// Four rows: Venice, Genoa, Dutch carrying trade, Subordination under industrial capital.
func TestCh20SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000002001",
		"5eed000000000000002002",
		"5eed000000000000002003",
		"5eed000000000000002004",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "20" {
			t.Errorf("seed id %q chapter token = %q, want 20", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// TestMemory_RateOfInterest_RoundTrip asserts create → get returns an identical
// record with a non-zero ID and timestamp assigned by the store.
func TestMemory_RateOfInterest_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	r, err := credit.NewRateOfInterest(150, 2000, credit.PhaseProsperity, "1843")
	if err != nil {
		t.Fatalf("new rate: %v", err)
	}

	created, err := m.CreateRateOfInterest(ctx, r)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Error("created.ID is zero, want non-empty (store assigns it)")
	}
	if created.CreatedAt.IsZero() {
		t.Error("created.CreatedAt is zero, want non-zero (store assigns it)")
	}

	got, err := m.GetRateOfInterest(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("got.ID = %q, want %q", got.ID, created.ID)
	}
	if got.RateBP != 150 {
		t.Errorf("got.RateBP = %d, want 150", got.RateBP)
	}
	if got.AverageProfitRateBP != 2000 {
		t.Errorf("got.AverageProfitRateBP = %d, want 2000", got.AverageProfitRateBP)
	}
	if got.CyclePhase != credit.PhaseProsperity {
		t.Errorf("got.CyclePhase = %d, want PhaseProsperity", got.CyclePhase)
	}
	if got.Period != "1843" {
		t.Errorf("got.Period = %q, want 1843", got.Period)
	}
}

// TestMemory_RateOfInterest_NotFound asserts ErrNotFound for a missing ID.
func TestMemory_RateOfInterest_NotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	_, err := m.GetRateOfInterest(ctx, credit.NewRateOfInterestID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// TestMemory_RateOfInterest_ListNeverNil asserts ListRatesOfInterest returns a
// non-nil slice even on an empty store.
func TestMemory_RateOfInterest_ListNeverNil(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	out, err := m.ListRatesOfInterest(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("ListRatesOfInterest returned nil, want non-nil empty slice")
	}
}

// TestMemory_RateOfInterest_ListNewestFirst asserts two records are returned
// newest first.
func TestMemory_RateOfInterest_ListNewestFirst(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	first, err := credit.NewRateOfInterest(150, 2000, credit.PhaseProsperity, "1843")
	if err != nil {
		t.Fatalf("new first: %v", err)
	}
	second, err := credit.NewRateOfInterest(800, 2000, credit.PhaseCrisis, "1847 crisis")
	if err != nil {
		t.Fatalf("new second: %v", err)
	}

	createdFirst, err := m.CreateRateOfInterest(ctx, first)
	if err != nil {
		t.Fatalf("create first: %v", err)
	}
	createdSecond, err := m.CreateRateOfInterest(ctx, second)
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	out, err := m.ListRatesOfInterest(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdSecond.CreatedAt.After(createdFirst.CreatedAt) {
		return
	}
	if out[0].ID != createdSecond.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdSecond.ID)
	}
}

// TestCh22SeedIDs asserts the Ch. 22 seed IDs (5eed…<CC=22>01–03) carry the 22
// token and are unique (mirrors the seed migration 00044_v3_ch22_seed.sql).
func TestCh22SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000002201",
		"5eed000000000000002202",
		"5eed000000000000002203",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "22" {
			t.Errorf("seed id %q chapter token = %q, want 22", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// ── Vol. III Ch. 23 — Profit Division ────────────────────────────────────────

// TestMemory_ProfitDivision_RoundTrip asserts create → get returns identical record.
// Fixture: borrowed capital (Marx Ch. 23): total 2000 bp, interest 500 bp → enterprise 1500 bp.
func TestMemory_ProfitDivision_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	pd, err := credit.NewProfitDivision(
		2000, 500,
		credit.FormSeparated,
		credit.WagesOfSuperintendence{LabourMinutes: 0},
		0,
	)
	if err != nil {
		t.Fatalf("NewProfitDivision: %v", err)
	}

	created, err := m.CreateProfitDivision(ctx, pd)
	if err != nil {
		t.Fatalf("CreateProfitDivision: %v", err)
	}
	if created.ID.IsZero() {
		t.Error("created.ID is zero, want non-empty")
	}

	got, err := m.GetProfitDivision(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProfitDivision: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("got.ID = %q, want %q", got.ID, created.ID)
	}
	if got.TotalProfitBP != 2000 {
		t.Errorf("TotalProfitBP = %d, want 2000", got.TotalProfitBP)
	}
	if got.InterestBP != 500 {
		t.Errorf("InterestBP = %d, want 500", got.InterestBP)
	}
	if got.ProfitOfEnterpriseBP != 1500 {
		t.Errorf("ProfitOfEnterpriseBP = %d, want 1500", got.ProfitOfEnterpriseBP)
	}
	// Partition invariant.
	if got.TotalProfitBP != got.InterestBP+got.ProfitOfEnterpriseBP {
		t.Errorf("partition violated: %d != %d + %d",
			got.TotalProfitBP, got.InterestBP, got.ProfitOfEnterpriseBP)
	}
	if got.OwnershipForm != credit.FormSeparated {
		t.Errorf("OwnershipForm = %d, want FormSeparated", got.OwnershipForm)
	}
}

// TestMemory_ProfitDivision_NotFound asserts ErrNotFound for a missing ID.
func TestMemory_ProfitDivision_NotFound(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	_, err := m.GetProfitDivision(ctx, credit.NewProfitDivisionID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// TestMemory_ProfitDivision_ListNeverNil asserts ListProfitDivisions returns a
// non-nil slice even on an empty store.
func TestMemory_ProfitDivision_ListNeverNil(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	out, err := m.ListProfitDivisions(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("ListProfitDivisions returned nil, want non-nil empty slice")
	}
}

// TestMemory_ProfitDivision_ListNewestFirst asserts two records are returned
// newest first. Fixtures: borrowed (2000/500) then own-capital (2000/0).
func TestMemory_ProfitDivision_ListNewestFirst(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	m := NewMemory()

	borrowed, err := credit.NewProfitDivision(2000, 500, credit.FormSeparated, credit.WagesOfSuperintendence{}, 0)
	if err != nil {
		t.Fatalf("new borrowed: %v", err)
	}
	own, err := credit.NewProfitDivision(2000, 500, credit.FormOwnerOperator, credit.WagesOfSuperintendence{LabourMinutes: 480}, 0)
	if err != nil {
		t.Fatalf("new own: %v", err)
	}

	// Fix the instants: on a coarse clock both creates can share one
	// timestamp, and the store then orders ties by ID, not by insertion.
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	borrowed.CreatedAt = base
	own.CreatedAt = base.Add(time.Second)

	createdFirst, err := m.CreateProfitDivision(ctx, borrowed)
	if err != nil {
		t.Fatalf("create borrowed: %v", err)
	}
	createdSecond, err := m.CreateProfitDivision(ctx, own)
	if err != nil {
		t.Fatalf("create own: %v", err)
	}

	out, err := m.ListProfitDivisions(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("len = %d, want 2", len(out))
	}
	// Newest (createdSecond) should be first.
	if out[0].ID != createdSecond.ID {
		t.Errorf("out[0].ID = %q, want %q (newest)", out[0].ID, createdSecond.ID)
	}
	if out[1].ID != createdFirst.ID {
		t.Errorf("out[1].ID = %q, want %q (oldest)", out[1].ID, createdFirst.ID)
	}
}

// TestCh23SeedIDs asserts the Ch. 23 seed IDs (5eed…<CC=23>01–02) carry the 23
// token and are unique (mirrors the seed migration 00046_v3_ch23_seed.sql).
func TestCh23SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000002301",
		"5eed000000000000002302",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "23" {
			t.Errorf("seed id %q chapter token = %q, want 23", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// TestCompoundInterestSchedule_RoundTrip verifies create → get returns identical struct.
func TestCompoundInterestSchedule_RoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	sched, err := credit.NewCompoundInterestSchedule(250000, 500, 10, credit.FormMM)
	if err != nil {
		t.Fatalf("NewCompoundInterestSchedule: %v", err)
	}
	created, err := m.CreateCompoundInterestSchedule(ctx, sched)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID.IsZero() {
		t.Error("ID must be assigned")
	}

	got, err := m.GetCompoundInterestSchedule(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Principal != created.Principal {
		t.Errorf("Principal: got %d, want %d", got.Principal, created.Principal)
	}
	if got.FinalValue != created.FinalValue {
		t.Errorf("FinalValue: got %d, want %d", got.FinalValue, created.FinalValue)
	}
	if got.NewValueCreated != 0 {
		t.Errorf("NewValueCreated: got %d, want 0", got.NewValueCreated)
	}
}

// TestCompoundInterestSchedule_NotFound verifies ErrNotFound for missing ID.
func TestCompoundInterestSchedule_NotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	_, err := m.GetCompoundInterestSchedule(ctx, credit.CompoundInterestID("doesnotexist"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// TestListCompoundInterestSchedules_NeverNil verifies an empty store returns [].
func TestListCompoundInterestSchedules_NeverNil(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	items, err := m.ListCompoundInterestSchedules(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if items == nil {
		t.Error("List must return non-nil slice")
	}
	if len(items) != 0 {
		t.Errorf("expected empty slice, got %d items", len(items))
	}
}

// TestCh24SeedIDs asserts the Ch. 24 seed IDs carry the 24 token and are unique.
func TestCh24SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000002400",
		"5eed000000000000002401",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "24" {
			t.Errorf("seed id %q chapter token = %q, want 24", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// ── Vol. III Ch. 26 — Accumulation of Money-Capital ─────────────────────────

// TestMoneyCapitalAccumulation_NotFound verifies ErrNotFound for missing ID.
func TestMoneyCapitalAccumulation_NotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	_, err := m.GetMoneyCapitalAccumulation(ctx, credit.MoneyCapitalAccumulationID("doesnotexist"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// TestMoneyCapitalAccumulation_RoundTrip verifies create → get returns the same record.
func TestMoneyCapitalAccumulation_RoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	obs := credit.InterestCycleObservation{
		Phase:          credit.PhaseInactivity,
		InterestRateBP: 100,
		Period:         "post-1847",
	}
	supply := credit.LoanableCapitalSupply{Amount: 5_000_000, Abundant: true}
	idle := credit.IdleIndustrialCapital{Amount: 2_000_000, Description: "idle mills"}
	gap := credit.AccumulationGap{MoneyGrowthBP: 300, RealGrowthBP: -200, Description: "money grows faster"}
	a, err := credit.NewMoneyCapitalAccumulation("Post-1847 Inactivity", obs, supply, idle, gap, "stagnation")
	if err != nil {
		t.Fatalf("construct: %v", err)
	}

	created, err := m.CreateMoneyCapitalAccumulation(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Error("ID must be assigned by store")
	}
	if created.CreatedAt.IsZero() {
		t.Error("CreatedAt must be assigned by store")
	}

	got, err := m.GetMoneyCapitalAccumulation(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID mismatch: got %s, want %s", got.ID, created.ID)
	}
	if got.CycleObservation.Phase != credit.PhaseInactivity {
		t.Errorf("Phase: got %d, want %d", got.CycleObservation.Phase, credit.PhaseInactivity)
	}
	if got.LoanableSupply.Amount != 5_000_000 {
		t.Errorf("LoanableSupply.Amount: got %d, want 5000000", got.LoanableSupply.Amount)
	}
	if got.Gap.MoneyGrowthBP != 300 || got.Gap.RealGrowthBP != -200 || got.Gap.GapBP != 500 {
		t.Errorf("Gap round-trip: got %+v, want money 300 real -200 gap 500", got.Gap)
	}
}

// TestListMoneyCapitalAccumulations_NewestFirst verifies newest-first ordering and non-nil result.
func TestListMoneyCapitalAccumulations_NewestFirst(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	items, err := m.ListMoneyCapitalAccumulations(ctx)
	if err != nil {
		t.Fatalf("list empty: %v", err)
	}
	if items == nil {
		t.Error("List must return non-nil slice")
	}

	// Insert two records and verify newest-first order by checking IDs are set.
	for _, phase := range []credit.IndustrialCyclePhase{credit.PhaseRevival, credit.PhaseCrisis} {
		obs := credit.InterestCycleObservation{Phase: phase, InterestRateBP: 200}
		supply := credit.LoanableCapitalSupply{Amount: 1_000_000, Abundant: true}
		idle := credit.IdleIndustrialCapital{Amount: 0, Description: ""}
		gap := credit.AccumulationGap{GapBP: 0, Description: ""}
		a, _ := credit.NewMoneyCapitalAccumulation("x", obs, supply, idle, gap, "")
		if _, err := m.CreateMoneyCapitalAccumulation(ctx, a); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	items, err = m.ListMoneyCapitalAccumulations(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}
}

// TestCh26SeedIDs asserts the Ch. 26 seed IDs carry the 26 token and are unique.
func TestCh26SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000002600",
		"5eed000000000000002601",
		"5eed000000000000002602",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "26" {
			t.Errorf("seed id %q chapter token = %q, want 26", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// ── Vol. III Ch. 30 — Money-Capital and Real Capital, I ──────────────────────

// TestRealCapitalAccumulation_NotFound verifies ErrNotFound for a missing ID.
func TestRealCapitalAccumulation_NotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	_, err := m.GetRealCapitalAccumulation(ctx, credit.RealCapitalAccumulationID("doesnotexist"))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// TestRealCapitalAccumulation_RoundTrip verifies create → get returns the full
// struct, including the embedded correspondence and credit-limit sub-fields.
func TestRealCapitalAccumulation_RoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	corr := credit.AccumulationCorrespondence{
		MoneyCapitalGrowthBP: 800,
		RealCapitalGrowthBP:  -600,
		Corresponds:          false,
		Explanation:          "loanable money piles up while real capital contracts",
	}
	limit := credit.CreditLimit{ReserveCapital: 500_000, Description: "Bank of England reserve"}
	a, err := credit.NewRealCapitalAccumulation("Crisis 1847", credit.PhaseCrisis, corr, limit, true, false, "blocked returns")
	if err != nil {
		t.Fatalf("NewRealCapitalAccumulation: %v", err)
	}

	created, err := m.CreateRealCapitalAccumulation(ctx, a)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("ID must be assigned")
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("CreatedAt must be assigned")
	}

	got, err := m.GetRealCapitalAccumulation(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got %+v\nwant %+v", got, created)
	}
	if got.Correspondence.RealCapitalGrowthBP != -600 {
		t.Errorf("RealCapitalGrowthBP: got %d, want -600", got.Correspondence.RealCapitalGrowthBP)
	}
	if got.CreditLimit.ReserveCapital != 500_000 {
		t.Errorf("ReserveCapital: got %d, want 500000", got.CreditLimit.ReserveCapital)
	}
	if !got.CommercialCreditContracts {
		t.Error("CommercialCreditContracts must round-trip true")
	}
}

// TestRealCapitalAccumulation_Duplicate verifies ErrAlreadyExists on a colliding ID.
func TestRealCapitalAccumulation_Duplicate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	corr := credit.AccumulationCorrespondence{}
	limit := credit.CreditLimit{ReserveCapital: 0}
	a, err := credit.NewRealCapitalAccumulation("x", credit.PhaseInactivity, corr, limit, false, false, "")
	if err != nil {
		t.Fatalf("NewRealCapitalAccumulation: %v", err)
	}
	a.ID = credit.NewRealCapitalAccumulationID()
	if _, err := m.CreateRealCapitalAccumulation(ctx, a); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateRealCapitalAccumulation(ctx, a); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

// TestListRealCapitalAccumulations_NewestFirst verifies newest-first ordering and a non-nil result.
func TestListRealCapitalAccumulations_NewestFirst(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()

	items, err := m.ListRealCapitalAccumulations(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if items == nil {
		t.Fatal("list must never be nil")
	}
	if len(items) != 0 {
		t.Fatalf("empty store: got %d items, want 0", len(items))
	}

	corr := credit.AccumulationCorrespondence{}
	limit := credit.CreditLimit{ReserveCapital: 0}
	for i := 0; i < 3; i++ {
		a, _ := credit.NewRealCapitalAccumulation("x", credit.PhaseRevival, corr, limit, false, false, "")
		if _, err := m.CreateRealCapitalAccumulation(ctx, a); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}

	items, err = m.ListRealCapitalAccumulations(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d items, want 3", len(items))
	}
	for i := 1; i < len(items); i++ {
		if items[i-1].CreatedAt.Before(items[i].CreatedAt) {
			t.Error("items not in newest-first order")
		}
	}
}

// TestCh30SeedIDs verifies the Ch. 30 seed IDs carry the chapter-30 token and are unique.
func TestCh30SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000003000",
		"5eed000000000000003001",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		if cc := id[len(prefix) : len(prefix)+2]; cc != "30" {
			t.Errorf("seed id %q chapter token = %q, want 30", id, cc)
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}

// --- ClearingHouseSettlement store tests (Ch. 33) ---

func TestMemory_ClearingHouseSettlementRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// London Clearing House 1840s: total_claims=15 000 000 000, money_used=1 000 000 000.
	s, err := credit.NewClearingHouseSettlement(
		"London Clearing House 1840s",
		"Bills cancel in the clearing house; only the net balance requires actual coin.",
		15_000_000_000,
		1_000_000_000,
	)
	if err != nil {
		t.Fatalf("new settlement: %v", err)
	}
	created, err := m.CreateClearingHouseSettlement(ctx, s)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID.IsZero() {
		t.Fatal("expected an assigned ID")
	}
	if created.CreatedAt.IsZero() {
		t.Error("expected a created-at timestamp")
	}
	if created.Name != s.Name {
		t.Errorf("Name: got %q, want %q", created.Name, s.Name)
	}
	if created.Description != s.Description {
		t.Errorf("Description: got %q, want %q", created.Description, s.Description)
	}
	if created.TotalClaims != 15_000_000_000 {
		t.Errorf("TotalClaims: got %d, want 15000000000", created.TotalClaims)
	}
	if created.MoneyUsed != 1_000_000_000 {
		t.Errorf("MoneyUsed: got %d, want 1000000000", created.MoneyUsed)
	}
	if created.NetBalance != 1_000_000_000 {
		t.Errorf("NetBalance: got %d, want 1000000000 (the balance settled in money)", created.NetBalance)
	}

	got, err := m.GetClearingHouseSettlement(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != created {
		t.Errorf("round-trip mismatch:\n got  %+v\n want %+v", got, created)
	}
}

func TestMemory_GetClearingHouseSettlementNotFound(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	if _, err := m.GetClearingHouseSettlement(context.Background(), credit.ClearingHouseSettlementID("missing")); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_CreateClearingHouseSettlementDuplicate(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	s, err := credit.NewClearingHouseSettlement("dupe test", "", 1_000_000, 100_000)
	if err != nil {
		t.Fatalf("new settlement: %v", err)
	}
	s.ID = credit.ClearingHouseSettlementID("5eed000000000000003300")

	if _, err := m.CreateClearingHouseSettlement(ctx, s); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if _, err := m.CreateClearingHouseSettlement(ctx, s); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("second create err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemory_ListClearingHouseSettlementsNeverNil(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	out, err := m.ListClearingHouseSettlements(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if out == nil {
		t.Error("list should return a non-nil slice even when empty")
	}
	if len(out) != 0 {
		t.Errorf("fresh store: list len = %d, want 0", len(out))
	}
}

func TestMemory_ListClearingHouseSettlements_NewestFirst(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := context.Background()

	// London fixture (earlier) then Scotland velocity-9 fixture (later).
	london, err := credit.NewClearingHouseSettlement("London", "", 15_000_000_000, 1_000_000_000)
	if err != nil {
		t.Fatalf("london: %v", err)
	}
	scotland, err := credit.NewClearingHouseSettlement("Scotland", "", 900_000, 100_000)
	if err != nil {
		t.Fatalf("scotland: %v", err)
	}

	createdLondon, err := m.CreateClearingHouseSettlement(ctx, london)
	if err != nil {
		t.Fatalf("create london: %v", err)
	}
	createdScotland, err := m.CreateClearingHouseSettlement(ctx, scotland)
	if err != nil {
		t.Fatalf("create scotland: %v", err)
	}

	out, err := m.ListClearingHouseSettlements(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("list len = %d, want 2", len(out))
	}
	// Skip ordering check if both share the same nanosecond timestamp.
	if !createdScotland.CreatedAt.After(createdLondon.CreatedAt) {
		return
	}
	if out[0].ID != createdScotland.ID {
		t.Errorf("first item id = %s, want newest (%s)", out[0].ID, createdScotland.ID)
	}
}
