package machinery_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/machinery"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/production"
)

// §3A: "Machinery, by throwing every member of that family on to the
// labour-market, spreads the value of the man's labour-power over his whole
// family. It thus depreciates his labour-power. To purchase the labour-power
// of a family of four workers may, perhaps, cost more than it formerly did to
// purchase the labour-power of the head of the family, but, in return, four
// days' labour takes the place of one." Marx gives the family of four, not
// its magnitudes: the 12-hour day, a 6-hour family maintenance and the dearer
// 8 hours for four are illustrative.
func TestSpreadFamilyValue_FamilyOfFour(t *testing.T) {
	t.Parallel()
	got, err := machinery.SpreadFamilyValue(360, 480, 4, 720)
	if err != nil {
		t.Fatalf("SpreadFamilyValue: %v", err)
	}
	if got.ValuePerEarnerBefore != 360 || got.ValuePerEarnerAfter != 120 {
		t.Errorf("value per earner %d -> %d, want 360 -> 120", got.ValuePerEarnerBefore, got.ValuePerEarnerAfter)
	}
	if got.HeadDepreciation != 240 {
		t.Errorf("head's labour-power depreciated by %d, want 240", got.HeadDepreciation)
	}
	if got.LabourBefore != 720 || got.LabourAfter != 2880 {
		t.Errorf("labour %d -> %d, want 720 -> 2880 (four days for one)", got.LabourBefore, got.LabourAfter)
	}
	if got.SurplusLabourBefore != 360 || got.SurplusLabourAfter != 2400 {
		t.Errorf("surplus-labour %d -> %d, want 360 -> 2400", got.SurplusLabourBefore, got.SurplusLabourAfter)
	}
	// "at the same time raises the degree of exploitation": 100% -> 500%.
	if got.RateOfSurplusValueBeforeBP != 10000 || got.RateOfSurplusValueAfterBP != 50000 {
		t.Errorf("s' %d -> %d bp, want 10000 -> 50000", got.RateOfSurplusValueBeforeBP, got.RateOfSurplusValueAfterBP)
	}
	if !got.FamilyCostsMore {
		t.Error("FamilyCostsMore = false, want true (480 > 360)")
	}
	// Conservation on each side: labour = value paid + surplus-labour.
	if got.LabourAfter != got.FamilyValueAfter+got.SurplusLabourAfter || got.LabourBefore != got.ValuePerEarnerBefore+got.SurplusLabourBefore {
		t.Error("labour != value paid + surplus-labour")
	}
}

func TestSpreadFamilyValue_Boundaries(t *testing.T) {
	t.Parallel()
	// One earner at the same family value: nothing changes.
	same, err := machinery.SpreadFamilyValue(360, 360, 1, 720)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if same.HeadDepreciation != 0 || same.SurplusLabourAfter != same.SurplusLabourBefore || same.FamilyCostsMore {
		t.Errorf("one earner, same value: %+v", same)
	}
	// Each earner now paid more than the head alone: the depreciation is negative.
	dearer, err := machinery.SpreadFamilyValue(100, 2000, 4, 720)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if dearer.HeadDepreciation != -400 {
		t.Errorf("dearer per earner: HeadDepreciation = %d, want -400", dearer.HeadDepreciation)
	}
	// Uneven split rounds half-up per earner, but totals stay exact.
	odd, err := machinery.SpreadFamilyValue(360, 361, 2, 720)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if odd.ValuePerEarnerAfter != 181 || odd.SurplusLabourAfter != 1440-361 {
		t.Errorf("odd split: per earner %d, surplus %d; want 181, %d", odd.ValuePerEarnerAfter, odd.SurplusLabourAfter, 1440-361)
	}

	for _, tc := range []struct {
		name                   string
		before, after, earners int64
		day                    int64
	}{
		{"no earners", 360, 480, 0, 720},
		{"no day", 360, 480, 4, 0},
		{"negative before", -1, 480, 4, 720},
		{"before exceeds the day", 721, 480, 4, 720},
		{"after exceeds the family's labour", 360, 2881, 4, 720},
		{"negative after", 360, -1, 4, 720},
	} {
		if _, err := machinery.SpreadFamilyValue(machinery.LabourMinutes(tc.before), machinery.LabourMinutes(tc.after), tc.earners, machinery.LabourMinutes(tc.day)); !errors.Is(err, machinery.ErrFamilyLabourInvalid) {
			t.Errorf("%s: err = %v, want ErrFamilyLabourInvalid", tc.name, err)
		}
	}
}

