package simulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// § Westphalian flax (Ch. 30): peasants who all spun flax are forcibly
// expropriated; large flax-spinning and weaving establishments arise in
// their place. Their output, once self-consumed, enters the commodity market.
// These are Prussian peasants under Frederick II, not part of the English
// stage; households and output are illustrative (Marx gives no magnitudes).
var westphalianFlax = simulation.DomesticIndustry{
	ID:                simulation.DomesticIndustryID("5eed000000000000003001"),
	HistoricalStageID: simulation.HistoricalStageID("5eed000000000000003002"),
	Name:              "Westphalian flax spinning",
	HouseholdsEngaged: 2000,
	AnnualOutputPence: 48000,
}

func TestDomesticIndustryValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		if err := westphalianFlax.Validate(); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("name required", func(t *testing.T) {
		t.Parallel()
		d := westphalianFlax
		d.Name = ""
		if err := d.Validate(); err != simulation.ErrDomesticIndustryNameRequired {
			t.Errorf("want ErrDomesticIndustryNameRequired, got %v", err)
		}
	})

	t.Run("households non-positive", func(t *testing.T) {
		t.Parallel()
		d := westphalianFlax
		d.HouseholdsEngaged = 0
		if err := d.Validate(); err != simulation.ErrHouseholdsNonPositive {
			t.Errorf("want ErrHouseholdsNonPositive, got %v", err)
		}
	})

	t.Run("annual output non-positive", func(t *testing.T) {
		t.Parallel()
		d := westphalianFlax
		d.AnnualOutputPence = 0
		if err := d.Validate(); err != simulation.ErrAnnualOutputNonPositive {
			t.Errorf("want ErrAnnualOutputNonPositive, got %v", err)
		}
	})
}

func TestComputeMarketFormation(t *testing.T) {
	t.Parallel()

	// § peasant → commodity buyer: expropriation of 1500 Westphalian households
	// creates 1500 new wage workers who must now purchase what they once made.
	t.Run("Westphalian flax partial expropriation", func(t *testing.T) {
		t.Parallel()
		f := simulation.ComputeMarketFormation(westphalianFlax, 1500)

		if f.NewWageLabourers != f.LabourersProletarianised {
			t.Errorf("invariant: NewWageLabourers(%d) != LabourersProletarianised(%d)",
				f.NewWageLabourers, f.LabourersProletarianised)
		}
		if f.NewWageLabourers != 1500 {
			t.Errorf("want 1500 new wage labourers, got %d", f.NewWageLabourers)
		}
		// 1500 of 2000 households set free → three quarters of the 48000d
		// output returns as commodities they must buy with wages.
		if f.MarketSizePence != 36000 {
			t.Errorf("market size should be the expropriated share 36000, got %d", f.MarketSizePence)
		}
		if f.DomesticIndustryDestroyed {
			t.Error("partial expropriation should not mark industry as destroyed")
		}
		if f.Period != westphalianFlax.Name {
			t.Errorf("period should be %q, got %q", westphalianFlax.Name, f.Period)
		}
	})

	t.Run("total expropriation destroys domestic industry", func(t *testing.T) {
		t.Parallel()
		f := simulation.ComputeMarketFormation(westphalianFlax, 2000)
		if !f.DomesticIndustryDestroyed {
			t.Error("full expropriation should mark domestic industry as destroyed")
		}
		if f.MarketSizePence != westphalianFlax.AnnualOutputPence {
			t.Errorf("total expropriation should commoditise the whole output %d, got %d",
				westphalianFlax.AnnualOutputPence, f.MarketSizePence)
		}
	})

	t.Run("expropriation beyond households caps at whole output", func(t *testing.T) {
		t.Parallel()
		f := simulation.ComputeMarketFormation(westphalianFlax, 2500)
		if f.MarketSizePence != westphalianFlax.AnnualOutputPence {
			t.Errorf("market size must not exceed domestic output %d, got %d",
				westphalianFlax.AnnualOutputPence, f.MarketSizePence)
		}
		if f.NewWageLabourers != 2000 || f.LabourersProletarianised != 2000 {
			t.Errorf("an industry of 2000 households cannot release more: got %d/%d",
				f.LabourersProletarianised, f.NewWageLabourers)
		}
	})

	// § L-H1: the home market grows with expropriation, never ahead of it.
	t.Run("market grows monotonically with expropriation", func(t *testing.T) {
		t.Parallel()
		var prev simulation.Pence = -1
		for _, e := range []int64{0, 1, 500, 1000, 1500, 1999, 2000} {
			m := simulation.ComputeMarketFormation(westphalianFlax, e).MarketSizePence
			if m < prev {
				t.Errorf("market shrank from %d to %d at expropriated=%d", prev, m, e)
			}
			if m > westphalianFlax.AnnualOutputPence {
				t.Errorf("market %d exceeds domestic output at expropriated=%d", m, e)
			}
			prev = m
		}
	})

	t.Run("indivisible output rounds down without overflow", func(t *testing.T) {
		t.Parallel()
		di := simulation.DomesticIndustry{Name: "x", HouseholdsEngaged: 3, AnnualOutputPence: 10}
		if got := simulation.ComputeMarketFormation(di, 2).MarketSizePence; got != 6 {
			t.Errorf("2 of 3 households of 10d output: want 6, got %d", got)
		}
		big := simulation.DomesticIndustry{Name: "x", HouseholdsEngaged: 1 << 40, AnnualOutputPence: 1 << 60}
		if got := simulation.ComputeMarketFormation(big, 1<<39).MarketSizePence; got != 1<<59 {
			t.Errorf("half the households of 2^60 output: want 2^59, got %d", got)
		}
	})

	t.Run("zero expropriation", func(t *testing.T) {
		t.Parallel()
		f := simulation.ComputeMarketFormation(westphalianFlax, 0)
		if f.NewWageLabourers != 0 {
			t.Errorf("want 0 new wage labourers, got %d", f.NewWageLabourers)
		}
		if f.DomesticIndustryDestroyed {
			t.Error("zero expropriation should not destroy industry")
		}
		// No household set free, nothing to buy: no home market yet.
		if f.MarketSizePence != 0 {
			t.Errorf("zero expropriation should create no home market, got %d", f.MarketSizePence)
		}
	})

	t.Run("negative expropriation clamped to zero", func(t *testing.T) {
		t.Parallel()
		f := simulation.ComputeMarketFormation(westphalianFlax, -100)
		if f.NewWageLabourers != 0 {
			t.Errorf("negative expropriated should clamp to 0, got %d", f.NewWageLabourers)
		}
		if f.MarketSizePence != 0 {
			t.Errorf("negative expropriated should create no market, got %d", f.MarketSizePence)
		}
	})
}

