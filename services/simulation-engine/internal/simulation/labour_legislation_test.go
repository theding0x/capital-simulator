package simulation_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// Statute of Labourers 1349 — Marx's paradigm of state wage-fixing: a maximum
// but no minimum, enforced by imprisonment. Marx quotes no figure for the 1349
// tariff, so the ceiling is recorded as unstated (0), never invented.
var statuteOfLabourers = simulation.WageStatute{
	Period:             "1349",
	Jurisdiction:       "England",
	MaxWageHalfpence:   0,
	MinWageHalfpence:   0,
	EnforcementPenalty: "imprisonment",
}

// 8 George II — forbade a higher day's wage than 2s. 7½d. for journeymen
// tailors in and around London (Ch. 28): 2s. 7½d. = 31½d. = 63 halfpence.
var georgeIITailors = simulation.WageStatute{
	Period:             "1740s",
	Jurisdiction:       "London tailors",
	MaxWageHalfpence:   63,
	MinWageHalfpence:   0,
	EnforcementPenalty: "fine and imprisonment",
}

// Henry VIII vagrancy act 1530 — sturdy vagabonds whipped and
// imprisoned, tied to the cart-tail, sworn to return to birthplace.
var henryVIIIVagrancy = simulation.VagrancyLaw{
	Period:           "1530",
	Jurisdiction:     "England",
	Punishment:       "whipping+imprisonment",
	TargetPopulation: "sturdy vagabonds",
}

func TestWageStatute_ValidStatuteOfLabourers(t *testing.T) {
	t.Parallel()
	if err := statuteOfLabourers.Validate(); err != nil {
		t.Fatalf("Statute of Labourers should be valid: %v", err)
	}
}

func TestWageStatute_ValidGeorgeII(t *testing.T) {
	t.Parallel()
	if err := georgeIITailors.Validate(); err != nil {
		t.Fatalf("George II tailors statute should be valid: %v", err)
	}
}

func TestWageStatute_MissingPeriod(t *testing.T) {
	t.Parallel()
	w := statuteOfLabourers
	w.Period = ""
	if err := w.Validate(); err != simulation.ErrWageStatutePeriodRequired {
		t.Fatalf("want ErrWageStatutePeriodRequired, got %v", err)
	}
}

func TestWageStatute_MissingJurisdiction(t *testing.T) {
	t.Parallel()
	w := statuteOfLabourers
	w.Jurisdiction = ""
	if err := w.Validate(); err != simulation.ErrWageStatuteJurisdictionRequired {
		t.Fatalf("want ErrWageStatuteJurisdictionRequired, got %v", err)
	}
}

func TestWageStatute_MissingPenalty(t *testing.T) {
	t.Parallel()
	w := statuteOfLabourers
	w.EnforcementPenalty = ""
	if err := w.Validate(); err != simulation.ErrWageStatutePenaltyRequired {
		t.Fatalf("want ErrWageStatutePenaltyRequired, got %v", err)
	}
}

func TestWageStatute_NegativeMaxWage(t *testing.T) {
	t.Parallel()
	w := statuteOfLabourers
	w.MaxWageHalfpence = -1
	if err := w.Validate(); err != simulation.ErrWageStatuteNegativeHalfpence {
		t.Fatalf("want ErrWageStatuteNegativeHalfpence, got %v", err)
	}
}

func TestWageStatute_NegativeMinWage(t *testing.T) {
	t.Parallel()
	w := statuteOfLabourers
	w.MinWageHalfpence = -1
	if err := w.Validate(); err != simulation.ErrWageStatuteNegativeHalfpence {
		t.Fatalf("want ErrWageStatuteNegativeHalfpence, got %v", err)
	}
}

func TestWageStatute_MaxLessThanMin(t *testing.T) {
	t.Parallel()
	w := simulation.WageStatute{
		Period:             "1600",
		Jurisdiction:       "England",
		MaxWageHalfpence:   5,
		MinWageHalfpence:   10,
		EnforcementPenalty: "fine",
	}
	if err := w.Validate(); err != simulation.ErrWageStatuteBoundsInconsistent {
		t.Fatalf("want ErrWageStatuteBoundsInconsistent, got %v", err)
	}
}

