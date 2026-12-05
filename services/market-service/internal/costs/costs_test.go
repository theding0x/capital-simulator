package costs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
)

// --- NatureOf ---------------------------------------------------------------

// §I: the genuine costs of circulation, "which originate in a mere change of
// form of value … do not enter into the value of commodities" (§II opening).
// Storage kinds are §II and are tested in costs_storage_test.go.
func TestNatureOf_FauxFrais(t *testing.T) {
	t.Parallel()
	fauxFrais := []costs.CirculationCostKind{
		costs.CostPurchaseSaleTime,
		costs.CostBookKeeping,
		costs.CostMoneyAsFauxFraisKind,
	}
	for _, k := range fauxFrais {
		k := k
		t.Run(string(k), func(t *testing.T) {
			t.Parallel()
			if got := costs.NatureOf(k); got != costs.NatureValuePreserving {
				t.Errorf("NatureOf(%s) = %s, want value_preserving", k, got)
			}
		})
	}
}

func TestNatureOf_Transportation_ValueAdding(t *testing.T) {
	t.Parallel()
	if got := costs.NatureOf(costs.CostTransportation); got != costs.NatureValueAdding {
		t.Errorf("NatureOf(transportation) = %s, want value_adding", got)
	}
}

// --- NewCirculationCost -----------------------------------------------------