// § Mirabeau's distinction (Ch. 30 l.21; footnote l.35): "grand manufactories"
// of hundreds under one director vs. the "discrete workshop". 200 workers is the
// chapter spec's fixture; output per worker (6,000 pence) and the 5,000 bp gain
// are ILLUSTRATIVE. Marx's footnote has Mirabeau favouring the separate
// workshops; reunie > separee is the model's own claim.
func TestManufactureOutputs(t *testing.T) {
	t.Parallel()

	reunie, separee, err := simulation.ManufactureOutputs(200, 6000, 5000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if separee.OutputPence != 1200000 || separee.IndependentProducers != 200 {
		t.Errorf("separee = %+v, want 200 producers / 1,200,000", separee)
	}
	if reunie.OutputPence != 1800000 || reunie.Workers != 200 {
		t.Errorf("reunie = %+v, want 200 workers / 1,800,000", reunie)
	}

	t.Run("zero gain gives equal output", func(t *testing.T) {
		t.Parallel()
		r, s, err := simulation.ManufactureOutputs(200, 6000, 0)
		if err != nil || r.OutputPence != s.OutputPence {
			t.Errorf("want equal output at zero gain, got %d vs %d (%v)", r.OutputPence, s.OutputPence, err)
		}
	})
	t.Run("negative gain rejected", func(t *testing.T) {
		t.Parallel()
		if _, _, err := simulation.ManufactureOutputs(200, 6000, -1); !errors.Is(err, simulation.ErrConcentrationGainNegative) {
			t.Errorf("want ErrConcentrationGainNegative, got %v", err)
		}
	})
	t.Run("non-positive workers and output rejected", func(t *testing.T) {
		t.Parallel()
		if _, _, err := simulation.ManufactureOutputs(0, 6000, 0); !errors.Is(err, simulation.ErrHouseholdsNonPositive) {
			t.Errorf("want ErrHouseholdsNonPositive, got %v", err)
		}
		if _, _, err := simulation.ManufactureOutputs(10, 0, 0); !errors.Is(err, simulation.ErrAnnualOutputNonPositive) {
			t.Errorf("want ErrAnnualOutputNonPositive, got %v", err)
		}
	})
}

// Home market created by expropriation, allocated across industries in
// registration order, each capped at its own households (R-6722aa). The
// 1,000-household weaving industry is ILLUSTRATIVE.
func TestAggregateHomeMarket(t *testing.T) {
	t.Parallel()

	weaving := simulation.DomesticIndustry{
		Name:              "Westphalian linen weaving",
		HouseholdsEngaged: 1000,
		AnnualOutputPence: 24000,
	}
	industries := []simulation.DomesticIndustry{westphalianFlax, weaving}

	t.Run("all households expropriated: whole output", func(t *testing.T) {
		t.Parallel()
		size := simulation.AggregateHomeMarket(industries, 3000)
		if size.CommoditisedOutputPence != 72000 {
			t.Errorf("want 72000, got %d", size.CommoditisedOutputPence)
		}
		if size.WageLabourers != 3000 || size.ExpropriatedAllocated != 3000 || size.HouseholdsEngaged != 3000 {
			t.Errorf("got %+v, want 3000 wage labourers/allocated/engaged", size)
		}
	})

	t.Run("partial expropriation fills industries in order", func(t *testing.T) {
		t.Parallel()
		// 2,500 households: flax (2,000) is destroyed -> 48,000; weaving takes 500 of 1,000 -> 12,000.
		size := simulation.AggregateHomeMarket(industries, 2500)
		if size.CommoditisedOutputPence != 60000 || size.WageLabourers != 2500 {
			t.Errorf("got %+v, want 60000 pence / 2500 labourers", size)
		}
	})

	t.Run("no expropriation, no home market", func(t *testing.T) {
		t.Parallel()
		size := simulation.AggregateHomeMarket(industries, 0)
		if size.CommoditisedOutputPence != 0 || size.WageLabourers != 0 || size.HouseholdsEngaged != 3000 {
			t.Errorf("got %+v, want no market but 3000 engaged", size)
		}
	})

	t.Run("expropriation beyond households is capped", func(t *testing.T) {
		t.Parallel()
		size := simulation.AggregateHomeMarket(industries, 9000)
		if size.WageLabourers != 3000 || size.CommoditisedOutputPence != 72000 {
			t.Errorf("got %+v, want capped at 3000 / 72000", size)
		}
	})

	t.Run("empty slice returns zero", func(t *testing.T) {
		t.Parallel()
		empty := simulation.AggregateHomeMarket(nil, 100)
		if empty.CommoditisedOutputPence != 0 || empty.WageLabourers != 0 {
			t.Errorf("empty industries should yield zero HomeMarketSize, got %+v", empty)
		}
	})
}

// Market formation bound by the stage's separation (R-a69baf).
func TestComputeMarketFormationWithinSeparation(t *testing.T) {
	t.Parallel()
	sep := simulation.ProducerSeparation{PreCapitalistWorkers: 5000, DisplacedWorkers: 1500, FreeProletarians: 1500}

	f, err := simulation.ComputeMarketFormationWithinSeparation(westphalianFlax, 1500, sep)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.NewWageLabourers != 1500 || f.MarketSizePence != 36000 {
		t.Errorf("got %+v, want 1500 labourers / 36000 pence", f)
	}
	if _, err := simulation.ComputeMarketFormationWithinSeparation(westphalianFlax, 1501, sep); !errors.Is(err, simulation.ErrExpropriatedExceedsSeparation) {
		t.Errorf("want ErrExpropriatedExceedsSeparation, got %v", err)
	}
	bad := simulation.ProducerSeparation{PreCapitalistWorkers: 10, DisplacedWorkers: 20, FreeProletarians: 20}
	if _, err := simulation.ComputeMarketFormationWithinSeparation(westphalianFlax, 5, bad); !errors.Is(err, simulation.ErrDisplacedExceedsPreCapitalist) {
		t.Errorf("an invalid separation must be rejected, got %v", err)
	}
}