func TestWageStatute_EqualMaxMin(t *testing.T) {
	t.Parallel()
	// A fixed wage (max == min) is consistent only after the 1813 repeal; the
	// date and figures are illustrative.
	w := simulation.WageStatute{
		Period:             "1909",
		Jurisdiction:       "England",
		MaxWageHalfpence:   20,
		MinWageHalfpence:   20,
		EnforcementPenalty: "fine",
	}
	if err := w.Validate(); err != nil {
		t.Fatalf("equal max/min should be valid: %v", err)
	}
}

func TestWageStatuteID_Uniqueness(t *testing.T) {
	t.Parallel()
	a := simulation.NewWageStatuteID()
	b := simulation.NewWageStatuteID()
	if a == b {
		t.Fatal("two successive IDs must differ")
	}
	if len(string(a)) != 24 {
		t.Fatalf("ID length should be 24 hex chars, got %d", len(string(a)))
	}
}

func TestVagrancyLaw_Valid(t *testing.T) {
	t.Parallel()
	if err := henryVIIIVagrancy.Validate(); err != nil {
		t.Fatalf("Henry VIII vagrancy law should be valid: %v", err)
	}
}

func TestVagrancyLaw_MissingPeriod(t *testing.T) {
	t.Parallel()
	v := henryVIIIVagrancy
	v.Period = ""
	if err := v.Validate(); err != simulation.ErrVagrancyPeriodRequired {
		t.Fatalf("want ErrVagrancyPeriodRequired, got %v", err)
	}
}

func TestVagrancyLaw_MissingJurisdiction(t *testing.T) {
	t.Parallel()
	v := henryVIIIVagrancy
	v.Jurisdiction = ""
	if err := v.Validate(); err != simulation.ErrVagrancyJurisdictionRequired {
		t.Fatalf("want ErrVagrancyJurisdictionRequired, got %v", err)
	}
}

func TestVagrancyLaw_MissingPunishment(t *testing.T) {
	t.Parallel()
	v := henryVIIIVagrancy
	v.Punishment = ""
	if err := v.Validate(); err != simulation.ErrVagrancyPunishmentRequired {
		t.Fatalf("want ErrVagrancyPunishmentRequired, got %v", err)
	}
}

func TestVagrancyLaw_MissingTarget(t *testing.T) {
	t.Parallel()
	v := henryVIIIVagrancy
	v.TargetPopulation = ""
	if err := v.Validate(); err != simulation.ErrVagrancyTargetRequired {
		t.Fatalf("want ErrVagrancyTargetRequired, got %v", err)
	}
}

func TestVagrancyLawID_Uniqueness(t *testing.T) {
	t.Parallel()
	a := simulation.NewVagrancyLawID()
	b := simulation.NewVagrancyLawID()
	if a == b {
		t.Fatal("two successive IDs must differ")
	}
	if len(string(a)) != 24 {
		t.Fatalf("ID length should be 24 hex chars, got %d", len(string(a)))
	}
}

