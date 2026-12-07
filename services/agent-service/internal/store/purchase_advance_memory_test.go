package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/store"
)

// #526, R-a9ca47: CreatePurchase spends the buyer's money capital on the
// labour-power, all or nothing.
func TestMemory_CreatePurchase_DebitsMoneyCapital(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := store.NewMemory()
	c, err := m.CreateCapitalist(ctx, agent.Capitalist{MoneyCapital: 3240})
	if err != nil {
		t.Fatal(err)
	}
	p := agent.LabourPowerPurchase{SellerID: "mary", BuyerID: c.ID, WageMinutes: 360, ContractDays: 1}
	if _, err := m.CreatePurchase(ctx, p); err != nil {
		t.Fatalf("CreatePurchase: %v", err)
	}
	got, err := m.GetCapitalist(ctx, c.ID)
	if err != nil || got.MoneyCapital != 2880 {
		t.Fatalf("money capital = %d, %v; want 2880", got.MoneyCapital, err)
	}

	big := agent.LabourPowerPurchase{SellerID: "mary", BuyerID: c.ID, WageMinutes: 360, ContractDays: 9}
	if _, err := m.CreatePurchase(ctx, big); !errors.Is(err, agent.ErrInsufficientMoneyCapital) {
		t.Fatalf("err = %v, want ErrInsufficientMoneyCapital", err)
	}
	got, _ = m.GetCapitalist(ctx, c.ID)
	if got.MoneyCapital != 2880 {
		t.Fatalf("refused purchase changed money capital to %d", got.MoneyCapital)
	}
	if list, _ := m.ListPurchases(ctx); len(list) != 1 {
		t.Fatalf("purchases = %d, want 1 (the refused one is not stored)", len(list))
	}

	unknown := agent.LabourPowerPurchase{SellerID: "mary", BuyerID: "nobody", WageMinutes: 1, ContractDays: 1}
	if _, err := m.CreatePurchase(ctx, unknown); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestMemory_GetWageFormByID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := store.NewMemory()
	wf, err := m.CreateWageForm(ctx, agent.WageForm{
		AgentID:          "mary",
		Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: 720},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.GetWageFormByID(ctx, wf.ID)
	if err != nil || got.ID != wf.ID || got.Wage.DailyPence != 36 {
		t.Fatalf("GetWageFormByID = %+v, %v", got, err)
	}
	if _, err := m.GetWageFormByID(ctx, "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
