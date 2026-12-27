// Package rent — unit tests for Vol. III Ch. 40 (Differential Rent II).
// Fixtures drawn from Marx, Vol. III Ch. 40: Soil D doubled-investment.
// Capital £2.50 (250p), output 4 qtr (400), surplus-profit £9 (900p) per tranche.
package rent

import (
	"errors"
	"strings"
	"testing"
)

// ch40Regulator is soil A of Table I: £2.50 of capital, 1 qr, at £3 a quarter.
func ch40Regulator() DifferentialRentIEntry {
	return DifferentialRentIEntry{Grade: SoilGradeA, CapitalAdvancedBP: 250, OutputQuarters: 100, PriceOfProductionBP: 300}
}

// ch40Tranche returns a tranche with the Marx Ch. 40 Soil-D values.
func ch40Tranche(parcelID string, tranche int) SuccessiveInvestment {
	return SuccessiveInvestment{
		ParcelID:        parcelID,
		TrancheNumber:   tranche,
		CapitalBP:       250,
		OutputQuarters:  400,
		SurplusProfitBP: 900,
	}
}

func ch40Doubled(parcelID string) []SuccessiveInvestment {
	return []SuccessiveInvestment{ch40Tranche(parcelID, 1), ch40Tranche(parcelID, 2)}
}

// ── TrancheSurplusProfit ──────────────────────────────────────────────────────

func TestTrancheSurplusProfit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name            string
		capital, output int64
		want            int64
		wantErr         error
	}{
		{"D: 4 qrs on £2.50 against A's 1 qr", 250, 400, 900, nil},
		{"the same as A: no surplus-profit", 250, 100, 0, nil},
		{"twice the capital, twice the output", 500, 800, 1800, nil},
		{"less than A", 250, 50, 0, ErrBelowRegulatingProductivity},
	}
	for _, tc := range cases {
		got, err := TrancheSurplusProfit(tc.capital, tc.output, ch40Regulator())
		if got != tc.want || !errors.Is(err, tc.wantErr) {
			t.Errorf("%s: got %d, %v; want %d, %v", tc.name, got, err, tc.want, tc.wantErr)
		}
	}
	if _, err := TrancheSurplusProfit(250, 400, DifferentialRentIEntry{}); !errors.Is(err, ErrNoRegulatingEntry) {
		t.Errorf("no regulating entry: err = %v", err)
	}
}

// ── ComputeDifferentialRentII ─────────────────────────────────────────────────

func TestComputeDifferentialRentII_DoubledInvestment(t *testing.T) {
	t.Parallel()
	tbl := ComputeDifferentialRentII("soil-D", ch40Doubled("soil-D"), nil, 1)

	want := DifferentialRentIITable{ParcelID: "soil-D", TotalCapitalBP: 500, TotalOutputQuarters: 800,
		TotalSurplusProfitBP: 1800, TotalRentBP: 1800, RentPerAcreBP: 1800}
	if tbl != want {
		t.Errorf("got %+v, want %+v", tbl, want)
	}
}

// While a lease runs the rent is the one fixed in it, and the added
// surplus-profit stays with the tenant; on renewal it becomes rent.
func TestComputeDifferentialRentII_Lease(t *testing.T) {
	t.Parallel()
	lease := &LeaseTerm{ID: "L1", ParcelID: "soil-D", StartYear: 1, DurationYears: 7, FixedRentBP: 900}
	tbl := ComputeDifferentialRentII("soil-D", ch40Doubled("soil-D"), lease, 1)
	if tbl.TotalRentBP != 900 || tbl.TenantSurplusProfitBP != 900 || tbl.LeaseTermID != "L1" {
		t.Errorf("got %+v, want rent 900, tenant 900, lease L1", tbl)
	}
}

func TestLeaseInForce(t *testing.T) {
	t.Parallel()
	leases := []LeaseTerm{
		{ID: "old", ParcelID: "P", StartYear: 1, DurationYears: 7},
		{ID: "new", ParcelID: "P", StartYear: 8, DurationYears: 7},
		{ID: "other", ParcelID: "Q", StartYear: 20, DurationYears: 7},
	}
	for year, want := range map[int]LeaseTermID{0: "new", 1: "old", 7: "old", 8: "new", 14: "new"} {
		got := LeaseInForce(leases, "P", year)
		if got == nil || got.ID != want {
			t.Errorf("year %d: got %+v, want %s", year, got, want)
		}
	}
	if got := LeaseInForce(leases, "P", 15); got != nil {
		t.Errorf("year 15: got %+v, want none", got)
	}
}

func TestComputeDifferentialRentII_Acres(t *testing.T) {
	t.Parallel()
	invs := ch40Doubled("soil-D")
	if tbl := ComputeDifferentialRentII("soil-D", invs, nil, 2); tbl.RentPerAcreBP != 900 || tbl.TotalRentBP != 1800 {
		t.Errorf("2 acres: %+v", tbl)
	}
	for _, acres := range []int64{0, -3} {
		if tbl := ComputeDifferentialRentII("soil-D", invs, nil, acres); tbl.RentPerAcreBP != 1800 {
			t.Errorf("acres %d: RentPerAcreBP = %d, want 1800", acres, tbl.RentPerAcreBP)
		}
	}
}

func TestComputeDifferentialRentII_Empty(t *testing.T) {
	t.Parallel()
	for _, invs := range [][]SuccessiveInvestment{nil, {}} {
		want := DifferentialRentIITable{ParcelID: "empty-parcel"}
		if tbl := ComputeDifferentialRentII("empty-parcel", invs, nil, 1); tbl != want {
			t.Errorf("got %+v, want %+v", tbl, want)
		}
	}
}

// ── ID constructors ───────────────────────────────────────────────────────────

func TestCh40NewIDsDistinct(t *testing.T) {
	t.Parallel()

	// Each ID must be 24 hex characters (96 bits = 12 bytes = 24 hex chars).
	const wantLen = 24

	siID := NewSuccessiveInvestmentID()
	dr2ID := NewDifferentialRentIITableID()
	ltID := NewLeaseTermID()

	ids := []struct {
		name string
		val  string
	}{
		{"SuccessiveInvestmentID", string(siID)},
		{"DifferentialRentIITableID", string(dr2ID)},
		{"LeaseTermID", string(ltID)},
	}

	for _, tc := range ids {
		if len(tc.val) != wantLen {
			t.Errorf("%s: len=%d, want %d", tc.name, len(tc.val), wantLen)
		}
		// Must be lowercase hex.
		if tc.val != strings.ToLower(tc.val) {
			t.Errorf("%s: %q is not lowercase hex", tc.name, tc.val)
		}
	}

	// All three must be distinct.
	if string(siID) == string(dr2ID) {
		t.Errorf("SuccessiveInvestmentID == DifferentialRentIITableID: %q", siID)
	}
	if string(siID) == string(ltID) {
		t.Errorf("SuccessiveInvestmentID == LeaseTermID: %q", siID)
	}
	if string(dr2ID) == string(ltID) {
		t.Errorf("DifferentialRentIITableID == LeaseTermID: %q", dr2ID)
	}

	// Two successive calls to the same constructor must also be distinct.
	siID2 := NewSuccessiveInvestmentID()
	if siID == siID2 {
		t.Errorf("NewSuccessiveInvestmentID returned duplicate: %q", siID)
	}
}
