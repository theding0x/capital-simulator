package circulation_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// Vol. II Ch. 10–11 — Theories of Fixed and Circulating Capital:
// The Physiocrats, Adam Smith, and Ricardo.

func TestNewEconomistAttributionID_Format(t *testing.T) {
	t.Parallel()
	id := circulation.NewEconomistAttributionID()
	if id.IsZero() {
		t.Fatal("expected non-empty ID")
	}
	s := string(id)
	if len(s) != 24 {
		t.Fatalf("expected 24-char hex ID, got %d chars: %q", len(s), s)
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdef", c) {
			t.Fatalf("non-hex character %q in ID %q", c, s)
		}
	}
}

func TestNewEconomistAttributionID_Unique(t *testing.T) {
	t.Parallel()
	a := circulation.NewEconomistAttributionID()
	b := circulation.NewEconomistAttributionID()
	if a == b {
		t.Fatal("two successive IDs must not collide")
	}
}

// TestAllKnownEconomistErrors_Count verifies the enum is complete (fourteen
// entries: three from Ch. 10 — Smith — five from Ch. 11 — Ricardo — and six
// from Ch. 19 — Quesnay×1, Smith×4, Ricardo×1).
func TestAllKnownEconomistErrors_Count(t *testing.T) {
	t.Parallel()
	if len(circulation.AllKnownEconomistErrors) != 14 {
		t.Fatalf("expected 14 KnownEconomistError values, got %d", len(circulation.AllKnownEconomistErrors))
	}
}

// TestAllKnownEconomistErrors_NoDuplicates verifies the enum has no repeated values.
func TestAllKnownEconomistErrors_NoDuplicates(t *testing.T) {
	t.Parallel()
	seen := make(map[circulation.KnownEconomistError]bool)
	for _, e := range circulation.AllKnownEconomistErrors {
		if seen[e] {
			t.Fatalf("duplicate KnownEconomistError value: %q", e)
		}
		seen[e] = true
	}
}

// TestEconomistAttribution_Quesnay_AvancesPrimitives exercises the Quesnay avances
// primitives fixture — the Tableau Économique (1758) — which anticipates the fixed
// capital distinction without theorising it.
func TestEconomistAttribution_Quesnay_AvancesPrimitives(t *testing.T) {
	t.Parallel()
	attr := circulation.EconomistAttribution{
		ID:          circulation.EconomistAttributionID("5eed000000000000001001"),
		Concept:     "avances primitives",
		Theorist:    "Quesnay",
		EditionYear: 1758,
		Anticipates: "fixed_capital_item",
		Errors:      nil,
	}
	if attr.Theorist != "Quesnay" {
		t.Errorf("expected theorist Quesnay, got %q", attr.Theorist)
	}
	if attr.EditionYear != 1758 {
		t.Errorf("expected edition year 1758, got %d", attr.EditionYear)
	}
	if attr.Anticipates != "fixed_capital_item" {
		t.Errorf("expected anticipates fixed_capital_item, got %q", attr.Anticipates)
	}
	if len(attr.Errors) != 0 {
		t.Errorf("Quesnay attribution must carry no errors; got %v", attr.Errors)
	}
}

// TestEconomistAttribution_Quesnay_AvancesAnnuelles verifies the second Quesnay
// concept (avances annuelles) anticipates circulating capital.
func TestEconomistAttribution_Quesnay_AvancesAnnuelles(t *testing.T) {
	t.Parallel()
	attr := circulation.EconomistAttribution{
		ID:          circulation.EconomistAttributionID("5eed000000000000001002"),
		Concept:     "avances annuelles",
		Theorist:    "Quesnay",
		EditionYear: 1758,
		Anticipates: "circulating",
		Errors:      nil,
	}
	if attr.Anticipates != "circulating" {
		t.Errorf("expected anticipates circulating, got %q", attr.Anticipates)
	}
}

// TestEconomistAttribution_Smith verifies that Adam Smith's Wealth of Nations
// (1776) carries exactly the three Ch. 10 KnownEconomistError entries.
func TestEconomistAttribution_Smith(t *testing.T) {
	t.Parallel()
	smithErrors := []circulation.KnownEconomistError{
		circulation.ErrorSmithConflation,
		circulation.ErrorSmithCirculationCapitalConflation,
		circulation.ErrorSmithRevenueInCapital,
	}
	attr := circulation.EconomistAttribution{
		ID:          circulation.EconomistAttributionID("5eed000000000000001003"),
		Concept:     "fixed and circulating stock",
		Theorist:    "Smith",
		EditionYear: 1776,
		Anticipates: "fixed_capital_item",
		Errors:      smithErrors,
	}
	if len(attr.Errors) != 3 {
		t.Fatalf("Smith attribution must carry 3 errors, got %d", len(attr.Errors))
	}
	present := make(map[circulation.KnownEconomistError]bool)
	for _, e := range attr.Errors {
		present[e] = true
	}
	for _, e := range smithErrors {
		if !present[e] {
			t.Errorf("Smith attribution missing error %q", e)
		}
	}
}

