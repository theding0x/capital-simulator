package simulation

import (
	"errors"
	"testing"
)

// Ch. 32 — The Historical Tendency of Capitalist Accumulation.
// Fixtures drawn from Marx's text: the three dialectical stages and the
// asymptotic centralisation that begets socialised property.

func TestNegationOfNegation_HappyPath(t *testing.T) {
	t.Parallel()
	got, err := NegationOfNegation(DialecticalSequence())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Stage != NegationStageSocialisedProperty {
		t.Fatalf("want socialised-property, got %q", got.Stage)
	}
	if got.Description == "" {
		t.Fatal("third stage description must not be empty")
	}
}

func TestNegationOfNegation_WrongCount(t *testing.T) {
	t.Parallel()
	cases := [][]Negation{
		{},
		{{Stage: NegationStagePettyProperty}},
		{
			{Stage: NegationStagePettyProperty},
			{Stage: NegationStageCapitalistExpropriation},
		},
		{
			{Stage: NegationStagePettyProperty},
			{Stage: NegationStageCapitalistExpropriation},
			{Stage: NegationStageSocialisedProperty},
			{Stage: "communist-fourth-stage"},
		},
	}
	for i, stages := range cases {
		if _, err := NegationOfNegation(stages); !errors.Is(err, ErrNegationStagesCount) {
			t.Errorf("case %d: want ErrNegationStagesCount, got %v", i, err)
		}
	}
}

func TestNegationOfNegation_WrongOrder(t *testing.T) {
	t.Parallel()
	out := []Negation{
		{Stage: NegationStageCapitalistExpropriation},
		{Stage: NegationStagePettyProperty},
		{Stage: NegationStageSocialisedProperty},
	}
	if _, err := NegationOfNegation(out); !errors.Is(err, ErrNegationStagesOrder) {
		t.Fatalf("want ErrNegationStagesOrder, got %v", err)
	}
}

func TestDialecticalSequence_HasThreeStages(t *testing.T) {
	t.Parallel()
	seq := DialecticalSequence()
	if len(seq) != 3 {
		t.Fatalf("want 3 stages, got %d", len(seq))
	}
	if seq[0].Stage != NegationStagePettyProperty {
		t.Errorf("first stage = %q, want %q", seq[0].Stage, NegationStagePettyProperty)
	}
	if seq[1].Stage != NegationStageCapitalistExpropriation {
		t.Errorf("second stage = %q, want %q", seq[1].Stage, NegationStageCapitalistExpropriation)
	}
	if seq[2].Stage != NegationStageSocialisedProperty {
		t.Errorf("third stage = %q, want %q", seq[2].Stage, NegationStageSocialisedProperty)
	}
}

func TestRunCentralisation_LancashireCotton(t *testing.T) {
	t.Parallel()
	// "Hand in hand with this centralisation, or this expropriation of
	// many capitalists by few, develop, on an ever-extending scale, the
	// cooperative form of the labour process."
	// The magnitudes below (1,000 mills, 2,000,000 pounds, 50,000
	// labourers) are illustrative; Marx gives no Lancashire census here.
	initial := CapitalistPrivateProperty{
		Firms:             1000,
		TotalCapitalPence: 2_000_000 * 240, // illustrative: 2M pounds in pence
		WageLabourers:     50_000,
	}
	traj := RunCentralisation(initial, 6, 0.2, 0.05)

	if traj.FinalFirms >= initial.Firms {
		t.Fatalf("centralisation must reduce firms: initial %d, final %d", initial.Firms, traj.FinalFirms)
	}
	if traj.FinalCapitalPence <= 0 {
		t.Fatalf("final capital must remain positive, got %d", traj.FinalCapitalPence)
	}
	if len(traj.Steps) == 0 {
		t.Fatal("trajectory must contain at least one step")
	}
	for i, s := range traj.Steps {
		if s.FirmsAbsorbed <= 0 {
			t.Errorf("step %d: firms_absorbed must be > 0, got %d", i, s.FirmsAbsorbed)
		}
		if s.CapitalConcentratedPence <= 0 {
			t.Errorf("step %d: capital_concentrated_pence must be > 0, got %d", i, s.CapitalConcentratedPence)
		}
		if s.StepIndex != int64(i)+1 {
			t.Errorf("step %d: step_index = %d, want %d", i, s.StepIndex, i+1)
		}
	}
	if traj.ReserveArmySize != 0 {
		t.Errorf("absorbed firms' workers are not a reserve army: want 0 at constant composition, got %d", traj.ReserveArmySize)
	}
}

