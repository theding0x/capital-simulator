package simulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// England 15th–18th c. — the canonical fixture used throughout the tests
// below. Magnitudes are pedagogical and mirror 00011_ch26_seed.sql.
func englandStage() simulation.HistoricalStage {
	return simulation.HistoricalStage{
		Name:        "England 15th-18th c.",
		Description: "agrarian expropriation creating free proletariat",
		PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
			{Period: "1450-1640", Method: "enclosure of common lands", LabourersExpropriated: 40000, CapitalFormed: 80000},
			{Period: "1500-1640", Method: "expropriation of church property", LabourersExpropriated: 15000, CapitalFormed: 30000},
			{Period: "1500-1800", Method: "colonial plunder and slave trade", LabourersExpropriated: 0, CapitalFormed: 90000},
		},
	}
}

func TestPrimitiveAccumulation_ValidateRequiresPositiveCapital(t *testing.T) {
	t.Parallel()
	p := simulation.PrimitiveAccumulation{Period: "X", Method: "y", LabourersExpropriated: 1, CapitalFormed: 0}
	if err := p.Validate(); !errors.Is(err, simulation.ErrCapitalFormedNonPositive) {
		t.Fatalf("want ErrCapitalFormedNonPositive, got %v", err)
	}
}

func TestPrimitiveAccumulation_ValidateRejectsNegativeLabourers(t *testing.T) {
	t.Parallel()
	p := simulation.PrimitiveAccumulation{Period: "X", Method: "y", LabourersExpropriated: -1, CapitalFormed: 100}
	if err := p.Validate(); !errors.Is(err, simulation.ErrLabourersNegative) {
		t.Fatalf("want ErrLabourersNegative, got %v", err)
	}
}

func TestPrimitiveAccumulation_ValidateAcceptsCanonical(t *testing.T) {
	t.Parallel()
	for _, p := range englandStage().PrimitiveAccumulations {
		if err := p.Validate(); err != nil {
			t.Fatalf("England episode %q failed validation: %v", p.Method, err)
		}
	}
}

// Invariant (#582, R-29a14e/R-44f336): Free <= Displaced <= PreCapitalist.
func TestProducerSeparation_ChainOfInequalities(t *testing.T) {
	t.Parallel()
	good := simulation.ProducerSeparation{PreCapitalistWorkers: 100000, DisplacedWorkers: 40000, FreeProletarians: 40000}
	if err := good.Validate(); err != nil {
		t.Fatalf("conservation case rejected: %v", err)
	}
	// Not every dispossessed producer becomes a free proletarian (Ch. 27/28).
	fewerFree := simulation.ProducerSeparation{PreCapitalistWorkers: 100000, DisplacedWorkers: 40000, FreeProletarians: 30000}
	if err := fewerFree.Validate(); err != nil {
		t.Fatalf("Free < Displaced must be valid: %v", err)
	}
	moreFree := simulation.ProducerSeparation{PreCapitalistWorkers: 100000, DisplacedWorkers: 40000, FreeProletarians: 50000}
	if err := moreFree.Validate(); !errors.Is(err, simulation.ErrSeparationMismatch) {
		t.Fatalf("want ErrSeparationMismatch, got %v", err)
	}
	tooMany := simulation.ProducerSeparation{PreCapitalistWorkers: 30000, DisplacedWorkers: 40000, FreeProletarians: 40000}
	if err := tooMany.Validate(); !errors.Is(err, simulation.ErrDisplacedExceedsPreCapitalist) {
		t.Fatalf("want ErrDisplacedExceedsPreCapitalist, got %v", err)
	}
}

func TestProducerSeparation_RejectsNegative(t *testing.T) {
	t.Parallel()
	s := simulation.ProducerSeparation{PreCapitalistWorkers: -1, DisplacedWorkers: 0, FreeProletarians: 0}
	if err := s.Validate(); !errors.Is(err, simulation.ErrLabourersNegative) {
		t.Fatalf("want ErrLabourersNegative, got %v", err)
	}
}