// §3B: "a machine working 16 hours daily for 7½ years, covers as long a
// working period as, and transmits to the total product no more value than,
// the same machine would if it worked only 8 hours daily for 15 years. But in
// the first case the value of the machine would be reproduced twice as
// quickly." The 5,475-day life is 15 years of 365 days at 8 hours.
func TestValueReproduction_SixteenAgainstEight(t *testing.T) {
	t.Parallel()
	m := machinery.Machine{MachineValue: 438_000, LifespanDays: 5475, ProductivePower: 1}
	if got := m.ValueReproductionHours(); got != 43_800 {
		t.Errorf("reproduction hours = %d, want 43800 (same at any day length)", got)
	}
	d8, d16 := m.ValueReproductionDays(8), m.ValueReproductionDays(16)
	if d8 != 5475 {
		t.Errorf("days at 8h = %d, want 5475 (15 years)", d8)
	}
	if d16 != 2738 {
		t.Errorf("days at 16h = %d, want 2738 (7½ years, 2737.5 rounded up)", d16)
	}
	// Rounded up, never down: 43,800 hours at 7 a day is 6,257.14 -> 6,258.
	if got := m.ValueReproductionDays(7); got != 6258 {
		t.Errorf("days at 7h = %d, want 6258", got)
	}
	if got := m.ValueReproductionDays(0); got != 0 {
		t.Errorf("days at 0h = %d, want 0", got)
	}
}

// §3B: "The shorter the period taken to reproduce its total value, the less is
// the danger of moral depreciation; and the longer the working-day, the
// shorter is that period." A rival at half the value arrives after 5 years:
// at 8 hours two thirds of the machine's value is still unreproduced and
// exposed, at 16 hours only one third. The rival and its arrival are
// illustrative.
func TestMoralDepreciationExposure_LongerDayHalvesExposure(t *testing.T) {
	t.Parallel()
	existing := machinery.Machine{MachineValue: 438_000, LifespanDays: 5475, ProductivePower: 100}
	rival := machinery.Machine{MachineValue: 219_000, LifespanDays: 5475, ProductivePower: 100}
	const fiveYears = 5 * 365

	at8 := machinery.MoralDepreciationExposure(existing, rival, 8, fiveYears)
	at16 := machinery.MoralDepreciationExposure(existing, rival, 16, fiveYears)
	if at8.Value != 146_000 {
		t.Errorf("exposure at 8h = %d, want 146000 (2/3 of 219000)", at8.Value)
	}
	if at16.Value != 73_000 {
		t.Errorf("exposure at 16h = %d, want 73000 (1/3 of 219000)", at16.Value)
	}
	// Once the value is reproduced, there is nothing left to depreciate.
	if got := machinery.MoralDepreciationExposure(existing, rival, 16, 2738); got.Value != 0 {
		t.Errorf("after reproduction = %d, want 0", got.Value)
	}
	// Arriving on day 0, the whole depreciation falls on the machine.
	if got := machinery.MoralDepreciationExposure(existing, rival, 8, 0); got.Value != 219_000 {
		t.Errorf("rival on day 0 = %d, want 219000", got.Value)
	}
	if got := machinery.MoralDepreciationExposure(existing, rival, 0, fiveYears); got.Value != 0 {
		t.Errorf("no working-day = %d, want 0", got.Value)
	}
	if got := machinery.MoralDepreciationExposure(existing, rival, 8, -1); got.Value != 0 {
		t.Errorf("negative days = %d, want 0", got.Value)
	}
	// A better rival (same value, twice the power) depreciates by half the value;
	// at 8 hours after 5 years two thirds of that is exposed.
	better := machinery.Machine{MachineValue: 438_000, LifespanDays: 5475, ProductivePower: 200}
	if got := machinery.MoralDepreciationExposure(existing, better, 8, fiveYears); got.Value != 146_000 {
		t.Errorf("better rival at 8h = %d, want 146000", got.Value)
	}
}

