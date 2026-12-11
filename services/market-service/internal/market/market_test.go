package market_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
)

func TestBarterRatio_Validate_LinenCoat(t *testing.T) {
	t.Parallel()
	// "x Commodity A = y Commodity B": 20 yards linen = 1 coat
	// Both sides must have different commodities and positive quantities.
	linenID := market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaaaa")
	coatID := market.CommodityID("bbbbbbbbbbbbbbbbbbbbbbbbbb")
	r := market.BarterRatio{CommodityA: linenID, QtyA: 20, CommodityB: coatID, QtyB: 1}
	if err := r.Validate(); err != nil {
		t.Fatalf("valid barter ratio rejected: %v", err)
	}
}

func TestBarterRatio_Validate_SameCommodity(t *testing.T) {
	t.Parallel()
	id := market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaaaa")
	r := market.BarterRatio{CommodityA: id, QtyA: 20, CommodityB: id, QtyB: 20}
	if err := r.Validate(); err == nil {
		t.Fatal("expected error for barter ratio with identical commodities")
	}
}

func TestExchange_Validate_SelfExchange(t *testing.T) {
	t.Parallel()
	// "commodities must be realised as values before they can be realised as
	// use-values" — but the giver and receiver must be different persons.
	ownerID := market.NewOwnerID()
	e := market.Exchange{
		GiverID:             ownerID,
		ReceiverID:          ownerID,
		GiverCommodityID:    market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaaaa"),
		GiverQty:            20,
		ReceiverCommodityID: market.CommodityID("bbbbbbbbbbbbbbbbbbbbbbbbbb"),
		ReceiverQty:         1,
		RealisedValue:       600,
	}
	if err := e.Validate(); !errors.Is(err, market.ErrSelfExchange) {
		t.Fatalf("expected ErrSelfExchange, got %v", err)
	}
}

func TestExchange_Validate_Valid(t *testing.T) {
	t.Parallel()
	giverID := market.NewOwnerID()
	receiverID := market.NewOwnerID()
	e := market.Exchange{
		GiverID:             giverID,
		ReceiverID:          receiverID,
		GiverCommodityID:    market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaaaa"),
		GiverQty:            20,
		ReceiverCommodityID: market.CommodityID("bbbbbbbbbbbbbbbbbbbbbbbbbb"),
		ReceiverQty:         1,
		RealisedValue:       600,
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("valid exchange rejected: %v", err)
	}
}

func TestOffer_Validate_SeeksOwnCommodity(t *testing.T) {
	t.Parallel()
	// "All commodities are non-use-values for their owners" — an owner cannot
	// seek the same commodity they bring to market.
	ownerID := market.NewOwnerID()
	commodityID := market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaaaa")
	o := market.Offer{
		OwnerID:          ownerID,
		CommodityID:      commodityID,
		Quantity:         20,
		SeeksKind:        "linen",
		SeeksCommodityID: commodityID,
	}
	if err := o.Validate(); !errors.Is(err, market.ErrOfferInvalid) {
		t.Fatalf("expected ErrOfferInvalid, got %v", err)
	}
}

func TestOffer_Validate_Valid(t *testing.T) {
	t.Parallel()
	ownerID := market.NewOwnerID()
	o := market.Offer{
		OwnerID:     ownerID,
		CommodityID: market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaaaa"),
		Quantity:    20,
		SeeksKind:   "coat",
	}
	if err := o.Validate(); err != nil {
		t.Fatalf("valid offer rejected: %v", err)
	}
}

func TestComputePrice_PettyLaw(t *testing.T) {
	t.Parallel()
	// Petty (Capital Vol. I, Ch. 2, fn. 12):
	// "if a man can procure two ounces of silver as easily as he formerly did one,
	// the corn will be as cheap at ten shillings the bushel as it was before at
	// five shillings, caeteris paribus."
	// Halving silver SNLT (doubling productivity) must double corn's price in silver.
	cornSNLT := int64(300)
	silverSNLT := int64(300)
	p1, err := market.ComputePrice(cornSNLT, silverSNLT, 1)
	if err != nil {
		t.Fatalf("compute price: %v", err)
	}
	p2, err := market.ComputePrice(cornSNLT, silverSNLT/2, 1)
	if err != nil {
		t.Fatalf("compute price with halved silver SNLT: %v", err)
	}
	if p2 != p1*2 {
		t.Fatalf("Petty law violated: expected doubled price %d, got %d", p1*2, p2)
	}
}

