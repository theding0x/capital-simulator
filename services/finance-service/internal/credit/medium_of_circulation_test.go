package credit

import (
	"strings"
	"testing"
)

// ── Fixtures from Capital Vol. III Ch. 28 ────────────────────────────────────
//
// ILLUSTRATIVE, NOT MARX. Ch. 28 gives no coin/capital split of any currency:
// that split is the Tooke-Fullarton dichotomy Marx rejects as "altogether
// wrong" (the same money is currency in both functions). The magnitudes of the
// two fixtures below are invented to exercise the arithmetic of the value
// object (total, split, reserve, coin share) and are not attributed to Marx.
//
// The only figures in the chapter that bear on the type are these:
//   - "the £8 million lying in the coffers of the Bank" (1847 evidence, the
//     reserve of the first fixture);
//   - Fullarton's Bank of England returns (footnote): circulation of
//     £18,892,000 on 4 June 1833; on 3 January 1837 advances on loan and
//     discount of £17,022,000 against aggregate issues of £17,076,000.
// TestCurrencyObservation_FullartonReturns uses the latter.

// fixtureIllustrativeBankSplit is a bank-of-issue shaped observation: £20m
// outstanding (illustrative), £14m/£4m split (illustrative), £8m reserve (the
// reserve figure alone echoes Marx's 1847 evidence).
func fixtureIllustrativeBankSplit(t *testing.T) CurrencyObservation {
	t.Helper()
	reserve := ReserveFund{
		Amount:      800_000_000,
		Description: "Bank of England Banking Department reserve 1844",
	}
	obs, err := NewCurrencyObservation(
		"Illustrative bank of issue",
		2_000_000_000,
		1_400_000_000,
		400_000_000,
		reserve,
		"illustrative magnitudes (not Ch. 28): £20m outstanding, £14m coin function, "+
			"£4m capital transfer; £8m reserve after the 1847 evidence",
	)
	if err != nil {
		t.Fatalf("fixtureIllustrativeBankSplit: %v", err)
	}
	return obs
}

// fixtureIllustrativeCapitalTransferDominant exercises the case in which the
// capital-transfer share exceeds the coin share. All magnitudes are
// illustrative; Ch. 28 gives no Scottish figures (Scotland is named once, in a
// passage on payments, without numbers).
func fixtureIllustrativeCapitalTransferDominant(t *testing.T) CurrencyObservation {
	t.Helper()
	reserve := ReserveFund{
		Amount:      5_000_000,
		Description: "illustrative minimal metallic reserve",
	}
	// Model: £10m outstanding, £1m coin, £7m capital-transfer (all illustrative).
	obs, err := NewCurrencyObservation(
		"Illustrative capital-transfer-dominant system",
		1_000_000_000,
		100_000_000,
		700_000_000,
		reserve,
		"illustrative magnitudes (not Ch. 28): capital-transfer function dominates",
	)
	if err != nil {
		t.Fatalf("fixtureIllustrativeCapitalTransferDominant: %v", err)
	}
	return obs
}

// ── NewCurrencyObservation happy paths ────────────────────────────────────────

func TestNewCurrencyObservation_IllustrativeBankSplit(t *testing.T) {
	t.Parallel()
	obs := fixtureIllustrativeBankSplit(t)
	if obs.TotalCurrencyOutstanding != 2_000_000_000 {
		t.Errorf("Total: got %d, want 2000000000", obs.TotalCurrencyOutstanding)
	}
	if obs.CoinFunctionAmount != 1_400_000_000 {
		t.Errorf("Coin: got %d, want 1400000000", obs.CoinFunctionAmount)
	}
	if obs.CapitalTransferAmount != 400_000_000 {
		t.Errorf("CapitalTransfer: got %d, want 400000000", obs.CapitalTransferAmount)
	}
	if obs.ReserveFund.Amount != 800_000_000 {
		t.Errorf("Reserve: got %d, want 800000000", obs.ReserveFund.Amount)
	}
	if obs.ID.IsZero() == false {
		// ID must remain zero until store assigns it.
		t.Error("ID must be zero before store persists")
	}
	if !obs.ID.IsZero() {
		t.Error("fresh observation must have zero ID")
	}
}

func TestNewCurrencyObservation_IllustrativeCapitalTransferDominant(t *testing.T) {
	t.Parallel()
	obs := fixtureIllustrativeCapitalTransferDominant(t)
	if obs.TotalCurrencyOutstanding != 1_000_000_000 {
		t.Errorf("Total: got %d, want 1000000000", obs.TotalCurrencyOutstanding)
	}
	if obs.CoinFunctionAmount != 100_000_000 {
		t.Errorf("Coin: got %d, want 100000000", obs.CoinFunctionAmount)
	}
}

func TestNewCurrencyObservation_SplitEqualTotal(t *testing.T) {
	t.Parallel()
	// Boundary: coin + capital == total exactly — must succeed.
	reserve := ReserveFund{Amount: 0}
	obs, err := NewCurrencyObservation("exact", 1000, 600, 400, reserve, "")
	if err != nil {
		t.Fatalf("expected no error when split == total, got: %v", err)
	}
	if obs.CoinFunctionAmount+obs.CapitalTransferAmount != obs.TotalCurrencyOutstanding {
		t.Error("split must equal total")
	}
}

