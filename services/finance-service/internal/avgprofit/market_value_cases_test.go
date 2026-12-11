package avgprofit

import (
	"errors"
	"math"
	"testing"
)

// Ch. 10 gives the three determinations of market-value without figures, so
// the masses below are illustrative. The unit values are the spec's cotton
// fixture (bulk 100, best 80, worst 130); only the masses vary between cases.

// cottonCaseI balances the extremes: 300×(80−100) + 200×(130−100) = 0.
var cottonCaseI = [3]MarketLot{{UnitValue: 100, Qty: 1000}, {UnitValue: 80, Qty: 300}, {UnitValue: 130, Qty: 200}}

// TestComputeMarketValue_CaseI_ExtremesBalance: "the market-value is determined
// by the value of the commodities produced under average conditions. The value
// of the entire mass of commodities is equal to the actual sum of the values of
// all individual commodities taken together".
func TestComputeMarketValue_CaseI_ExtremesBalance(t *testing.T) {
	t.Parallel()
	mv, err := ComputeMarketValue("cotton", cottonCaseI[0], cottonCaseI[1], cottonCaseI[2])
	if err != nil {
		t.Fatalf("ComputeMarketValue: %v", err)
	}
	if mv.Value != 100 {
		t.Errorf("Value = %d, want 100 (the average lot's value)", mv.Value)
	}
	if mv.Case != CaseAverageRegulates {
		t.Errorf("Case = %q, want %q", mv.Case, CaseAverageRegulates)
	}
	if mv.TotalQty != 1500 {
		t.Errorf("TotalQty = %d, want 1500", mv.TotalQty)
	}
	// Sum of individual values: 1000×100 + 300×80 + 200×130 = 150000.
	if mv.TotalValue != 150000 {
		t.Errorf("TotalValue = %d, want 150000 (sum of individual values)", mv.TotalValue)
	}
	// Case I conservation is exact: market-value × mass == sum of individual values.
	if int64(mv.Value)*mv.TotalQty != int64(mv.TotalValue) {
		t.Errorf("Value×TotalQty = %d, want TotalValue %d", int64(mv.Value)*mv.TotalQty, mv.TotalValue)
	}
}

// TestComputeMarketValue_CaseII_WorseLotRegulates: the worse lot "forms a
// relatively weighty quantity"; the market-value "would exceed the individual
// value not only of the commodities belonging to the favourable extreme, but
// also of those belonging to the average lot. Yet it would still be below the
// individual value of those commodities produced at the unfavourable extreme."
func TestComputeMarketValue_CaseII_WorseLotRegulates(t *testing.T) {
	t.Parallel()
	mv, err := ComputeMarketValue("cotton",
		MarketLot{UnitValue: 100, Qty: 1000},
		MarketLot{UnitValue: 80, Qty: 100},
		MarketLot{UnitValue: 130, Qty: 600},
	)
	if err != nil {
		t.Fatalf("ComputeMarketValue: %v", err)
	}
	// 186000 / 1700 = 109.41… → 109 (half-up).
	if mv.TotalValue != 186000 || mv.TotalQty != 1700 {
		t.Fatalf("TotalValue/TotalQty = %d/%d, want 186000/1700", mv.TotalValue, mv.TotalQty)
	}
	if mv.Value != 109 {
		t.Errorf("Value = %d, want 109", mv.Value)
	}
	if mv.Case != CaseWorseRegulates {
		t.Errorf("Case = %q, want %q", mv.Case, CaseWorseRegulates)
	}
	if !(mv.Value > mv.BulkConditionValue && mv.Value < mv.WorstConditionValue) {
		t.Errorf("Value %d not strictly between average %d and worst %d", mv.Value, mv.BulkConditionValue, mv.WorstConditionValue)
	}
}

// TestComputeMarketValue_CaseIII_BetterLotRegulates: "if the lot of
// commodities produced at the favourable extreme occupies greater place than
// the other extreme, and also than the average lot, as it does in case III,
// then the market-value falls below the average value."
func TestComputeMarketValue_CaseIII_BetterLotRegulates(t *testing.T) {
	t.Parallel()
	mv, err := ComputeMarketValue("cotton",
		MarketLot{UnitValue: 100, Qty: 1000},
		MarketLot{UnitValue: 80, Qty: 1200},
		MarketLot{UnitValue: 130, Qty: 100},
	)
	if err != nil {
		t.Fatalf("ComputeMarketValue: %v", err)
	}
	// 209000 / 2300 = 90.87… → 91.
	if mv.Value != 91 {
		t.Errorf("Value = %d, want 91", mv.Value)
	}
	if mv.Case != CaseBetterRegulates {
		t.Errorf("Case = %q, want %q", mv.Case, CaseBetterRegulates)
	}
	// "The market-value cannot ever coincide with this individual value of the
	// commodities produced under the most favourable conditions" while other
	// lots are on the market.
	if !(mv.Value > mv.BestConditionValue && mv.Value < mv.BulkConditionValue) {
		t.Errorf("Value %d not strictly between best %d and average %d", mv.Value, mv.BestConditionValue, mv.BulkConditionValue)
	}
}

