package profit

import (
	"errors"
	"testing"
)

// §I: "If the labourers must work 18 instead of 12 hours, this makes a
// difference of three days more per week, so that one week is stretched into
// one and a half, and two years into three. If this overtime is unpaid the
// labourers give away gratis a week out of every three and a year out of every
// three ... In this way, the reproduction of the value of the machinery is
// speeded up 50% and accomplished in ⅔ of the usually required time."
func TestWorkdayExtension_TurnoverAcceleration(t *testing.T) {
	t.Parallel()
	ext := WorkdayExtensionEffect{Kind: KindWorkdayExtension, FixedCapital: ch5WorkdayFixed, OriginalHours: 12, ExtendedHours: 18}

	if got := ext.ReproductionTimeBP(); got != 6667 {
		t.Errorf("reproduction time = %d bp, want 6667 (two thirds)", got)
	}
	if got := ext.ReproductionSpeedUpBP(); got != 5000 {
		t.Errorf("speed-up = %d bp, want 5000 (50%%)", got)
	}
	if got := ext.GratisShareBP(); got != 3333 {
		t.Errorf("gratis share = %d bp, want 3333 (one period in three)", got)
	}
	// A six-day week gains three days; two years become three.
	if got := ext.StretchedPeriods(6); got != 9 {
		t.Errorf("6-day week stretched to %d days, want 9", got)
	}
	if got := ext.StretchedPeriods(2); got != 3 {
		t.Errorf("2 years stretched to %d, want 3", got)
	}
	if got := ext.StretchedPeriods(-1); got != 0 {
		t.Errorf("negative periods stretched to %d, want 0", got)
	}
}

func TestWorkdayExtension_TurnoverBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                      string
		original, extended        int64
		wantTime, wantUp, wantGra int64
	}{
		{"unchanged day", 12, 12, 10000, 0, 0},
		{"12 to 16 hours", 12, 16, 7500, 3333, 2500},
		{"shortened 18 to 12", 18, 12, 15000, -3333, -5000},
		{"no original day", 0, 18, 0, 0, 0},
		{"no extended day", 12, 0, 0, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ext := WorkdayExtensionEffect{Kind: KindWorkdayExtension, FixedCapital: ch5WorkdayFixed, OriginalHours: tc.original, ExtendedHours: tc.extended}
			if got := ext.ReproductionTimeBP(); got != tc.wantTime {
				t.Errorf("time = %d, want %d", got, tc.wantTime)
			}
			if got := ext.ReproductionSpeedUpBP(); got != tc.wantUp {
				t.Errorf("speed-up = %d, want %d", got, tc.wantUp)
			}
			if got := ext.GratisShareBP(); got != tc.wantGra {
				t.Errorf("gratis = %d, want %d", got, tc.wantGra)
			}
			if tc.original <= 0 || tc.extended <= 0 {
				if got := ext.StretchedPeriods(2); got != 0 {
					t.Errorf("stretched with a non-positive day = %d, want 0", got)
				}
			}
		})
	}
}

// §II: the same economy that raises p' is counted against the labourers' life
// and health. It is a recognised economy kind and the only one borne by them.
func TestEconomyKind_LabourConditions(t *testing.T) {
	t.Parallel()
	if !KindLabourConditions.Valid() {
		t.Fatal("KindLabourConditions not Valid()")
	}
	for _, k := range []EconomyKind{KindSharedConditions, KindWasteReduction, KindWorkdayExtension, KindImprovedMachinery, KindRawMaterialSaving} {
		if k.AtLabourersExpense() {
			t.Errorf("%q.AtLabourersExpense() = true, want false", k)
		}
	}
	if !KindLabourConditions.AtLabourersExpense() {
		t.Error("labour_conditions.AtLabourersExpense() = false, want true")
	}
	// The rate of profit rises exactly as for any other saving in c.
	e := ConstantCapitalEconomy{Kind: KindLabourConditions, ConstantCapital: 9000, VariableCapital: 1000, SurplusValue: 1000, Saving: 1000}
	if err := e.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if old, nw, gain := e.OldProfitRate(), e.NewProfitRate(), e.ProfitRateGain(); old != 1000 || nw != 1111 || gain != 111 {
		t.Errorf("old/new/gain = %d/%d/%d bp, want 1000/1111/111", old, nw, gain)
	}
}

