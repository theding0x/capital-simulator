package simulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func TestComputeRealRent_HalvedCurrency(t *testing.T) {
	t.Parallel()
	// §depreciation factor: prices doubled → factor 0.5 → real rent halved.
	// "continuous rise in the price of corn ... swelled the money capital of the farmer"
	nominal := simulation.Pence(1200)
	md := simulation.MoneyDepreciation{DepreciationFactor: 0.5}
	got := simulation.ComputeRealRent(nominal, md)
	if got != 600 {
		t.Fatalf("want 600, got %d", got)
	}
}

func TestComputeRealRent_Invariant(t *testing.T) {
	t.Parallel()
	// Invariant: int64(ComputeRealRent) == int64(float64(nominal) * factor)
	nominal := simulation.Pence(1000)
	factor := 0.75
	md := simulation.MoneyDepreciation{DepreciationFactor: factor}
	got := simulation.ComputeRealRent(nominal, md)
	want := simulation.Pence(int64(float64(nominal) * factor))
	if got != want {
		t.Fatalf("want %d, got %d", want, got)
	}
}

func TestComputeRealRent_NoDepreciation(t *testing.T) {
	t.Parallel()
	// Factor 1.0 — currency unchanged, real rent equals nominal.
	nominal := simulation.Pence(800)
	md := simulation.MoneyDepreciation{DepreciationFactor: 1.0}
	got := simulation.ComputeRealRent(nominal, md)
	if got != nominal {
		t.Fatalf("want %d, got %d", nominal, got)
	}
}

func TestComputeFarmingSurplus_HarrisonFixture(t *testing.T) {
	t.Parallel()
	// Harrison's estimate: farmer accumulates fifty or a hundred pounds profit.
	// Pedagogical magnitudes: revenue 2000, rent 800, wages 400 → profit 800.
	s := simulation.ComputeFarmingSurplus(2000, 800, 400)
	if s.Profit != 800 {
		t.Fatalf("want profit 800, got %d", s.Profit)
	}
	// Invariant: Profit == Revenue - NominalRent - WageCosts
	if s.Profit != s.Revenue-s.NominalRent-s.WageCosts {
		t.Fatal("profit invariant violated")
	}
}

func TestComputeFarmingSurplus_ZeroRevenue(t *testing.T) {
	t.Parallel()
	s := simulation.ComputeFarmingSurplus(0, 0, 0)
	if s.Profit != 0 {
		t.Fatalf("want 0, got %d", s.Profit)
	}
}

