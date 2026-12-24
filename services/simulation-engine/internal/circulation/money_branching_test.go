package circulation

import (
	"errors"
	"testing"
)

// Vol. II Ch. 3 — money-branching at M′. Fixture: Spinning Mill 1871,
// C′ = £500 (c=£372, v=£50, s=£78).

func spinningMill1871Circuit(mode ReproductionMode) CommodityCircuit {
	return CommodityCircuit{
		ID: "mill-1871",
		Initial: OpeningCommodityCapital{
			ConstantPence: 37200,
			VariablePence: 5000,
			SurplusPence:  7800, LivingLabourMinutes: 307200,
			PoundsTotal: 10000,
		},
		Mode: mode,
	}
}

// realisedMill1871 is the Spinning Mill 1871 C′ sold at value in Marx's three
// tranches (7,440 / 1,000 / 1,560 lbs for £372 / £50 / £78), so M′ = £500.
func realisedMill1871(t *testing.T, mode ReproductionMode) CommodityCircuit {
	t.Helper()
	cc := spinningMill1871Circuit(mode)
	sellAt(t, &cc, 7440, 37200)
	sellAt(t, &cc, 1000, 5000)
	sellAt(t, &cc, 1560, 7800)
	return cc
}

func TestVol2Ch03_BranchMoney_SimpleReproduction_AllSurplusToRevenue(t *testing.T) {
	t.Parallel()
	b, err := realisedMill1871(t, ReproductionSimple).BranchMoney(7800)
	if err != nil {
		t.Fatalf("BranchMoney() = %v, want nil", err)
	}
	if b.ReproductionFundPence != 42200 || b.RevenuePence != 7800 || b.CapitalisedPence != 0 {
		t.Errorf("got fund=%d revenue=%d capitalised=%d, want 42200/7800/0",
			b.ReproductionFundPence, b.RevenuePence, b.CapitalisedPence)
	}
	if b.RealisedPence != 50000 {
		t.Errorf("RealisedPence = %d, want 50000", b.RealisedPence)
	}
}

func TestVol2Ch03_BranchMoney_ExtendedReproduction_AllSurplusCapitalised(t *testing.T) {
	t.Parallel()
	b, err := realisedMill1871(t, ReproductionExtended).BranchMoney(0)
	if err != nil {
		t.Fatalf("BranchMoney() = %v, want nil", err)
	}
	if b.ReproductionFundPence != 42200 || b.RevenuePence != 0 || b.CapitalisedPence != 7800 {
		t.Errorf("got fund=%d revenue=%d capitalised=%d, want 42200/0/7800",
			b.ReproductionFundPence, b.RevenuePence, b.CapitalisedPence)
	}
}

func TestVol2Ch03_BranchMoney_Mixed_SplitsSurplusAndConserves(t *testing.T) {
	t.Parallel()
	b, err := realisedMill1871(t, ReproductionMixed).BranchMoney(3000)
	if err != nil {
		t.Fatalf("BranchMoney() = %v, want nil", err)
	}
	if b.RevenuePence != 3000 || b.CapitalisedPence != 4800 {
		t.Errorf("got revenue=%d capitalised=%d, want 3000/4800", b.RevenuePence, b.CapitalisedPence)
	}
	if sum := b.ReproductionFundPence + b.RevenuePence + b.CapitalisedPence; sum != b.RealisedPence {
		t.Errorf("branches sum to %d, want realised %d", sum, b.RealisedPence)
	}
}

func TestVol2Ch03_BranchMoney_Errors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    ReproductionMode
		revenue Pence
		want    error
	}{
		{"revenue exceeds surplus", ReproductionMixed, 7801, ErrBranchingExceedsSurplus},
		{"negative revenue", ReproductionMixed, -1, ErrBranchingNegative},
		{"simple must consume all surplus", ReproductionSimple, 3000, ErrBranchingModeMismatch},
		{"extended must consume none", ReproductionExtended, 100, ErrBranchingModeMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := realisedMill1871(t, tt.mode).BranchMoney(tt.revenue); !errors.Is(err, tt.want) {
				t.Errorf("BranchMoney(%d) = %v, want %v", tt.revenue, err, tt.want)
			}
		})
	}
}

