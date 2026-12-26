// Package reproduction — Vol. II Ch. 21: Accumulation and Reproduction on an Extended Scale.
//
// Tests for pure domain functions and ID constructors introduced in Ch. 21.
// Marx's canonical Ch. 21 fixture (in units of 1 000 pence):
//
//	Dept I:  4 000c + 1 000v + 1 000s = 6 000  total  (50% accumulation → ΔcI=400, ΔvI=100)
//	Dept II: 1 500c +   750v +   750s = 3 000  total
//
// Keystone equation: I(v + ΔvI + consumed_sI) == II(c + ΔcII)
//
//	1000 + 100 + 500 = 1600 == 1500 + 100 = 1600 ✓
package reproduction

import (
	"errors"
	"testing"
)

// ch21 canonical fixture (pence — scaled 1000× from Marx's £ values)
const (
	ch21DeptIConstant  int64 = 4_000_000
	ch21DeptIVariable  int64 = 1_000_000
	ch21DeptISurplus   int64 = 1_000_000
	ch21DeptITotal     int64 = 6_000_000
	ch21DeptIIConstant int64 = 1_500_000
	ch21DeptIIVariable int64 = 750_000
	ch21DeptIISurplus  int64 = 750_000
	ch21DeptIITotal    int64 = 3_000_000
)

func newExtDeptI(schemeID ExtendedReproductionSchemeID) DepartmentalCapital {
	return DepartmentalCapital{
		ID:            NewDepartmentalCapitalID(),
		SchemeID:      SimpleReproductionSchemeID(schemeID),
		Department:    DepartmentI,
		ConstantPence: ch21DeptIConstant,
		VariablePence: ch21DeptIVariable,
		SurplusPence:  ch21DeptISurplus,
		TotalPence:    ch21DeptITotal,
	}
}

func newExtDeptII(schemeID ExtendedReproductionSchemeID) DepartmentalCapital {
	return DepartmentalCapital{
		ID:            NewDepartmentalCapitalID(),
		SchemeID:      SimpleReproductionSchemeID(schemeID),
		Department:    DepartmentII,
		ConstantPence: ch21DeptIIConstant,
		VariablePence: ch21DeptIIVariable,
		SurplusPence:  ch21DeptIISurplus,
		TotalPence:    ch21DeptIITotal,
	}
}

// --- ComputeExtendedBalance -------------------------------------------------

// TestComputeExtendedBalance_Balanced verifies the extended keystone equation
// for Marx's canonical Year I fixture:
//
//	I.v(1_000_000) + ΔvI(100_000) + consumed_sI(500_000) = 1_600_000
//	II.c(1_500_000) + ΔcII(100_000) = 1_600_000  ✓
func TestComputeExtendedBalance_Balanced(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dI := newExtDeptI(sid)
	dII := newExtDeptII(sid)

	// Dept I: 50% accumulation, c/(c+v) split → ΔcI=400_000, ΔvI=100_000, consumed=500_000
	rI, err := ComputeReinvestment(dI, 5000)
	if err != nil {
		t.Fatalf("ComputeReinvestment(Dept I, 50%%): %v", err)
	}
	// Marx's year 1: II adds 100c and 50v, and consumes 600.
	rII := Reinvestment{
		SchemeID:             sid,
		Department:           DepartmentII,
		DeltaConstantPence:   100_000,
		DeltaVariablePence:   50_000,
		ConsumedSurplusPence: 600_000,
	}

	if !ComputeExtendedBalance(dI, dII, rI, rII) {
		t.Fatalf("expected balanced: lhs=%d, rhs=%d",
			dI.VariablePence+rI.DeltaVariablePence+rI.ConsumedSurplusPence,
			dII.ConstantPence+rII.DeltaConstantPence)
	}
}

// TestComputeExtendedBalance_Imbalanced verifies the equation fails when
// ΔvI is perturbed so I(v+ΔvI+consumed_sI) != II(c+ΔcII).
func TestComputeExtendedBalance_Imbalanced(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dI := newExtDeptI(sid)
	dII := newExtDeptII(sid)

	// Break the balance: rI.consumed too low, rII.ΔcII=0
	rI := Reinvestment{
		SchemeID:             sid,
		Department:           DepartmentI,
		DeltaConstantPence:   0,
		DeltaVariablePence:   200_000,
		ConsumedSurplusPence: 100_000, // deliberately wrong — doesn't add up
	}
	rII := Reinvestment{
		SchemeID:             sid,
		Department:           DepartmentII,
		DeltaConstantPence:   0,
		DeltaVariablePence:   0,
		ConsumedSurplusPence: ch21DeptIISurplus,
	}

	if ComputeExtendedBalance(dI, dII, rI, rII) {
		t.Fatal("expected imbalanced")
	}
}