func TestNewCurrencyObservation_ZeroSplit(t *testing.T) {
	t.Parallel()
	// Boundary: both amounts zero — valid (all currency unclassified).
	reserve := ReserveFund{Amount: 0}
	_, err := NewCurrencyObservation("zero split", 1000, 0, 0, reserve, "")
	if err != nil {
		t.Fatalf("zero split must be valid: %v", err)
	}
}

// ── Invariant failures ────────────────────────────────────────────────────────

func TestNewCurrencyObservation_NonPositiveTotal(t *testing.T) {
	t.Parallel()
	reserve := ReserveFund{Amount: 0}
	_, err := NewCurrencyObservation("bad", 0, 0, 0, reserve, "")
	if err != ErrNonPositiveCurrency {
		t.Errorf("got %v, want ErrNonPositiveCurrency", err)
	}
}

func TestNewCurrencyObservation_NegativeTotal(t *testing.T) {
	t.Parallel()
	reserve := ReserveFund{Amount: 0}
	_, err := NewCurrencyObservation("bad", -1, 0, 0, reserve, "")
	if err != ErrNonPositiveCurrency {
		t.Errorf("got %v, want ErrNonPositiveCurrency", err)
	}
}

func TestNewCurrencyObservation_SplitExceedsTotal(t *testing.T) {
	t.Parallel()
	reserve := ReserveFund{Amount: 0}
	_, err := NewCurrencyObservation("bad", 1000, 700, 400, reserve, "")
	if err != ErrFunctionSplitExceedsTotal {
		t.Errorf("got %v, want ErrFunctionSplitExceedsTotal", err)
	}
}

func TestNewCurrencyObservation_NegativeReserve(t *testing.T) {
	t.Parallel()
	reserve := ReserveFund{Amount: -1}
	_, err := NewCurrencyObservation("bad", 1000, 100, 200, reserve, "")
	if err != ErrNegativeReserve {
		t.Errorf("got %v, want ErrNegativeReserve", err)
	}
}

// ── CurrencyFunction.IsValid ──────────────────────────────────────────────────

func TestCurrencyFunction_IsValid(t *testing.T) {
	t.Parallel()
	cases := []struct {
		fn   CurrencyFunction
		want bool
	}{
		{FunctionCoin, true},
		{FunctionCapitalTransfer, true},
		{0, false},
		{3, false},
		{-1, false},
	}
	for _, tc := range cases {
		got := tc.fn.IsValid()
		if got != tc.want {
			t.Errorf("CurrencyFunction(%d).IsValid() = %v, want %v", tc.fn, got, tc.want)
		}
	}
}

// ── CurrencyObservation.CoinShareBP ──────────────────────────────────────────

func TestCoinShareBP_IllustrativeBankSplit(t *testing.T) {
	t.Parallel()
	obs := fixtureIllustrativeBankSplit(t)
	// 1_400_000_000 * 10000 / 2_000_000_000 = 7000 bp (70%)
	got := obs.CoinShareBP()
	if got != 7000 {
		t.Errorf("CoinShareBP: got %d, want 7000", got)
	}
}

func TestCoinShareBP_IllustrativeCapitalTransferDominant(t *testing.T) {
	t.Parallel()
	obs := fixtureIllustrativeCapitalTransferDominant(t)
	// 100_000_000 * 10000 / 1_000_000_000 = 1000 bp (10%)
	got := obs.CoinShareBP()
	if got != 1000 {
		t.Errorf("CoinShareBP: got %d, want 1000", got)
	}
}

func TestCoinShareBP_ZeroTotal(t *testing.T) {
	t.Parallel()
	// Guard against division by zero on a manually constructed zero struct.
	var obs CurrencyObservation
	got := obs.CoinShareBP()
	if got != 0 {
		t.Errorf("CoinShareBP with zero total: got %d, want 0", got)
	}
}

// ── ClassifyCurrency ──────────────────────────────────────────────────────────

func TestClassifyCurrency_CoinDominant(t *testing.T) {
	t.Parallel()
	obs := fixtureIllustrativeBankSplit(t)
	got := ClassifyCurrency(obs)
	want := "predominantly coin function: currency serves mainly revenue expenditure (retail/consumer)"
	if got != want {
		t.Errorf("ClassifyCurrency illustrative bank split: got %q, want %q", got, want)
	}
}

func TestClassifyCurrency_CapitalTransferDominant(t *testing.T) {
	t.Parallel()
	obs := fixtureIllustrativeCapitalTransferDominant(t)
	got := ClassifyCurrency(obs)
	want := "predominantly capital-transfer function: currency moves productive capital between capitalists"
	if got != want {
		t.Errorf("ClassifyCurrency illustrative capital-transfer-dominant: got %q, want %q", got, want)
	}
}