func TestComputePrice_ZeroMoneySNLT(t *testing.T) {
	t.Parallel()
	_, err := market.ComputePrice(300, 0, 1)
	if err == nil {
		t.Fatal("expected error for zero money_snlt")
	}
}

func TestNewOwnerID_Unique(t *testing.T) {
	t.Parallel()
	a := market.NewOwnerID()
	b := market.NewOwnerID()
	if a == b {
		t.Fatal("NewOwnerID returned duplicate IDs")
	}
	if a.IsZero() || b.IsZero() {
		t.Fatal("NewOwnerID returned zero ID")
	}
}

// TestComputePrice_PettyShillings reproduces Petty's own figures (Ch. 2,
// fn. 12): corn priced at five shillings the bushel is priced at ten once the
// labour-time of the money-commodity is halved.
func TestComputePrice_PettyShillings(t *testing.T) {
	t.Parallel()
	const bushelSNLT = int64(600) // labour-minutes in a bushel of corn
	before, err := market.ComputePrice(bushelSNLT, 120, 1)
	if err != nil {
		t.Fatal(err)
	}
	after, err := market.ComputePrice(bushelSNLT, 60, 1)
	if err != nil {
		t.Fatal(err)
	}
	if before != 5 || after != 10 {
		t.Fatalf("Petty: want 5 then 10 shillings, got %d then %d", before, after)
	}
}

// TestComputePrice_RoundsHalfUp exercises non-divisible magnitudes (R-8c8dfc).
// The price is the nearest whole money-unit, never a truncation: integer
// division would price corn 300 in silver 200 at 1 instead of 1½ → 2.
func TestComputePrice_RoundsHalfUp(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                        string
		commodity, money, qty, want int64
	}{
		{"exact half rounds up", 300, 200, 1, 2},
		{"three quarters rounds up", 300, 400, 1, 1},
		{"one third rounds down", 100, 300, 1, 0},
		{"two thirds rounds up", 200, 300, 1, 1},
		{"quantity scales before rounding", 300, 200, 3, 5}, // 4.5 → 5
		{"divisible is exact", 300, 150, 1, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := market.ComputePrice(tc.commodity, tc.money, tc.qty)
			if err != nil {
				t.Fatal(err)
			}
			if int64(got) != tc.want {
				t.Fatalf("ComputePrice(%d, %d, %d) = %d, want %d", tc.commodity, tc.money, tc.qty, got, tc.want)
			}
		})
	}
}

// TestComputePrice_InvariantWithinHalfUnit checks the spec invariant
// p * moneySNLT == commoditySNLT * unitQty in the only form integer money can
// satisfy it: the price misses the value it expresses by at most half a
// money-unit's worth of labour-time, and hits it exactly when divisible.
func TestComputePrice_InvariantWithinHalfUnit(t *testing.T) {
	t.Parallel()
	for c := int64(0); c <= 50; c++ {
		for m := int64(1); m <= 20; m++ {
			for q := int64(1); q <= 4; q++ {
				p, err := market.ComputePrice(c, m, q)
				if err != nil {
					t.Fatal(err)
				}
				diff := int64(p)*m - c*q
				if diff < 0 {
					diff = -diff
				}
				if 2*diff > m {
					t.Fatalf("ComputePrice(%d, %d, %d) = %d misses value by %d min (> half of %d)", c, m, q, p, diff, m)
				}
				if (c*q)%m == 0 && diff != 0 {
					t.Fatalf("ComputePrice(%d, %d, %d) = %d is not exact for divisible inputs", c, m, q, p)
				}
			}
		}
	}
}

// TestComputePrice_OverflowRejected refuses magnitudes whose product would
// overflow int64 rather than wrapping silently.
func TestComputePrice_OverflowRejected(t *testing.T) {
	t.Parallel()
	if _, err := market.ComputePrice(1<<40, 1, 1<<30); err == nil {
		t.Fatal("expected an overflow error")
	}
}