func TestComputeStatutoryWage_WageSuppression(t *testing.T) {
	t.Parallel()
	// George II cap: 63 halfpence (2s. 7½d.) against an ILLUSTRATIVE market rate
	// of 70 halfpence (Marx quotes no market wage) → suppression.
	sw, err := simulation.ComputeStatutoryWage(63, 70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sw.ActedWageHalfpence != 63 {
		t.Errorf("acted: want 63, got %d", sw.ActedWageHalfpence)
	}
	if sw.MarketWageHalfpence != 70 {
		t.Errorf("market: want 70, got %d", sw.MarketWageHalfpence)
	}
	if sw.Deviation >= 0 {
		t.Errorf("deviation should be negative (wage suppression), got %f", sw.Deviation)
	}
	want := float64(63-70) / float64(70)
	if sw.Deviation != want {
		t.Errorf("deviation: want %f, got %f", want, sw.Deviation)
	}
}

func TestComputeStatutoryWage_PostRepeal(t *testing.T) {
	t.Parallel()
	// After 1813 repeal: acted == market → zero deviation
	sw, err := simulation.ComputeStatutoryWage(40, 40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sw.Deviation != 0.0 {
		t.Errorf("post-repeal deviation should be 0, got %f", sw.Deviation)
	}
}

func TestComputeStatutoryWage_ZeroMarket(t *testing.T) {
	t.Parallel()
	if _, err := simulation.ComputeStatutoryWage(10, 0); err != simulation.ErrMarketWageZero {
		t.Fatalf("want ErrMarketWageZero, got %v", err)
	}
}

func TestComputeStatutoryWage_NegativeMarket(t *testing.T) {
	t.Parallel()
	if _, err := simulation.ComputeStatutoryWage(10, -5); err != simulation.ErrMarketWageZero {
		t.Fatalf("want ErrMarketWageZero, got %v", err)
	}
}

func TestAssembleRegime_DedupMechanisms(t *testing.T) {
	t.Parallel()
	ws := []simulation.WageStatute{
		{EnforcementPenalty: "imprisonment"},
		{EnforcementPenalty: "imprisonment"}, // duplicate
	}
	vl := []simulation.VagrancyLaw{
		{Punishment: "whipping"},
		{Punishment: "imprisonment"}, // duplicate across types
	}
	regime := simulation.AssembleRegime("England 15th–18th c.", ws, vl)
	if len(regime.Mechanisms) != 2 {
		t.Errorf("want 2 deduped mechanisms, got %d: %v", len(regime.Mechanisms), regime.Mechanisms)
	}
}

func TestAssembleRegime_EmptyIsPostCapitalist(t *testing.T) {
	t.Parallel()
	// An empty regime represents post-1825 market compulsion.
	regime := simulation.AssembleRegime("post-1825", nil, nil)
	if len(regime.Mechanisms) != 0 {
		t.Errorf("empty regime should have no mechanisms, got %v", regime.Mechanisms)
	}
	if regime.WageStatutes == nil {
		t.Error("WageStatutes should be non-nil empty slice, not nil")
	}
	if regime.VagrancyLaws == nil {
		t.Error("VagrancyLaws should be non-nil empty slice, not nil")
	}
}

func TestWageStatute_CompareToMarket_GeorgeII(t *testing.T) {
	t.Parallel()
	// Market rate 70 halfpence is illustrative, not Marx's.
	sw, err := georgeIITailors.CompareToMarket(70)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sw.ActedWageHalfpence != 63 || sw.Deviation >= 0 {
		t.Fatalf("want acted 63 with negative deviation, got %+v", sw)
	}
}

func TestWageStatute_CompareToMarket_UnstatedCeilingRefused(t *testing.T) {
	t.Parallel()
	// Statute of Labourers 1349: ceiling unstated, so no comparison is computed.
	if _, err := statuteOfLabourers.CompareToMarket(24); err != simulation.ErrStatuteCeilingUnstated {
		t.Fatalf("want ErrStatuteCeilingUnstated, got %v", err)
	}
}

func TestWageStatute_UnstatedCeilingValid(t *testing.T) {
	t.Parallel()
	if err := statuteOfLabourers.Validate(); err != nil {
		t.Fatalf("unstated ceiling should validate: %v", err)
	}
}

// Ch. 28: "a maximum of wages is dictated by the State, but on no account a
// minimum". The floor figures below are illustrative.
func TestWageStatute_NoFloorUpToRepeal(t *testing.T) {
	t.Parallel()
	for _, period := range []string{"1349", "1740s", "1750", "1796", "1813", "15th century", ""} {
		for _, max := range []int64{0, 63} {
			w := georgeIITailors
			w.Period, w.MaxWageHalfpence, w.MinWageHalfpence = period, max, 20
			want := simulation.ErrWageStatuteFloor
			if period == "" {
				want = simulation.ErrWageStatutePeriodRequired
			}
			if err := w.Validate(); err != want {
				t.Errorf("period %q max %d: want %v, got %v", period, max, want, err)
			}
		}
	}
	after := georgeIITailors
	after.Period, after.MaxWageHalfpence, after.MinWageHalfpence = "1909", 0, 20
	if err := after.Validate(); err != nil {
		t.Errorf("a floor dated after 1813 is outside the chapter's rule: %v", err)
	}
}
