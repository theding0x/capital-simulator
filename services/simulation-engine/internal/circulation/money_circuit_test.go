package circulation_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// Fixtures drawn from Vol. II Ch. 1 §I–§III (Marx's Spinning Mill 1871 examples).

// TestPurchasePhaseValidate_SpinningMill1871 checks the proportional law from §I.
// "weekly wage of its 50 labourers amounts to £50, £372 must be spent for means
// of production" — 3,000 total labour-hours with 3,000 capacity-hours in MP.
func TestPurchasePhaseValidate_SpinningMill1871(t *testing.T) {
	t.Parallel()
	p := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 3000},
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("valid purchase phase rejected: %v", err)
	}
}

// TestPurchasePhaseValidate_InsufficientMeans checks §I:
// "If the means of production at hand were insufficient, the excess labour at
// the disposal of the purchaser could not be utilised."
func TestPurchasePhaseValidate_InsufficientMeans(t *testing.T) {
	t.Parallel()
	p := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 10000, MeansCapacityHours: 1000},
	}
	if err := p.Validate(); !errors.Is(err, circulation.ErrLabourMeansMismatch) {
		t.Fatalf("expected ErrLabourMeansMismatch, got %v", err)
	}
}

// TestPurchasePhaseValidate_ExcessMeans checks §I:
// "If there were more means of production than available labour, they would not
// be saturated with labour, would not be transformed into products."
func TestPurchasePhaseValidate_ExcessMeans(t *testing.T) {
	t.Parallel()
	p := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 80000, MeansCapacityHours: 8000},
	}
	if err := p.Validate(); !errors.Is(err, circulation.ErrLabourMeansMismatch) {
		t.Fatalf("expected ErrLabourMeansMismatch, got %v", err)
	}
}

// TestPurchasePhaseTotal verifies LabourLeg.Amount + MeansLeg.Amount = advance total.
func TestPurchasePhaseTotal(t *testing.T) {
	t.Parallel()
	p := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 3000},
	}
	if got := p.Total(); got != 42200 {
		t.Fatalf("expected 42200 (£422), got %d", got)
	}
}

// TestProductiveStateTotalAdvance checks form-change magnitude preservation §I.
// "M is the same capital-value as P, only it has a different mode of existence."
func TestProductiveStateTotalAdvance(t *testing.T) {
	t.Parallel()
	ps := circulation.ProductiveState{
		ConstantPence: 37200, // £372 means of production
		VariablePence: 5000,  // £50 wages
	}
	if got := ps.TotalAdvance(); got != 42200 {
		t.Fatalf("expected 42200 (£422), got %d", got)
	}
}

// TestCommodityCapitalTotal checks §II:
// "The 10,000 lbs. of yarn therefore represent a value of £500."
// C′ = C (£422 advance) + c (£78 surplus) = £500.
func TestCommodityCapitalTotal(t *testing.T) {
	t.Parallel()
	cc := circulation.CommodityCapital{
		ValueOriginal: 42200, // £422 advance
		ValueSurplus:  7800,  // £78 surplus
	}
	if got := cc.Total(); got != 50000 {
		t.Fatalf("expected 50000 (£500), got %d", got)
	}
}

// TestMoneyCircuitSurplusRealised_156pct checks §II: Spinning Mill 1871 at 156%.
// Advance £422, realised £500 → surplus = £78. Rate = 78/50 = 156%.
func TestMoneyCircuitSurplusRealised_156pct(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{
		Advance:     circulation.MoneyAdvance{Amount: 42200},
		Realisation: &circulation.Realisation{RealisedPence: 50000},
	}
	if got := mc.SurplusRealised(); got != 7800 {
		t.Fatalf("expected 7800 (£78), got %d", got)
	}
}

// TestMoneyCircuitSurplusRealised_100pct checks §III: Spinning Mill 1871 at 100%.
// "If he had paid his labourers £64 in wages instead of £50 his surplus-value
// would only be £64 instead of £78." Advance = £372 + £64 = £436.
func TestMoneyCircuitSurplusRealised_100pct(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{
		Advance:     circulation.MoneyAdvance{Amount: 43600}, // £372 MP + £64 wages
		Realisation: &circulation.Realisation{RealisedPence: 50000},
	}
	if got := mc.SurplusRealised(); got != 6400 {
		t.Fatalf("expected 6400 (£64), got %d", got)
	}
}

// TestMoneyCircuitSurplusRealised_BeforeRealisation verifies 0 before M′.
func TestMoneyCircuitSurplusRealised_BeforeRealisation(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{
		Advance: circulation.MoneyAdvance{Amount: 42200},
	}
	if got := mc.SurplusRealised(); got != 0 {
		t.Fatalf("expected 0 before realisation, got %d", got)
	}
}

