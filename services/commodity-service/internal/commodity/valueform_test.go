package commodity

import (
	"math"
	"testing"
)

func makeIron() Commodity {
	return Commodity{
		ID:             "iron-id",
		Name:           "iron",
		UseValue:       UseValue{Description: "pig iron for tools", Unit: "cwt"},
		ConcreteLabour: ConcreteLabour{Kind: "smelting"},
		SNLTPerUnit:    60, // ½ ton (10 cwt) = 20 yards of linen
	}
}

func makeCorn() Commodity {
	return Commodity{
		ID:             "corn-id",
		Name:           "corn",
		UseValue:       UseValue{Description: "corn for food", Unit: "qtr"},
		ConcreteLabour: ConcreteLabour{Kind: "agriculture"},
		SNLTPerUnit:    600, // 1 quarter = 20 yards of linen
	}
}

func makeGold() Commodity {
	return Commodity{
		ID:             "gold-id",
		Name:           "gold",
		UseValue:       UseValue{Description: "gold as universal equivalent", Unit: "oz"},
		ConcreteLabour: ConcreteLabour{Kind: "mining"},
		SNLTPerUnit:    300, // 2 oz = 20 yards of linen
	}
}

func makeTea() Commodity {
	return Commodity{ID: "tea-id", Name: "tea", UseValue: UseValue{Description: "tea", Unit: "lb"},
		ConcreteLabour: ConcreteLabour{Kind: "tea growing"}, SNLTPerUnit: 60} // 10 lbs = 20 yards
}

func makeCoffee() Commodity {
	return Commodity{ID: "coffee-id", Name: "coffee", UseValue: UseValue{Description: "coffee", Unit: "lb"},
		ConcreteLabour: ConcreteLabour{Kind: "coffee growing"}, SNLTPerUnit: 15} // 40 lbs = 20 yards
}

// marxWorld is the population of Marx's equations in §3, linen included.
func marxWorld() []Commodity {
	linen, coat := makeLinen(), makeCoat()
	linen.ID, coat.ID = "linen-id", "coat-id"
	return []Commodity{linen, coat, makeTea(), makeCoffee(), makeCorn(), makeGold(), makeIron()}
}

// Marx's quantities in each commodity's own unit: 1 coat, 10 lbs of tea, 40 lbs
// of coffee, 1 quarter of corn, 2 ounces of gold, half a ton (10 cwt) of iron.
var marxQuantities = map[string]Quantity{"coat": 1, "tea": 10, "coffee": 40, "corn": 1, "gold": 2, "iron": 10}

// §3 A–B: "20 yards of linen = 1 coat or = 10 lbs tea or = 40 lbs. coffee or
// = 1 quarter corn or = 2 ounces gold or = ½ ton iron".
func TestExpandedFormOf_TwentyYardsOfLinen(t *testing.T) {
	t.Parallel()
	world := marxWorld()
	ef, err := ExpandedFormOf(world[0], 20, world)
	if err != nil {
		t.Fatal(err)
	}
	if ef.RelativeQty != 20 || ef.CommonValue != 600 || len(ef.Equivalents) != len(marxQuantities) {
		t.Fatalf("qty %v, value %d, %d equivalents", ef.RelativeQty, ef.CommonValue, len(ef.Equivalents))
	}
	for _, sf := range ef.Equivalents {
		if want := marxQuantities[sf.Equivalent.Name]; sf.EquivalentQty != want || sf.CommonValue != 600 {
			t.Errorf("%s: qty %v value %d, want %v and 600", sf.Equivalent.Name, sf.EquivalentQty, sf.CommonValue, want)
		}
	}
}

// §3 C: every commodity of the list "= 20 yards of linen".
func TestGeneralFormOf_EqualsTwentyYardsOfLinen(t *testing.T) {
	t.Parallel()
	world := marxWorld()
	gf, err := GeneralFormOf(world[0], 20, world)
	if err != nil {
		t.Fatal(err)
	}
	if len(gf.Relatives) != len(marxQuantities) {
		t.Fatalf("%d relatives", len(gf.Relatives))
	}
	for _, sf := range gf.Relatives {
		if want := marxQuantities[sf.Relative.Name]; sf.RelativeQty != want || sf.EquivalentQty != 20 || sf.CommonValue != 600 {
			t.Errorf("%s: %v = %v linen (value %d), want %v = 20", sf.Relative.Name, sf.RelativeQty, sf.EquivalentQty, sf.CommonValue, want)
		}
	}
}

func TestValueForms_RejectBadQuantity(t *testing.T) {
	t.Parallel()
	world := marxWorld()
	for _, q := range []Quantity{0, -1, Quantity(math.NaN()), Quantity(math.Inf(1)), MaxFormQuantity * 2} {
		if _, err := SimpleFormOf(world[0], world[1], q); err == nil {
			t.Errorf("SimpleFormOf(%v): want error", q)
		}
		if _, err := ExpandedFormOf(world[0], q, world); err == nil {
			t.Errorf("ExpandedFormOf(%v): want error", q)
		}
		if _, err := GeneralFormOf(world[0], q, world); err == nil {
			t.Errorf("GeneralFormOf(%v): want error", q)
		}
	}
}

