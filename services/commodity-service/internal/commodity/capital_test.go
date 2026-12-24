package commodity_test

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/commodity-service/internal/commodity"
)

func TestWearFractionFor_Instrument(t *testing.T) {
	t.Parallel()
	c := commodity.MeansOfProduction{
		OriginalValue:   600,
		Kind:            commodity.KindInstrument,
		ServiceLifeDays: 6,
	}
	got := commodity.WearFractionFor(c)
	want := commodity.WearFraction(1.0 / 6.0)
	if math.Abs(float64(got-want)) > 1e-9 {
		t.Errorf("WearFractionFor(6-day instrument): want %v, got %v", want, got)
	}
}

func TestWearFractionFor_RawMaterial(t *testing.T) {
	t.Parallel()
	c := commodity.MeansOfProduction{
		OriginalValue:   120,
		Kind:            commodity.KindRawMaterial,
		ServiceLifeDays: 0,
	}
	got := commodity.WearFractionFor(c)
	if float64(got) != 1.0 {
		t.Errorf("WearFractionFor(raw_material): want 1.0, got %v", got)
	}
}

func TestTransferredValue_Machine(t *testing.T) {
	t.Parallel()
	machine := commodity.MeansOfProduction{
		OriginalValue:   2_400_000, // £1,000 at £1 = 2,400 labour-minutes
		Kind:            commodity.KindInstrument,
		ServiceLifeDays: 1000,
	}
	fraction := commodity.WearFractionFor(machine)
	got := commodity.TransferredValue(machine, fraction)
	const want = commodity.LabourMinutes(2400) // 1/1,000 a day
	if got != want {
		t.Errorf("TransferredValue(1000-day machine): want %d, got %d", want, got)
	}
}

func TestTransferredValue_NeverExceedsOriginal(t *testing.T) {
	t.Parallel()
	c := commodity.MeansOfProduction{
		OriginalValue:   360,
		Kind:            commodity.KindRawMaterial,
		ServiceLifeDays: 0,
	}
	fraction := commodity.WearFractionFor(c)
	got := commodity.TransferredValue(c, fraction)
	if got > c.OriginalValue {
		t.Errorf("TransferredValue(%d) > OriginalValue(%d)", got, c.OriginalValue)
	}
}

func TestNewValue_Identity(t *testing.T) {
	t.Parallel()
	for _, d := range []commodity.LabourMinutes{0, 60, 360, 720} {
		if got := commodity.NewValue(d); got != d {
			t.Errorf("NewValue(%d): want %d, got %d", d, d, got)
		}
	}
}

// Twelve hours' spinning (Ch. 7 §2): 20 lbs of cotton (20 s.) and 4 s. of
// spindle wear, 3 s. of labour-power and 3 s. of surplus-value, a product of
// 30 s. At 1 s. = 120 labour-minutes.
func TestDecomposeProductValue_CottonSpinning(t *testing.T) {
	t.Parallel()
	constants := []commodity.MeansOfProduction{
		{OriginalValue: 2400, Kind: commodity.KindRawMaterial, ServiceLifeDays: 0},
		{OriginalValue: 480, Kind: commodity.KindInstrument, ServiceLifeDays: 1},
	}
	v := commodity.LabourPowerAdvance{WageValue: 360, WorkingDay: 720}
	pv := commodity.DecomposeProductValue(constants, v)
	if pv.Constant != 2880 || pv.Variable != 360 || pv.Surplus != 360 {
		t.Errorf("c, v, s = %d, %d, %d; want 2880, 360, 360", pv.Constant, pv.Variable, pv.Surplus)
	}
	if pv.Total() != 3600 {
		t.Errorf("Total = %d, want 3600 (30 s.)", pv.Total())
	}
}

func TestProductValue_TotalInvariant(t *testing.T) {
	t.Parallel()
	pv := commodity.ProductValue{Constant: 500, Variable: 90, Surplus: 90}
	want := commodity.LabourMinutes(680)
	if pv.Total() != want {
		t.Errorf("Total invariant: want %d, got %d", want, pv.Total())
	}
}

func TestCapitalComposition_Ratio(t *testing.T) {
	t.Parallel()
	cc := commodity.CapitalComposition{Constant: 410, Variable: 90}
	got := cc.Ratio()
	want := 410.0 / 90.0
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Ratio: want %v, got %v", want, got)
	}
}

func TestCapitalComposition_RatioZeroVariable(t *testing.T) {
	t.Parallel()
	cc := commodity.CapitalComposition{Constant: 100, Variable: 0}
	if got := cc.Ratio(); got != 0 {
		t.Errorf("Ratio with zero variable: want 0, got %v", got)
	}
}

func TestVariableCapital_Validate_WageExceedsDay(t *testing.T) {
	t.Parallel()
	v := commodity.LabourPowerAdvance{WageValue: 720, WorkingDay: 360}
	if err := v.Validate(); err == nil {
		t.Error("expected error when wage_value > working_day")
	}
}
