package value_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// Vol. I Ch. 17: a 12-hour working day creates 6s. of value, so 6s. at the
// MELT is 720 labour-minutes; v of 3s. (half the day) is 360 minutes, which is
// Marx's Ch. 6 value of a day's labour-power.
func TestVariableCapitalFromPence_MarxSixShillingDay(t *testing.T) {
	t.Parallel()
	if got := value.VariableCapitalFromPence(money.FromLSD(0, 3, 0)); got != 360 {
		t.Errorf("v of 3s. = %d min, want 360", got)
	}
	if got := value.LabourMinutesFromPence(money.FromLSD(0, 6, 0)); got != 720 {
		t.Errorf("6s. = %d min, want 720", got)
	}
}

func TestConstantAndSurplusFromPence(t *testing.T) {
	t.Parallel()
	// Vol. III Ch. 6 §II: 2,000c + 400v + 600s, in £.
	c := value.ConstantCapitalFromPence(money.FromLSD(2000, 0, 0))
	v := value.VariableCapitalFromPence(money.FromLSD(400, 0, 0))
	s := value.SurplusValueFromPence(money.FromLSD(600, 0, 0))
	if c != 4_800_000 || v != 960_000 || s != 1_440_000 {
		t.Errorf("c, v, s = %d, %d, %d; want 4800000, 960000, 1440000", c, v, s)
	}
}

// The money-form of a labour-time magnitude rounds half away from zero to
// the penny; whole pennies round-trip exactly.
func TestPence_RoundTripAndRounding(t *testing.T) {
	t.Parallel()
	for _, p := range []money.Pence{0, 1, 36, 240, 24_000} {
		if got := value.LabourMinutesFromPence(p).Pence(); got != p {
			t.Errorf("round trip of %d pence = %d", p, got)
		}
	}
	cases := map[value.LabourMinutes]money.Pence{4: 0, 5: 1, 14: 1, 15: 2, -5: -1}
	for lm, want := range cases {
		if got := lm.Pence(); got != want {
			t.Errorf("LabourMinutes(%d).Pence() = %d, want %d", lm, got, want)
		}
	}
	if got := value.VariableCapital(360).Pence(); got != 36 {
		t.Errorf("v 360 min = %d pence, want 36", got)
	}
	if got := value.ConstantCapital(720).Pence(); got != 72 {
		t.Errorf("c 720 min = %d pence, want 72", got)
	}
	if got := value.SurplusValue(360).Pence(); got != 36 {
		t.Errorf("s 360 min = %d pence, want 36", got)
	}
}

func TestLabourMinutes_String(t *testing.T) {
	t.Parallel()
	cases := map[value.LabourMinutes]string{
		0:   "0m",
		45:  "45m",
		60:  "1h",
		90:  "1h 30m",
		600: "10h",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("LabourMinutes(%d).String() = %q, want %q", in, got, want)
		}
	}
}

func TestLabourMinutes_Hours(t *testing.T) {
	t.Parallel()
	if got := value.LabourMinutes(90).Hours(); got != 1.5 {
		t.Errorf("Hours() = %v, want 1.5", got)
	}
}