// §II, Sir John Kincaid's Glasgow firm: protective shields for all its
// machinery cost £9 1s.; joining the manufacturers' union would have cost an
// assessment of 2s. per horse-power, £11 for its 110 horse-power, "more than
// the cost of all its protective appliances".
func TestSafeguardResistance_Kincaid(t *testing.T) {
	t.Parallel()
	r := SafeguardResistance{SafeguardCostPence: 9*240 + 1*12, HorsePower: 110, AssessmentPerHorsePowerPence: 2 * 12}
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if got := r.AssessmentPence(); got != 11*240 {
		t.Errorf("assessment = %dd, want %dd (£11)", got, 11*240)
	}
	if got := r.ExcessOfResistancePence(); got != 11*240-(9*240+12) {
		t.Errorf("excess = %dd, want %dd (£1 19s.)", got, 11*240-(9*240+12))
	}
	if !r.ResistanceExceedsSafeguards() {
		t.Error("ResistanceExceedsSafeguards() = false, want true")
	}

	cheap := SafeguardResistance{SafeguardCostPence: 2640, HorsePower: 110, AssessmentPerHorsePowerPence: 24}
	if cheap.ResistanceExceedsSafeguards() {
		t.Error("equal costs: ResistanceExceedsSafeguards() = true, want false")
	}
}

func TestSafeguardResistance_RejectsNegative(t *testing.T) {
	t.Parallel()
	for _, r := range []SafeguardResistance{
		{SafeguardCostPence: -1, HorsePower: 110, AssessmentPerHorsePowerPence: 24},
		{SafeguardCostPence: 2172, HorsePower: -1, AssessmentPerHorsePowerPence: 24},
		{SafeguardCostPence: 2172, HorsePower: 110, AssessmentPerHorsePowerPence: -1},
	} {
		if err := r.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
			t.Errorf("%+v: err = %v, want ErrNegativeMagnitude", r, err)
		}
	}
}

// §V: "the great difference in the cost of the first model of a new machine
// and that of its reproduction", and "the far greater cost of operating an
// establishment based on a new invention as compared to later establishments
// arising ex suis ossibus". Marx gives no figures, so these are illustrative.
func TestInventionEconomy(t *testing.T) {
	t.Parallel()
	inv := InventionEconomy{FirstModelCost: 5000, ReproductionCost: 1000, PioneerEstablishmentCost: 20000, LaterEstablishmentCost: 12000}
	if err := inv.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if got := inv.ModelReproductionSaving(); got != 4000 {
		t.Errorf("model saving = %d, want 4000", got)
	}
	if got := inv.PioneerDisadvantage(); got != 8000 {
		t.Errorf("pioneer disadvantage = %d, want 8000", got)
	}
	if !inv.LaterComersGain() {
		t.Error("LaterComersGain() = false, want true")
	}

	for _, bad := range []InventionEconomy{
		{FirstModelCost: 1000, ReproductionCost: 5000, PioneerEstablishmentCost: 1, LaterEstablishmentCost: 1},
		{FirstModelCost: 1, ReproductionCost: 1, PioneerEstablishmentCost: 1000, LaterEstablishmentCost: 2000},
	} {
		if err := bad.Validate(); !errors.Is(err, ErrInventionCostInverted) {
			t.Errorf("%+v: err = %v, want ErrInventionCostInverted", bad, err)
		}
	}
	if err := (InventionEconomy{FirstModelCost: -1}).Validate(); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("negative: err = %v, want ErrNegativeMagnitude", err)
	}
	// Equal costs are admissible: an invention whose reproduction is no cheaper.
	if err := (InventionEconomy{FirstModelCost: 1, ReproductionCost: 1, PioneerEstablishmentCost: 1, LaterEstablishmentCost: 1}).Validate(); err != nil {
		t.Errorf("equal costs: err = %v, want nil", err)
	}
}

// §V: "a distinction should be made between universal labour and co-operative
// labour ... Universal labour is all scientific labour, all discovery and all
// invention ... Co-operative labour ... is the direct co-operation of individuals."
func TestSocialLabourKind(t *testing.T) {
	t.Parallel()
	for _, k := range []SocialLabourKind{UniversalLabour, CooperativeLabour} {
		if !k.Valid() {
			t.Errorf("%q not Valid()", k)
		}
	}
	if SocialLabourKind("individual").Valid() {
		t.Error("unknown kind Valid()")
	}
}
