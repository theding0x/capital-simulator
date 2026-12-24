package profit

import (
	"errors"
	"testing"
)

// Ch. 7: with s' constant the rate "will rise with a relatively rising variable
// capital". Doubling a £100 capital while v goes from 20 to 60 trebles the
// profit and takes the rate from 20% to 30% (#598, R-0982b8). Illustrative
// figures: Marx gives none for this case.
func TestCapitalMagnitudeChangeOrganic_RisingVariable(t *testing.T) {
	t.Parallel()
	m := CapitalMagnitudeChange{Kind: KindOrganicChange, OriginalCapital: 100, OriginalProfit: 20, Factor: 200, OriginalVariable: 20, NewVariable: 60}
	if err := m.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if m.OldRate() != 2000 || m.NewRate() != 3000 {
		t.Errorf("rate %d -> %d, want 2000 -> 3000", m.OldRate(), m.NewRate())
	}
}

func TestCapitalMagnitudeChange_VariableValidation(t *testing.T) {
	t.Parallel()
	base := CapitalMagnitudeChange{Kind: KindOrganicChange, OriginalCapital: 100, OriginalProfit: 20, Factor: 200, OriginalVariable: 20, NewVariable: 60}
	for name, mutate := range map[string]func(*CapitalMagnitudeChange){
		"only one stated":          func(m *CapitalMagnitudeChange) { m.NewVariable = 0 },
		"v above original capital": func(m *CapitalMagnitudeChange) { m.OriginalVariable = 101 },
		"v above new capital":      func(m *CapitalMagnitudeChange) { m.NewVariable = 201 },
		"nominal kind":             func(m *CapitalMagnitudeChange) { m.Kind = KindMoneyValueChange },
	} {
		m := base
		mutate(&m)
		if err := m.Validate(); !errors.Is(err, ErrVariableCapitalInvalid) {
			t.Errorf("%s: Validate = %v, want ErrVariableCapitalInvalid", name, err)
		}
	}
}
