package merchant

import (
	"errors"
	"math"
	"testing"
)

// R-88838c: the Ch. 17 constructors refuse magnitudes whose products would
// wrap int64 and silently break Σ shares == s.
func TestCh17ConstructorsRefuseOverflowingMagnitudes(t *testing.T) {
	t.Parallel()
	huge := Pence(math.MaxInt64 / 2)
	for _, args := range [][3]Pence{{huge, 1, 1}, {1, huge, 1}, {1, 1, huge}} {
		p, m, s := args[0], args[1], args[2]
		if _, err := NewCommercialProfit(p, m, s); !errors.Is(err, ErrMagnitudeTooLarge) {
			t.Errorf("NewCommercialProfit(%d,%d,%d) = %v", p, m, s, err)
		}
		if _, err := NewAdjustedGeneralRate(p, m, s); !errors.Is(err, ErrMagnitudeTooLarge) {
			t.Errorf("NewAdjustedGeneralRate(%d,%d,%d) = %v", p, m, s, err)
		}
		if _, err := NewSurplusValueDeduction(s, p, m); !errors.Is(err, ErrMagnitudeTooLarge) {
			t.Errorf("NewSurplusValueDeduction(%d,%d,%d) = %v", s, p, m, err)
		}
	}
}

// R-39b301: storage, transport and distribution are productive processes
// continued in circulation, which Ch. 16 strips off to obtain commercial
// capital in its pure form. They are not recorded as commercial capital.
func TestNewCommercialCapital_RefusesIncidentalFunctions(t *testing.T) {
	t.Parallel()
	for _, fn := range []CommercialCapitalFunction{FunctionStorage, FunctionTransport, FunctionDistribution, 9} {
		if _, err := NewCommercialCapital(300000, "linen", fn); !errors.Is(err, ErrIncidentalFunction) {
			t.Errorf("function %d: %v", fn, err)
		}
	}
	if _, err := NewCommercialCapital(300000, "linen", FunctionRealisation); err != nil {
		t.Errorf("realisation: %v", err)
	}
}