func TestNewCirculationCost_Happy(t *testing.T) {
	t.Parallel()
	c, err := costs.NewCirculationCost("ic-001", costs.CostBookKeeping, 1200, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.ID == "" {
		t.Error("ID should be set")
	}
	if c.Nature != costs.NatureValuePreserving {
		t.Errorf("Nature = %s, want value_preserving", c.Nature)
	}
}

func TestNewCirculationCost_Transportation_NatureValueAdding(t *testing.T) {
	t.Parallel()
	c, err := costs.NewCirculationCost("ic-002", costs.CostTransportation, 500, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Nature != costs.NatureValueAdding {
		t.Errorf("Nature = %s, want value_adding", c.Nature)
	}
}

func TestNewCirculationCost_EmptyCapitalID_Error(t *testing.T) {
	t.Parallel()
	_, err := costs.NewCirculationCost("", costs.CostBookKeeping, 100, time.Now())
	if err == nil {
		t.Error("expected error for empty IndustrialCapitalID")
	}
}

func TestNewCirculationCost_NegativePence_Error(t *testing.T) {
	t.Parallel()
	_, err := costs.NewCirculationCost("ic-003", costs.CostBookKeeping, -1, time.Now())
	if err == nil {
		t.Error("expected error for negative pence")
	}
}

// --- CirculationAgent -------------------------------------------------------

// §I(a): "He may receive daily the value of the product of eight working-hours,
// yet functions ten. But the two hours of surplus-labour he performs do not
// produce value anymore than his eight hours of necessary labour."
//
// Fixture: Spinning Mill 1871 seller — 480 necessary + 120 surplus minutes.
func TestCirculationAgent_ValueContribution_AlwaysZero(t *testing.T) {
	t.Parallel()
	agent := costs.CirculationAgent{
		ID:                     costs.NewCirculationAgentID(),
		IndustrialCapitalID:    "ic-spinner-1871",
		Role:                   costs.RoleSeller,
		WageRatePence:          480,
		LabourMinutesNecessary: 480,
		LabourMinutesSurplus:   120,
	}
	if got := agent.ValueContribution(); got != 0 {
		t.Errorf("ValueContribution() = %d, want 0", got)
	}
}

func TestCirculationAgent_WageEffectivePence_ReducedBySurplus(t *testing.T) {
	t.Parallel()
	// 480 necessary + 120 surplus = 600 total; effective wage = 480 × 480/600 = 384
	agent := costs.CirculationAgent{
		WageRatePence:          480,
		LabourMinutesNecessary: 480,
		LabourMinutesSurplus:   120,
	}
	got := agent.WageEffectivePence()
	want := costs.Pence(384)
	if got != want {
		t.Errorf("WageEffectivePence() = %d, want %d", got, want)
	}
}

func TestCirculationAgent_WageEffectivePence_ZeroTotal_NoDiv(t *testing.T) {
	t.Parallel()
	agent := costs.CirculationAgent{WageRatePence: 100}
	if got := agent.WageEffectivePence(); got != 0 {
		t.Errorf("WageEffectivePence() with zero labour = %d, want 0", got)
	}
}

// §I(b): Spinning Mill 1871 book-keeper at 1,000 pence/week labour + 200 stationery = 1,200.
func TestNewCirculationCost_BookKeeping_Nature(t *testing.T) {
	t.Parallel()
	c, err := costs.NewCirculationCost("ic-spinner-1871", costs.CostBookKeeping, 1200, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c.Nature != costs.NatureValuePreserving {
		t.Error("book-keeping cost must be value_preserving")
	}
}

// --- StorageCost ------------------------------------------------------------

func TestStorageCost_Total(t *testing.T) {
	t.Parallel()
	// §II(b) voluntary supply: building 500 + labour 300 + preservation 200 = 1000.
	sc := costs.StorageCost{
		ID:                      costs.NewStorageCostID(),
		CommoditySupplyID:       "cs-001",
		BuildingPence:           500,
		LabourPence:             300,
		PreservationLabourPence: 200,
	}
	if got := sc.Total(); got != 1000 {
		t.Errorf("Total() = %d, want 1000", got)
	}
}

// --- TransportTariff --------------------------------------------------------

// §III Birmingham glass: historic 10s/ton over 50 miles = 120d / 50 =
// 2.4d/ton-mile = 240 centipence (#526, R-fdde40: formerly 24 whole pence,
// ten times the text). Modern: the railway charges 3× to cover breakage.
func TestTransportTariff_EffectiveRate_BreakageRisk3x(t *testing.T) {
	t.Parallel()
	tariff := costs.TransportTariff{
		BaseCentipencePerTonMile:          240,
		BreakageRiskMultiplierBasisPoints: 30000,
	}
	got := tariff.EffectiveRateCentipencePerTonMile()
	want := costs.Centipence(720)
	if got != want {
		t.Errorf("EffectiveRateCentipencePerTonMile() = %d, want %d", got, want)
	}
}

func TestTransportTariff_EffectiveRate_NoMultiplier(t *testing.T) {
	t.Parallel()
	tariff := costs.TransportTariff{BaseCentipencePerTonMile: 1000}
	if got := tariff.EffectiveRateCentipencePerTonMile(); got != 1000 {
		t.Errorf("EffectiveRateCentipencePerTonMile() with no multiplier = %d, want 1000", got)
	}
}

func TestTransportTariff_EffectiveRate_FragilityBeatsBreakage(t *testing.T) {
	t.Parallel()
	tariff := costs.TransportTariff{
		BaseCentipencePerTonMile:          1000,
		FragilityMultiplierBasisPoints:    20000,
		BreakageRiskMultiplierBasisPoints: 15000,
	}
	if got := tariff.EffectiveRateCentipencePerTonMile(); got != 2000 {
		t.Errorf("EffectiveRateCentipencePerTonMile() = %d, want 2000", got)
	}
}

// --- TransportLeg -----------------------------------------------------------

func TestTransportLeg_AddedValue(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{
		LabourCostPence:       300,
		MeansOfTransportPence: 100,
		SurplusPence:          50,
	}
	if got := leg.AddedValue(); got != 450 {
		t.Errorf("AddedValue() = %d, want 450", got)
	}
}

func TestTransportLeg_AddedValue_ZeroForEmptyLeg(t *testing.T) {
	t.Parallel()
	var leg costs.TransportLeg
	if got := leg.AddedValue(); got != 0 {
		t.Errorf("empty TransportLeg.AddedValue() = %d, want 0", got)
	}
}

// --- TransportValue: the law of §III --------------------------------------
//
// "The absolute magnitude of the value which transportation adds to the
// commodities stands in inverse proportion to the productive power of the
// transport industry and in direct proportion to the distance traveled."

// birminghamGlass is the §III fixture: 10s per ton within 50 miles of
// Birmingham, i.e. 2.4d = 240 centipence per ton-mile, no multiplier.
func birminghamGlass() costs.TransportTariff {
	return costs.TransportTariff{CommodityID: "glass-birmingham-historic", BaseCentipencePerTonMile: 240}
}

// A full 50 miles (80,450 m) × 1 tonne × 2.4d/ton-mile = 120d = 10s, Marx's
// figure for "about 10 s. per ton, within 50 miles of Birmingham".
func TestTransportValue_BirminghamTenShillingsPerTon(t *testing.T) {
	t.Parallel()
	got, err := costs.TransportValue(80450, costs.GramsPerTonne, birminghamGlass())
	if err != nil {
		t.Fatalf("TransportValue: %v", err)
	}
	if got != 120 {
		t.Errorf("TransportValue = %d, want 120 (10s)", got)
	}
}

// Direct proportion to distance: doubling DistanceMeters doubles the value.
func TestTransportValue_DirectlyProportionalToDistance(t *testing.T) {
	t.Parallel()
	short, err := costs.TransportValue(80450, costs.GramsPerTonne, birminghamGlass())
	if err != nil {
		t.Fatal(err)
	}
	long, err := costs.TransportValue(2*80450, costs.GramsPerTonne, birminghamGlass())
	if err != nil {
		t.Fatal(err)
	}
	if long != 2*short {
		t.Errorf("doubling distance: got %d, want %d", long, 2*short)
	}
	if long <= short {
		t.Errorf("value must rise with distance: short=%d long=%d", short, long)
	}
}

// Inverse proportion to productivity: halving the productive power of the
// transport industry doubles the per-ton-mile rate, and so doubles the value.
func TestTransportValue_InverselyProportionalToProductivity(t *testing.T) {
	t.Parallel()
	productive := birminghamGlass()
	halfAsProductive := productive
	halfAsProductive.BaseCentipencePerTonMile = 2 * productive.BaseCentipencePerTonMile

	v1, err := costs.TransportValue(80450, costs.GramsPerTonne, productive)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := costs.TransportValue(80450, costs.GramsPerTonne, halfAsProductive)
	if err != nil {
		t.Fatal(err)
	}
	if v2 != 2*v1 {
		t.Errorf("halving productivity: got %d, want %d", v2, 2*v1)
	}
}

// Weight enters as tonnage: doubling the load doubles the value.
func TestTransportValue_ProportionalToWeight(t *testing.T) {
	t.Parallel()
	one, _ := costs.TransportValue(80450, costs.GramsPerTonne, birminghamGlass())
	two, _ := costs.TransportValue(80450, 2*costs.GramsPerTonne, birminghamGlass())
	if two != 2*one {
		t.Errorf("doubling weight: got %d, want %d", two, 2*one)
	}
}

// §III Birmingham glass, modern: the railway charges three times the old
// rate "to cover risk of breakage", which Marx gives among the "routine
// pretexts for fraudulent charges". The charge triples; the value the
// carriage adds does not (#526, R-fdde40).
func TestTransportValue_BreakageRiskRaisesChargeNotValue(t *testing.T) {
	t.Parallel()
	modern := birminghamGlass()
	modern.BreakageRiskMultiplierBasisPoints = 30000
	value, err := costs.TransportValue(80450, costs.GramsPerTonne, modern)
	if err != nil {
		t.Fatal(err)
	}
	if value != 120 {
		t.Errorf("TransportValue = %d, want 120 (breakage risk adds no value)", value)
	}
	charge, err := costs.TransportCharge(80450, costs.GramsPerTonne, modern)
	if err != nil {
		t.Fatal(err)
	}
	if charge != 360 {
		t.Errorf("TransportCharge = %d, want 360 (3 × 10s)", charge)
	}
}

// A huge client-supplied rate must not wrap negative: the rate is scaled
// inside the arbitrary-precision product, and an unrepresentable result is
// refused rather than stored.
func TestTransportValue_HugeRateDoesNotWrap(t *testing.T) {
	t.Parallel()
	tariff := costs.TransportTariff{BaseCentipencePerTonMile: 1 << 50, FragilityMultiplierBasisPoints: 30000}
	got, err := costs.TransportValue(80450, costs.GramsPerTonne, tariff)
	if err != nil {
		t.Fatal(err)
	}
	if got <= 0 {
		t.Fatalf("TransportValue = %d, want positive", got)
	}
	if r := tariff.EffectiveRateCentipencePerTonMile(); r <= 0 {
		t.Fatalf("EffectiveRate = %d, want positive (saturated)", r)
	}
}

func TestTransportTariff_Validate(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]costs.TransportTariff{
		"base":      {BaseCentipencePerTonMile: -1},
		"fragility": {BaseCentipencePerTonMile: 240, FragilityMultiplierBasisPoints: -1},
		"breakage":  {BaseCentipencePerTonMile: 240, BreakageRiskMultiplierBasisPoints: -1},
	} {
		if err := tt.Validate(); !errors.Is(err, costs.ErrInvalidTransportTariff) {
			t.Errorf("%s: err = %v, want ErrInvalidTransportTariff", name, err)
		}
	}
	if err := birminghamGlass().Validate(); err != nil {
		t.Errorf("Birmingham glass: unexpected %v", err)
	}
}

// Fragility is labour of careful handling, so it does enter the value.
func TestTransportValue_FragilityRaisesValue(t *testing.T) {
	t.Parallel()
	fragile := birminghamGlass()
	fragile.FragilityMultiplierBasisPoints = 20000
	got, err := costs.TransportValue(80450, costs.GramsPerTonne, fragile)
	if err != nil {
		t.Fatal(err)
	}
	if got != 240 {
		t.Errorf("TransportValue = %d, want 240 (2 × 10s)", got)
	}
}

func TestTransportValue_ZeroDistanceAddsNoValue(t *testing.T) {
	t.Parallel()
	got, err := costs.TransportValue(0, costs.GramsPerTonne, birminghamGlass())
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Errorf("TransportValue at zero distance = %d, want 0", got)
	}
}

func TestTransportValue_RejectsNegativeInputs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		distance int64
		weight   int64
		base     costs.Centipence
	}{
		{"distance", -1, costs.GramsPerTonne, 240},
		{"weight", 80450, -1, 240},
		{"rate", 80450, costs.GramsPerTonne, -240},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := costs.TransportValue(tc.distance, tc.weight, costs.TransportTariff{BaseCentipencePerTonMile: tc.base})
			if !errors.Is(err, costs.ErrInvalidTransportLeg) {
				t.Errorf("err = %v, want ErrInvalidTransportLeg", err)
			}
		})
	}
}