func TestClassifyCurrency_Mixed(t *testing.T) {
	t.Parallel()
	reserve := ReserveFund{Amount: 0}
	// 50% coin = 5000 bp → mixed
	obs, err := NewCurrencyObservation("mixed", 1000, 500, 300, reserve, "")
	if err != nil {
		t.Fatalf("construct: %v", err)
	}
	got := ClassifyCurrency(obs)
	want := "mixed function: currency serves both revenue expenditure and capital transfer"
	if got != want {
		t.Errorf("ClassifyCurrency mixed: got %q, want %q", got, want)
	}
}

// ── NewTookeFullartonAnalysis ─────────────────────────────────────────────────

func TestNewTookeFullartonAnalysis(t *testing.T) {
	t.Parallel()
	a := NewTookeFullartonAnalysis()
	if len(a.ConflatedCategories) != 3 {
		t.Errorf("ConflatedCategories: got %d, want 3", len(a.ConflatedCategories))
	}
	if a.CorrectDistinction == "" {
		t.Error("CorrectDistinction must not be empty")
	}
}

// Ch. 28: "To reduce the difference between circulation as circulation of
// revenue and circulation of capital into a difference between currency and
// capital is, therefore, altogether wrong." The correction must state Marx's
// position, not the Tooke/Fullarton banker's view he criticises.
func TestNewTookeFullartonAnalysis_StatesMarxsCorrection(t *testing.T) {
	t.Parallel()
	got := NewTookeFullartonAnalysis().CorrectDistinction

	mustContain := []string{
		"money-form of revenue",
		"money-form of capital",
		"not between currency and capital",
		"equally currency in both functions",
		"velocity",
		"immaterial",
		"expands in crisis",
	}
	for _, want := range mustContain {
		if !strings.Contains(got, want) {
			t.Errorf("CorrectDistinction missing %q: %q", want, got)
		}
	}

	// The banker's standpoint Marx rejects: only revenue circulation governs
	// the note issue, capital transfers need no currency.
	mustNotContain := []string{
		"Only the coin function governs",
		"no net addition",
	}
	for _, bad := range mustNotContain {
		if strings.Contains(got, bad) {
			t.Errorf("CorrectDistinction restates Tooke's view %q: %q", bad, got)
		}
	}
}

// ── NewCurrencyObservationID ──────────────────────────────────────────────────

func TestNewCurrencyObservationID_Format(t *testing.T) {
	t.Parallel()
	id := NewCurrencyObservationID()
	if len(string(id)) != 24 {
		t.Errorf("ID length: got %d, want 24 hex chars", len(string(id)))
	}
}

func TestNewCurrencyObservationID_Unique(t *testing.T) {
	t.Parallel()
	a := NewCurrencyObservationID()
	b := NewCurrencyObservationID()
	if a == b {
		t.Error("two IDs must not be equal")
	}
}

func TestCurrencyObservationID_IsZero(t *testing.T) {
	t.Parallel()
	var id CurrencyObservationID
	if !id.IsZero() {
		t.Error("zero value must be zero")
	}
	id = NewCurrencyObservationID()
	if id.IsZero() {
		t.Error("fresh ID must not be zero")
	}
}

// TestCurrencyObservation_FullartonReturns takes Fullarton's Bank of England
// returns as Marx quotes them in a Ch. 28 footnote (pounds, x100 for decimal
// pence). The chapter gives issues and advances but no coin/capital split, and
// Marx rejects that split, so the observations carry the issues as the total
// and no classification. The point of the returns is the one Fullarton makes:
// demand for advances of capital is not a demand for circulating medium, so at
// the strain of January 1837 advances (17,022,000) stood almost level with
// issues (17,076,000) while issues were below the 18,892,000 of June 1833.
func TestCurrencyObservation_FullartonReturns(t *testing.T) {
	t.Parallel()
	const (
		circulation1833 = 18_892_000 * 100 // 4 June 1833
		issues1837      = 17_076_000 * 100 // 3 January 1837
		advances1837    = 17_022_000 * 100 // advances on loan and discount, same date
	)
	june1833, err := NewCurrencyObservation("Fullarton: 4 June 1833", circulation1833, 0, 0, ReserveFund{}, "circulation of £18,892,000")
	if err != nil {
		t.Fatal(err)
	}
	jan1837, err := NewCurrencyObservation("Fullarton: 3 January 1837", issues1837, 0, 0, ReserveFund{}, "advances of £17,022,000 against issues of £17,076,000")
	if err != nil {
		t.Fatal(err)
	}
	if jan1837.TotalCurrencyOutstanding >= june1833.TotalCurrencyOutstanding {
		t.Errorf("1837 issues %d must be below 1833 circulation %d", jan1837.TotalCurrencyOutstanding, june1833.TotalCurrencyOutstanding)
	}
	if advances1837 >= jan1837.TotalCurrencyOutstanding || advances1837*100/jan1837.TotalCurrencyOutstanding < 99 {
		t.Errorf("1837 advances %d must be just below issues %d (within 1%%)", int64(advances1837), jan1837.TotalCurrencyOutstanding)
	}
	if june1833.CoinShareBP() != 0 || jan1837.CoinShareBP() != 0 {
		t.Error("Marx draws no coin/capital split from these returns; the share must be 0")
	}
}