func TestSimpleFormOf(t *testing.T) {
	t.Parallel()
	linen := makeLinen()
	linen.ID = "linen-id"
	coat := makeCoat()
	coat.ID = "coat-id"

	sf, err := SimpleFormOf(linen, coat, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sf.Relative.ID != "linen-id" || sf.Equivalent.ID != "coat-id" {
		t.Errorf("relative/equivalent mis-assigned: %+v", sf)
	}
	// §3 A: "20 yards of linen = 1 coat".
	if sf.RelativeQty != 20 || sf.EquivalentQty != 1 {
		t.Errorf("%v linen = %v coat, want 20 = 1", sf.RelativeQty, sf.EquivalentQty)
	}
	if sf.CommonValue != linen.Value(20) {
		t.Errorf("CommonValue = %d, want %d", sf.CommonValue, linen.Value(20))
	}
}

func TestExpandedFormOf(t *testing.T) {
	t.Parallel()
	linen := makeLinen()
	linen.ID = "linen-id"
	coat := makeCoat()
	coat.ID = "coat-id"
	iron := makeIron()
	corn := makeCorn()

	pop := []Commodity{linen, coat, iron, corn}
	ef, err := ExpandedFormOf(linen, 1, pop)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ef.Relative.ID != "linen-id" {
		t.Errorf("Relative = %v, want linen-id", ef.Relative.ID)
	}
	// Should equate linen to every commodity except itself: coat, iron, corn.
	if got := len(ef.Equivalents); got != 3 {
		t.Fatalf("Equivalents count = %d, want 3", got)
	}
	if ef.CommonValue != 30 {
		t.Errorf("CommonValue = %d, want 30 (one yard linen)", ef.CommonValue)
	}
	for _, sf := range ef.Equivalents {
		if sf.Equivalent.ID == "linen-id" {
			t.Errorf("expanded form should not include self as equivalent")
		}
		if sf.CommonValue != 30 {
			t.Errorf("each equivalent should equal the relative's value: got %d, want 30",
				sf.CommonValue)
		}
	}
}

func TestExpandedFormOf_SkipsZeroValueCommodities(t *testing.T) {
	t.Parallel()
	linen := makeLinen()
	linen.ID = "linen-id"
	coat := makeCoat()
	coat.ID = "coat-id"
	free := makeIron()
	free.SNLTPerUnit = 0

	ef, err := ExpandedFormOf(linen, 1, []Commodity{linen, coat, free})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ef.Equivalents) != 1 {
		t.Errorf("Equivalents = %d, want 1 (coat only)", len(ef.Equivalents))
	}
}

func TestGeneralFormOf(t *testing.T) {
	t.Parallel()
	gold := makeGold()
	linen := makeLinen()
	linen.ID = "linen-id"
	coat := makeCoat()
	coat.ID = "coat-id"
	iron := makeIron()

	gf, err := GeneralFormOf(gold, 2, []Commodity{gold, linen, coat, iron})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gf.Equivalent.ID != "gold-id" {
		t.Errorf("Equivalent = %v, want gold-id", gf.Equivalent.ID)
	}
	if got := len(gf.Relatives); got != 3 {
		t.Fatalf("Relatives count = %d, want 3", got)
	}
	for _, sf := range gf.Relatives {
		if sf.Equivalent.ID != "gold-id" {
			t.Errorf("each relative should be expressed in gold; got equivalent=%v",
				sf.Equivalent.ID)
		}
	}
}

func TestGeneralFormOf_RejectsZeroValueEquivalent(t *testing.T) {
	t.Parallel()
	dud := makeGold()
	dud.SNLTPerUnit = 0
	_, err := GeneralFormOf(dud, 1, []Commodity{makeLinen(), makeCoat()})
	if err == nil {
		t.Fatal("expected error when equivalent has no value, got nil")
	}
}

func TestMoneyFormOf(t *testing.T) {
	t.Parallel()
	gold := makeGold()
	linen := makeLinen()
	coat := makeCoat()

	mf, err := MoneyFormOf(gold, 2, []Commodity{gold, linen, coat})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mf.MoneyCommodity.ID != "gold-id" {
		t.Errorf("MoneyCommodity = %v, want gold-id", mf.MoneyCommodity.ID)
	}
	if mf.Equivalent.ID != mf.MoneyCommodity.ID {
		t.Errorf("MoneyForm.Equivalent should be the money-commodity")
	}
	// §3 D: "20 yards of linen = 2 ounces of gold", and 1 coat likewise 2 ounces.
	for _, sf := range mf.Relatives {
		if sf.Relative.Name == "linen" && sf.RelativeQty != 20 {
			t.Errorf("linen for 2 oz gold = %v yards, want 20", sf.RelativeQty)
		}
		if sf.Relative.Name == "coat" && sf.RelativeQty != 1 {
			t.Errorf("coats for 2 oz gold = %v, want 1", sf.RelativeQty)
		}
	}
}

func TestValueFormKind_Validate(t *testing.T) {
	t.Parallel()
	for _, k := range []ValueFormKind{KindSimple, KindExpanded, KindGeneral, KindMoney} {
		if err := k.Validate(); err != nil {
			t.Errorf("Validate(%q) = %v, want nil", k, err)
		}
	}
	if err := ValueFormKind("nonsense").Validate(); err == nil {
		t.Error("expected error for unknown kind, got nil")
	}
}