// TestMoneyCircuitSurplusRealised_PartialRealisation checks §III partial cases.
// "If the capitalist succeeds in selling only 7,440 lbs. at their value of £372,
// he has replaced only the value of his constant capital."
// RealisedPence=37200 → surplus = 37200 - 42200 = -5000 (loss).
func TestMoneyCircuitSurplusRealised_PartialRealisation(t *testing.T) {
	t.Parallel()
	// Only constant capital recovered; variable and surplus both lost.
	mc := circulation.MoneyCircuit{
		Advance:     circulation.MoneyAdvance{Amount: 42200},
		Realisation: &circulation.Realisation{RealisedPence: 37200},
	}
	if got := mc.SurplusRealised(); got != -5000 {
		t.Fatalf("expected -5000 (loss), got %d", got)
	}
}

// TestMoneyCircuitSurplusRealised_BreakEven checks break-even (simple reproduction limit).
// RealisedPence == advance → surplus = 0.
func TestMoneyCircuitSurplusRealised_BreakEven(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{
		Advance:     circulation.MoneyAdvance{Amount: 42200},
		Realisation: &circulation.Realisation{RealisedPence: 42200},
	}
	if got := mc.SurplusRealised(); got != 0 {
		t.Fatalf("expected 0 (break-even), got %d", got)
	}
}

// TestMoneyCircuitCanTransitionTo_HappyPath checks the full linear sequence M→M′.
func TestMoneyCircuitCanTransitionTo_HappyPath(t *testing.T) {
	t.Parallel()
	pairs := []struct {
		from circulation.CircuitMoment
		to   circulation.CircuitMoment
	}{
		{circulation.MomentM, circulation.MomentMC},
		{circulation.MomentMC, circulation.MomentP},
		{circulation.MomentP, circulation.MomentCPrime},
		{circulation.MomentCPrime, circulation.MomentCMPrime},
		{circulation.MomentCMPrime, circulation.MomentMPrime},
	}
	for _, tc := range pairs {
		mc := circulation.MoneyCircuit{Moment: tc.from}
		if err := mc.CanTransitionTo(tc.to); err != nil {
			t.Errorf("expected valid transition %s→%s, got %v", tc.from, tc.to, err)
		}
	}
}

// TestMoneyCircuitCanTransitionTo_SkipP verifies ErrInvalidPhaseTransition on skip.
func TestMoneyCircuitCanTransitionTo_SkipP(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{Moment: circulation.MomentMC}
	// Attempting to jump directly to C-prime without going through P.
	if err := mc.CanTransitionTo(circulation.MomentCPrime); !errors.Is(err, circulation.ErrInvalidPhaseTransition) {
		t.Fatalf("expected ErrInvalidPhaseTransition, got %v", err)
	}
}

// TestMoneyCircuitCanTransitionTo_ReEntry verifies ErrInvalidPhaseTransition on re-entry.
func TestMoneyCircuitCanTransitionTo_ReEntry(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{Moment: circulation.MomentP}
	if err := mc.CanTransitionTo(circulation.MomentMC); !errors.Is(err, circulation.ErrInvalidPhaseTransition) {
		t.Fatalf("expected ErrInvalidPhaseTransition, got %v", err)
	}
}

// TestNewMoneyCircuitID checks uniqueness and length.
func TestNewMoneyCircuitID(t *testing.T) {
	t.Parallel()
	a := circulation.NewMoneyCircuitID()
	b := circulation.NewMoneyCircuitID()
	if a == b {
		t.Fatal("two IDs must not be equal")
	}
	if len(string(a)) != 24 {
		t.Fatalf("expected 24 hex chars (96 bits), got %d", len(string(a)))
	}
}

// TestMoneyCircuitCheckPurchase_AtValue checks law L-MC3 on the Spinning Mill
// 1871 fixture (Vol. II Ch. 1 §I): £50 wages + £372 means of production
// exhaust exactly the £422 advanced, so ΔM at M—C is zero.
func TestMoneyCircuitCheckPurchase_AtValue(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{Advance: circulation.MoneyAdvance{Amount: 42200}}
	p := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 3000},
	}
	if err := mc.CheckPurchase(p); err != nil {
		t.Fatalf("equivalent purchase rejected: %v", err)
	}
}

// TestMoneyCircuitCheckPurchase_NotEquivalent checks law L-MC3: M—C is a mere
// form-change, so legs that sum to more (or less) than M would make value
// appear (or vanish) in circulation. "M is the same capital-value as P, only
// it has a different mode of existence" (§I).
func TestMoneyCircuitCheckPurchase_NotEquivalent(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{Advance: circulation.MoneyAdvance{Amount: 42200}}
	cases := []struct {
		name   string
		labour circulation.Pence
		means  circulation.Pence
	}{
		{"exceeds advance (issue #522: 50000p against 42200p)", 12800, 37200},
		{"falls short of advance", 5000, 30000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := circulation.PurchasePhase{
				LabourLeg: circulation.LabourLeg{Amount: tc.labour, LabourPowerHours: 3000},
				MeansLeg:  circulation.MeansLeg{Amount: tc.means, MeansCapacityHours: 3000},
			}
			if err := mc.CheckPurchase(p); !errors.Is(err, circulation.ErrPurchaseNotEquivalent) {
				t.Fatalf("expected ErrPurchaseNotEquivalent, got %v", err)
			}
		})
	}
}

