package avgprofit

import (
	"errors"
	"testing"
)

// TestComputeCapitalFlow_PriceBasedOutflow verifies the spec fixture:
// ComputeCapitalFlow("", 0, 0, 95, 100).Direction == KindOutflow
// because generalRate==0 so the price path fires: price 95 < value 100 → outflow.
func TestComputeCapitalFlow_PriceBasedOutflow(t *testing.T) {
	t.Parallel()
	cf := ComputeCapitalFlow("", 0, 0, 95, 100)

	if cf.Direction != KindOutflow {
		t.Errorf("Direction = %q, want %q (price 95 < value 100)", cf.Direction, KindOutflow)
	}
}

// TestComputeCapitalFlow_RateBasedInflow verifies the spec fixture:
// ComputeCapitalFlow("cotton", 3000, 2200, 0, 0).Direction == KindInflow
// because currentRate 3000 > generalRate 2200 → capital flows in.
func TestComputeCapitalFlow_RateBasedInflow(t *testing.T) {
	t.Parallel()
	cf := ComputeCapitalFlow("cotton", 3000, 2200, 0, 0)

	if cf.Direction != KindInflow {
		t.Errorf("Direction = %q, want %q (rate 3000 > general 2200)", cf.Direction, KindInflow)
	}
	if cf.SphereName != "cotton" {
		t.Errorf("SphereName = %q, want %q", cf.SphereName, "cotton")
	}
}

// TestComputeCapitalFlow_EqualRatesStable verifies the spec fixture:
// ComputeCapitalFlow("x", 2200, 2200, 0, 0).Direction == KindStable.
func TestComputeCapitalFlow_EqualRatesStable(t *testing.T) {
	t.Parallel()
	cf := ComputeCapitalFlow("x", 2200, 2200, 0, 0)

	if cf.Direction != KindStable {
		t.Errorf("Direction = %q, want %q (rates equal)", cf.Direction, KindStable)
	}
}

// TestComputeCapitalFlow_RateBasedOutflow verifies that a sphere rate below the general
// rate produces KindOutflow (rate path).
func TestComputeCapitalFlow_RateBasedOutflow(t *testing.T) {
	t.Parallel()
	cf := ComputeCapitalFlow("linen", 1500, 2200, 0, 0)

	if cf.Direction != KindOutflow {
		t.Errorf("Direction = %q, want %q (rate 1500 < general 2200)", cf.Direction, KindOutflow)
	}
}

// TestComputeCapitalFlow_PriceBasedInflow verifies price > value → KindInflow (price path).
func TestComputeCapitalFlow_PriceBasedInflow(t *testing.T) {
	t.Parallel()
	cf := ComputeCapitalFlow("coal", 0, 0, 110, 100)

	if cf.Direction != KindInflow {
		t.Errorf("Direction = %q, want %q (price 110 > value 100)", cf.Direction, KindInflow)
	}
}

// TestComputeCapitalFlow_AllZeros verifies that when all inputs are zero, KindStable is returned.
func TestComputeCapitalFlow_AllZeros(t *testing.T) {
	t.Parallel()
	cf := ComputeCapitalFlow("empty", 0, 0, 0, 0)

	if cf.Direction != KindStable {
		t.Errorf("Direction = %q, want %q (all zero)", cf.Direction, KindStable)
	}
}

// TestComputeCapitalFlow_RatePriorityOverPrice verifies that when generalRate != 0,
// the rate comparison wins over the market price/value.
func TestComputeCapitalFlow_RatePriorityOverPrice(t *testing.T) {
	t.Parallel()
	// generalRate != 0 → rate path: currentRate 1500 < generalRate 2200 → outflow,
	// even though price 110 > value 100 would signal inflow on the price path.
	cf := ComputeCapitalFlow("mixed", 1500, 2200, 110, 100)

	if cf.Direction != KindOutflow {
		t.Errorf("Direction = %q, want %q (rate path takes priority)", cf.Direction, KindOutflow)
	}
}

// TestNewEqualisationID_Format verifies that NewEqualisationID returns a 24-character
// hex string (96-bit = 12 bytes).
func TestNewEqualisationID_Format(t *testing.T) {
	t.Parallel()
	id := NewEqualisationID()
	if id.IsZero() {
		t.Error("NewEqualisationID() returned a zero ID")
	}
	if len(string(id)) != 24 {
		t.Errorf("id length = %d, want 24 hex chars", len(string(id)))
	}
}

// TestSimulateEqualisation_FlowFieldPopulated verifies the embedded Flow is the
// rate-path CapitalFlow for the spec's cotton fixture.
func TestSimulateEqualisation_FlowFieldPopulated(t *testing.T) {
	t.Parallel()
	eq := mustSimulate(t, cottonInflow)
	if eq.Flow.Direction != KindInflow || eq.Flow.CurrentSphereRate != 3000 || eq.Flow.GeneralRate != 2200 {
		t.Errorf("Flow = %+v, want inflow 3000 → 2200", eq.Flow)
	}
}

// TestEqualisation_Validate mirrors SimulateEqualisation's refusals on a
// stored record.
func TestEqualisation_Validate(t *testing.T) {
	t.Parallel()
	eq := mustSimulate(t, cottonInflow)
	if err := eq.Validate(); err != nil {
		t.Errorf("Validate(cotton) = %v", err)
	}
	eq.InitialRate = -1
	if err := eq.Validate(); !errors.Is(err, ErrNegativeMagnitude) {
		t.Errorf("Validate(negative) = %v, want ErrNegativeMagnitude", err)
	}
}
