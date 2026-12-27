// Package rent — unit tests for Vol. III Ch. 41 Differential Rent II,
// First Case (Constant Price of Production). Fixtures drawn from Marx
// Vol. III Ch. 41 Tables II & III: Soil D, two successive capital tranches
// each £2.50 (250bp) with proportional (900bp each) or decreasing (900/450bp)
// surplus-profit.
package rent

import (
	"errors"
	"testing"
)

// ── CapitalProductivityCase.IsValid ──────────────────────────────────────────

func TestCapitalProductivityCaseIsValid(t *testing.T) {
	t.Parallel()

	valid := []CapitalProductivityCase{
		CaseAverageOnly,
		CaseProportional,
		CaseDecreasingRate,
		CaseIncreasingReturn,
	}
	for _, c := range valid {
		if !c.IsValid() {
			t.Errorf("case %d should be valid", c)
		}
	}

	invalid := []CapitalProductivityCase{0, 5}
	for _, c := range invalid {
		if c.IsValid() {
			t.Errorf("case %d should be invalid", c)
		}
	}
}

// ── ComputeDR2Outcome — Case II (Proportional) ────────────────────────────────

// TestComputeDR2Outcome_CaseII mirrors Marx Table II, Soil D: two tranches
// each 250bp capital, 900bp surplus-profit → TotalRentalBP=1800,
// AdditionalCapitalBP=250 (tranche 2 only), RateOfSurplusProfitBP=36000.
func TestComputeDR2Outcome_CaseII(t *testing.T) {
	t.Parallel()

	invs := []SuccessiveInvestment{
		{TrancheNumber: 1, CapitalBP: 250, SurplusProfitBP: 900, ParcelID: "PD"},
		{TrancheNumber: 2, CapitalBP: 250, SurplusProfitBP: 900, ParcelID: "PD"},
	}
	out, err := ComputeDR2Outcome(CaseProportional, invs)
	if err != nil {
		t.Fatal(err)
	}

	if out.TotalRentalBP != 1800 {
		t.Errorf("TotalRentalBP = %d, want 1800", out.TotalRentalBP)
	}
	if out.AdditionalCapitalBP != 250 {
		t.Errorf("AdditionalCapitalBP = %d, want 250 (tranche-2 only)", out.AdditionalCapitalBP)
	}
	if out.NewRentPerAcreBP != 1800 {
		t.Errorf("NewRentPerAcreBP = %d, want 1800", out.NewRentPerAcreBP)
	}
	if out.RateOfSurplusProfitBP != 36000 {
		t.Errorf("RateOfSurplusProfitBP = %d, want 36000", out.RateOfSurplusProfitBP)
	}
	if out.ParcelID != "PD" {
		t.Errorf("ParcelID = %q, want %q", out.ParcelID, "PD")
	}
	if out.Case != CaseProportional {
		t.Errorf("Case = %d, want CaseProportional (%d)", out.Case, CaseProportional)
	}
}

// ── ComputeDR2Outcome — Case III (Decreasing Rate) ────────────────────────────

// TestComputeDR2Outcome_CaseIII_DecreasingRate mirrors Marx Table III, Soil D:
// tranche 1 surplus=900bp, tranche 2 surplus=600 (£6).
// The rent on D rises "from £9 to £15": TotalRentalBP=1500, rate 30000.
// Absolute rent rose (1500 > 900) though the rate fell (30000 < 36000).
func TestComputeDR2Outcome_CaseIII_DecreasingRate(t *testing.T) {
	t.Parallel()

	invs := []SuccessiveInvestment{
		{TrancheNumber: 1, CapitalBP: 250, SurplusProfitBP: 900, ParcelID: "PD"},
		{TrancheNumber: 2, CapitalBP: 250, SurplusProfitBP: 600, ParcelID: "PD"},
	}
	out, err := ComputeDR2Outcome(CaseDecreasingRate, invs)
	if err != nil {
		t.Fatal(err)
	}

	if out.TotalRentalBP != 1500 {
		t.Errorf("TotalRentalBP = %d, want 1500", out.TotalRentalBP)
	}
	if out.RateOfSurplusProfitBP != 30000 {
		t.Errorf("RateOfSurplusProfitBP = %d, want 30000", out.RateOfSurplusProfitBP)
	}
	// Absolute rent rose even though rate fell.
	if !(out.RateOfSurplusProfitBP < 36000) {
		t.Errorf("rate %d should be < 36000 (Case II rate)", out.RateOfSurplusProfitBP)
	}
	if !(out.TotalRentalBP > 900) {
		t.Errorf("total rental %d should be > 900 (single-tranche base)", out.TotalRentalBP)
	}
}

// ── ComputeDR2Outcome — AdditionalCapital only from tranche ≥2 ───────────────

// TestComputeDR2Outcome_SingleInvestmentRefused: differential rent II is a
// matter of successive investments, so one alone is not an outcome.
func TestComputeDR2Outcome_SingleInvestmentRefused(t *testing.T) {
	t.Parallel()

	invs := []SuccessiveInvestment{
		{TrancheNumber: 1, CapitalBP: 250, SurplusProfitBP: 900, ParcelID: "PD"},
	}
	if _, err := ComputeDR2Outcome(CaseProportional, invs); !errors.Is(err, ErrDR2NoFirstInvestment) {
		t.Errorf("err = %v, want ErrDR2NoFirstInvestment", err)
	}
}