// --- ComputeReinvestment ----------------------------------------------------

// TestComputeReinvestment_HappyPath_50PctRate verifies a 50 % accumulation
// rate on Dept I (4000c+1000v+1000s) using Marx's c/(c+v) organic-composition split:
//
//	reinvestedTotal = 1_000_000 * 5000 / 10000 = 500_000
//	DeltaC = 500_000 * 4_000_000 / (4_000_000+1_000_000) = 400_000
//	DeltaV = 500_000 − 400_000 = 100_000
//	Consumed = 1_000_000 − 500_000 = 500_000
//
// Balance check: I.v(1_000_000) + ΔvI(100_000) + consumed_I(500_000) = 1_600_000
//
//	II.c(1_500_000) + ΔcII(100_000) = 1_600_000  ✓
func TestComputeReinvestment_HappyPath_50PctRate(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	r, err := ComputeReinvestment(dept, 5000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.DeltaConstantPence != 400_000 {
		t.Fatalf("DeltaC: want 400_000, got %d", r.DeltaConstantPence)
	}
	if r.DeltaVariablePence != 100_000 {
		t.Fatalf("DeltaV: want 100_000, got %d", r.DeltaVariablePence)
	}
	if r.ConsumedSurplusPence != 500_000 {
		t.Fatalf("ConsumedSurplus: want 500_000, got %d", r.ConsumedSurplusPence)
	}
	// DeltaC + DeltaV + Consumed == SurplusPence
	total := r.DeltaConstantPence + r.DeltaVariablePence + r.ConsumedSurplusPence
	if total != dept.SurplusPence {
		t.Fatalf("partition invariant: DeltaC+DeltaV+Consumed=%d != SurplusPence=%d",
			total, dept.SurplusPence)
	}
}

// TestComputeReinvestment_ZeroRate verifies that a 0 bps rate produces
// no reinvestment — the simple-reproduction limiting case.
func TestComputeReinvestment_ZeroRate(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	r, err := ComputeReinvestment(dept, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.DeltaConstantPence != 0 {
		t.Fatalf("DeltaConstant: want 0, got %d", r.DeltaConstantPence)
	}
	if r.DeltaVariablePence != 0 {
		t.Fatalf("DeltaVariable: want 0, got %d", r.DeltaVariablePence)
	}
	if r.ConsumedSurplusPence != dept.SurplusPence {
		t.Fatalf("ConsumedSurplus: want %d (all surplus), got %d",
			dept.SurplusPence, r.ConsumedSurplusPence)
	}
}

// TestComputeReinvestment_100PctRate verifies that a 10000 bps (100%) rate
// reinvests all surplus: ConsumedSurplus == 0.
func TestComputeReinvestment_100PctRate(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	r, err := ComputeReinvestment(dept, 10000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.ConsumedSurplusPence != 0 {
		t.Fatalf("ConsumedSurplus: want 0, got %d", r.ConsumedSurplusPence)
	}
	gotTotal := r.DeltaConstantPence + r.DeltaVariablePence
	if gotTotal != dept.SurplusPence {
		t.Fatalf("DeltaC+DeltaV: want %d (all surplus), got %d",
			dept.SurplusPence, gotTotal)
	}
}

// TestComputeReinvestment_NegativeRate verifies that a negative rate returns
// ErrNegativeAccumulationRate.
func TestComputeReinvestment_NegativeRate(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	_, err := ComputeReinvestment(dept, -1)
	if !errors.Is(err, ErrNegativeAccumulationRate) {
		t.Fatalf("expected ErrNegativeAccumulationRate, got %v", err)
	}
}

// TestComputeReinvestment_ExceedsMax verifies that a rate > 10000 bps returns
// ErrAccumulationRateExceeds100Pct.
func TestComputeReinvestment_ExceedsMax(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	_, err := ComputeReinvestment(dept, 10001)
	if !errors.Is(err, ErrAccumulationRateExceeds100Pct) {
		t.Fatalf("expected ErrAccumulationRateExceeds100Pct, got %v", err)
	}
}

// --- ComputeNextPeriodCapital -----------------------------------------------

// TestComputeNextPeriodCapital_AdvancesCorrectly verifies that after applying a
// 50% accumulation reinvestment to Dept I, the new capital has grown correctly:
// new c = old c + ΔcI, new v = old v + ΔvI, TotalPence = c+v+s invariant holds.
func TestComputeNextPeriodCapital_AdvancesCorrectly(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	r, err := ComputeReinvestment(dept, 5000)
	if err != nil {
		t.Fatalf("ComputeReinvestment: %v", err)
	}

	next := ComputeNextPeriodCapital(dept, r)
	if next.ConstantPence != dept.ConstantPence+r.DeltaConstantPence {
		t.Fatalf("ConstantPence: want %d, got %d",
			dept.ConstantPence+r.DeltaConstantPence, next.ConstantPence)
	}
	if next.VariablePence != dept.VariablePence+r.DeltaVariablePence {
		t.Fatalf("VariablePence: want %d, got %d",
			dept.VariablePence+r.DeltaVariablePence, next.VariablePence)
	}
	if next.TotalPence != next.ConstantPence+next.VariablePence+next.SurplusPence {
		t.Fatalf("TotalPence invariant violated: c+v+s=%d != total=%d",
			next.ConstantPence+next.VariablePence+next.SurplusPence, next.TotalPence)
	}
	// Capital must have grown
	if next.TotalPence <= dept.TotalPence {
		t.Fatalf("expected capital growth: next.Total=%d > prev.Total=%d",
			next.TotalPence, dept.TotalPence)
	}
}

// TestComputeNextPeriodCapital_ZeroReinvestmentIsIdentity verifies that a
// zero-delta reinvestment leaves constant and variable pence unchanged.
func TestComputeNextPeriodCapital_ZeroReinvestmentIsIdentity(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	r := Reinvestment{
		SchemeID:             sid,
		Department:           DepartmentI,
		DeltaConstantPence:   0,
		DeltaVariablePence:   0,
		ConsumedSurplusPence: dept.SurplusPence,
	}

	next := ComputeNextPeriodCapital(dept, r)
	if next.ConstantPence != dept.ConstantPence {
		t.Fatalf("ConstantPence: want %d, got %d", dept.ConstantPence, next.ConstantPence)
	}
	if next.VariablePence != dept.VariablePence {
		t.Fatalf("VariablePence: want %d, got %d", dept.VariablePence, next.VariablePence)
	}
}

// --- ComputeCompositionBps --------------------------------------------------

// TestComputeCompositionBps_DeptI verifies the organic composition for
// Marx's Dept I: c/v = 4_000_000 / 1_000_000 = 4.0 → 40000 bps.
func TestComputeCompositionBps_DeptI(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	want := int64(40000) // 4000/1000 = 4.0 → 40000 bps
	got := ComputeCompositionBps(dept)
	if got != want {
		t.Fatalf("CompositionBps: want %d, got %d", want, got)
	}
}

// TestComputeCompositionBps_DeptII verifies the organic composition for
// Marx's Dept II: c/v = 1_500_000 / 750_000 = 2.0 → 20000 bps.
func TestComputeCompositionBps_DeptII(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptII(sid)

	want := int64(20000) // 1500/750 = 2.0 → 20000 bps
	got := ComputeCompositionBps(dept)
	if got != want {
		t.Fatalf("CompositionBps Dept II: want %d, got %d", want, got)
	}
}

// TestComputeCompositionBps_ZeroVariable verifies that a zero variable
// capital returns 0 without panicking.
func TestComputeCompositionBps_ZeroVariable(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := DepartmentalCapital{
		ID:            NewDepartmentalCapitalID(),
		SchemeID:      SimpleReproductionSchemeID(sid),
		Department:    DepartmentI,
		ConstantPence: 4_000_000,
		VariablePence: 0,
		SurplusPence:  0,
		TotalPence:    4_000_000,
	}

	got := ComputeCompositionBps(dept)
	if got != 0 {
		t.Fatalf("CompositionBps with zero variable: want 0, got %d", got)
	}
}

// --- ComputeGrowthBps -------------------------------------------------------

// TestComputeGrowthBps_ZeroPrev verifies that a zero previous total returns 0.
func TestComputeGrowthBps_ZeroPrev(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	prev := DepartmentalCapital{
		ID:            NewDepartmentalCapitalID(),
		SchemeID:      SimpleReproductionSchemeID(sid),
		Department:    DepartmentI,
		ConstantPence: 0,
		VariablePence: 0,
		SurplusPence:  0,
		TotalPence:    0,
	}
	curr := newExtDeptI(sid)

	got := ComputeGrowthBps(prev, curr)
	if got != 0 {
		t.Fatalf("GrowthBps with zero prev: want 0, got %d", got)
	}
}

// TestComputeGrowthBps_NoGrowth verifies that identical periods produce 0 bps.
func TestComputeGrowthBps_NoGrowth(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dept := newExtDeptI(sid)

	got := ComputeGrowthBps(dept, dept)
	if got != 0 {
		t.Fatalf("GrowthBps for identical periods: want 0, got %d", got)
	}
}

// --- ComputeExtendedMoneyRequirement ----------------------------------------

// TestComputeExtendedMoneyRequirement_HappyPath: in year 1 of Marx's first
// illustration the product of both departments grows from 9,000 to 9,800, so
// at an unchanged velocity a money-stock of £1,000 (illustrative) must grow by
// 800/9000 of itself.
func TestComputeExtendedMoneyRequirement_HappyPath(t *testing.T) {
	t.Parallel()
	s := illustration(4_000_000, 1_000_000, 1_500_000, 750_000)

	req, err := ComputeExtendedMoneyRequirement(s, 1_000_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.BaseMoneyPence != 1_000_000 || req.AdditionalMoneyPence != 88_889 || req.TotalMoneyPence != 1_088_889 {
		t.Fatalf("got %d + %d = %d, want 1000000 + 88889 = 1088889",
			req.BaseMoneyPence, req.AdditionalMoneyPence, req.TotalMoneyPence)
	}
	if req.SchemeID != s.ID {
		t.Fatalf("SchemeID: want %q, got %q", s.ID, req.SchemeID)
	}
}

// TestComputeExtendedMoneyRequirement_NilDepts verifies that a scheme with
// neither department returns ErrExtendedImbalance.
func TestComputeExtendedMoneyRequirement_NilDepts(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()

	scheme := ExtendedReproductionScheme{
		ID:                    sid,
		Period:                "1871",
		AccumulationRateIBps:  5000,
		AccumulationRateIIBps: 3000,
		DepartmentI:           nil,
		DepartmentII:          nil,
	}

	_, err := ComputeExtendedMoneyRequirement(scheme, 1_000_000)
	if !errors.Is(err, ErrExtendedImbalance) {
		t.Fatalf("expected ErrExtendedImbalance, got %v", err)
	}
}

// TestComputeExtendedMoneyRequirement_OnlyDeptI verifies that a scheme with
// only DepartmentI returns ErrExtendedImbalance.
func TestComputeExtendedMoneyRequirement_OnlyDeptI(t *testing.T) {
	t.Parallel()
	sid := NewExtendedReproductionSchemeID()
	dI := newExtDeptI(sid)

	scheme := ExtendedReproductionScheme{
		ID:                    sid,
		Period:                "1871",
		AccumulationRateIBps:  5000,
		AccumulationRateIIBps: 3000,
		DepartmentI:           &dI,
		DepartmentII:          nil,
	}

	_, err := ComputeExtendedMoneyRequirement(scheme, 1_000_000)
	if !errors.Is(err, ErrExtendedImbalance) {
		t.Fatalf("expected ErrExtendedImbalance for missing Dept II, got %v", err)
	}
}

// TestComputeExtendedMoneyRequirement_ZeroRates verifies zero accumulation
// rates produce zero additional money.
func TestComputeExtendedMoneyRequirement_ZeroRates(t *testing.T) {
	t.Parallel()
	// Ch. 20's balanced scheme with no accumulation: the product does not grow.
	// (With I(v + s) above IIc, Dept II would still accumulate.)
	scheme := illustration(4_000_000, 1_000_000, 2_000_000, 500_000)
	scheme.AccumulationRateIBps = 0

	req, err := ComputeExtendedMoneyRequirement(scheme, 1_000_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.AdditionalMoneyPence != 0 {
		t.Fatalf("AdditionalMoney with zero rates: want 0, got %d", req.AdditionalMoneyPence)
	}
	if req.TotalMoneyPence != req.BaseMoneyPence {
		t.Fatalf("TotalMoney should equal BaseMoney when rates=0: %d != %d",
			req.TotalMoneyPence, req.BaseMoneyPence)
	}
}

// --- ID constructors --------------------------------------------------------

// TestNewExtendedReproductionSchemeID_Unique verifies that two generated IDs
// are distinct and non-empty.
func TestNewExtendedReproductionSchemeID_Unique(t *testing.T) {
	t.Parallel()
	a := NewExtendedReproductionSchemeID()
	b := NewExtendedReproductionSchemeID()
	if a == "" || b == "" {
		t.Fatal("expected non-empty IDs")
	}
	if a == b {
		t.Fatal("expected distinct IDs")
	}
}

// TestNewReinvestmentID_Unique verifies Reinvestment IDs are unique.
func TestNewReinvestmentID_Unique(t *testing.T) {
	t.Parallel()
	a := NewReinvestmentID()
	b := NewReinvestmentID()
	if a == "" || b == "" {
		t.Fatal("expected non-empty IDs")
	}
	if a == b {
		t.Fatal("expected distinct IDs")
	}
}

// TestNewMultiPeriodSchemeID_Unique verifies MultiPeriodScheme IDs are unique.
func TestNewMultiPeriodSchemeID_Unique(t *testing.T) {
	t.Parallel()
	a := NewMultiPeriodSchemeID()
	b := NewMultiPeriodSchemeID()
	if a == "" || b == "" {
		t.Fatal("expected non-empty IDs")
	}
	if a == b {
		t.Fatal("expected distinct IDs")
	}
}

// TestNewCompositionShiftID_Unique verifies CompositionShift IDs are unique.
func TestNewCompositionShiftID_Unique(t *testing.T) {
	t.Parallel()
	a := NewCompositionShiftID()
	b := NewCompositionShiftID()
	if a == "" || b == "" {
		t.Fatal("expected non-empty IDs")
	}
	if a == b {
		t.Fatal("expected distinct IDs")
	}
}

// TestNewDepartmentIGrowthLeadID_Unique verifies DepartmentIGrowthLead IDs are unique.
func TestNewDepartmentIGrowthLeadID_Unique(t *testing.T) {
	t.Parallel()
	a := NewDepartmentIGrowthLeadID()
	b := NewDepartmentIGrowthLeadID()
	if a == "" || b == "" {
		t.Fatal("expected non-empty IDs")
	}
	if a == b {
		t.Fatal("expected distinct IDs")
	}
}

// --- Sentinel errors --------------------------------------------------------

// TestSentinelErrors_Distinct verifies that the three Ch. 21 sentinel errors
// are distinct and non-nil.
func TestSentinelErrors_Distinct(t *testing.T) {
	t.Parallel()
	if ErrExtendedImbalance == nil {
		t.Fatal("ErrExtendedImbalance must be non-nil")
	}
	if ErrNegativeAccumulationRate == nil {
		t.Fatal("ErrNegativeAccumulationRate must be non-nil")
	}
	if ErrAccumulationRateExceeds100Pct == nil {
		t.Fatal("ErrAccumulationRateExceeds100Pct must be non-nil")
	}
	if errors.Is(ErrExtendedImbalance, ErrNegativeAccumulationRate) {
		t.Fatal("ErrExtendedImbalance and ErrNegativeAccumulationRate must be distinct")
	}
	if errors.Is(ErrNegativeAccumulationRate, ErrAccumulationRateExceeds100Pct) {
		t.Fatal("ErrNegativeAccumulationRate and ErrAccumulationRateExceeds100Pct must be distinct")
	}
}

// --- AdvanceExtendedYear: Marx's two illustrations year by year --------------

// illustration builds a scheme in which Dept I accumulates one half.
func illustration(cI, vI, cII, vII int64) ExtendedReproductionScheme {
	dept := func(d CapitalDepartment, c, v int64) *DepartmentalCapital {
		return &DepartmentalCapital{Department: d, ConstantPence: c, VariablePence: v, SurplusPence: v, TotalPence: c + 2*v}
	}
	return ExtendedReproductionScheme{
		ID:                   NewExtendedReproductionSchemeID(),
		DepartmentI:          dept(DepartmentI, cI, vI),
		DepartmentII:         dept(DepartmentII, cII, vII),
		AccumulationRateIBps: 5000,
	}
}

type reckonedYear struct {
	dcI, dvI, consI    int64
	dcII, dvII, consII int64
	exchange           int64 // I(v + Δv + consumed) = II(c + Δc)
	capitalI           int64
	capitalII          int64
	rateII             int64
}

func TestAdvanceExtendedYear_Illustrations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		s     ExtendedReproductionScheme
		years []reckonedYear
	}{
		{"first", illustration(4000, 1000, 1500, 750), []reckonedYear{
			{400, 100, 500, 100, 50, 600, 1600, 5500, 2400, 2000},
			{440, 110, 550, 160, 80, 560, 1760, 6050, 2640, 3000},
			// Marx keeps the halves here (27½ + 60½ = 88v, 616 consumed). Whole
			// pounds round both up, which moves one pound from consumption to v.
			{484, 121, 605, 176, 89, 615, 1936, 6655, 2905, 3011},
		}},
		// Year 2 gives II 2,056 in whole pounds, since Marx rounds both halves of
		// 1,083 up and has 2,057.
		{"second, whole pounds", illustration(5000, 1000, 1430, 285), []reckonedYear{
			{417, 83, 500, 153, 31, 101, 1583, 6500, 1899, 6456},
			{452, 90, 541, 131, 26, 159, 1714, 7042, 2056, 4968},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := tc.s
			for i, want := range tc.years {
				before := s
				y, err := AdvanceExtendedYear(s)
				if err != nil {
					t.Fatalf("year %d: %v", i+1, err)
				}
				s = y.Next
				rI, rII := y.ReinvestmentI, y.ReinvestmentII
				got := reckonedYear{
					rI.DeltaConstantPence, rI.DeltaVariablePence, rI.ConsumedSurplusPence,
					rII.DeltaConstantPence, rII.DeltaVariablePence, rII.ConsumedSurplusPence,
					before.DepartmentI.VariablePence + rI.DeltaVariablePence + rI.ConsumedSurplusPence,
					s.DepartmentI.AdvancedPence(), s.DepartmentII.AdvancedPence(), s.AccumulationRateIIBps,
				}
				if got != want {
					t.Fatalf("year %d:\n got %+v\nwant %+v", i+1, got, want)
				}
				if rhs := before.DepartmentII.ConstantPence + rII.DeltaConstantPence; got.exchange != rhs {
					t.Fatalf("year %d: %d != %d", i+1, got.exchange, rhs)
				}
				if !s.IsBalanced {
					t.Fatalf("year %d: want balanced", i+1)
				}
				cycle := int64(i + 1)
				if s.TickCount != cycle || rI.CycleNumber != cycle || rII.CycleNumber != cycle || rI.SchemeID != s.ID || rII.SchemeID != s.ID {
					t.Fatalf("year %d: tick %d, cycles %d/%d", i+1, s.TickCount, rI.CycleNumber, rII.CycleNumber)
				}
			}
		})
	}
}

// Reckoned at ×1000 and rounded to whole pounds, the second illustration gives
// Marx's capital of both departments after both years. The split of I into c and
// v may differ by a pound, since he starts year 2 from rounded figures.
func TestAdvanceExtendedYear_SecondIllustrationScaled(t *testing.T) {
	t.Parallel()
	s := illustration(5_000_000, 1_000_000, 1_430_000, 285_000)
	pounds := func(p int64) int64 { return (p + 500) / 1000 }
	for i, want := range [][4]int64{{5417, 1083, 1583, 316}, {5869, 1173, 1715, 342}} {
		y, err := AdvanceExtendedYear(s)
		if err != nil {
			t.Fatal(err)
		}
		s = y.Next
		got := [4]int64{
			pounds(s.DepartmentI.ConstantPence), pounds(s.DepartmentI.VariablePence),
			pounds(s.DepartmentII.ConstantPence), pounds(s.DepartmentII.VariablePence),
		}
		for k := range got {
			if d := got[k] - want[k]; d > 1 || d < -1 || !s.IsBalanced {
				t.Fatalf("year %d: got %v (balanced %v), want %v", i+1, got, s.IsBalanced, want)
			}
		}
		capI, capII := pounds(s.DepartmentI.AdvancedPence()), pounds(s.DepartmentII.AdvancedPence())
		if capI != want[0]+want[1] || capII != want[2]+want[3] {
			t.Fatalf("year %d: capital I %d, II %d; want %d, %d", i+1, capI, capII, want[0]+want[1], want[2]+want[3])
		}
	}
}

// The first illustration ends with 8,784c + 2,782v = 11,566 after five years.
func TestAdvanceExtendedYear_FirstIllustrationFiveYears(t *testing.T) {
	t.Parallel()
	s := illustration(4_000_000, 1_000_000, 1_500_000, 750_000)
	for range 5 {
		y, err := AdvanceExtendedYear(s)
		if err != nil {
			t.Fatal(err)
		}
		if s = y.Next; !s.IsBalanced {
			t.Fatalf("year %d: want balanced", s.TickCount)
		}
	}
	near := func(got, wantPounds int64) bool { d := got - wantPounds*1000; return d <= 3000 && d >= -3000 }
	c := s.DepartmentI.ConstantPence + s.DepartmentII.ConstantPence
	v := s.DepartmentI.VariablePence + s.DepartmentII.VariablePence
	if !near(c, 8784) || !near(v, 2782) {
		t.Fatalf("got %dc + %dv, want 8,784c + 2,782v to within 3 pounds", c, v)
	}
}

func TestAdvanceExtendedYear_ConstantComposition(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		s        ExtendedReproductionScheme
		compI    int64
		compII   int64
		tolerate int64
	}{
		{illustration(4_000_000, 1_000_000, 1_500_000, 750_000), 40000, 20000, 1},
		{illustration(5_000_000, 1_000_000, 1_430_000, 285_000), 50000, 50175, 2},
	} {
		s := tc.s
		for range 5 {
			y, err := AdvanceExtendedYear(s)
			if err != nil {
				t.Fatal(err)
			}
			s = y.Next
			dI := ComputeCompositionBps(*s.DepartmentI) - tc.compI
			dII := ComputeCompositionBps(*s.DepartmentII) - tc.compII
			if max(dI, -dI, dII, -dII) > tc.tolerate {
				t.Fatalf("year %d: composition moved by %d and %d bps", s.TickCount, dI, dII)
			}
		}
	}
}

func TestComputeGrowthLead_Sign(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		s        ExtendedReproductionScheme
		i, ii    int64
		leadSign int
	}{
		{"first", illustration(4_000_000, 1_000_000, 1_500_000, 750_000), 1000, 666, 1},
		{"second", illustration(5_000_000, 1_000_000, 1_430_000, 285_000), 833, 1072, -1},
	} {
		y1, err := AdvanceExtendedYear(tc.s)
		if err != nil {
			t.Fatal(err)
		}
		y2, err := AdvanceExtendedYear(y1.Next)
		if err != nil {
			t.Fatal(err)
		}
		gl := ComputeGrowthLead(tc.s, y1.Next)
		if d := gl.DeptIIGrowthBps - tc.ii; gl.DeptIGrowthBps != tc.i || d > 2 || d < -2 {
			t.Fatalf("%s, year 1: growth %d and %d, want %d and about %d", tc.name, gl.DeptIGrowthBps, gl.DeptIIGrowthBps, tc.i, tc.ii)
		}
		if gl.LeadBps != gl.DeptIGrowthBps-gl.DeptIIGrowthBps || gl.LeadBps*int64(tc.leadSign) <= 0 || gl.LeadConfirmed != (tc.leadSign > 0) {
			t.Fatalf("%s, year 1: %+v", tc.name, gl)
		}
		if gl := ComputeGrowthLead(y1.Next, y2.Next); gl.LeadBps > 2 || gl.LeadBps < -2 {
			t.Fatalf("%s, year 2: lead %d bps, want about 0", tc.name, gl.LeadBps)
		}
	}
}

func TestAdvanceExtendedYear_LimitingCases(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name             string
		s                ExtendedReproductionScheme
		rateI            int64
		dcII, dvII, rate int64
		balanced         bool
	}{
		// Ch. 20: I(1,000v + 1,000s) = 2,000 IIc.
		{"zero rate is simple reproduction", illustration(4000, 1000, 2000, 500), 0, 0, 0, 0, true},
		// Need 1,600 − 2,000 < 0.
		{"negative need", illustration(4000, 1000, 2000, 500), 5000, 0, 0, 0, false},
		// Need 1,600 − 1,000 = 600c + 300v exceeds the surplus-value of 500.
		{"surplus cap", illustration(4000, 1000, 1000, 500), 5000, 333, 167, 10000, false},
		// Need exactly equal to the surplus-value: 500c + 250v of 750.
		{"whole surplus suffices", illustration(4000, 1000, 1500, 750), 0, 500, 250, 10000, true},
		// First part 1,500 − 1,550 = −50, need 50, in one step 25v.
		{"negative first part", illustration(4000, 1000, 1550, 775), 5000, 50, 25, 968, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := tc.s
			s.AccumulationRateIBps = tc.rateI
			y, err := AdvanceExtendedYear(s)
			if err != nil {
				t.Fatal(err)
			}
			r := y.ReinvestmentII
			if r.DeltaConstantPence != tc.dcII || r.DeltaVariablePence != tc.dvII || y.Next.AccumulationRateIIBps != tc.rate {
				t.Fatalf("II: Δc=%d Δv=%d rate=%d, want %d, %d, %d", r.DeltaConstantPence, r.DeltaVariablePence, y.Next.AccumulationRateIIBps, tc.dcII, tc.dvII, tc.rate)
			}
			if r.DeltaConstantPence+r.DeltaVariablePence+r.ConsumedSurplusPence != s.DepartmentII.SurplusPence {
				t.Fatalf("surplus-value of II not conserved: %+v", r)
			}
			if y.Next.IsBalanced != tc.balanced {
				t.Fatalf("IsBalanced = %v, want %v", y.Next.IsBalanced, tc.balanced)
			}
		})
	}
}