// Large but realistic legs (1,000 t over 1,000 km at 3x) must not overflow.
func TestTransportValue_NoOverflowOnLargeLegs(t *testing.T) {
	t.Parallel()
	tariff := costs.TransportTariff{BaseCentipencePerTonMile: 240, FragilityMultiplierBasisPoints: 30000}
	got, err := costs.TransportValue(1_000_000_000, 1000*costs.GramsPerTonne, tariff)
	if err != nil {
		t.Fatal(err)
	}
	// 1,000,000 km / 1.609 km per mile × 1,000 t × 7.2d ≈ 4.4748e9
	if got < 4_474_000_000 || got > 4_476_000_000 {
		t.Errorf("TransportValue = %d, want ≈ 4,474,829,086", got)
	}
}

// --- TransportLeg.PricedBy ---------------------------------------------------

// The tariff fixes the magnitude; the caller's components fix only the
// composition (transferred wear of means of transport, labour, surplus).
func TestTransportLeg_PricedBy_MagnitudeFromTariff(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{
		DistanceMeters:        80450,
		WeightGrams:           costs.GramsPerTonne,
		LabourCostPence:       100,
		MeansOfTransportPence: 20,
	}
	priced, err := leg.PricedBy(birminghamGlass())
	if err != nil {
		t.Fatalf("PricedBy: %v", err)
	}
	if priced.AddedValue() != 120 {
		t.Errorf("AddedValue = %d, want 120", priced.AddedValue())
	}
	if priced.LabourCostPence != 100 || priced.MeansOfTransportPence != 20 || priced.SurplusPence != 0 {
		t.Errorf("composition = %d/%d/%d, want 100/20/0 (5:1:0 preserved)",
			priced.LabourCostPence, priced.MeansOfTransportPence, priced.SurplusPence)
	}
}