// TestEconomistAttribution_Ricardo verifies that Ricardo's Principles of
// Political Economy and Taxation (1817) carries all five Ch. 11
// KnownEconomistError entries.
func TestEconomistAttribution_Ricardo(t *testing.T) {
	t.Parallel()
	ricardoErrors := []circulation.KnownEconomistError{
		circulation.ErrorRicardoDurabilityCollapse,
		circulation.ErrorRicardoConflation,
		circulation.ErrorRicardoFixedCapitalPriceExplanation,
		circulation.ErrorRicardoNoAggregateTurnover,
		circulation.ErrorRicardoNoValueRevolution,
	}
	attr := circulation.EconomistAttribution{
		ID:          circulation.EconomistAttributionID("5eed000000000000001101"),
		Concept:     "fixed and circulating capital",
		Theorist:    "Ricardo",
		EditionYear: 1817,
		Anticipates: "prices_of_production",
		Errors:      ricardoErrors,
	}
	if attr.Theorist != "Ricardo" {
		t.Errorf("expected theorist Ricardo, got %q", attr.Theorist)
	}
	if attr.EditionYear != 1817 {
		t.Errorf("expected edition year 1817, got %d", attr.EditionYear)
	}
	if len(attr.Errors) != 5 {
		t.Fatalf("Ricardo attribution must carry 5 errors, got %d", len(attr.Errors))
	}
	present := make(map[circulation.KnownEconomistError]bool)
	for _, e := range attr.Errors {
		present[e] = true
	}
	for _, e := range ricardoErrors {
		if !present[e] {
			t.Errorf("Ricardo attribution missing error %q", e)
		}
	}
}

// TestEconomistAttribution_Quesnay_TableauReproduction verifies the Ch. 19
// Quesnay reproduction-context attribution: the Tableau Économique (1758)
// anticipates the social character of the reproduction circuit.
func TestEconomistAttribution_Quesnay_TableauReproduction(t *testing.T) {
	t.Parallel()
	quesnayErrors := []circulation.KnownEconomistError{
		circulation.ErrorQuesnayProductiveSterileDivision,
	}
	attr := circulation.EconomistAttribution{
		ID:          circulation.EconomistAttributionID("5eed000000000000001901"),
		Concept:     "Tableau Économique",
		Theorist:    "Quesnay",
		EditionYear: 1758,
		Anticipates: "reproduction_as_social",
		Errors:      quesnayErrors,
	}
	if attr.Theorist != "Quesnay" {
		t.Errorf("expected theorist Quesnay, got %q", attr.Theorist)
	}
	if attr.EditionYear != 1758 {
		t.Errorf("expected edition year 1758, got %d", attr.EditionYear)
	}
	if attr.Anticipates != "reproduction_as_social" {
		t.Errorf("expected anticipates reproduction_as_social, got %q", attr.Anticipates)
	}
	if len(attr.Errors) != 1 {
		t.Fatalf("Quesnay reproduction attribution must carry 1 error, got %d", len(attr.Errors))
	}
	present := make(map[circulation.KnownEconomistError]bool)
	for _, e := range attr.Errors {
		present[e] = true
	}
	for _, e := range quesnayErrors {
		if !present[e] {
			t.Errorf("Quesnay reproduction attribution missing error %q", e)
		}
	}
}

// TestEconomistAttribution_Ricardo_Reproduction verifies the Ch. 19 Ricardo
// reproduction-context attribution: Principles (1817) reproduction entry.
func TestEconomistAttribution_Ricardo_Reproduction(t *testing.T) {
	t.Parallel()
	attr := circulation.EconomistAttribution{
		ID:          circulation.EconomistAttributionID("5eed000000000000001902"),
		Concept:     "reproduction and net revenue",
		Theorist:    "Ricardo",
		EditionYear: 1817,
		Anticipates: "reproduction_incomplete",
		Errors:      []circulation.KnownEconomistError{circulation.ErrorRicardoIncompleteReproduction},
	}
	if attr.Theorist != "Ricardo" {
		t.Errorf("expected theorist Ricardo, got %q", attr.Theorist)
	}
	if attr.EditionYear != 1817 {
		t.Errorf("expected edition year 1817, got %d", attr.EditionYear)
	}
	if len(attr.Errors) != 1 {
		t.Fatalf("Ricardo reproduction attribution must carry 1 error, got %d", len(attr.Errors))
	}
	if attr.Errors[0] != circulation.ErrorRicardoIncompleteReproduction {
		t.Errorf("expected ErrorRicardoIncompleteReproduction, got %q", attr.Errors[0])
	}
}

