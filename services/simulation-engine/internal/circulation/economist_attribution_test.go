package circulation_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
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

// TestAllKnownEconomistErrors_Count: three Smith errors from Ch. 10-19, four
// Ricardo errors from Ch. 11, and six from Ch. 19.
func TestAllKnownEconomistErrors_Count(t *testing.T) {
	t.Parallel()
	if len(circulation.AllKnownEconomistErrors) != 13 {
		t.Fatalf("expected 13 KnownEconomistError values, got %d", len(circulation.AllKnownEconomistErrors))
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

// TestEconomistAttribution_ShippedRows asserts against the rows the migrations
// leave behind, not against literals built in the test.
func TestEconomistAttribution_ShippedRows(t *testing.T) {
	t.Parallel()
	rows := shippedAttributions(t)
	tests := []struct {
		name, id, theorist, anticipates string
		errors                          []circulation.KnownEconomistError
	}{
		{"avances primitives", "5eed000000000000001001", "Quesnay", "fixed_capital_item", nil},
		{"avances annuelles", "5eed000000000000001002", "Quesnay", "circulating", nil},
		{"Smith", "5eed000000000000001003", "Smith", "fixed_capital_item", []circulation.KnownEconomistError{
			circulation.ErrorSmithConflation,
			circulation.ErrorSmithCirculationCapitalConflation,
			circulation.ErrorSmithRevenueInCapital,
			circulation.ErrorSmithRevenueDogma,
			circulation.ErrorSmithValueProductConfusion,
			circulation.ErrorSmithMissingConstantReplacement,
			circulation.ErrorSmithLabourRegress,
		}},
		// Ch. 11: capital in raw and auxiliary materials "does not appear on
		// either side in Ricardo. It disappears entirely".
		{"Ricardo", "5eed000000000000001101", "Ricardo", "prices_of_production", []circulation.KnownEconomistError{
			circulation.ErrorRicardoDurabilityCollapse,
			circulation.ErrorRicardoConflation,
			circulation.ErrorRicardoFixedCapitalPriceExplanation,
			circulation.ErrorRicardoMaterialCapitalOmitted,
		}},
		// Ch. 19 l.125: Smith "does not, like Quesnay before him, see the
		// re-appearance of the value of constant capital in a renewed form".
		{"Tableau", "5eed000000000000001901", "Quesnay", "constant_capital_reappearance", []circulation.KnownEconomistError{
			circulation.ErrorQuesnayProductiveSterileDivision,
		}},
		{"Ricardo reproduction", "5eed000000000000001902", "Ricardo", "reproduction_incomplete", []circulation.KnownEconomistError{
			circulation.ErrorRicardoIncompleteReproduction,
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			row, ok := rows[tc.id]
			if !ok {
				t.Fatalf("row %s not shipped", tc.id)
			}
			if row.theorist != tc.theorist || row.anticipates != tc.anticipates {
				t.Errorf("row = %s/%s, want %s/%s", row.theorist, row.anticipates, tc.theorist, tc.anticipates)
			}
			if len(row.errors) != len(tc.errors) {
				t.Errorf("errors = %v, want %v", row.errors, tc.errors)
			}
			for _, e := range tc.errors {
				if !row.errors[string(e)] {
					t.Errorf("missing error %q", e)
				}
			}
		})
	}
}

// TestEconomistErrorCitations_Sections pins each citation to the section of the
// text that makes the charge. Ch. 10 and Ch. 11 have no numbered sections; Ch. 19
// is "I. The Physiocrats", "II. Adam Smith" (subsections 1-5), "III. Later
// Economists".
func TestEconomistErrorCitations_Sections(t *testing.T) {
	t.Parallel()
	want := map[circulation.KnownEconomistError]string{
		circulation.ErrorSmithConflation:                     "Vol. II Ch. 10 (",
		circulation.ErrorSmithCirculationCapitalConflation:   "Vol. II Ch. 10 (",
		circulation.ErrorSmithRevenueInCapital:               "Vol. II Ch. 19 §II.1 (",
		circulation.ErrorRicardoDurabilityCollapse:           "Vol. II Ch. 11 (",
		circulation.ErrorRicardoConflation:                   "Vol. II Ch. 11 (",
		circulation.ErrorRicardoFixedCapitalPriceExplanation: "Vol. II Ch. 11 (",
		circulation.ErrorRicardoMaterialCapitalOmitted:       "Vol. II Ch. 11 (",
		circulation.ErrorQuesnayProductiveSterileDivision:    "Vol. II Ch. 19 §I (",
		circulation.ErrorSmithRevenueDogma:                   "Vol. II Ch. 19 §II.2 (",
		circulation.ErrorSmithValueProductConfusion:          "Vol. II Ch. 19 §II.3, ",
		circulation.ErrorSmithMissingConstantReplacement:     "Vol. II Ch. 19 §II.3 (",
		circulation.ErrorSmithLabourRegress:                  "Vol. II Ch. 19 §II.3 (",
		circulation.ErrorRicardoIncompleteReproduction:       "Vol. II Ch. 19 §III (",
	}
	for e, prefix := range want {
		if got := circulation.EconomistErrorCitations[e]; !strings.HasPrefix(got, prefix) {
			t.Errorf("citation for %q = %q, want prefix %q", e, got, prefix)
		}
	}
}

// TestEconomistAttribution_MemoryMatchesMigrations keeps the Memory reference
// data equal to what the migrations leave in MySQL.
func TestEconomistAttribution_MemoryMatchesMigrations(t *testing.T) {
	t.Parallel()
	want := shippedAttributions(t)
	got, err := store.NewMemory().ListEconomistAttributions(context.Background(), "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("memory holds %d rows, migrations ship %d", len(got), len(want))
	}
	for _, a := range got {
		row, ok := want[string(a.ID)]
		if !ok {
			t.Errorf("row %s is not shipped by any migration", a.ID)
			continue
		}
		if a.Theorist != row.theorist || a.Anticipates != row.anticipates {
			t.Errorf("row %s = %s/%s, want %s/%s", a.ID, a.Theorist, a.Anticipates, row.theorist, row.anticipates)
		}
		if len(a.Errors) != len(row.errors) {
			t.Errorf("row %s errors = %v, want %v", a.ID, a.Errors, row.errors)
		}
		for _, e := range a.Errors {
			if !row.errors[string(e)] {
				t.Errorf("row %s carries unshipped error %q", a.ID, e)
			}
		}
	}
}

type shippedRow struct {
	theorist, anticipates string
	errors                map[string]bool
}

// shippedAttributions replays the Up sections of the migrations in order over
// the two economist_attribution tables.
func shippedAttributions(t *testing.T) map[string]*shippedRow {
	t.Helper()
	dir := filepath.Join("..", "store", "migrations")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	var (
		insRow  = regexp.MustCompile(`INSERT INTO economist_attributions\s*\([^)]*\)\s*VALUES\s*\('([0-9a-f]+)',\s*'[^']*',\s*'([^']*)',\s*\d+,\s*'([^']*)'\)`)
		insErr  = regexp.MustCompile(`INSERT INTO economist_attribution_errors\s*\([^)]*\)\s*VALUES\s*\('([0-9a-f]+)',\s*'([a-z_]+)'\)`)
		delErr  = regexp.MustCompile(`(?s)DELETE FROM economist_attribution_errors\s+WHERE attribution_id = '([0-9a-f]+)'\s+AND error_code (?:= |IN \()([^;)]*)`)
		updAnti = regexp.MustCompile(`(?s)UPDATE economist_attributions\s+SET anticipates = '([^']*)'\s+WHERE id = '([0-9a-f]+)'`)
		code    = regexp.MustCompile(`'([a-z_]+)'`)
	)
	rows := make(map[string]*shippedRow)
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		up, _, _ := strings.Cut(string(raw), "-- +goose Down")
		for _, stmt := range strings.Split(up, ";") {
			if m := insRow.FindStringSubmatch(stmt); m != nil {
				rows[m[1]] = &shippedRow{theorist: m[2], anticipates: m[3], errors: map[string]bool{}}
			}
			if m := insErr.FindStringSubmatch(stmt); m != nil {
				rows[m[1]].errors[m[2]] = true
			}
			if m := delErr.FindStringSubmatch(stmt); m != nil {
				for _, c := range code.FindAllStringSubmatch(m[2]+")", -1) {
					delete(rows[m[1]].errors, c[1])
				}
			}
			if m := updAnti.FindStringSubmatch(stmt); m != nil {
				rows[m[2]].anticipates = m[1]
			}
		}
	}
	return rows
}

// TestEconomistAttribution_EveryErrorHasAttribution verifies the build-time
// invariant: every KnownEconomistError value survives the migrations, has a
// citation into Marx's text, and no retired code is left in a row.
func TestEconomistAttribution_EveryErrorHasAttribution(t *testing.T) {
	t.Parallel()
	seeded := make(map[string]bool)
	for _, row := range shippedAttributions(t) {
		for code := range row.errors {
			seeded[code] = true
		}
	}
	for _, e := range circulation.AllKnownEconomistErrors {
		if !seeded[string(e)] {
			t.Errorf("KnownEconomistError %q is not inserted by any seed migration", e)
		}
		if circulation.EconomistErrorCitations[e] == "" {
			t.Errorf("KnownEconomistError %q has no Marx citation", e)
		}
	}
	for code := range seeded {
		if circulation.EconomistErrorCitations[circulation.KnownEconomistError(code)] == "" {
			t.Errorf("migrations leave unknown error code %q", code)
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
