package agent_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// Vol. I Ch. 6–7 (#526, R-a9ca47): buying a day's labour-power at its value of
// 6 hours (3s.) advances 360 minutes of the capitalist's money capital as v.
func TestLabourPowerPurchase_AdvanceMinutes(t *testing.T) {
	t.Parallel()
	p := agent.LabourPowerPurchase{SellerID: "s", BuyerID: "b", WageMinutes: 360, ContractDays: 6}
	got, err := p.AdvanceMinutes()
	if err != nil || got != 2160 {
		t.Fatalf("AdvanceMinutes() = %d, %v; want 2160 (a week of six days at 360)", got, err)
	}
	zero := agent.LabourPowerPurchase{SellerID: "s", BuyerID: "b", WageMinutes: 0, ContractDays: 1}
	if got, err := zero.AdvanceMinutes(); err != nil || got != 0 {
		t.Fatalf("zero wage: %d, %v", got, err)
	}
}

func TestLabourPowerPurchase_AdvanceTooLarge(t *testing.T) {
	t.Parallel()
	p := agent.LabourPowerPurchase{SellerID: "s", BuyerID: "b", WageMinutes: math.MaxInt64 / 2, ContractDays: 3}
	if _, err := p.AdvanceMinutes(); !errors.Is(err, agent.ErrAdvanceTooLarge) {
		t.Fatalf("err = %v, want ErrAdvanceTooLarge", err)
	}
	if err := p.Validate(); !errors.Is(err, agent.ErrAdvanceTooLarge) {
		t.Fatalf("Validate() = %v, want ErrAdvanceTooLarge", err)
	}
}

// The capitalist's money capital pays for the labour-power: what is left is
// the rest of the advance (Ch. 7's 27s. = 3,240 min less 3s. = 360 min).
func TestCapitalist_AdvanceVariableCapital(t *testing.T) {
	t.Parallel()
	c := agent.Capitalist{MoneyCapital: 3240}
	p := agent.LabourPowerPurchase{SellerID: "s", BuyerID: "b", WageMinutes: 360, ContractDays: 1}
	after, err := c.AdvanceVariableCapital(p)
	if err != nil || after.MoneyCapital != 2880 {
		t.Fatalf("AdvanceVariableCapital = %d, %v; want 2880", after.MoneyCapital, err)
	}
	if c.MoneyCapital != 3240 {
		t.Fatalf("receiver mutated: %d", c.MoneyCapital)
	}
	short := agent.Capitalist{MoneyCapital: 359}
	if _, err := short.AdvanceVariableCapital(p); !errors.Is(err, agent.ErrInsufficientMoneyCapital) {
		t.Fatalf("err = %v, want ErrInsufficientMoneyCapital", err)
	}
}

// Ch. 19: the wage-form's daily wage is the money-form of the wage the
// purchase pays. 3s. = 36d. is 360 minutes at the MELT (1d. = 10 min).
func TestLabourPowerPurchase_CheckWageForm(t *testing.T) {
	t.Parallel()
	wf := agent.WageForm{
		ID:      "wf",
		AgentID: "mary",
		Wage:    agent.Wage{DailyPence: 36, WorkingDayMinutes: 720},
	}
	p := agent.LabourPowerPurchase{SellerID: "mary", BuyerID: "b", WageMinutes: 360, ContractDays: 1}
	if err := p.CheckWageForm(wf); err != nil {
		t.Fatalf("CheckWageForm: %v", err)
	}
	p.WageMinutes = 300
	if err := p.CheckWageForm(wf); !errors.Is(err, agent.ErrWageFormMismatch) {
		t.Fatalf("err = %v, want ErrWageFormMismatch", err)
	}
	p.WageMinutes = 360
	p.SellerID = "someone-else"
	if err := p.CheckWageForm(wf); !errors.Is(err, agent.ErrWageFormNotSellers) {
		t.Fatalf("err = %v, want ErrWageFormNotSellers", err)
	}
}
