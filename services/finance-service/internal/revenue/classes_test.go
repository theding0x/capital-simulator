package revenue

import (
	"errors"
	"testing"
)

func TestValidClassTendencyDirection(t *testing.T) {
	t.Parallel()
	for _, d := range []string{"expansion", "concentration", "dissolution", "subordination"} {
		if !ValidClassTendencyDirection(d) {
			t.Errorf("ValidClassTendencyDirection(%q) = false, want true", d)
		}
	}
	for _, d := range []string{"", "growth", "collapse"} {
		if ValidClassTendencyDirection(d) {
			t.Errorf("ValidClassTendencyDirection(%q) = true, want false", d)
		}
	}
}

// TestClassIncomeSourcesPartitionNewValue asserts the Ch. 52 invariant through
// Validate and ValidateClassPartition: wages recover variable capital (component
// 0); profit and rent are portions of surplus-value (>0) that together partition
// s. The magnitudes 900 + 600 = 1500 are ILLUSTRATIVE: Marx gives no figures in
// the unfinished chapter.
func TestClassIncomeSourcesPartitionNewValue(t *testing.T) {
	t.Parallel()
	const s = 1500
	wages := ClassIncomeSource{RevenueForm: "wages", SurplusValueComponentBP: 0}
	profit := ClassIncomeSource{RevenueForm: "profit", SurplusValueComponentBP: 900}
	rent := ClassIncomeSource{RevenueForm: "rent", SurplusValueComponentBP: 600}

	if err := ValidateClassPartition([]ClassIncomeSource{wages, profit, rent}, s); err != nil {
		t.Fatalf("valid partition rejected: %v", err)
	}
	if err := ValidateClassPartition([]ClassIncomeSource{wages, profit, rent}, s+1); !errors.Is(err, ErrClassPartitionMismatch) {
		t.Errorf("mismatched total: got %v, want ErrClassPartitionMismatch", err)
	}
}

func TestClassIncomeSourceValidate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		src  ClassIncomeSource
		want error
	}{
		{"wages zero", ClassIncomeSource{RevenueForm: "wages"}, nil},
		{"wages carrying surplus", ClassIncomeSource{RevenueForm: "wages", SurplusValueComponentBP: 100}, ErrWagesCarrySurplus},
		{"profit positive", ClassIncomeSource{RevenueForm: "profit", SurplusValueComponentBP: 900}, nil},
		{"profit zero", ClassIncomeSource{RevenueForm: "profit"}, ErrSurplusSourceNotPositive},
		{"rent negative", ClassIncomeSource{RevenueForm: "rent", SurplusValueComponentBP: -1}, ErrSurplusSourceNotPositive},
		{"unknown form", ClassIncomeSource{RevenueForm: "interest", SurplusValueComponentBP: 5}, ErrUnknownRevenueForm},
	}
	for _, tc := range cases {
		if err := tc.src.Validate(); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestCh52IDsUniqueAndHex(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		for _, id := range []string{
			string(NewSocialClassID()),
			string(NewClassIncomeSourceID()),
			string(NewClassTendencyID()),
			string(NewClassAmbiguityID()),
		} {
			if len(id) != 24 {
				t.Fatalf("id %q length = %d, want 24", id, len(id))
			}
			if seen[id] {
				t.Fatalf("duplicate id %q", id)
			}
			seen[id] = true
		}
	}
}

// Ch. 52 names three classes and three revenues; a single profit source, or two
// profit sources and no rent, is not that partition even where s adds up.
func TestValidateClassPartition_RequiresEachFormOnce(t *testing.T) {
	t.Parallel()
	wages := ClassIncomeSource{RevenueForm: "wages"}
	profit := func(n int64) ClassIncomeSource {
		return ClassIncomeSource{RevenueForm: "profit", SurplusValueComponentBP: n}
	}
	for name, sources := range map[string][]ClassIncomeSource{
		"profit alone": {profit(1500)},
		"two profits":  {wages, profit(900), profit(600)},
		"no wages":     {profit(900), {RevenueForm: "rent", SurplusValueComponentBP: 600}},
	} {
		if err := ValidateClassPartition(sources, 1500); !errors.Is(err, ErrClassPartitionForms) {
			t.Errorf("%s: err = %v, want ErrClassPartitionForms", name, err)
		}
	}
}