// TestComputeMarketValue_MassWeighted checks the general rule "adding up the
// values of the commodities produced under different conditions" and dividing
// by the mass, rounded half-up, against a float reference.
func TestComputeMarketValue_MassWeighted(t *testing.T) {
	t.Parallel()
	cases := []struct {
		bulk, best, worst MarketLot
	}{
		{MarketLot{100, 1000}, MarketLot{80, 300}, MarketLot{130, 200}},
		{MarketLot{100, 1}, MarketLot{80, 1}, MarketLot{130, 0}},  // 90
		{MarketLot{100, 1}, MarketLot{81, 1}, MarketLot{130, 0}},  // 90.5 → 91
		{MarketLot{50, 7}, MarketLot{40, 3}, MarketLot{60, 5}},    // 760/15
		{MarketLot{100, 0}, MarketLot{80, 0}, MarketLot{130, 10}}, // only the worst lot
	}
	for _, tc := range cases {
		mv, err := ComputeMarketValue("s", tc.bulk, tc.best, tc.worst)
		if err != nil {
			t.Fatalf("ComputeMarketValue(%v,%v,%v): %v", tc.bulk, tc.best, tc.worst, err)
		}
		sum := int64(tc.bulk.UnitValue)*tc.bulk.Qty + int64(tc.best.UnitValue)*tc.best.Qty + int64(tc.worst.UnitValue)*tc.worst.Qty
		qty := tc.bulk.Qty + tc.best.Qty + tc.worst.Qty
		want := int64(math.Floor(float64(sum)/float64(qty) + 0.5))
		if int64(mv.TotalValue) != sum || mv.TotalQty != qty || int64(mv.Value) != want {
			t.Errorf("(%v,%v,%v) = total %d qty %d value %d, want %d %d %d",
				tc.bulk, tc.best, tc.worst, mv.TotalValue, mv.TotalQty, mv.Value, sum, qty, want)
		}
		// Rounding never moves the mass's market-value more than half a
		// unit per commodity away from the sum of individual values.
		if d := int64(mv.Value)*qty - sum; 2*d > qty || -2*d > qty {
			t.Errorf("|Value×qty − sum| = %d exceeds qty/2 = %d", d, qty/2)
		}
	}
}

// TestComputeMarketValue_Refusals covers negative magnitudes, an empty mass and
// a product that would overflow int64.
func TestComputeMarketValue_Refusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name              string
		bulk, best, worst MarketLot
		want              error
	}{
		{"negative bulk value", MarketLot{-1, 1}, MarketLot{80, 1}, MarketLot{130, 1}, ErrNegativeMagnitude},
		{"negative best value", MarketLot{100, 1}, MarketLot{-1, 1}, MarketLot{130, 1}, ErrNegativeMagnitude},
		{"negative worst value", MarketLot{100, 1}, MarketLot{80, 1}, MarketLot{-1, 1}, ErrNegativeMagnitude},
		{"negative qty", MarketLot{100, -1}, MarketLot{80, 1}, MarketLot{130, 1}, ErrNegativeMagnitude},
		{"best above average", MarketLot{100, 1}, MarketLot{101, 1}, MarketLot{130, 1}, ErrLotsOutOfOrder},
		{"average above worst", MarketLot{131, 1}, MarketLot{80, 1}, MarketLot{130, 1}, ErrLotsOutOfOrder},
		{"empty mass", MarketLot{100, 0}, MarketLot{80, 0}, MarketLot{130, 0}, ErrEmptyMarketMass},
		{"overflowing product", MarketLot{math.MaxInt64 / 2, 3}, MarketLot{80, 0}, MarketLot{math.MaxInt64 / 2, 0}, ErrMarketValueOverflow},
		{"overflowing sum", MarketLot{math.MaxInt64 / 2, 1}, MarketLot{math.MaxInt64 / 2, 1}, MarketLot{math.MaxInt64 / 2, 1}, ErrMarketValueOverflow},
		{"overflowing qty", MarketLot{0, math.MaxInt64}, MarketLot{0, 1}, MarketLot{0, 0}, ErrMarketValueOverflow},
	}
	for _, tc := range cases {
		if _, err := ComputeMarketValue("s", tc.bulk, tc.best, tc.worst); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
}

// TestMarketValue_Validate_DerivedFieldsMustAgree: a record whose stored Value,
// TotalValue or Case disagrees with its lots is refused, so a caller cannot
// assert a market-value the masses do not produce.
func TestMarketValue_Validate_DerivedFieldsMustAgree(t *testing.T) {
	t.Parallel()
	good, err := ComputeMarketValue("cotton", cottonCaseI[0], cottonCaseI[1], cottonCaseI[2])
	if err != nil {
		t.Fatal(err)
	}
	if err := good.Validate(); err != nil {
		t.Fatalf("Validate(good) = %v", err)
	}
	for name, mutate := range map[string]func(*MarketValue){
		"value":       func(m *MarketValue) { m.Value = 101 },
		"total value": func(m *MarketValue) { m.TotalValue = 1 },
		"total qty":   func(m *MarketValue) { m.TotalQty = 1 },
		"case":        func(m *MarketValue) { m.Case = CaseWorseRegulates },
	} {
		bad := good
		mutate(&bad)
		if err := bad.Validate(); !errors.Is(err, ErrMarketValueMismatch) {
			t.Errorf("%s: Validate() = %v, want ErrMarketValueMismatch", name, err)
		}
	}
}
