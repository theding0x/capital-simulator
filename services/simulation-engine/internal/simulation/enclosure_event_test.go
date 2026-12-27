package simulation_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func TestEnclosureEventValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid Sutherland clearances", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			Period:              "1814–1820",
			AcresEnclosed:       794000,
			PopulationDisplaced: 15000,
			Beneficiary:         "Countess of Sutherland",
		}
		if err := e.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("missing period", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			AcresEnclosed:       500000,
			PopulationDisplaced: 40000,
			Beneficiary:         "landed gentry",
		}
		if err := e.Validate(); err != simulation.ErrPeriodRequired {
			t.Fatalf("want ErrPeriodRequired, got %v", err)
		}
	})

	t.Run("zero acres", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			Period:              "1450–1540",
			AcresEnclosed:       0,
			PopulationDisplaced: 40000,
			Beneficiary:         "landed gentry",
		}
		if err := e.Validate(); err != simulation.ErrAcresNonPositive {
			t.Fatalf("want ErrAcresNonPositive, got %v", err)
		}
	})

	t.Run("negative acres", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			Period:              "1450–1540",
			AcresEnclosed:       -1,
			PopulationDisplaced: 40000,
			Beneficiary:         "landed gentry",
		}
		if err := e.Validate(); err != simulation.ErrAcresNonPositive {
			t.Fatalf("want ErrAcresNonPositive, got %v", err)
		}
	})

	t.Run("negative population", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			Period:              "1450–1540",
			AcresEnclosed:       500000,
			PopulationDisplaced: -1,
			Beneficiary:         "landed gentry",
		}
		if err := e.Validate(); err != simulation.ErrPopulationNegative {
			t.Fatalf("want ErrPopulationNegative, got %v", err)
		}
	})

	t.Run("zero population is allowed", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			Period:              "1760–1800",
			AcresEnclosed:       3000000,
			PopulationDisplaced: 0,
			Beneficiary:         "improving landlords",
		}
		if err := e.Validate(); err != nil {
			t.Fatalf("unexpected error for zero population: %v", err)
		}
	})

	t.Run("missing beneficiary", func(t *testing.T) {
		t.Parallel()
		e := simulation.EnclosureEvent{
			Period:              "1450–1540",
			AcresEnclosed:       500000,
			PopulationDisplaced: 40000,
		}
		if err := e.Validate(); err != simulation.ErrBeneficiaryRequired {
			t.Fatalf("want ErrBeneficiaryRequired, got %v", err)
		}
	})
}

func TestNewEnclosureEventID(t *testing.T) {
	t.Parallel()
	id1 := simulation.NewEnclosureEventID()
	id2 := simulation.NewEnclosureEventID()
	if id1 == id2 {
		t.Fatal("two consecutive IDs must differ")
	}
	if len(string(id1)) != 24 {
		t.Fatalf("expected 24-char hex ID, got %d chars", len(string(id1)))
	}
}
// Marx, Ch. 27: 3,511,770 acres of common land stolen 1801-1831 (l.43);
// Sutherland, 15,000 inhabitants, 794,000 acres, 1814-1820 (l.47). The text
// gives no number who became wage-labourers, so new_proletarians is unrecorded.
func TestEnclosureEvent_Projections(t *testing.T) {
	t.Parallel()
	parliamentary := simulation.EnclosureEvent{
		Period: "1801–1831", AcresEnclosed: 3511770, Beneficiary: "landlords (Parliamentary enclosures)",
	}
	if got, want := parliamentary.Enclosure(), (simulation.Enclosure{Period: "1801–1831", CommonAcres: 3511770, PrivateAcres: 3511770}); got != want {
		t.Errorf("Enclosure() = %+v, want %+v", got, want)
	}
	if err := parliamentary.Validate(); err != nil {
		t.Fatalf("Parliamentary enclosures rejected: %v", err)
	}

	sutherland := simulation.EnclosureEvent{
		Period: "1814–1820", AcresEnclosed: 794000, PopulationDisplaced: 15000,
		Beneficiary: "Duchess of Sutherland",
	}
	if got := sutherland.Episode(); got.PeasantsDispossessed != 15000 || got.NewProletarians != 0 || got.Period != "1814–1820" {
		t.Errorf("Episode() = %+v", got)
	}
}

func TestEnclosureEvent_ValidateRejectsMoreProletariansThanDisplaced(t *testing.T) {
	t.Parallel()
	e := simulation.EnclosureEvent{
		Period: "1814–1820", AcresEnclosed: 794000, PopulationDisplaced: 15000,
		NewProletarians: 15001, Beneficiary: "Countess of Sutherland",
	}
	if err := e.Validate(); err != simulation.ErrNewProletariansExceedDispossessed {
		t.Fatalf("want ErrNewProletariansExceedDispossessed, got %v", err)
	}
	e.NewProletarians = -1
	if err := e.Validate(); err != simulation.ErrDispossessedNegative {
		t.Fatalf("want ErrDispossessedNegative, got %v", err)
	}
}

// Two ILLUSTRATIVE episodes fold into one AgrarianTransition.
func TestTransitionFromEvents(t *testing.T) {
	t.Parallel()
	events := []simulation.EnclosureEvent{
		{Period: "illustrative A", AcresEnclosed: 794000, PopulationDisplaced: 15000, NewProletarians: 15000, Beneficiary: "illustrative landlord"},
		{Period: "illustrative", AcresEnclosed: 1000, PopulationDisplaced: 400, NewProletarians: 300, Beneficiary: "illustrative landlord"},
	}
	tr, err := simulation.TransitionFromEvents(events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tr.TotalProletarians != 15300 || tr.SumPeasantsDispossessed() != 15400 || len(tr.Episodes) != 2 {
		t.Errorf("got %+v, want 15300 proletarians / 15400 dispossessed / 2 episodes", tr)
	}
	empty, err := simulation.TransitionFromEvents(nil)
	if err != nil || empty.Episodes == nil || empty.TotalProletarians != 0 {
		t.Errorf("empty must yield non-nil episodes and zero total, got %+v (%v)", empty, err)
	}
}

func TestCheckEnclosureWithinStage(t *testing.T) {
	t.Parallel()
	stage := simulation.HistoricalStage{Name: "s", PrimitiveAccumulations: []simulation.PrimitiveAccumulation{
		{Period: "p", Method: "enclosure", LabourersExpropriated: 20000, CapitalFormed: 1},
	}}
	sutherland := simulation.EnclosureEvent{PopulationDisplaced: 15000}
	if err := simulation.CheckEnclosureWithinStage(stage, nil, sutherland); err != nil {
		t.Fatalf("15,000 of 20,000 must fit: %v", err)
	}
	second := simulation.EnclosureEvent{PopulationDisplaced: 5000}
	if err := simulation.CheckEnclosureWithinStage(stage, []simulation.EnclosureEvent{sutherland}, second); err != nil {
		t.Fatalf("exactly 20,000 must fit: %v", err)
	}
	third := simulation.EnclosureEvent{PopulationDisplaced: 5001}
	if err := simulation.CheckEnclosureWithinStage(stage, []simulation.EnclosureEvent{sutherland}, third); err != simulation.ErrEnclosureExceedsStage {
		t.Fatalf("want ErrEnclosureExceedsStage, got %v", err)
	}
}
