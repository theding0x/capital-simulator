package agent_test

import (
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

func TestStandardiseWage(t *testing.T) {
	t.Parallel()
	// Spec fixture: FR nominal 36d, works 720 min; standardised to 600 min ref day
	// Expected: 36 * 600 / 720 = 30
	w := agent.DayWage{CountryCode: "FR", NominalPence: 36, WorkingDayMinutes: 720}
	got := agent.StandardiseWage(w, 600)
	if got.CountryCode != "FR" {
		t.Fatalf("country_code: got %s, want FR", got.CountryCode)
	}
	if got.Amount != 30 {
		t.Fatalf("amount: got %d, want 30", got.Amount)
	}
}

func TestStandardiseWageIdentityWhenSameDay(t *testing.T) {
	t.Parallel()
	w := agent.DayWage{CountryCode: "GB", NominalPence: 48, WorkingDayMinutes: 600}
	got := agent.StandardiseWage(w, 600)
	if got.Amount != 48 {
		t.Fatalf("amount: got %d, want 48", got.Amount)
	}
}

// Redgrave's Oldenburg mill (Ch. 22, Reports of Insp. of Fact., 31 Oct. 1866):
// the working day there "lasted from 5:30 a.m. to 8 p.m." (870 minutes) against
// the English 10 hours (600); wages "in many cases 50%" lower; hands to
// machinery "in the proportion of 5:3"; and under English overlookers the mill
// did "not supply during this time quite so much product as the English in 10
// hours". England is the reference: 48d. a day at intensity 1.0.
var (
	englishDay    = agent.DayWage{CountryCode: "GB", NominalPence: 48, WorkingDayMinutes: 600}
	englishLabour = agent.NationalIntensity{CountryCode: "GB", Factor: 1.0}
	oldenburgDay  = agent.DayWage{CountryCode: "DE", NominalPence: 24, WorkingDayMinutes: 870}
)

// Per-hand intensity is product per hand-minute relative to England. Under
// English overlookers the whole mill's 870-minute product is just under the
// English 600-minute product with 5 hands for every 3, so per hand it is at
// most 600×3 / (870×5) = 12/29.
const englishOverlookersBound = 12.0 / 29.0

// The inversion threshold: Oldenburg's relative price equals England's when
// 24 / (870 f) = 48 / 600, i.e. f = 10/29.
const inversionThreshold = 10.0 / 29.0

func TestComputeRelativePrice_EnglandReference(t *testing.T) {
	t.Parallel()
	// 48d. over 10 hours at average intensity: 4.8d. per hour of product.
	got := agent.ComputeRelativePrice(englishDay, englishLabour)
	if math.Abs(got.Ratio-4.8) > 1e-9 {
		t.Fatalf("ratio: got %f, want 4.8", got.Ratio)
	}
}

// With English overlookers the Oldenburg figures, taken at face value, make
// continental labour cheaper: the half wage outweighs the lower product.
func TestComputeRelativePrice_OldenburgEnglishOverlookers(t *testing.T) {
	t.Parallel()
	gb := agent.ComputeRelativePrice(englishDay, englishLabour)
	de := agent.ComputeRelativePrice(oldenburgDay, agent.NationalIntensity{CountryCode: "DE", Factor: englishOverlookersBound})
	if math.Abs(de.Ratio-4.0) > 1e-9 {
		t.Fatalf("Oldenburg ratio: got %f, want 4.0", de.Ratio)
	}
	if de.Ratio >= gb.Ratio {
		t.Fatalf("at the English-overlooker bound Oldenburg (%f) should be below England (%f)", de.Ratio, gb.Ratio)
	}
}

// Cowell's inversion, "in England wages are virtually lower to the capitalist,
// though higher to the operative": it holds once Oldenburg's product under
// German overlookers ("much less") falls below the threshold 10/29.
func TestComputeRelativePrice_CowellInversionThreshold(t *testing.T) {
	t.Parallel()
	gb := agent.ComputeRelativePrice(englishDay, englishLabour)
	at := agent.ComputeRelativePrice(oldenburgDay, agent.NationalIntensity{Factor: inversionThreshold})
	if math.Abs(at.Ratio-gb.Ratio) > 1e-9 {
		t.Fatalf("at the threshold: got %f, want England's %f", at.Ratio, gb.Ratio)
	}
	below := agent.ComputeRelativePrice(oldenburgDay, agent.NationalIntensity{Factor: inversionThreshold * 0.9})
	if below.Ratio <= gb.Ratio {
		t.Fatalf("below the threshold Oldenburg (%f) should be dearer than England (%f)", below.Ratio, gb.Ratio)
	}
}

// A longer working day at the same wage and intensity lowers the relative
// price: the old NominalPence / Factor ignored the day entirely (#526, R-e254b1).
func TestComputeRelativePrice_LongerDayLowersRatio(t *testing.T) {
	t.Parallel()
	ni := agent.NationalIntensity{Factor: 1.0}
	short := agent.ComputeRelativePrice(agent.DayWage{NominalPence: 24, WorkingDayMinutes: 600}, ni)
	long := agent.ComputeRelativePrice(agent.DayWage{NominalPence: 24, WorkingDayMinutes: 870}, ni)
	if long.Ratio >= short.Ratio {
		t.Fatalf("870-minute day ratio %f should be below 600-minute %f", long.Ratio, short.Ratio)
	}
}

// Higher intensity at the same wage and day lowers the relative price.
func TestComputeRelativePrice_InverseInIntensity(t *testing.T) {
	t.Parallel()
	low := agent.ComputeRelativePrice(englishDay, agent.NationalIntensity{Factor: 1.0})
	high := agent.ComputeRelativePrice(englishDay, agent.NationalIntensity{Factor: 2.0})
	if math.Abs(high.Ratio*2-low.Ratio) > 1e-9 {
		t.Fatalf("doubling intensity should halve the ratio: %f vs %f", high.Ratio, low.Ratio)
	}
}

func TestComputeRelativePriceSameIntensityDifferentWage(t *testing.T) {
	t.Parallel()
	intensity := agent.NationalIntensity{Factor: 2.0}
	pA := agent.ComputeRelativePrice(agent.DayWage{CountryCode: "A", NominalPence: 20, WorkingDayMinutes: 600}, intensity)
	pB := agent.ComputeRelativePrice(agent.DayWage{CountryCode: "B", NominalPence: 40, WorkingDayMinutes: 600}, intensity)
	if pA.Ratio == pB.Ratio {
		t.Fatalf("same-intensity countries with different wages must differ (got %f == %f)", pA.Ratio, pB.Ratio)
	}
}

func TestNationalIntensityValidate(t *testing.T) {
	t.Parallel()
	if err := (agent.NationalIntensity{CountryCode: "GB", Factor: 0}).Validate(); err == nil {
		t.Fatal("expected error for zero factor")
	}
	if err := (agent.NationalIntensity{CountryCode: "GB", Factor: -1}).Validate(); err == nil {
		t.Fatal("expected error for negative factor")
	}
	if err := (agent.NationalIntensity{CountryCode: "GB", Factor: 2.0}).Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDayWageValidate(t *testing.T) {
	t.Parallel()
	if err := (agent.DayWage{CountryCode: "GB", NominalPence: 0, WorkingDayMinutes: 600}).Validate(); err == nil {
		t.Fatal("expected error for zero nominal_pence")
	}
	if err := (agent.DayWage{CountryCode: "GB", NominalPence: 48, WorkingDayMinutes: 0}).Validate(); err == nil {
		t.Fatal("expected error for zero working_day_minutes")
	}
	if err := (agent.DayWage{CountryCode: "GB", NominalPence: 48, WorkingDayMinutes: 600}).Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSpindleRatioValidate(t *testing.T) {
	t.Parallel()
	if err := (agent.SpindleRatio{CountryCode: "GB", SpindlesPerWorker: 0}).Validate(); err == nil {
		t.Fatal("expected error for zero spindles_per_worker")
	}
	if err := (agent.SpindleRatio{CountryCode: "GB", SpindlesPerWorker: 74}).Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// The seeded rows (migration 00040): England at 2.0 on the international
// scale, Oldenburg at 0.3 of England's per hand-minute (below the 10/29
// threshold), so England's higher wage is "virtually lower to the capitalist".
func TestComputeRelativePrice_SeededOldenburg(t *testing.T) {
	t.Parallel()
	gb := agent.ComputeRelativePrice(englishDay, agent.NationalIntensity{CountryCode: "GB", Factor: 2.0})
	de := agent.ComputeRelativePrice(oldenburgDay, agent.NationalIntensity{CountryCode: "DE", Factor: 0.6})
	if math.Abs(gb.Ratio-2.4) > 1e-9 {
		t.Fatalf("GB ratio: got %f, want 2.4", gb.Ratio)
	}
	if gb.Ratio >= de.Ratio {
		t.Fatalf("GB ratio %f should be below Oldenburg %f", gb.Ratio, de.Ratio)
	}
}

// Bounds keep the ratio finite: a factor of 1e-308 would overflow it to +Inf.
func TestNationalWageValidate_Bounds(t *testing.T) {
	t.Parallel()
	for _, f := range []float64{1e-308, 1e7, math.NaN(), math.Inf(1)} {
		if err := (agent.NationalIntensity{CountryCode: "GB", Factor: f}).Validate(); err == nil {
			t.Errorf("factor %g: expected error", f)
		}
	}
	if err := (agent.DayWage{CountryCode: "DE", NominalPence: 24, WorkingDayMinutes: 1441}).Validate(); err == nil {
		t.Error("1441-minute day: expected error")
	}
	if err := oldenburgDay.Validate(); err != nil {
		t.Errorf("Oldenburg day: %v", err)
	}
}