// §3B: "or by better machines entering into competition with it ... its value
// is no longer determined by the labour actually materialised in it, but by
// the labour-time requisite to reproduce either it or the better machine."
// A rival of the same value and twice the productive power halves the old
// machine's worth.
func TestMoralDepreciation_BetterMachine(t *testing.T) {
	t.Parallel()
	existing := machinery.Machine{MachineValue: 1_000_000, LifespanDays: 1000, ProductivePower: 145_000}
	better := machinery.Machine{MachineValue: 1_000_000, LifespanDays: 1000, ProductivePower: 290_000}
	if got := machinery.ComputeMoralDepreciation(existing, better); got.Value != 500_000 {
		t.Errorf("better machine: depreciation = %d, want 500000", got.Value)
	}
	// Cheaper and better at once: 700,000 for twice the output -> 350,000 per old output.
	cheaperBetter := machinery.Machine{MachineValue: 700_000, LifespanDays: 1000, ProductivePower: 290_000}
	if got := machinery.ComputeMoralDepreciation(existing, cheaperBetter); got.Value != 650_000 {
		t.Errorf("cheaper and better: depreciation = %d, want 650000", got.Value)
	}
	// A dearer machine of less power never raises the old one's value.
	worse := machinery.Machine{MachineValue: 1_000_000, LifespanDays: 1000, ProductivePower: 72_500}
	if got := machinery.ComputeMoralDepreciation(existing, worse); got.Value != 0 {
		t.Errorf("worse machine: depreciation = %d, want 0", got.Value)
	}
	// An existing machine with no productive power has nothing to revalue.
	if got := machinery.ComputeMoralDepreciation(machinery.Machine{MachineValue: 1_000_000}, better); got.Value != 0 {
		t.Errorf("powerless existing: depreciation = %d, want 0", got.Value)
	}
	// A rival with no productive power is no rival.
	if got := machinery.ComputeMoralDepreciation(existing, machinery.Machine{MachineValue: 1}); got.Value != 0 {
		t.Errorf("powerless rival: depreciation = %d, want 0", got.Value)
	}
}

// §3: machinery "first introduced sporadically into an industry ... rais[es]
// the social value of the article produced above its individual value ...
// During this transition period ... the profits are therefore exceptional."
// A factory producing 100 units a day at an individual value of 20 per unit
// (c 1,000 + living labour 1,000) against a social value of 30 captures 1,000
// of extra surplus-value. The figures are illustrative.
func TestFactory_ExtraSurplusValue(t *testing.T) {
	t.Parallel()
	f := machinery.Factory{
		PrimeMover:                  machinery.PrimeMover{Kind: machinery.PrimeMoverSteam, Horsepower: 10},
		Machines:                    []machinery.Machine{{MachineValue: 1_000_000, LifespanDays: 1000, ProductivePower: 100}},
		Attendants:                  2,
		LivingLabourPerAttendant:    500,
		NecessaryLabourPerAttendant: 250,
	}
	if got := f.IndividualValueOfProduct(); got != 2000 {
		t.Fatalf("individual value of the day's product = %d, want 2000", got)
	}
	if got := f.ExtraSurplusValue(30); got != 1000 {
		t.Errorf("extra surplus-value at social value 30 = %d, want 1000", got)
	}
	// It is what production.ExtraSurplusValue gives for the per-unit values.
	if want := production.ExtraSurplusValue(20, 30, 100); f.ExtraSurplusValue(30) != want {
		t.Errorf("factory extra %d != production.ExtraSurplusValue %d", f.ExtraSurplusValue(30), want)
	}
	// "As the use of machinery becomes more general ... the social value of the
	// product sinks down to its individual value": the extra vanishes.
	if got := f.ExtraSurplusValue(20); got != 0 {
		t.Errorf("at individual value = %d, want 0", got)
	}
	if got := f.ExtraSurplusValue(10); got != 0 {
		t.Errorf("below individual value = %d, want 0 (never negative)", got)
	}
}
