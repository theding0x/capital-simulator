package market

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// weaverPrice is £2, the price of 20 yards of linen in Ch. 3 §2, in canonical
// pre-decimal pence. weaverValue is the labour-time that £2 expresses at the
// project MELT (1d = 10 labour-minutes, pkg/money): 480d = 4,800 minutes. Marx
// gives no labour-time for the linen in Ch. 3, so the value is read off the
// price through the declared MELT rather than invented.
const (
	weaverPrice money.Pence   = 2 * money.PencePerPound
	weaverValue RealisedValue = RealisedValue(int64(weaverPrice) * money.LabourMinutesPerPence)
)

// weaverCircuit is the canonical Ch. 3 §2 fixture: the weaver sells 20 yards of
// linen for £2, then lays out that same £2 on a family Bible. Each leg carries
// the value moved (labour-minutes) and, separately, the price it is realised
// at (pence): W(C) and the money M are distinct magnitudes (R-7ef4db).
func weaverCircuit() Circuit {
	return Circuit{
		SaleLeg:     CircuitLeg{Kind: KindSale, CommodityID: "linen", MoneyID: "gold", OwnerID: "weaver", Value: weaverValue, Price: weaverPrice},
		PurchaseLeg: CircuitLeg{Kind: KindPurchase, CommodityID: "bible", MoneyID: "gold", OwnerID: "weaver", Value: weaverValue, Price: weaverPrice},
	}
}

// TestWeaverCircuit_ValueIsLabourTime pins the fixture's units: £2 is 480
// pence and the value it expresses is 4,800 labour-minutes, not 200.
func TestWeaverCircuit_ValueIsLabourTime(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	if c.SaleLeg.Price != 480 {
		t.Errorf("sale price = %d pence, want 480 (£2)", c.SaleLeg.Price)
	}
	if c.SaleLeg.Value != 4800 {
		t.Errorf("sale value = %d min, want 4800", c.SaleLeg.Value)
	}
}

// TestCircuitValidate_UnequalPricesRejected: the £2 the weaver receives is the
// £2 she lays out. Legs realised at different prices are not one C—M—C.
func TestCircuitValidate_UnequalPricesRejected(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	c.PurchaseLeg.Price = 600 // £2 10s
	if err := c.Validate(); !errors.Is(err, ErrCircuitNotEquivalent) {
		t.Fatalf("want ErrCircuitNotEquivalent, got %v", err)
	}
}

// TestCircuitValidate_PriceOnOneLegOnly rejects a circuit priced on one leg
// but not the other: the money that mediates both legs is one sum.
func TestCircuitValidate_PriceOnOneLegOnly(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	c.PurchaseLeg.Price = 0
	if err := c.Validate(); !errors.Is(err, ErrCircuitNotEquivalent) {
		t.Fatal("expected an error when only one leg is priced")
	}
}

// TestCircuitValidate_Unpriced keeps the value-only form valid: a circuit may
// record the value moved without naming its price.
func TestCircuitValidate_Unpriced(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	c.SaleLeg.Price, c.PurchaseLeg.Price = 0, 0
	if err := c.Validate(); err != nil {
		t.Fatalf("unpriced circuit should validate, got %v", err)
	}
}

// TestCircuitLegValidate_NegativePrice rejects a negative price.
func TestCircuitLegValidate_NegativePrice(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	c.SaleLeg.Price = -1
	if err := c.SaleLeg.Validate(); err == nil {
		t.Fatal("expected an error for a negative price")
	}
}

// TestCircuitValidate_Equivalent asserts the load-bearing invariant: a circuit
// whose sale and purchase legs carry the same value-magnitude is valid. "The
// same value-magnitude leaves in commodity-form and returns in commodity-form."
func TestCircuitValidate_Equivalent(t *testing.T) {
	t.Parallel()
	if err := weaverCircuit().Validate(); err != nil {
		t.Fatalf("equivalent circuit should validate, got %v", err)
	}
}

// TestCircuitValidate_NonEquivalentRejected asserts that unequal legs are
// rejected with ErrCircuitNotEquivalent — the difference would be surplus-value,
// which belongs to the M—C—M′ capital circuit (Ch. 4), not simple circulation.
func TestCircuitValidate_NonEquivalentRejected(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	c.PurchaseLeg.Value = weaverValue + 600 // a Bible worth more than the linen
	if err := c.Validate(); !errors.Is(err, ErrCircuitNotEquivalent) {
		t.Fatalf("want ErrCircuitNotEquivalent, got %v", err)
	}
}

// TestCircuitValidate_WrongLegKinds rejects a circuit whose legs are not a sale
// followed by a purchase.
func TestCircuitValidate_WrongLegKinds(t *testing.T) {
	t.Parallel()
	c := weaverCircuit()
	c.SaleLeg.Kind = KindPurchase
	if err := c.Validate(); err == nil {
		t.Fatal("expected error when sale_leg kind is not a sale")
	}
}

// TestCircuitValidate_LegMissingFields exercises the per-leg field validation.
func TestCircuitValidate_LegMissingFields(t *testing.T) {
	t.Parallel()
	cases := map[string]func(*Circuit){
		"missing sale owner":     func(c *Circuit) { c.SaleLeg.OwnerID = "" },
		"missing purchase money": func(c *Circuit) { c.PurchaseLeg.MoneyID = "" },
		"zero sale value":        func(c *Circuit) { c.SaleLeg.Value = 0; c.PurchaseLeg.Value = 0 },
	}
	for name, mutate := range cases {
		mutate := mutate
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := weaverCircuit()
			mutate(&c)
			if err := c.Validate(); err == nil {
				t.Fatalf("%s: expected validation error", name)
			}
		})
	}
}
