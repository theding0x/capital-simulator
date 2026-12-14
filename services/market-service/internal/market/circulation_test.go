package market_test

import (
	"testing"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
)

// Marx, Vol. I Ch. 3 §2.b: wheat, linen, Bible and brandy at £2 each, the sum
// of prices £8, the same £2 changing hands four times (R-18e47a).
func TestMoneyRequired_MarxWheatLinenBibleBrandy(t *testing.T) {
	t.Parallel()
	got, err := market.MoneyRequired(money.FromLSD(8, 0, 0), 4)
	if err != nil {
		t.Fatal(err)
	}
	if want := money.FromLSD(2, 0, 0); got != want {
		t.Fatalf("MoneyRequired(£8, 4) = %d, want %d (£2)", got, want)
	}
}

// The coin needed to carry ΣP in V moves is at least ΣP/V: a remainder costs
// one further penny (R-9a2754).
func TestMoneyRequired_RoundsUpNotDown(t *testing.T) {
	t.Parallel()
	got, err := market.MoneyRequired(money.FromLSD(8, 0, 0)+1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if want := money.FromLSD(2, 0, 0) + 1; got != want {
		t.Fatalf("MoneyRequired(1921, 4) = %d, want %d", got, want)
	}
}

func TestMoneyRequired_ZeroSum(t *testing.T) {
	t.Parallel()
	got, err := market.MoneyRequired(0, 3)
	if err != nil || got != 0 {
		t.Fatalf("MoneyRequired(0, 3) = %d, %v; want 0, nil", got, err)
	}
}

func TestMoneyRequired_RejectsNonPositiveVelocity(t *testing.T) {
	t.Parallel()
	for _, v := range []int64{0, -1} {
		if _, err := market.MoneyRequired(100, v); err == nil {
			t.Errorf("velocity %d: want error", v)
		}
	}
	if _, err := market.MoneyRequired(-1, 1); err == nil {
		t.Error("negative sum: want error")
	}
}

// Circuit prices and MoneyRequired share one scale: four £2 prices (the price
// legs of the §2.b fixture) divided by four moves give £2 again.
func TestMoneyRequired_CircuitPricesShareTheScale(t *testing.T) {
	t.Parallel()
	var leg market.CircuitLeg
	leg.Price = money.FromLSD(2, 0, 0)
	sum := leg.Price * 4
	got, err := market.MoneyRequired(sum, 4)
	if err != nil {
		t.Fatal(err)
	}
	if got != money.Pence(480) {
		t.Fatalf("got %d, want 480d", got)
	}
}
