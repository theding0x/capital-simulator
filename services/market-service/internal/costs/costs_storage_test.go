package costs_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
)

// §II: costs of storage "differ from those mentioned under I by the fact that
// they enter to a certain extent into the value of the commodities, i.e., they
// increase the prices of commodities" — but when the supply is a stagnation,
// "they do not enter into the values of the commodities but constitute
// deductions, losses of value in the realisation of the value" (#526,
// R-b33d3b).
func TestStorageNature_NormalVersusStagnation(t *testing.T) {
	t.Parallel()
	if got := costs.StorageNature(true); got != costs.NaturePriceAdding {
		t.Errorf("voluntary supply: %s, want price_adding", got)
	}
	if got := costs.StorageNature(false); got != costs.NatureRealisationLoss {
		t.Errorf("involuntary supply: %s, want realisation_loss", got)
	}
	for _, k := range []costs.CirculationCostKind{costs.CostSupplyFormation, costs.CostCommoditySupply} {
		if got := costs.NatureOf(k); got != costs.NaturePriceAdding {
			t.Errorf("NatureOf(%s) without a supply = %s, want price_adding (the normal case)", k, got)
		}
	}
}

func TestNatureFor_StorageKindFollowsSupply(t *testing.T) {
	t.Parallel()
	stagnant := costs.CommoditySupply{ID: "cs-stagnant", IndustrialCapitalID: "ic-001", Pence: 100000, IsVoluntary: false}
	if got := costs.NatureFor(costs.CostCommoditySupply, &stagnant); got != costs.NatureRealisationLoss {
		t.Errorf("commodity_supply on a stagnant supply = %s, want realisation_loss", got)
	}
	normal := stagnant
	normal.IsVoluntary = true
	if got := costs.NatureFor(costs.CostSupplyFormation, &normal); got != costs.NaturePriceAdding {
		t.Errorf("supply_formation on a normal supply = %s, want price_adding", got)
	}
	if got := costs.NatureFor(costs.CostBookKeeping, &normal); got != costs.NatureValuePreserving {
		t.Errorf("book_keeping ignores the supply: %s", got)
	}
}

func TestNewStorageCirculationCost(t *testing.T) {
	t.Parallel()
	at := time.Date(1871, 1, 1, 0, 0, 0, 0, time.UTC)
	stagnant := costs.CommoditySupply{ID: "cs-stagnant", IndustrialCapitalID: "ic-001", Pence: 100000}
	c, err := costs.NewStorageCirculationCost(stagnant, costs.CostCommoditySupply, 1000, at)
	if err != nil {
		t.Fatal(err)
	}
	if c.Nature != costs.NatureRealisationLoss || c.CommoditySupplyID != "cs-stagnant" || c.IndustrialCapitalID != "ic-001" {
		t.Errorf("cost = %+v", c)
	}
	if _, err := costs.NewStorageCirculationCost(stagnant, costs.CostBookKeeping, 1000, at); !errors.Is(err, costs.ErrInvalidCirculationCost) {
		t.Errorf("non-storage kind on a supply: err = %v", err)
	}
}

func TestNewCirculationCost_UnknownKind(t *testing.T) {
	t.Parallel()
	if _, err := costs.NewCirculationCost("ic-001", "tea_and_biscuits", 10, time.Now()); !errors.Is(err, costs.ErrInvalidCirculationCost) {
		t.Errorf("unknown kind: err = %v", err)
	}
}

// §II(a): "The costs of supply formation consist: 1) of a quantitative
// diminution of the mass of the products (for instance in the case of a flour
// supply); 2) of a deterioration of quality; 3) of the materialised and living
// labour required for the preservation of the supply" (#526, R-5a7842). The
// buildings, the labour of storing and the labour of protecting are the
// materialised and living labour of the third.
func TestStorageCost_MarxThreeBuckets(t *testing.T) {
	t.Parallel()
	sc := costs.StorageCost{
		QuantitativeLossPence:   40,
		QualitativeLossPence:    60,
		BuildingPence:           500,
		LabourPence:             300,
		PreservationLabourPence: 200,
	}
	if err := sc.Validate(); err != nil {
		t.Fatal(err)
	}
	for kind, want := range map[costs.SupplyDeteriorationKind]costs.Pence{
		costs.DeteriorationQuantitative: 40,
		costs.DeteriorationQualitative:  60,
		costs.DeteriorationLabour:       1000,
	} {
		if got := sc.Bucket(kind); got != want {
			t.Errorf("Bucket(%s) = %d, want %d", kind, got, want)
		}
	}
	if got := sc.Total(); got != 1100 {
		t.Errorf("Total() = %d, want 1100", got)
	}
}

func TestStorageCost_Validate(t *testing.T) {
	t.Parallel()
	for name, sc := range map[string]costs.StorageCost{
		"negative mass loss":    {QuantitativeLossPence: -1},
		"negative quality loss": {QualitativeLossPence: -1},
		"negative building":     {BuildingPence: -1},
		"sum overflows":         {BuildingPence: math.MaxInt64, LabourPence: 1},
	} {
		if err := sc.Validate(); !errors.Is(err, costs.ErrInvalidStorageCost) {
			t.Errorf("%s: err = %v, want ErrInvalidStorageCost", name, err)
		}
	}
}