func TestRunCentralisation_NeverReachesMonopoly(t *testing.T) {
	t.Parallel()
	// "The monopoly of capital becomes a fetter ... the knell of capitalist
	// private property sounds." Marx names the limit; the simulation stops
	// with two firms and never reaches it.
	initial := CapitalistPrivateProperty{
		Firms:             100,
		TotalCapitalPence: 100_000,
		WageLabourers:     1_000,
	}
	traj := RunCentralisation(initial, 10_000, 0.5, 0.0)
	if traj.FinalFirms < 2 {
		t.Fatalf("simulation must stop at 2 firms or more, got %d", traj.FinalFirms)
	}
	if traj.FinalFirms != 2 {
		t.Fatalf("with 10,000 steps at rate 0.5 the run must reach the floor of 2, got %d", traj.FinalFirms)
	}
}

func TestRunCentralisation_TwoFirmsIsTheFloor(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{Firms: 2, TotalCapitalPence: 10_000, WageLabourers: 50}
	traj := RunCentralisation(initial, 10, 0.5, 0.0)
	if traj.FinalFirms != 2 || len(traj.Steps) != 0 {
		t.Fatalf("2 firms at rate 0.5: want 2 firms and no steps, got %d firms, %d steps", traj.FinalFirms, len(traj.Steps))
	}
}

func TestRunCentralisation_ThreeFirmsAbsorbsOne(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{Firms: 3, TotalCapitalPence: 30_000, WageLabourers: 30}
	traj := RunCentralisation(initial, 5, 0.9, 0.0)
	if traj.FinalFirms != 2 || len(traj.Steps) != 1 || traj.Steps[0].FirmsAbsorbed != 1 {
		t.Fatalf("3 firms: want one step absorbing 1 firm to 2, got %+v", traj)
	}
}

func TestRunCentralisation_ConcentrationDoesNotDestroyValue(t *testing.T) {
	t.Parallel()
	// Invariant from spec: trajectory.FinalCapitalPence >= sum(concentrated).
	// Concentration of ownership redistributes value; it does not annihilate it.
	initial := CapitalistPrivateProperty{
		Firms:             500,
		TotalCapitalPence: 500_000,
		WageLabourers:     10_000,
	}
	traj := RunCentralisation(initial, 8, 0.25, 0.0)
	var sumConcentrated int64
	for _, s := range traj.Steps {
		sumConcentrated += int64(s.CapitalConcentratedPence)
	}
	if int64(traj.FinalCapitalPence) < sumConcentrated {
		t.Fatalf("final capital %d < sum concentrated %d: value must not be destroyed", traj.FinalCapitalPence, sumConcentrated)
	}
}

func TestRunCentralisation_ZeroStepsLeavesInitialState(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{
		Firms:             100,
		TotalCapitalPence: 10_000,
		WageLabourers:     500,
	}
	traj := RunCentralisation(initial, 0, 0.2, 0.0)
	if traj.FinalFirms != initial.Firms {
		t.Errorf("final firms = %d, want %d", traj.FinalFirms, initial.Firms)
	}
	if traj.FinalCapitalPence != initial.TotalCapitalPence {
		t.Errorf("final capital = %d, want %d", traj.FinalCapitalPence, initial.TotalCapitalPence)
	}
	if len(traj.Steps) != 0 {
		t.Errorf("want empty steps, got %d", len(traj.Steps))
	}
}