func TestAdvanceExtendedYear_MissingDepartment(t *testing.T) {
	t.Parallel()
	s := illustration(4000, 1000, 1500, 750)
	s.DepartmentII = nil
	if _, err := AdvanceExtendedYear(s); !errors.Is(err, ErrExtendedImbalance) {
		t.Fatalf("got %v, want ErrExtendedImbalance", err)
	}
}

func TestMulDivHalfUp(t *testing.T) {
	t.Parallel()
	const big = int64(1) << 62
	for _, tc := range [][4]int64{
		{500, 5000, 6000, 417}, {83, 285, 1430, 17}, {1083, 5000, 10000, 542}, {1, 1, 3, 0},
		{0, 5, 7, 0}, {-5, 5, 7, 0}, {5, 5, 0, 0},
		{big, 10000, 10000, big}, {big, big, 1, 1<<63 - 1},
	} {
		if got := mulDivHalfUp(tc[0], tc[1], tc[2]); got != tc[3] {
			t.Errorf("mulDivHalfUp(%d, %d, %d) = %d, want %d", tc[0], tc[1], tc[2], got, tc[3])
		}
	}
}

// A year that would carry the capital past int64 is refused. The ticker repeats
// years without limit, so the case is reached in the end.
func TestAdvanceExtendedYear_Overflow(t *testing.T) {
	t.Parallel()
	s := illustration(4_000_000, 1_000_000, 1_500_000, 750_000)
	for year := 1; year < 1000; year++ {
		y, err := AdvanceExtendedYear(s)
		if errors.Is(err, ErrCapitalOverflow) {
			// Both departments fitted, and the last year is still Marx's: the
			// composition of I has stayed 4 : 1.
			if comp := ComputeCompositionBps(*s.DepartmentI); comp < 39999 || comp > 40001 {
				t.Fatalf("composition %d bps after %d years", comp, year)
			}
			if got := ComputeSocialCompositionBps(s.DepartmentI, s.DepartmentII); got <= 0 {
				t.Fatalf("social composition %d", got)
			}
			return
		}
		if err != nil {
			t.Fatalf("year %d: %v", year, err)
		}
		next := y.Next
		if next.DepartmentI.TotalPence < s.DepartmentI.TotalPence || next.DepartmentII.TotalPence < s.DepartmentII.TotalPence {
			t.Fatalf("year %d: capital fell to %d and %d", year, next.DepartmentI.TotalPence, next.DepartmentII.TotalPence)
		}
		if g := ComputeGrowthBps(*s.DepartmentI, *next.DepartmentI); g < 999 || g > 1001 {
			t.Fatalf("year %d: Dept I grew %d bps", year, g)
		}
		s = next
	}
	t.Fatal("no overflow reported in 1000 years")
}

// Marx's two departments together hold 5,500c + 1,750v.
func TestComputeSocialCompositionBps(t *testing.T) {
	t.Parallel()
	s := illustration(4000, 1000, 1500, 750)
	if got := ComputeSocialCompositionBps(s.DepartmentI, s.DepartmentII); got != 31428 {
		t.Fatalf("got %d bps, want 31428", got)
	}
}