// The stagnation link (R-5a7842): an involuntary supply may name the Ch. 4
// StageBlock (simulation-engine) that holds its capital in commodity-form; a
// voluntary supply may not, since it is no stagnation.
func TestCommoditySupply_Validate_StageBlock(t *testing.T) {
	t.Parallel()
	stagnant := costs.CommoditySupply{IndustrialCapitalID: "ic-001", Pence: 100000, StageBlockID: "5eed00000000000000004b01"}
	if err := stagnant.Validate(); err != nil {
		t.Errorf("involuntary with block: %v", err)
	}
	normal := stagnant
	normal.IsVoluntary = true
	if err := normal.Validate(); !errors.Is(err, costs.ErrInvalidCommoditySupply) {
		t.Errorf("voluntary with block: err = %v", err)
	}
	for name, s := range map[string]costs.CommoditySupply{
		"no capital":       {Pence: 1},
		"negative pence":   {IndustrialCapitalID: "ic-001", Pence: -1},
		"block not hex":    {IndustrialCapitalID: "ic-001", StageBlockID: "5EED00000000000000004B01"},
		"block wrong size": {IndustrialCapitalID: "ic-001", StageBlockID: "5eed"},
	} {
		if err := s.Validate(); !errors.Is(err, costs.ErrInvalidCommoditySupply) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// R-87dab0: the deduction is computed, not only labelled. Seed 00006 for the
// Spinning Mill 1871: book-keeping 1,200 (§I), a normal supply and a stagnant
// supply of 100,000 each with the same 1,000 of storage, and one transport
// cost. §I and the stagnant storage are deducted from surplus-value; the
// normal storage is added to price; transport adds value.
func TestAggregate_DeductsFromSurplusValue(t *testing.T) {
	t.Parallel()
	at := time.Date(1871, 1, 1, 0, 0, 0, 0, time.UTC)
	normal := costs.CommoditySupply{ID: "cs-normal", IndustrialCapitalID: "ic-001", Pence: 100000, IsVoluntary: true}
	stagnant := costs.CommoditySupply{ID: "cs-stagnant", IndustrialCapitalID: "ic-001", Pence: 100000}
	book, _ := costs.NewCirculationCost("ic-001", costs.CostBookKeeping, 1200, at)
	carriage, _ := costs.NewCirculationCost("ic-001", costs.CostTransportation, 500, at)
	storage := []costs.StorageCost{
		{CommoditySupplyID: "cs-normal", BuildingPence: 500, LabourPence: 300, PreservationLabourPence: 200},
		{CommoditySupplyID: "cs-stagnant", BuildingPence: 500, LabourPence: 300, PreservationLabourPence: 200},
	}
	got, err := costs.Aggregate("ic-001", "1871", []costs.CirculationCost{book, carriage},
		[]costs.CommoditySupply{normal, stagnant}, storage)
	if err != nil {
		t.Fatal(err)
	}
	if got.DeductionFromSurplusValuePence != 2200 {
		t.Errorf("deduction = %d, want 2200 (1,200 book-keeping + 1,000 stagnant storage)", got.DeductionFromSurplusValuePence)
	}
	if got.PriceAdditionPence != 1000 {
		t.Errorf("price addition = %d, want 1000 (normal storage)", got.PriceAdditionPence)
	}
	if got.TotalTransportPence != 500 {
		t.Errorf("transport = %d, want 500", got.TotalTransportPence)
	}
	if got.TotalFauxFraisPence != 3200 {
		t.Errorf("faux frais = %d, want 3200 (all unproductive costs)", got.TotalFauxFraisPence)
	}
	net, err := costs.NetSurplusValue(10000, got)
	if err != nil || net != 7800 {
		t.Errorf("NetSurplusValue(10000) = %d, %v; want 7800", net, err)
	}
	if _, err := costs.NetSurplusValue(-1, got); err == nil {
		t.Error("negative surplus-value should be refused")
	}
}

func TestAggregate_StorageOnUnknownSupplyRefused(t *testing.T) {
	t.Parallel()
	_, err := costs.Aggregate("ic-001", "", nil, nil, []costs.StorageCost{{CommoditySupplyID: "cs-elsewhere", BuildingPence: 1}})
	if !errors.Is(err, costs.ErrInvalidStorageCost) {
		t.Errorf("err = %v, want ErrInvalidStorageCost", err)
	}
}

func TestAggregate_UnknownNatureRefused(t *testing.T) {
	t.Parallel()
	c := costs.CirculationCost{IndustrialCapitalID: "ic-001", Kind: costs.CostBookKeeping, Pence: 1}
	if _, err := costs.Aggregate("ic-001", "", []costs.CirculationCost{c}, nil, nil); !errors.Is(err, costs.ErrInvalidCirculationCost) {
		t.Errorf("empty nature: err = %v, want ErrInvalidCirculationCost", err)
	}
}

func TestAggregate_Overflow(t *testing.T) {
	t.Parallel()
	at := time.Now()
	a, _ := costs.NewCirculationCost("ic-001", costs.CostBookKeeping, math.MaxInt64, at)
	b, _ := costs.NewCirculationCost("ic-001", costs.CostBookKeeping, 1, at)
	if _, err := costs.Aggregate("ic-001", "", []costs.CirculationCost{a, b}, nil, nil); !errors.Is(err, costs.ErrAggregateOverflow) {
		t.Errorf("err = %v, want ErrAggregateOverflow", err)
	}
}