func TestFarmTenure_Validate_Metayer(t *testing.T) {
	t.Parallel()
	// §15th-century metayer: advances one part of stock, product split "in
	// proportions determined by contract" (Ch. 29 l.19). The 50/50 share and the
	// revenue of 1000 are ILLUSTRATIVE; rent = round(1000 x 5000/10000) = 500.
	ft := simulation.FarmTenure{
		Form:                 simulation.TenantFormMetayer,
		LeasePeriodYears:     1,
		RentPence:            500,
		CapitalAdvancedPence: 500,
		RevenuePence:         1000,
		LandlordShareBP:      5000,
	}
	if err := ft.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFarmTenure_Validate_LongLease(t *testing.T) {
	t.Parallel()
	// §long-lease effect: 99-year lease, capitalist-farmer, fixed nominal rent.
	// Harrison: "foure pounds of old rent" = 960 pence; "six or seven years
	// rent lying by him" -> six years' rent = 5760 pence of capital (fn l.27).
	ft := simulation.FarmTenure{
		Form:                 simulation.TenantFormCapitalistFarmer,
		LeasePeriodYears:     99,
		RentPence:            960,
		CapitalAdvancedPence: 5760,
		WageCostsPence:       600, // illustrative, as seed 00017
	}
	if err := ft.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFarmTenure_Validate_Bailiff(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{
		Form:             simulation.TenantFormBailiff,
		LeasePeriodYears: 1,
	}
	if err := ft.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFarmTenure_Validate_MissingForm(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{LeasePeriodYears: 10}
	if err := ft.Validate(); err == nil {
		t.Fatal("expected error for missing form")
	}
}

func TestFarmTenure_Validate_InvalidForm(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{Form: "lord", LeasePeriodYears: 10}
	if err := ft.Validate(); err == nil {
		t.Fatal("expected error for invalid form")
	}
}

func TestFarmTenure_Validate_ZeroLease(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{Form: simulation.TenantFormMetayer, LeasePeriodYears: 0}
	if err := ft.Validate(); err == nil {
		t.Fatal("expected error for zero lease_period_years")
	}
}

func TestFarmTenure_Validate_NegativeRent(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{Form: simulation.TenantFormMetayer, LeasePeriodYears: 1, RentPence: -1}
	if err := ft.Validate(); err == nil {
		t.Fatal("expected error for negative rent_pence")
	}
}

// Ch. 29 (L-H2): the tenant forms evolve one way — bailiff → metayer →
// capitalist-farmer. Order() makes that historical sequence strictly comparable.
func TestTenantForm_Order(t *testing.T) {
	t.Parallel()
	if !(simulation.TenantFormBailiff.Order() < simulation.TenantFormMetayer.Order() &&
		simulation.TenantFormMetayer.Order() < simulation.TenantFormCapitalistFarmer.Order()) {
		t.Errorf("tenant forms not strictly ordered: bailiff=%d metayer=%d capitalist=%d",
			simulation.TenantFormBailiff.Order(),
			simulation.TenantFormMetayer.Order(),
			simulation.TenantFormCapitalistFarmer.Order())
	}
	if got := simulation.TenantForm("unknown").Order(); got != 0 {
		t.Errorf("unknown form Order() = %d, want 0", got)
	}
}

// Ch. 29 (L-H2): the tenant-form sequence is one-way, so a stage cannot record a
// form below the highest it has already reached. CheckTenantFormProgression
// enforces that; equal or higher forms are allowed.
func TestCheckTenantFormProgression(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		existing []simulation.TenantForm
		next     simulation.TenantForm
		wantErr  bool
	}{
		{"empty accepts bailiff", nil, simulation.TenantFormBailiff, false},
		{"bailiff → metayer advances", []simulation.TenantForm{simulation.TenantFormBailiff}, simulation.TenantFormMetayer, false},
		{"metayer repeats", []simulation.TenantForm{simulation.TenantFormMetayer}, simulation.TenantFormMetayer, false},
		{"→ capitalist-farmer advances", []simulation.TenantForm{simulation.TenantFormBailiff, simulation.TenantFormMetayer}, simulation.TenantFormCapitalistFarmer, false},
		{"capitalist-farmer → bailiff regresses", []simulation.TenantForm{simulation.TenantFormCapitalistFarmer}, simulation.TenantFormBailiff, true},
		{"metayer → bailiff regresses", []simulation.TenantForm{simulation.TenantFormBailiff, simulation.TenantFormMetayer}, simulation.TenantFormBailiff, true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := simulation.CheckTenantFormProgression(tc.existing, tc.next)
			if tc.wantErr {
				if !errors.Is(err, simulation.ErrFarmTenureFormRegression) {
					t.Errorf("want ErrFarmTenureFormRegression, got %v", err)
				}
			} else if err != nil {
				t.Errorf("want nil, got %v", err)
			}
		})
	}
}

func TestNewFarmTenureID_Unique(t *testing.T) {
	t.Parallel()
	id1 := simulation.NewFarmTenureID()
	id2 := simulation.NewFarmTenureID()
	if id1 == id2 {
		t.Fatal("NewFarmTenureID must return unique IDs")
	}
	if len(string(id1)) != 24 {
		t.Fatalf("expected 24 hex chars, got %d", len(string(id1)))
	}
}

func TestFarmTenure_Validate_MetayerShareRequired(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{Form: simulation.TenantFormMetayer, LeasePeriodYears: 1}
	if err := ft.Validate(); err != simulation.ErrFarmTenureLandlordShareInvalid {
		t.Fatalf("want ErrFarmTenureLandlordShareInvalid, got %v", err)
	}
}

func TestFarmTenure_Validate_MetayerRentMustMatchShare(t *testing.T) {
	t.Parallel()
	// Illustrative: revenue 1000 at a 40% share must pay 400, not 500.
	ft := simulation.FarmTenure{
		Form: simulation.TenantFormMetayer, LeasePeriodYears: 1,
		RevenuePence: 1000, LandlordShareBP: 4000, RentPence: 500,
	}
	if err := ft.Validate(); err != simulation.ErrFarmTenureRentShareMismatch {
		t.Fatalf("want ErrFarmTenureRentShareMismatch, got %v", err)
	}
	ft.RentPence = 400
	if err := ft.Validate(); err != nil {
		t.Fatalf("matching rent should validate: %v", err)
	}
}

func TestFarmTenure_Validate_ShareOutOfRange(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{Form: simulation.TenantFormMetayer, LeasePeriodYears: 1, LandlordShareBP: 10000}
	if err := ft.Validate(); err != simulation.ErrFarmTenureShareOutOfRange {
		t.Fatalf("want ErrFarmTenureShareOutOfRange, got %v", err)
	}
}

func TestFarmTenure_Validate_CapitalistFarmerNeedsCapital(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{Form: simulation.TenantFormCapitalistFarmer, LeasePeriodYears: 99, RentPence: 960}
	if err := ft.Validate(); err != simulation.ErrFarmTenureCapitalistCapital {
		t.Fatalf("want ErrFarmTenureCapitalistCapital, got %v", err)
	}
}

func TestFarmTenure_Validate_CapitalistFarmerPaysNoShare(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{
		Form: simulation.TenantFormCapitalistFarmer, LeasePeriodYears: 99,
		RentPence: 960, CapitalAdvancedPence: 5760, LandlordShareBP: 5000, WageCostsPence: 600,
	}
	if err := ft.Validate(); err != simulation.ErrFarmTenureCapitalistShare {
		t.Fatalf("want ErrFarmTenureCapitalistShare, got %v", err)
	}
}

// Ch. 29 l.21: 99-year leases while the precious metals fell and wages were
// lowered. Prices doubled (factor 0.5): the fixed rent of 960 (Harrison) is
// worth 480 in old money and so loses 480; the 600 wage bill (illustrative)
// loses 300.
func TestComputeFarmersWindfall_PricesDoubled(t *testing.T) {
	t.Parallel()
	got, err := simulation.ComputeFarmersWindfall(960, 600, simulation.MoneyDepreciation{DepreciationFactor: 0.5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.RentErosion != 480 || got.WageErosion != 300 || got.Total != 780 {
		t.Fatalf("want 480/300/780, got %+v", got)
	}
}

func TestComputeFarmersWindfall_NoDepreciation(t *testing.T) {
	t.Parallel()
	got, err := simulation.ComputeFarmersWindfall(960, 600, simulation.MoneyDepreciation{DepreciationFactor: 1})
	if err != nil || got.Total != 0 {
		t.Fatalf("factor 1 must give zero windfall, got %+v err %v", got, err)
	}
}

func TestComputeFarmersWindfall_Invalid(t *testing.T) {
	t.Parallel()
	for _, f := range []float64{0, -0.5, 1.5} {
		if _, err := simulation.ComputeFarmersWindfall(960, 600, simulation.MoneyDepreciation{DepreciationFactor: f}); err != simulation.ErrDepreciationFactorInvalid {
			t.Errorf("factor %v: want ErrDepreciationFactorInvalid, got %v", f, err)
		}
	}
	if _, err := simulation.ComputeFarmersWindfall(-1, 0, simulation.MoneyDepreciation{DepreciationFactor: 0.5}); err == nil {
		t.Error("negative rent must be rejected")
	}
}

func TestFarmTenure_Validate_CapitalistFarmerNeedsWageLabour(t *testing.T) {
	t.Parallel()
	ft := simulation.FarmTenure{
		Form: simulation.TenantFormCapitalistFarmer, LeasePeriodYears: 99,
		RentPence: 960, CapitalAdvancedPence: 5760,
	}
	if err := ft.Validate(); err != simulation.ErrFarmTenureCapitalistWages {
		t.Fatalf("want ErrFarmTenureCapitalistWages, got %v", err)
	}
}

// The erosion is measured in the same money as the real rent, so it never
// exceeds the nominal sum, however far prices rise.
func TestComputeFarmersWindfall_NeverExceedsNominal(t *testing.T) {
	t.Parallel()
	md := simulation.MoneyDepreciation{DepreciationFactor: 0.25}
	got, err := simulation.ComputeFarmersWindfall(960, 0, md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.RentErosion != 720 || got.RentErosion+simulation.ComputeRealRent(960, md) != 960 {
		t.Fatalf("want erosion 720 = 960 - real rent, got %+v", got)
	}
}
