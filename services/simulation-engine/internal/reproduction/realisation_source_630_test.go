package reproduction

import "testing"

// Ch. 17 §II ranks economy in the use of money and the release of hoards ahead
// of new gold (#630, R-f7eff3).
func TestRealisationSource_EconomyAndHoard(t *testing.T) {
	t.Parallel()
	for _, src := range []RealisationSource{SourceMoneyEconomy, SourceHoardRelease} {
		if err := src.Validate(); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
}
