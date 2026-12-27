// Package rent — Vol. III Ch. 42 unit tests: Differential Rent II, Falling
// Price of Production. Fixtures drawn from Marx Capital Vol. III Ch. 42
// Tables IV and IVd (Moore–Aveling edition).
package rent

import (
	"errors"
	"strings"
	"testing"
)

// ── FallingPriceVariant.IsValid ───────────────────────────────────────────────

func TestFallingPriceVariantIsValid(t *testing.T) {
	t.Parallel()

	valid := []FallingPriceVariant{
		FallingPriceConstantProductivity,
		FallingPriceDecreasingProductivity,
		FallingPriceRisingProductivity,
	}
	for _, v := range valid {
		if !v.IsValid() {
			t.Errorf("variant %d: IsValid() = false, want true", v)
		}
	}

	invalid := []FallingPriceVariant{0, 4}
	for _, v := range invalid {
		if v.IsValid() {
			t.Errorf("variant %d: IsValid() = true, want false", v)
		}
	}
}

// ── SoilExclusionEvent.Validate ───────────────────────────────────────────────

func TestSoilExclusionEventValidate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name               string
		excluded, newReg   SoilGrade
		oldPrice, newPrice int64
		want               error
	}{
		{"A to B, 60s to 30s", SoilGradeA, SoilGradeB, 300, 150, nil},
		{"B to A", SoilGradeB, SoilGradeA, 300, 150, ErrInvalidExclusion},
		{"A to A", SoilGradeA, SoilGradeA, 300, 150, ErrInvalidExclusion},
		{"price unchanged", SoilGradeA, SoilGradeB, 300, 300, ErrPriceNotFallen},
		{"price risen", SoilGradeA, SoilGradeB, 300, 540, ErrPriceNotFallen},
		{"old price not recorded", SoilGradeA, SoilGradeB, 0, 150, ErrPriceNotFallen},
	}
	for _, tc := range cases {
		e := SoilExclusionEvent{ExcludedGrade: tc.excluded, NewRegulatingGrade: tc.newReg, OldPriceOfProductionBP: tc.oldPrice, NewPriceOfProductionBP: tc.newPrice}
		if err := e.Validate(); !errors.Is(err, tc.want) {
			t.Errorf("%s: Validate() = %v, want %v", tc.name, err, tc.want)
		}
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

// tableIVExclusion returns the soil-exclusion event of Tables IV to IVd: A is
// excluded, B becomes the regulator, and the price falls from 60s to 30s.
func tableIVExclusion() SoilExclusionEvent {
	return SoilExclusionEvent{
		ID:                     NewSoilExclusionEventID(),
		ExcludedGrade:          SoilGradeA,
		NewRegulatingGrade:     SoilGradeB,
		OldPriceOfProductionBP: 300,
		NewPriceOfProductionBP: 150,
	}
}

// soilInvestment is the whole capital on one acre: £ × 100, and output and
// grain-rent in 1/100 qr.
func soilInvestment(capital, output, grainRent int64) FallingPriceInvestment {
	return FallingPriceInvestment{CapitalBP: capital, OutputQuarters: output, GrainRentQtrs: grainRent}
}

// tableIVInvestments returns Table IV: £5 on each of B, C and D.
func tableIVInvestments() []FallingPriceInvestment {
	return []FallingPriceInvestment{soilInvestment(500, 400, 0), soilInvestment(500, 600, 200), soilInvestment(500, 800, 400)}
}

// ── ComputeFallingPriceDR2 — Tables IV, IVc, IVd ──────────────────────────────

func TestComputeFallingPriceDR2_Tables(t *testing.T) {
	t.Parallel()

	// Table I: price £3, grain-rent 6 qrs, money-rent £18.
	const tableIRental, tableIGrainRent = int64(1800), int64(600)

	cases := []struct {
		name                          string
		invs                          []FallingPriceInvestment
		capital, output, grain, money int64
	}{
		{"IV", tableIVInvestments(), 1500, 1800, tableIGrainRent, 900},
		{"IVc", []FallingPriceInvestment{soilInvestment(500, 400, 0), soilInvestment(1500, 1800, 600), soilInvestment(750, 1200, 600)}, 2750, 3400, 2 * tableIGrainRent, tableIRental},
		{"IVd", []FallingPriceInvestment{soilInvestment(500, 400, 0), soilInvestment(500, 600, 200), soilInvestment(1250, 2000, 1000)}, 2250, 3000, 2 * tableIGrainRent, tableIRental},
	}
	for _, tc := range cases {
		excl := tableIVExclusion()
		out, err := ComputeFallingPriceDR2(FallingPriceConstantProductivity, excl, tc.invs, tableIGrainRent)
		if err != nil {
			t.Fatalf("Table %s: %v", tc.name, err)
		}
		if out.TotalCapitalBP != tc.capital || out.TotalOutputQuarters != tc.output ||
			out.TotalGrainRentQtrs != tc.grain || out.TotalMoneyRentalBP != tc.money {
			t.Errorf("Table %s: capital %d, output %d, grain-rent %d, money-rent %d; want %d, %d, %d, %d", tc.name,
				out.TotalCapitalBP, out.TotalOutputQuarters, out.TotalGrainRentQtrs, out.TotalMoneyRentalBP,
				tc.capital, tc.output, tc.grain, tc.money)
		}
		if out.BaselineGrainRentQtrs != tableIGrainRent || out.BaselineMoneyRentalBP != tableIRental {
			t.Errorf("Table %s: baseline %d, %d", tc.name, out.BaselineGrainRentQtrs, out.BaselineMoneyRentalBP)
		}
		// The price is halved, so money-rent holds exactly when grain-rent doubles.
		if (out.TotalMoneyRentalBP == out.BaselineMoneyRentalBP) != (out.TotalGrainRentQtrs == 2*out.BaselineGrainRentQtrs) {
			t.Errorf("Table %s: compensation does not follow the ratio", tc.name)
		}
		if out.ExclusionEventID != string(excl.ID) || out.Variant != FallingPriceConstantProductivity {
			t.Errorf("Table %s: event %q variant %d not carried over", tc.name, out.ExclusionEventID, out.Variant)
		}
	}
}

// Table VI: no soil is excluded. A takes added capital and regulates at the
// average price of its whole yield, £6 over 2⅕ qrs.
func TestComputeFallingPriceDR2_VariantIII(t *testing.T) {
	t.Parallel()
	excl := AveragedPriceEvent(300, []RegulatorTranche{{PriceOfProductionBP: 300, OutputQuarters: 100}, {PriceOfProductionBP: 300, OutputQuarters: 120}})
	if excl.ExcludedGrade != 0 || excl.NewRegulatingGrade != SoilGradeA || excl.NewPriceOfProductionBP != 273 {
		t.Fatalf("event = %+v, want A regulating at 273", excl)
	}
	if err := excl.Validate(); err != nil {
		t.Fatal(err)
	}
	invs := []FallingPriceInvestment{
		soilInvestment(500, 220, 0), soilInvestment(500, 440, 220),
		soilInvestment(500, 660, 440), soilInvestment(500, 880, 660),
	}
	out, err := ComputeFallingPriceDR2(FallingPriceRisingProductivity, excl, invs, 600)
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalCapitalBP != 2000 || out.TotalOutputQuarters != 2200 || out.TotalGrainRentQtrs != 1320 || out.TotalMoneyRentalBP != 3600 {
		t.Errorf("got %+v, want 2000, 2200, 1320, 3600", out)
	}
	if _, err := ComputeFallingPriceDR2(FallingPriceConstantProductivity, excl, invs, 0); !errors.Is(err, ErrVariantNeedsExclusion) {
		t.Errorf("variant 1 with no soil excluded: err = %v", err)
	}
	bad := excl
	bad.NewPriceOfProductionBP = 250
	if err := bad.Validate(); !errors.Is(err, ErrInvalidAveragedPrice) {
		t.Errorf("price not the average: err = %v", err)
	}
}

// ── ComputeFallingPriceDR2 — empty investments ────────────────────────────────

func TestComputeFallingPriceDR2_Empty(t *testing.T) {
	t.Parallel()

	excl := tableIVExclusion()
	out, err := ComputeFallingPriceDR2(FallingPriceConstantProductivity, excl, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := FallingPriceDR2Outcome{Variant: FallingPriceConstantProductivity, ExclusionEventID: string(excl.ID)}
	if out != want {
		t.Errorf("got %+v, want %+v", out, want)
	}
}

// ── ComputeFallingPriceDR2 — zero price guard ─────────────────────────────────

func TestComputeFallingPriceDR2_ZeroPriceGuard(t *testing.T) {
	t.Parallel()

	excl := SoilExclusionEvent{
		ID:                 NewSoilExclusionEventID(),
		ExcludedGrade:      SoilGradeA,
		NewRegulatingGrade: SoilGradeB,
	}
	out, err := ComputeFallingPriceDR2(FallingPriceConstantProductivity, excl, tableIVInvestments(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalMoneyRentalBP != 0 {
		t.Errorf("TotalMoneyRentalBP = %d, want 0 when NewPriceOfProductionBP=0", out.TotalMoneyRentalBP)
	}
}

// ── ID constructors ───────────────────────────────────────────────────────────

func TestCh42NewIDsDistinct(t *testing.T) {
	t.Parallel()

	// NewSoilExclusionEventID: 24-char hex, two calls differ.
	id1 := NewSoilExclusionEventID()
	id2 := NewSoilExclusionEventID()
	if len(string(id1)) != 24 {
		t.Errorf("SoilExclusionEventID len = %d, want 24", len(string(id1)))
	}
	if !isLowerHex(string(id1)) {
		t.Errorf("SoilExclusionEventID %q is not lowercase hex", id1)
	}
	if id1 == id2 {
		t.Error("two NewSoilExclusionEventID() calls returned the same value")
	}

	// NewFallingPriceDR2OutcomeID: 24-char hex, two calls differ.
	oid1 := NewFallingPriceDR2OutcomeID()
	oid2 := NewFallingPriceDR2OutcomeID()
	if len(string(oid1)) != 24 {
		t.Errorf("FallingPriceDR2OutcomeID len = %d, want 24", len(string(oid1)))
	}
	if !isLowerHex(string(oid1)) {
		t.Errorf("FallingPriceDR2OutcomeID %q is not lowercase hex", oid1)
	}
	if oid1 == oid2 {
		t.Error("two NewFallingPriceDR2OutcomeID() calls returned the same value")
	}

	// NewNormalCapitalPerAcreID: 24-char hex, two calls differ.
	nid1 := NewNormalCapitalPerAcreID()
	nid2 := NewNormalCapitalPerAcreID()
	if len(string(nid1)) != 24 {
		t.Errorf("NormalCapitalPerAcreID len = %d, want 24", len(string(nid1)))
	}
	if !isLowerHex(string(nid1)) {
		t.Errorf("NormalCapitalPerAcreID %q is not lowercase hex", nid1)
	}
	if nid1 == nid2 {
		t.Error("two NewNormalCapitalPerAcreID() calls returned the same value")
	}
}

// isLowerHex reports whether s consists entirely of [0-9a-f].
func isLowerHex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}
