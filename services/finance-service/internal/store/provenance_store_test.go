package store

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
)

// The provenance ids (#579) survive a create-then-get round trip.
func TestMemory_ProvenanceRoundTrip(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	ctx := t.Context()

	ibc, err := m.CreateInterestBearingCapital(ctx, credit.InterestBearingCapital{
		MoneyCircuitID: "mc1", GeneralRateID: "gr1", RateOfInterestID: "roi1",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.GetInterestBearingCapital(ctx, ibc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MoneyCircuitID != "mc1" || got.GeneralRateID != "gr1" || got.RateOfInterestID != "roi1" {
		t.Errorf("ibc provenance lost: %+v", got)
	}

	md, err := m.CreateMoneyDealingCapital(ctx, merchant.MoneyDealingCapital{MoneyCircuitID: "mc1", GeneralRateID: "gr1"})
	if err != nil {
		t.Fatal(err)
	}
	gotMD, err := m.GetMoneyDealingCapital(ctx, md.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotMD.MoneyCircuitID != "mc1" || gotMD.GeneralRateID != "gr1" {
		t.Errorf("money-dealing provenance lost: %+v", gotMD)
	}
}

func TestNullableIDRoundTrip(t *testing.T) {
	t.Parallel()
	if nullableID("") != nil {
		t.Error("empty id must bind as NULL")
	}
	if nullableID("abc") != "abc" {
		t.Error("non-empty id must bind as itself")
	}
}
