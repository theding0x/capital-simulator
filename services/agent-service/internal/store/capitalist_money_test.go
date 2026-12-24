package store

import (
	"context"
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// A Ch. 4 capitalist and the Ch. 6 buyer of labour-power are one person with
// one M: it is held on the Capitalist record, in labour-minutes, and the
// agent's balance in decimal pence is read from it (#596, R-35b3bc).
func TestCapitalistAgentMoneyIsHeldOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	a, err := m.Create(ctx, agent.Agent{Name: "Watt", Class: agent.CapitalistClass, MoneyBalance: 1000})
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.GetCapitalist(ctx, agent.AgentID(a.ID))
	if err != nil {
		t.Fatalf("no capitalist record: %v", err)
	}
	if c.MoneyCapital != 24_000 {
		t.Errorf("money_capital = %d min, want 24000 (£10)", c.MoneyCapital)
	}

	// M—L spends it: 100 minutes is 4 1/6 pence, so the whole pence held floor.
	if _, err := m.CreatePurchase(ctx, agent.LabourPowerPurchase{
		SellerID: agent.NewAgentID(), BuyerID: c.ID, WageMinutes: 100, ContractDays: 1,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := m.Get(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MoneyBalance != 995 {
		t.Errorf("balance after wages = %d, want 995", got.MoneyBalance)
	}

	// An M—C—M′ moves the same record and keeps the remainder.
	if _, err := m.CreateCircuit(ctx, agent.CapitalCircuit{
		AgentID: a.ID, MAdvanced: 500, MReturned: 600, SurplusValue: 100,
		CommodityID: "linen", CircuitType: agent.CircuitMCM,
	}); err != nil {
		t.Fatal(err)
	}
	c, _ = m.GetCapitalist(ctx, c.ID)
	if c.MoneyCapital != 24_000-100+2_400 {
		t.Errorf("money_capital = %d, want 26300", c.MoneyCapital)
	}

	// Renaming must not round the money away.
	name := "James Watt"
	if _, err := m.Update(ctx, a.ID, Update{Name: &name}); err != nil {
		t.Fatal(err)
	}
	if c, _ = m.GetCapitalist(ctx, c.ID); c.MoneyCapital != 26_300 {
		t.Errorf("after rename money_capital = %d, want 26300", c.MoneyCapital)
	}
	set := agent.Pence(50)
	if up, err := m.Update(ctx, a.ID, Update{MoneyBalance: &set}); err != nil || up.MoneyBalance != 50 {
		t.Fatalf("set balance: %v %d", err, up.MoneyBalance)
	}
	if list, _ := m.ListByClass(ctx, agent.CapitalistClass); len(list) != 1 || list[0].MoneyBalance != 50 {
		t.Errorf("list = %+v", list)
	}

	if err := m.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetCapitalist(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("capitalist record after delete: %v", err)
	}
}

func TestOtherClassesKeepTheirOwnMoney(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	a, err := m.Create(ctx, agent.Agent{Name: "Thomas", Class: agent.Miser, MoneyBalance: 7})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetCapitalist(ctx, agent.AgentID(a.ID)); !errors.Is(err, ErrNotFound) {
		t.Errorf("a miser is no capitalist: %v", err)
	}
	if got, _ := m.Get(ctx, a.ID); got.MoneyBalance != 7 {
		t.Errorf("balance = %d", got.MoneyBalance)
	}
}

func TestCapitalistBalanceTooLarge(t *testing.T) {
	t.Parallel()
	_, err := NewMemory().Create(context.Background(), agent.Agent{Name: "x", Class: agent.CapitalistClass, MoneyBalance: 1 << 62})
	if !errors.Is(err, agent.ErrMoneyTooLarge) {
		t.Errorf("err = %v, want ErrMoneyTooLarge", err)
	}
}