// Ch. 25/32: the reserve army follows the rising organic composition, via the
// labour-demand function, not the workers of absorbed firms.
// Illustrative magnitudes: capital 1,000,000 pence, 1,000 labourers,
// composition 0.5 -> 0.75 with no growth: wage = 500,000/1,000 = 500 pence;
// demand = 1,000,000 x 0.25 / 500 = 500; reserve = 1,000 - 500 = 500.
func TestRunCentralisationWithComposition_RisingCompositionReleasesLabour(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{Firms: 100, TotalCapitalPence: 1_000_000, WageLabourers: 1_000}
	comp := CentralisationComposition{
		Initial: OrganicComposition{Ratio: 0.5},
		Final:   OrganicComposition{Ratio: 0.75},
	}
	traj, err := RunCentralisationWithComposition(initial, 5, 0.2, 0.0, comp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if traj.ReserveArmySize != 500 {
		t.Fatalf("ReserveArmySize = %d, want 500", traj.ReserveArmySize)
	}
}

func TestRunCentralisationWithComposition_EqualCompositionNoReserve(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{Firms: 100, TotalCapitalPence: 50_000, WageLabourers: 10}
	comp := CentralisationComposition{Initial: OrganicComposition{Ratio: 0.6}, Final: OrganicComposition{Ratio: 0.6}}
	traj, err := RunCentralisationWithComposition(initial, 5, 0.2, 0.05, comp)
	if err != nil || traj.ReserveArmySize != 0 {
		t.Fatalf("equal composition: want reserve 0, got %d (err %v)", traj.ReserveArmySize, err)
	}
}

func TestRunCentralisationWithComposition_GrowthAbsorbsRisingComposition(t *testing.T) {
	t.Parallel()
	// Accumulation that doubles capital while composition rises 0.5 -> 0.75
	// holds demand at the starting level: no reserve army is released.
	initial := CapitalistPrivateProperty{Firms: 100, TotalCapitalPence: 1_000_000, WageLabourers: 1_000}
	comp := CentralisationComposition{Initial: OrganicComposition{Ratio: 0.5}, Final: OrganicComposition{Ratio: 0.75}}
	traj, err := RunCentralisationWithComposition(initial, 1, 0.2, 1.0, comp)
	if err != nil || traj.FinalCapitalPence != 2_000_000 || traj.ReserveArmySize != 0 {
		t.Fatalf("want capital 2,000,000 and reserve 0, got %+v (err %v)", traj, err)
	}
}

func TestRunCentralisationWithComposition_RejectsBadRatio(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{Firms: 10, TotalCapitalPence: 1000, WageLabourers: 10}
	for _, r := range []float64{-0.1, 1.0, 1.5} {
		comp := CentralisationComposition{Initial: OrganicComposition{Ratio: 0.5}, Final: OrganicComposition{Ratio: r}}
		if _, err := RunCentralisationWithComposition(initial, 1, 0.2, 0, comp); !errors.Is(err, ErrCentralisationCompositionRange) {
			t.Errorf("ratio %v: got %v, want ErrCentralisationCompositionRange", r, err)
		}
	}
}

// Ch. 26 stage totals feed the trajectory (R-3b3f9f). Stage figures are the
// 00011 seed (illustrative): capital 200,000 pence, 60,000 labourers.
func TestCapitalistPropertyFromStage_DefaultsFromStage(t *testing.T) {
	t.Parallel()
	stage := HistoricalStage{PrimitiveAccumulations: []PrimitiveAccumulation{
		{LabourersExpropriated: 40_000, CapitalFormed: 80_000},
		{LabourersExpropriated: 15_000, CapitalFormed: 30_000},
		{LabourersExpropriated: 5_000, CapitalFormed: 90_000},
	}}
	got := CapitalistPropertyFromStage(stage, 100)
	if got.Firms != 100 || got.TotalCapitalPence != 200_000 || got.WageLabourers != 60_000 {
		t.Fatalf("got %+v, want 100 firms, 200000 pence, 60000 labourers", got)
	}
	if err := CheckTrajectoryAgainstStage(stage, 0, 0); err != nil {
		t.Errorf("omitted explicit values must pass: %v", err)
	}
	if err := CheckTrajectoryAgainstStage(stage, 200_000, 60_000); err != nil {
		t.Errorf("explicit values equal to the stage must pass: %v", err)
	}
	if err := CheckTrajectoryAgainstStage(stage, 199_999, 0); !errors.Is(err, ErrTrajectoryStageMismatch) {
		t.Errorf("capital mismatch: got %v", err)
	}
	if err := CheckTrajectoryAgainstStage(stage, 0, 59_999); !errors.Is(err, ErrTrajectoryStageMismatch) {
		t.Errorf("labourer mismatch: got %v", err)
	}
}

func TestRunCentralisation_SingleFirmIsTerminal(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{
		Firms:             1,
		TotalCapitalPence: 10_000,
		WageLabourers:     50,
	}
	traj := RunCentralisation(initial, 10, 0.5, 0.0)
	if traj.FinalFirms != 1 {
		t.Fatalf("a monopoly cannot be further centralised, got final firms %d", traj.FinalFirms)
	}
	if len(traj.Steps) != 0 {
		t.Fatalf("want no steps when already at monopoly, got %d", len(traj.Steps))
	}
}

func TestAccumulationTrajectory_Validate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		traj    AccumulationTrajectory
		wantErr error
	}{
		{
			name:    "missing-name",
			traj:    AccumulationTrajectory{InitialFirms: 10},
			wantErr: ErrTrajectoryNameRequired,
		},
		{
			name:    "zero-firms",
			traj:    AccumulationTrajectory{Name: "x", InitialFirms: 0},
			wantErr: ErrTrajectoryFirmsPositive,
		},
		{
			name: "ok",
			traj: AccumulationTrajectory{Name: "Lancashire cotton, 1820-1880", InitialFirms: 1000},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.traj.Validate()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// A wage below one penny (capital spread over more labourers than pence)
// cannot price labour-power: the reserve army is refused, not zero-wage.
func TestRunCentralisationWithComposition_WageBelowOne(t *testing.T) {
	t.Parallel()
	initial := CapitalistPrivateProperty{Firms: 10, TotalCapitalPence: 100, WageLabourers: 1000}
	comp := CentralisationComposition{
		Initial: OrganicComposition{Ratio: 0.5},
		Final:   OrganicComposition{Ratio: 0.8},
	}
	if _, err := RunCentralisationWithComposition(initial, 2, 0.2, 0.1, comp); !errors.Is(err, ErrCentralisationWageBelowOne) {
		t.Errorf("err = %v, want ErrCentralisationWageBelowOne", err)
	}
}