// ── ComputeDR2Outcome — empty input ──────────────────────────────────────────

func TestComputeDR2Outcome_Empty(t *testing.T) {
	t.Parallel()

	out, err := ComputeDR2Outcome(CaseProportional, nil)
	if err != nil {
		t.Fatal(err)
	}

	if out.TotalRentalBP != 0 {
		t.Errorf("TotalRentalBP = %d, want 0 for empty input", out.TotalRentalBP)
	}
	if out.AdditionalCapitalBP != 0 {
		t.Errorf("AdditionalCapitalBP = %d, want 0 for empty input", out.AdditionalCapitalBP)
	}
	if out.NewRentPerAcreBP != 0 {
		t.Errorf("NewRentPerAcreBP = %d, want 0 for empty input", out.NewRentPerAcreBP)
	}
	if out.RateOfSurplusProfitBP != 0 {
		t.Errorf("RateOfSurplusProfitBP = %d, want 0 for empty input", out.RateOfSurplusProfitBP)
	}
	if out.Case != CaseProportional {
		t.Errorf("Case = %d, want CaseProportional (%d)", out.Case, CaseProportional)
	}
	if out.ParcelID != "" {
		t.Errorf("ParcelID = %q, want empty string for empty input", out.ParcelID)
	}

	// Empty slice is equivalent to nil.
	out2, err2 := ComputeDR2Outcome(CaseDecreasingRate, []SuccessiveInvestment{})
	if err2 != nil {
		t.Fatal(err2)
	}
	if out2.TotalRentalBP != 0 {
		t.Errorf("TotalRentalBP = %d, want 0 for empty slice", out2.TotalRentalBP)
	}
}

// ── CheckDR2Case ─────────────────────────────────────────────────────────────

func TestCheckDR2Case(t *testing.T) {
	t.Parallel()
	first := SuccessiveInvestment{ParcelID: "PD", TrancheNumber: 1, CapitalBP: 250, SurplusProfitBP: 900}
	second := func(capital, surplus int64) []SuccessiveInvestment {
		return []SuccessiveInvestment{first, {ParcelID: "PD", TrancheNumber: 2, CapitalBP: capital, SurplusProfitBP: surplus}}
	}
	cases := []struct {
		name string
		c    CapitalProductivityCase
		invs []SuccessiveInvestment
		want error
	}{
		{"I: only the average profit", CaseAverageOnly, second(250, 0), nil},
		{"I: but a surplus", CaseAverageOnly, second(250, 100), ErrDR2CaseDoesNotFit},
		{"II: proportional", CaseProportional, second(500, 1800), nil},
		{"II: but less than proportional", CaseProportional, second(250, 600), ErrDR2CaseDoesNotFit},
		{"III: decreasing", CaseDecreasingRate, second(250, 600), nil},
		{"III: but nothing", CaseDecreasingRate, second(250, 0), ErrDR2CaseDoesNotFit},
		{"IV: increasing", CaseIncreasingReturn, second(250, 1200), nil},
		{"IV: but the same", CaseIncreasingReturn, second(250, 900), ErrDR2CaseDoesNotFit},
		{"no additional investment", CaseProportional, []SuccessiveInvestment{first}, ErrDR2NoFirstInvestment},
		{"no first investment", CaseProportional, []SuccessiveInvestment{{ParcelID: "PD", TrancheNumber: 2, CapitalBP: 250}}, ErrDR2NoFirstInvestment},
		{"two parcels", CaseProportional, append(second(250, 900), SuccessiveInvestment{ParcelID: "PC", TrancheNumber: 2}), ErrDR2MixedParcels},
	}
	for _, tc := range cases {
		if err := CheckDR2Case(tc.c, tc.invs); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
}

// ── ID generators ─────────────────────────────────────────────────────────────

// TestCh41NewIDsDistinct verifies that both Ch. 41 ID generators return
// 24-character hex strings and that two successive calls produce distinct values.
func TestCh41NewIDsDistinct(t *testing.T) {
	t.Parallel()

	id1 := NewDifferentialRentIIOutcomeID()
	id2 := NewDifferentialRentIIOutcomeID()
	if len(string(id1)) != 24 {
		t.Errorf("DifferentialRentIIOutcomeID len = %d, want 24", len(string(id1)))
	}
	if id1 == id2 {
		t.Error("two DifferentialRentIIOutcomeIDs must be distinct")
	}

	cid1 := NewIntensiveExtensiveComparisonID()
	cid2 := NewIntensiveExtensiveComparisonID()
	if len(string(cid1)) != 24 {
		t.Errorf("IntensiveExtensiveComparisonID len = %d, want 24", len(string(cid1)))
	}
	if cid1 == cid2 {
		t.Error("two IntensiveExtensiveComparisonIDs must be distinct")
	}

	// IDs from different constructors must also be distinct.
	if DifferentialRentIIOutcomeID(cid1) == DifferentialRentIIOutcomeID(id1) {
		t.Error("IDs from different constructors must be distinct")
	}
}