// Replaces the former tautology: the leg's distance, not hand-doubled
// addends, now drives AddedValue().
func TestTransportLeg_AddedValue_MonotonicInDistance(t *testing.T) {
	t.Parallel()
	short := costs.TransportLeg{DistanceMeters: 80450, WeightGrams: costs.GramsPerTonne,
		LabourCostPence: 3, MeansOfTransportPence: 1, SurplusPence: 1}
	long := short
	long.DistanceMeters = 2 * short.DistanceMeters

	ps, err := short.PricedBy(birminghamGlass())
	if err != nil {
		t.Fatal(err)
	}
	pl, err := long.PricedBy(birminghamGlass())
	if err != nil {
		t.Fatal(err)
	}
	if pl.AddedValue() != 2*ps.AddedValue() {
		t.Errorf("doubling DistanceMeters: AddedValue %d, want %d", pl.AddedValue(), 2*ps.AddedValue())
	}
}

func TestTransportLeg_AddedValue_AntitonicInProductivity(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{DistanceMeters: 80450, WeightGrams: costs.GramsPerTonne,
		LabourCostPence: 3, MeansOfTransportPence: 1, SurplusPence: 1}
	lessProductive := birminghamGlass()
	lessProductive.BaseCentipencePerTonMile *= 2

	p1, err := leg.PricedBy(birminghamGlass())
	if err != nil {
		t.Fatal(err)
	}
	p2, err := leg.PricedBy(lessProductive)
	if err != nil {
		t.Fatal(err)
	}
	if p2.AddedValue() != 2*p1.AddedValue() {
		t.Errorf("halving productivity: AddedValue %d, want %d", p2.AddedValue(), 2*p1.AddedValue())
	}
}

