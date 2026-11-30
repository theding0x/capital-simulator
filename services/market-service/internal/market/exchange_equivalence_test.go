package market_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
)

// Fixture (Capital I, Ch. 1 §3 / Ch. 2): "20 yards of linen = 1 coat". Taking a
// coat to embody 10 hours (600 labour-minutes), a yard of linen embodies 30
// minutes, so 20 yards and 1 coat are equivalents.
const (
	linenPerYard market.RealisedValue = 30
	coatPerUnit  market.RealisedValue = 600
)

var (
	linenID = market.CommodityID("aaaaaaaaaaaaaaaaaaaaaaaa")
	coatID  = market.CommodityID("bbbbbbbbbbbbbbbbbbbbbbbb")
)

func TestValueOf_LinenCoat(t *testing.T) {
	t.Parallel()
	if got := market.ValueOf(linenPerYard, 20); got != 600 {
		t.Errorf("ValueOf(30, 20) = %d, want 600", got)
	}
	if got := market.ValueOf(coatPerUnit, 1); got != 600 {
		t.Errorf("ValueOf(600, 1) = %d, want 600", got)
	}
	// Rounds to the nearest labour-minute: 1/3 yard at 30 min/yard = 10 min.
	if got := market.ValueOf(linenPerYard, 1.0/3.0); got != 10 {
		t.Errorf("ValueOf(30, 1/3) = %d, want 10", got)
	}
}

func TestBarterRatio_CheckEquivalence_LinenCoat(t *testing.T) {
	t.Parallel()
	r := market.BarterRatio{CommodityA: linenID, QtyA: 20, CommodityB: coatID, QtyB: 1}
	if err := r.CheckEquivalence(linenPerYard, coatPerUnit); err != nil {
		t.Fatalf("20 yards linen = 1 coat rejected: %v", err)
	}
}

// "40 yards of linen = 1 coat" is an exchange of non-equivalents when both
// magnitudes are unchanged: the linen side carries twice the coat's value.
func TestBarterRatio_CheckEquivalence_NonEquivalents(t *testing.T) {
	t.Parallel()
	r := market.BarterRatio{CommodityA: linenID, QtyA: 40, CommodityB: coatID, QtyB: 1}
	if err := r.CheckEquivalence(linenPerYard, coatPerUnit); !errors.Is(err, market.ErrValueMismatch) {
		t.Fatalf("40 yards linen = 1 coat: err = %v, want ErrValueMismatch", err)
	}
}

func TestBarterRatio_CheckEquivalence_StructuralErrorFirst(t *testing.T) {
	t.Parallel()
	r := market.BarterRatio{CommodityA: linenID, QtyA: 20, CommodityB: linenID, QtyB: 20}
	err := r.CheckEquivalence(linenPerYard, linenPerYard)
	if err == nil || errors.Is(err, market.ErrValueMismatch) {
		t.Fatalf("same-commodity ratio: err = %v, want structural error", err)
	}
}

func TestBarterRatio_CheckEquivalence_NonPositiveUnitValue(t *testing.T) {
	t.Parallel()
	r := market.BarterRatio{CommodityA: linenID, QtyA: 20, CommodityB: coatID, QtyB: 1}
	if err := r.CheckEquivalence(0, coatPerUnit); err == nil {
		t.Fatal("zero unit value accepted")
	}
}

func linenCoatExchange(realised market.RealisedValue) market.Exchange {
	return market.Exchange{
		GiverID:             market.NewOwnerID(),
		ReceiverID:          market.NewOwnerID(),
		GiverCommodityID:    linenID,
		GiverQty:            20,
		ReceiverCommodityID: coatID,
		ReceiverQty:         1,
		RealisedValue:       realised,
	}
}

func TestExchange_CheckEquivalence_Equal(t *testing.T) {
	t.Parallel()
	e := linenCoatExchange(600)
	if err := e.CheckEquivalence(600, 600); err != nil {
		t.Fatalf("equivalent exchange rejected: %v", err)
	}
}

func TestExchange_CheckEquivalence_SidesDiffer(t *testing.T) {
	t.Parallel()
	e := linenCoatExchange(600)
	if err := e.CheckEquivalence(1200, 600); !errors.Is(err, market.ErrValueMismatch) {
		t.Fatalf("err = %v, want ErrValueMismatch", err)
	}
}

// Even when both sides agree, the RealisedValue recorded on the Exchange must
// equal their common value: Exchange.RealisedValue == Value(QtyA) == Value(QtyB).
func TestExchange_CheckEquivalence_RealisedValueDiffers(t *testing.T) {
	t.Parallel()
	e := linenCoatExchange(900)
	if err := e.CheckEquivalence(600, 600); !errors.Is(err, market.ErrValueMismatch) {
		t.Fatalf("err = %v, want ErrValueMismatch", err)
	}
}