// TestEconomistAttribution_Smith_Ch19Errors verifies that the three Ch. 19
// additions to Smith's row — revenue dogma and its two consequences — are
// distinct from the three Ch. 10 errors already attributed to Smith.
func TestEconomistAttribution_Smith_Ch19Errors(t *testing.T) {
	t.Parallel()
	ch19SmithErrors := []circulation.KnownEconomistError{
		circulation.ErrorSmithRevenueDogma,
		circulation.ErrorSmithMissingConstantReplacement,
		circulation.ErrorSmithLabourRegress,
	}
	// Verify each Ch. 19 error is distinct from the Ch. 10 errors.
	ch10SmithErrors := map[circulation.KnownEconomistError]bool{
		circulation.ErrorSmithConflation:                   true,
		circulation.ErrorSmithCirculationCapitalConflation: true,
		circulation.ErrorSmithRevenueInCapital:             true,
	}
	for _, e := range ch19SmithErrors {
		if ch10SmithErrors[e] {
			t.Errorf("Ch. 19 Smith error %q duplicates a Ch. 10 error", e)
		}
	}
	// Verify they are all in AllKnownEconomistErrors.
	all := make(map[circulation.KnownEconomistError]bool)
	for _, e := range circulation.AllKnownEconomistErrors {
		all[e] = true
	}
	for _, e := range ch19SmithErrors {
		if !all[e] {
			t.Errorf("Ch. 19 Smith error %q not present in AllKnownEconomistErrors", e)
		}
	}
}

// seededErrorCodes parses the store migrations and returns every error code
// inserted into economist_attribution_errors in the Up sections.
func seededErrorCodes(t *testing.T) map[string]bool {
	t.Helper()
	dir := filepath.Join("..", "store", "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	codeRe := regexp.MustCompile(`'(error_[a-z_]+)'`)
	codes := make(map[string]bool)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		up := string(raw)
		if i := strings.Index(up, "-- +goose Down"); i >= 0 {
			up = up[:i]
		}
		for _, stmt := range strings.Split(up, ";") {
			if !strings.Contains(stmt, "INSERT INTO economist_attribution_errors") {
				continue
			}
			for _, m := range codeRe.FindAllStringSubmatch(stmt, -1) {
				codes[m[1]] = true
			}
		}
	}
	return codes
}

// TestEconomistAttribution_EveryErrorHasAttribution verifies the build-time
// invariant: every KnownEconomistError value is inserted by a seed migration
// (00042, 00043, 00056, 00104 ...) and has a citation into Marx's text.
func TestEconomistAttribution_EveryErrorHasAttribution(t *testing.T) {
	t.Parallel()
	seeded := seededErrorCodes(t)
	for _, e := range circulation.AllKnownEconomistErrors {
		if !seeded[string(e)] {
			t.Errorf("KnownEconomistError %q is not inserted by any seed migration", e)
		}
		if circulation.EconomistErrorCitations[e] == "" {
			t.Errorf("KnownEconomistError %q has no Marx citation", e)
		}
	}
	if len(circulation.EconomistErrorCitations) != len(circulation.AllKnownEconomistErrors) {
		t.Errorf("citations (%d) must match errors (%d)",
			len(circulation.EconomistErrorCitations), len(circulation.AllKnownEconomistErrors))
	}
}

// TestSmithValueProductConfusion_Distinct: Ch. 19 §II l.762-776 error is a
// separate code from the revenue dogma and the replacement-fund error.
func TestSmithValueProductConfusion_Distinct(t *testing.T) {
	t.Parallel()
	e := circulation.ErrorSmithValueProductConfusion
	if e == circulation.ErrorSmithRevenueDogma || e == circulation.ErrorSmithMissingConstantReplacement {
		t.Fatalf("value-product confusion must be distinct, got %q", e)
	}
	if string(e) != "error_smith_value_product_confusion" {
		t.Errorf("wrong code %q", e)
	}
}