// TestVol2Ch03_BranchMoney_RequiresRealisation: "Not until its transformation
// into money has been accomplished does the movement branch out into
// movements of capital and of revenue." Surplus-value still embodied in
// unsold C′ cannot be spent as revenue or re-advanced (#580, R-90ca43).
func TestVol2Ch03_BranchMoney_RequiresRealisation(t *testing.T) {
	t.Parallel()
	unsold := spinningMill1871Circuit(ReproductionSimple)
	if _, err := unsold.BranchMoney(7800); !errors.Is(err, ErrCommodityCapitalUnrealised) {
		t.Errorf("nothing sold: got %v, want ErrCommodityCapitalUnrealised", err)
	}
	partly := spinningMill1871Circuit(ReproductionMixed)
	sellAt(t, &partly, 7440, 37200)
	sellAt(t, &partly, 1000, 5000)
	if _, err := partly.BranchMoney(0); !errors.Is(err, ErrCommodityCapitalUnrealised) {
		t.Errorf("1,560 lbs unsold: got %v, want ErrCommodityCapitalUnrealised", err)
	}
}

// TestVol2Ch03_BranchMoney_BranchesTheMoneyRealised: off-value sales change
// the money that branches, not the value of C′. The surplus fund is M′ less
// the capital-value c + v; the divergence from s is a transfer between buyer
// and seller (L-CM2), and a sale too far below value to replace c + v leaves
// nothing to branch.
func TestVol2Ch03_BranchMoney_BranchesTheMoneyRealised(t *testing.T) {
	t.Parallel()
	above := spinningMill1871Circuit(ReproductionSimple)
	sellAt(t, &above, 7440, 37200)
	sellAt(t, &above, 1000, 5000)
	sellAt(t, &above, 1560, 8300) // £5 above value
	b, err := above.BranchMoney(8300)
	if err != nil {
		t.Fatalf("above value: BranchMoney = %v, want nil", err)
	}
	if b.RealisedPence != 50500 || b.ReproductionFundPence != 42200 || b.RevenuePence != 8300 {
		t.Errorf("above value: got realised=%d fund=%d revenue=%d, want 50500/42200/8300",
			b.RealisedPence, b.ReproductionFundPence, b.RevenuePence)
	}
	if _, err := above.BranchMoney(7800); !errors.Is(err, ErrBranchingModeMismatch) {
		t.Errorf("above value, revenue = s: got %v, want ErrBranchingModeMismatch", err)
	}

	below := spinningMill1871Circuit(ReproductionMixed)
	sellAt(t, &below, 10000, 40000) // £100 below value: M′ < c + v
	if _, err := below.BranchMoney(0); !errors.Is(err, ErrBranchingCapitalUnreplaced) {
		t.Errorf("below c + v: got %v, want ErrBranchingCapitalUnreplaced", err)
	}
}

func TestVol2Ch03_MoneyBranching_Validate(t *testing.T) {
	t.Parallel()
	if err := (MoneyBranching{RealisedPence: 50000, ReproductionFundPence: 42200, RevenuePence: 7000}).Validate(); !errors.Is(err, ErrBranchingUnbalanced) {
		t.Errorf("unbalanced: got %v, want ErrBranchingUnbalanced", err)
	}
	if err := (MoneyBranching{RealisedPence: 0, ReproductionFundPence: 100, RevenuePence: -100}).Validate(); !errors.Is(err, ErrBranchingNegative) {
		t.Errorf("negative: got %v, want ErrBranchingNegative", err)
	}
}

// Only s can be capitalised (L-CM2): what M′ fetches above c + v + s is a
// transfer from the buyer, set apart from the capitalised surplus-value, and
// both Ch. 3 gates agree on the magnitude (#600, R-9226d0).
func TestVol2Ch03_BranchMoney_CapitalisesNoMoreThanS(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name                           string
		mode                           ReproductionMode
		revenue, capitalised, transfer Pence
	}{
		{"extended", ReproductionExtended, 0, 7800, 500},
		{"mixed, little revenue", ReproductionMixed, 200, 7800, 300},
		{"mixed, more revenue", ReproductionMixed, 3000, 5300, 0},
		{"simple", ReproductionSimple, 8300, 0, 0},
	} {
		cc := spinningMill1871Circuit(tt.mode)
		sellAt(t, &cc, 7440, 37200)
		sellAt(t, &cc, 1000, 5000)
		sellAt(t, &cc, 1560, 8300) // £5 above value
		b, err := cc.BranchMoney(tt.revenue)
		if err != nil {
			t.Fatalf("%s: BranchMoney = %v", tt.name, err)
		}
		if b.CapitalisedPence != tt.capitalised || b.PriceTransferPence != tt.transfer {
			t.Errorf("%s: capitalised=%d transfer=%d, want %d/%d",
				tt.name, b.CapitalisedPence, b.PriceTransferPence, tt.capitalised, tt.transfer)
		}
	}
}
