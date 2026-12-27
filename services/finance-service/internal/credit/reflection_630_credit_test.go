package credit

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// #630 R-01c8aa: components are the parts of cash and securities.
func TestNewBankCapital_ReconcilesComponents(t *testing.T) {
	t.Parallel()
	comps := []BankCapitalComponent{{Amount: 555, Kind: KindStock}}
	if _, err := NewBankCapital("x", 100, 900, comps, ""); !errors.Is(err, ErrBankCapitalMismatch) {
		t.Errorf("err=%v, want ErrBankCapitalMismatch", err)
	}
	ok := []BankCapitalComponent{{Amount: 100, Kind: KindCash}, {Amount: 900, Kind: KindStock}}
	if _, err := NewBankCapital("x", 100, 900, ok, ""); err != nil {
		t.Errorf("reconciled components: %v", err)
	}
	for _, c := range []struct{ cash, sec int64 }{{-1, 5}, {5, -1}} {
		if _, err := NewBankCapital("x", decpence.Pence(c.cash), decpence.Pence(c.sec), nil, ""); !errors.Is(err, ErrNegativeBankAmount) {
			t.Errorf("cash=%d sec=%d: err=%v, want ErrNegativeBankAmount", c.cash, c.sec, err)
		}
	}
}

// #630 R-d4bcff: Scotland's currency £3m against deposits of £27m (Ch. 29).
func TestDepositBase_Scotland(t *testing.T) {
	t.Parallel()
	d, err := NewDepositBase(300_000_000, 2_700_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if d.ExceedingCurrency() != 2_400_000_000 || d.ExceedingShareBP() != 8889 {
		t.Errorf("exceeding=%d share=%d, want 2400000000 / 8889", d.ExceedingCurrency(), d.ExceedingShareBP())
	}
}

// #630 R-ab62ea, R-bedd52: £14m + £14m metal, £20m circulating, £8m reserve; a
// £6m drain leaves £2m (Ch. 29).
func TestIssueAccount_Ch29Drain(t *testing.T) {
	t.Parallel()
	a, err := NewIssueAccount(1_400_000_000, 1_400_000_000, 2_000_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if a.NotesIssuable() != 2_800_000_000 || a.BankingReserve() != 800_000_000 {
		t.Fatalf("issuable=%d reserve=%d", a.NotesIssuable(), a.BankingReserve())
	}
	d, err := a.Drain(GoldDrain{Amount: 600_000_000, IsExport: true})
	if err != nil {
		t.Fatal(err)
	}
	if d.NotesIssuable() != 2_200_000_000 || d.BankingReserve() != 200_000_000 {
		t.Errorf("after drain issuable=%d reserve=%d, want 2200000000 / 200000000", d.NotesIssuable(), d.BankingReserve())
	}
	// The banking department fails while metal is still in the issue department.
	if _, err := a.Drain(GoldDrain{Amount: 900_000_000}); !errors.Is(err, ErrBankingReserveExhausted) {
		t.Errorf("err=%v, want ErrBankingReserveExhausted", err)
	}
	if _, err := a.Drain(GoldDrain{Amount: 1_500_000_000}); !errors.Is(err, ErrDrainExceedsMetal) {
		t.Errorf("err=%v, want ErrDrainExceedsMetal", err)
	}
}

// #630 R-6c29c5: before 1844 there was no statutory maximum.
func TestNoteIssue_PreActHasNoStatutoryMaximum(t *testing.T) {
	t.Parallel()
	n, err := NewNoteIssueConstraint("pre", RegimePreAct1844, 900, 0, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := n.StatutoryMaximum(); ok || n.MaxNotes != 0 {
		t.Errorf("max=%d ok=%v, want none", n.MaxNotes, ok)
	}
	for _, c := range [][2]int64{{1, 0}, {0, 1}} {
		if _, err := NewNoteIssueConstraint("pre", RegimePreAct1844, 900, decpence.Pence(c[0]), decpence.Pence(c[1]), ""); !errors.Is(err, ErrNoStatutoryMaximum) {
			t.Errorf("unbacked=%d beyond=%d: err=%v", c[0], c[1], err)
		}
	}
}

// #630 R-ba5c64: a correspondence flag cannot contradict the two rates.
func TestRealCapitalAccumulation_CorrespondenceMustAgreeWithRates(t *testing.T) {
	t.Parallel()
	build := func(money, real int64, corresponds bool) error {
		_, err := NewRealCapitalAccumulation("x", PhaseInactivity,
			AccumulationCorrespondence{MoneyCapitalGrowthBP: money, RealCapitalGrowthBP: real, Corresponds: corresponds},
			CreditLimit{}, false, false, "")
		return err
	}
	if err := build(800, -3333, true); !errors.Is(err, ErrCorrespondenceContradictsRates) {
		t.Errorf("opposite rates: err=%v", err)
	}
	if err := build(800, 0, true); !errors.Is(err, ErrCorrespondenceContradictsRates) {
		t.Errorf("one still: err=%v", err)
	}
	for _, c := range []struct {
		m, r int64
		ok   bool
	}{{400, 450, true}, {-800, -600, true}, {400, 450, false}, {800, -3333, false}} {
		if err := build(c.m, c.r, c.ok); err != nil {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

// #630 R-e47f22: in the improvement the surplus accompanies expansion.
func TestRelationToAccumulation_Improvement(t *testing.T) {
	t.Parallel()
	got := FloatingCapital{Source: SourceImprovementSurplus}.RelationToAccumulation()
	want := "accompanies real accumulation without causing it — idle loan capital already being drawn into use as the improvement begins"
	if !SourceImprovementSurplus.IsValid() || got != want {
		t.Errorf("got %q", got)
	}
}

// #630 R-e82880: the mass of notes follows prices and transactions; the surplus
// flows back to the issuer.
func TestRequiredCirculationAndReflux(t *testing.T) {
	t.Parallel()
	req, err := RequiredCirculation(1000, 3)
	if err != nil || req != 333 {
		t.Fatalf("req=%d err=%v, want 333", req, err)
	}
	if held, back := Reflux(500, req); held != 333 || back != 167 {
		t.Errorf("held=%d back=%d", held, back)
	}
	if held, back := Reflux(100, req); held != 100 || back != 0 {
		t.Errorf("held=%d back=%d", held, back)
	}
	if _, err := RequiredCirculation(1, 0); !errors.Is(err, ErrVelocityTooLow) {
		t.Errorf("err=%v", err)
	}
	if _, err := RequiredCirculation(-1, 1); !errors.Is(err, ErrNegativeSumOfPrices) {
		t.Errorf("err=%v", err)
	}
}