// Rounding remainders are distributed so the parts always sum to the whole.
func TestTransportLeg_PricedBy_PartsSumExactly(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{DistanceMeters: 80450, WeightGrams: costs.GramsPerTonne,
		LabourCostPence: 1, MeansOfTransportPence: 1, SurplusPence: 1}
	priced, err := leg.PricedBy(costs.TransportTariff{BaseCentipencePerTonMile: 2500}) // 1250, not divisible by 3
	if err != nil {
		t.Fatal(err)
	}
	if priced.AddedValue() != 1250 {
		t.Errorf("AddedValue = %d, want 1250", priced.AddedValue())
	}
}

func TestTransportLeg_PricedBy_RequiresComposition(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{DistanceMeters: 80450, WeightGrams: costs.GramsPerTonne}
	if _, err := leg.PricedBy(birminghamGlass()); !errors.Is(err, costs.ErrInvalidTransportLeg) {
		t.Errorf("err = %v, want ErrInvalidTransportLeg", err)
	}
}

func TestTransportLeg_PricedBy_RejectsNegativeComponent(t *testing.T) {
	t.Parallel()
	leg := costs.TransportLeg{DistanceMeters: 80450, WeightGrams: costs.GramsPerTonne,
		LabourCostPence: 10, SurplusPence: -1}
	if _, err := leg.PricedBy(birminghamGlass()); !errors.Is(err, costs.ErrInvalidTransportLeg) {
		t.Errorf("err = %v, want ErrInvalidTransportLeg", err)
	}
}

// §III Birmingham glass: relative transport share rises as commodity value falls.
// £11/crate → transport fraction; £2/crate → transport fraction ≈ 5.5× larger.
func TestTransportLeg_RelativeShareInverselyProportionalToValue(t *testing.T) {
	t.Parallel()
	addedValue := costs.Pence(120)
	historicCrateValue := costs.Pence(2640) // £11 × 240
	modernCrateValue := costs.Pence(480)    // £2  × 240

	historicShare := float64(addedValue) / float64(historicCrateValue)
	modernShare := float64(addedValue) / float64(modernCrateValue)

	if modernShare <= historicShare {
		t.Errorf("modern share (%f) should exceed historic share (%f)", modernShare, historicShare)
	}
	ratio := modernShare / historicShare
	if ratio < 5.0 || ratio > 6.0 {
		t.Errorf("ratio modernShare/historicShare = %f, want ≈5.5", ratio)
	}
}

// §I(c): National gold reserve 1,000,000 pence, 1% annual wear = 10,000 replacement.
func TestMoneyAsFauxFrais_AnnualReplacement(t *testing.T) {
	t.Parallel()
	mf := costs.MoneyAsFauxFrais{
		ID:                     costs.NewMoneyAsFauxFraisID(),
		Pence:                  1_000_000,
		AnnualReplacementPence: 10_000,
	}
	if mf.AnnualReplacementPence <= 0 {
		t.Error("AnnualReplacementPence must be positive")
	}
	if mf.AnnualReplacementPence >= mf.Pence {
		t.Error("AnnualReplacementPence must be less than total reserve")
	}
}