// TestMoneyCircuitCheckPurchase_ProportionalLawFirst keeps the §I
// labour/means proportionality check in force alongside L-MC3.
func TestMoneyCircuitCheckPurchase_ProportionalLawFirst(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{Advance: circulation.MoneyAdvance{Amount: 42200}}
	p := circulation.PurchasePhase{
		LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
		MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 1000},
	}
	if err := mc.CheckPurchase(p); !errors.Is(err, circulation.ErrLabourMeansMismatch) {
		t.Fatalf("expected ErrLabourMeansMismatch, got %v", err)
	}
}

// spinningMillAtMC returns the Spinning Mill 1871 circuit (Vol. II Ch. 1 §I)
// standing at M—C: £50 laid out in labour-power, £372 in means of production.
func spinningMillAtMC() circulation.MoneyCircuit {
	return circulation.MoneyCircuit{
		Advance: circulation.MoneyAdvance{Amount: 42200},
		Moment:  circulation.MomentMC,
		Purchase: &circulation.PurchasePhase{
			LabourLeg: circulation.LabourLeg{Amount: 5000, LabourPowerHours: 3000},
			MeansLeg:  circulation.MeansLeg{Amount: 37200, MeansCapacityHours: 3000},
		},
	}
}

// TestMoneyCircuitCheckProductive_Composition checks the spec's §II fixture:
// the productive capital that enters P is the purchase, now in its bodily
// form, so c = £372 (MeansLeg) and v = £50 (LabourLeg).
func TestMoneyCircuitCheckProductive_Composition(t *testing.T) {
	t.Parallel()
	mc := spinningMillAtMC()
	ps := circulation.ProductiveState{ConstantPence: 37200, VariablePence: 5000}
	if err := mc.CheckProductive(ps); err != nil {
		t.Fatalf("P matching the purchase legs rejected: %v", err)
	}
}

// TestMoneyCircuitCheckProductive_CompositionNotPreserved covers issue #526
// (R-3eebad, R-0b250e): c + v may equal M while the split differs from the
// M—C legs. The capital laid out in labour-power is, by definition, the
// variable part (Vol. I Ch. 8), so a v that differs from what M—L bought is
// value moved between c and v without any purchase to account for it.
func TestMoneyCircuitCheckProductive_CompositionNotPreserved(t *testing.T) {
	t.Parallel()
	mc := spinningMillAtMC()
	cases := []struct {
		name     string
		constant circulation.Pence
		variable circulation.Pence
	}{
		{"legs swapped: c = £50, v = £372", 5000, 37200},
		{"R-0b250e: c = £20, v = £402", 2000, 40200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ps := circulation.ProductiveState{ConstantPence: tc.constant, VariablePence: tc.variable}
			if err := mc.CheckProductive(ps); !errors.Is(err, circulation.ErrCompositionNotPreserved) {
				t.Fatalf("expected ErrCompositionNotPreserved, got %v", err)
			}
		})
	}
}

// TestMoneyCircuitCheckProductive_MagnitudeFirst keeps the older guard's
// error: a P whose c + v differs from M is a magnitude failure, reported as
// such before the component check.
func TestMoneyCircuitCheckProductive_MagnitudeFirst(t *testing.T) {
	t.Parallel()
	mc := spinningMillAtMC()
	ps := circulation.ProductiveState{ConstantPence: 35000, VariablePence: 5000}
	if err := mc.CheckProductive(ps); !errors.Is(err, circulation.ErrMagnitudeNotPreserved) {
		t.Fatalf("expected ErrMagnitudeNotPreserved, got %v", err)
	}
}

// TestMoneyCircuitCheckProductive_NoPurchase refuses P on a circuit that has
// no recorded M—C: there are no legs for the productive capital to be.
func TestMoneyCircuitCheckProductive_NoPurchase(t *testing.T) {
	t.Parallel()
	mc := circulation.MoneyCircuit{Advance: circulation.MoneyAdvance{Amount: 42200}, Moment: circulation.MomentMC}
	ps := circulation.ProductiveState{ConstantPence: 37200, VariablePence: 5000}
	if err := mc.CheckProductive(ps); !errors.Is(err, circulation.ErrInvalidPhaseTransition) {
		t.Fatalf("expected ErrInvalidPhaseTransition, got %v", err)
	}
}