func TestHistoricalStage_ValidateRequiresName(t *testing.T) {
	t.Parallel()
	stage := englandStage()
	stage.Name = ""
	if err := stage.Validate(); err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestHistoricalStage_ValidateRequiresAtLeastOneEpisode(t *testing.T) {
	t.Parallel()
	stage := englandStage()
	stage.PrimitiveAccumulations = nil
	if err := stage.Validate(); !errors.Is(err, simulation.ErrStageEmpty) {
		t.Fatalf("want ErrStageEmpty, got %v", err)
	}
}

func TestHistoricalStage_ValidateBubblesEpisodeError(t *testing.T) {
	t.Parallel()
	stage := englandStage()
	stage.PrimitiveAccumulations[1].CapitalFormed = 0
	if err := stage.Validate(); !errors.Is(err, simulation.ErrCapitalFormedNonPositive) {
		t.Fatalf("want ErrCapitalFormedNonPositive, got %v", err)
	}
}

func TestHistoricalStage_Totals(t *testing.T) {
	t.Parallel()
	stage := englandStage()
	if got, want := stage.TotalCapitalFormed(), simulation.Pence(200000); got != want {
		t.Errorf("TotalCapitalFormed = %d, want %d", got, want)
	}
	if got, want := stage.TotalLabourersExpropriated(), int64(55000); got != want {
		t.Errorf("TotalLabourersExpropriated = %d, want %d", got, want)
	}
}

func TestSeparationFromStage_ConservesDispossessed(t *testing.T) {
	t.Parallel()
	stage := englandStage() // 55_000 total dispossessed (illustrative magnitudes)
	sep, err := simulation.SeparationFromStage(stage, 100000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sep.DisplacedWorkers != 55000 {
		t.Errorf("DisplacedWorkers = %d, want 55000", sep.DisplacedWorkers)
	}
	if sep.FreeProletarians != sep.DisplacedWorkers {
		t.Errorf("FreeProletarians = %d, want == DisplacedWorkers (%d)", sep.FreeProletarians, sep.DisplacedWorkers)
	}
}

func TestSeparationFromStage_RejectsMoreThanPopulation(t *testing.T) {
	t.Parallel()
	stage := englandStage() // 55_000 total dispossessed
	if _, err := simulation.SeparationFromStage(stage, 50000); !errors.Is(err, simulation.ErrDisplacedExceedsPreCapitalist) {
		t.Fatalf("want ErrDisplacedExceedsPreCapitalist, got %v", err)
	}
}

// Both episodes are ILLUSTRATIVE: Marx gives no count of new proletarians.
func TestSeparationFromTransition_FreeNeverExceedsDisplaced(t *testing.T) {
	t.Parallel()
	tr := simulation.AgrarianTransition{
		Episodes: []simulation.ExpropriationEpisode{
			{Period: "illustrative A", PeasantsDispossessed: 15000, NewProletarians: 15000},
			{Period: "illustrative", PeasantsDispossessed: 10000, NewProletarians: 7000},
		},
		TotalProletarians: 22000,
	}
	sep, err := simulation.SeparationFromTransition(tr, 30000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sep.DisplacedWorkers != 25000 || sep.FreeProletarians != 22000 || sep.PreCapitalistWorkers != 30000 {
		t.Errorf("got %+v, want pre 30000 / displaced 25000 / free 22000", sep)
	}
	if _, err := simulation.SeparationFromTransition(tr, 20000); !errors.Is(err, simulation.ErrDisplacedExceedsPreCapitalist) {
		t.Errorf("want ErrDisplacedExceedsPreCapitalist, got %v", err)
	}
}

func TestSeedCapitalStock_PartitionsTotal(t *testing.T) {
	t.Parallel()
	stage := englandStage() // total = 200_000
	cs, err := simulation.SeedCapitalStock(stage, simulation.ProducerSeparation{FreeProletarians: 1}, 0.8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total := cs.ConstantCapital + cs.VariableCapital; total != simulation.Pence(200000) {
		t.Errorf("partition broken: c+v = %d, want 200000", total)
	}
	if cs.ConstantCapital != simulation.Pence(160000) {
		t.Errorf("ConstantCapital = %d, want 160000 (0.8 * 200000)", cs.ConstantCapital)
	}
}

func TestSeedCapitalStock_RoundsRatherThanTruncates(t *testing.T) {
	t.Parallel()
	stage := simulation.HistoricalStage{Name: "r", PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
		{Period: "p", Method: "m", LabourersExpropriated: 1, CapitalFormed: 7},
	}}
	cs, err := simulation.SeedCapitalStock(stage, simulation.ProducerSeparation{FreeProletarians: 1}, 0.5) // 3.5 rounds to 4, truncation would give 3
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cs.ConstantCapital != 4 || cs.VariableCapital != 3 {
		t.Errorf("got c=%d v=%d, want c=4 v=3", cs.ConstantCapital, cs.VariableCapital)
	}
}

func TestSeedCapitalStock_RejectsRatioOutOfRange(t *testing.T) {
	t.Parallel()
	for _, r := range []float64{-0.1, 1.0, 1.5} {
		if _, err := simulation.SeedCapitalStock(englandStage(), simulation.ProducerSeparation{FreeProletarians: 1}, r); !errors.Is(err, simulation.ErrCompositionRatioOutOfRange) {
			t.Errorf("ratio %v: want ErrCompositionRatioOutOfRange, got %v", r, err)
		}
	}
}

func TestSeedCapitalStock_EmptyTotalYieldsZero(t *testing.T) {
	t.Parallel()
	stage := simulation.HistoricalStage{Name: "empty"}
	cs, err := simulation.SeedCapitalStock(stage, simulation.ProducerSeparation{FreeProletarians: 1}, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cs.ConstantCapital != 0 || cs.VariableCapital != 0 {
		t.Errorf("empty stage must yield zero capital, got c=%d v=%d", cs.ConstantCapital, cs.VariableCapital)
	}
}

// v = min(total, free x wage); c = total - v. Illustrative wage 2500 pence.
func TestSeedCapitalStockByWage(t *testing.T) {
	t.Parallel()
	stage := englandStage() // total 200_000
	cs := simulation.SeedCapitalStockByWage(stage, 40, 2500)
	if cs.VariableCapital != 100000 || cs.ConstantCapital != 100000 {
		t.Errorf("40 x 2500: got c=%d v=%d, want 100000/100000", cs.ConstantCapital, cs.VariableCapital)
	}
	all := simulation.SeedCapitalStockByWage(stage, 1000, 2500) // wage bill 2.5m > total
	if all.VariableCapital != 200000 || all.ConstantCapital != 0 {
		t.Errorf("wage bill above total: got c=%d v=%d, want 0/200000", all.ConstantCapital, all.VariableCapital)
	}
	none := simulation.SeedCapitalStockByWage(stage, 0, 2500)
	if none.VariableCapital != 0 || none.ConstantCapital != 200000 {
		t.Errorf("no labourers: got c=%d v=%d, want 200000/0", none.ConstantCapital, none.VariableCapital)
	}
}
