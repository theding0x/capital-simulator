package agent_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// §2: LabourPower must have positive capacity to be valid
func TestLabourPower_ZeroCapacity(t *testing.T) {
	t.Parallel()
	w := agent.Worker{
		OwnsLabourPower:         true,
		OwnsCommoditiesToSell:   false,
		LabourPower:             agent.LabourPower{CapacityMinutesPerDay: 0},
		SubsistenceBasket:       marxAverageDay,
		LabourPowerValueMinutes: 360,
	}
	if err := w.Validate(); err == nil {
		t.Error("worker with zero capacity should fail validation")
	}
}

// §3: IsFreeLabourer returns false when worker does not own their labour-power
func TestIsFreeLabourer_NotOwner(t *testing.T) {
	t.Parallel()
	w := agent.Worker{OwnsLabourPower: false, OwnsCommoditiesToSell: false}
	if agent.IsFreeLabourer(w) {
		t.Error("worker who does not own labour-power is not a free labourer")
	}
}

// §4: IsFreeLabourer returns false when worker owns other commodities to sell
func TestIsFreeLabourer_OwnsCommodities(t *testing.T) {
	t.Parallel()
	w := agent.Worker{OwnsLabourPower: true, OwnsCommoditiesToSell: true}
	if agent.IsFreeLabourer(w) {
		t.Error("worker who owns commodities is not a free labourer in Marx's double sense")
	}
}

// Invariant: IsFreeLabourer == (OwnsLabourPower && !OwnsCommoditiesToSell)
func TestIsFreeLabourer_DoubleFreedom(t *testing.T) {
	t.Parallel()
	w := agent.Worker{OwnsLabourPower: true, OwnsCommoditiesToSell: false}
	if !agent.IsFreeLabourer(w) {
		t.Error("worker with double freedom should be a free labourer")
	}
}

// §3: ContractDays <= 0 returns ErrInvalidContract
func TestLabourPowerOffering_ZeroContract(t *testing.T) {
	t.Parallel()
	o := agent.LabourPowerOffering{
		OwnerID:               agent.NewAgentID(),
		CapacityMinutesPerDay: 480,
		ContractDays:          0,
		AskingWage:            240,
	}
	if err := o.Validate(); !errors.Is(err, agent.ErrInvalidContract) {
		t.Errorf("ContractDays=0: want ErrInvalidContract, got %v", err)
	}
}

// §3: Negative ContractDays also returns ErrInvalidContract
func TestLabourPowerOffering_NegativeContract(t *testing.T) {
	t.Parallel()
	o := agent.LabourPowerOffering{
		OwnerID:               agent.NewAgentID(),
		CapacityMinutesPerDay: 480,
		ContractDays:          -5,
		AskingWage:            240,
	}
	if err := o.Validate(); !errors.Is(err, agent.ErrInvalidContract) {
		t.Errorf("ContractDays=-5: want ErrInvalidContract, got %v", err)
	}
}

// §5: DailyValue == SubsistenceBasket.TotalSNLT()
func TestLabourPowerValue_DailyValueEqualsBasketTotal(t *testing.T) {
	t.Parallel()
	basket := agent.SubsistenceBasket{
		{Name: "food", SNLTMinutes: 120, Essential: true},
		{Name: "shelter", SNLTMinutes: 120, Essential: false},
	}
	lpv := agent.LabourPowerValue{Basket: basket}
	if lpv.DailyValue() != basket.TotalSNLT() {
		t.Errorf("DailyValue (%d) must equal basket.TotalSNLT() (%d)",
			lpv.DailyValue(), basket.TotalSNLT())
	}
}

// §5: "suppose that in this mass of commodities requisite for the average day
// there are embodied 6 hours of social labour, then there is incorporated daily
// in labour-power half a day's average social labour". 6 hours = 360
// labour-minutes, half of a 12-hour (720-minute) day (#526, R-cef4a9).
var marxAverageDay = agent.SubsistenceBasket{
	{Name: "means of subsistence for the average day", SNLTMinutes: 360, Essential: true},
}

func TestLabourPowerValue_SixHoursHalfADay(t *testing.T) {
	t.Parallel()
	lpv := agent.LabourPowerValue{Basket: marxAverageDay}
	if got := lpv.DailyValue(); got != 360 {
		t.Errorf("DailyValue: want 360 (6 hours), got %d", got)
	}
	if got := lpv.DailyValue() * 2; got != 720 {
		t.Errorf("6 hours should be half a 12-hour day: 2 × %d = %d, want 720", lpv.DailyValue(), got)
	}
}

// §5: MinimumValue equals SNLT of essential items only
func TestLabourPowerValue_MinimumValue(t *testing.T) {
	t.Parallel()
	basket := agent.SubsistenceBasket{
		{Name: "food", SNLTMinutes: 120, Essential: true},
		{Name: "clothing", SNLTMinutes: 60, Essential: true},
		{Name: "leisure", SNLTMinutes: 60, Essential: false},
	}
	lpv := agent.LabourPowerValue{Basket: basket}
	if got := lpv.MinimumValue(); got != agent.LabourMinutes(180) {
		t.Errorf("MinimumValue: want 180, got %d", got)
	}
}

// Invariant: MinimumValue() <= DailyValue()
func TestLabourPowerValue_MinimumLEDailyValue(t *testing.T) {
	t.Parallel()
	basket := agent.SubsistenceBasket{
		{Name: "food", SNLTMinutes: 120, Essential: true},
		{Name: "tobacco", SNLTMinutes: 60, Essential: false},
	}
	lpv := agent.LabourPowerValue{Basket: basket}
	if lpv.MinimumValue() > lpv.DailyValue() {
		t.Errorf("MinimumValue (%d) must be <= DailyValue (%d)",
			lpv.MinimumValue(), lpv.DailyValue())
	}
}

// ReproductionCost == DailyValue under normal conditions [§5]
func TestLabourPowerValue_ReproductionCost(t *testing.T) {
	t.Parallel()
	basket := agent.SubsistenceBasket{
		{Name: "food", SNLTMinutes: 240, Essential: true},
	}
	lpv := agent.LabourPowerValue{Basket: basket}
	if lpv.ReproductionCost() != lpv.DailyValue() {
		t.Errorf("ReproductionCost (%d) must equal DailyValue (%d)",
			lpv.ReproductionCost(), lpv.DailyValue())
	}
}

// §5: the purchase records the seller's value of labour-power, so paying the
// 6 hours' value is an exchange of equivalents and any other wage is not. The
// invariant was vacuous while the purchase held no value to compare against
// (#526, R-842658).
func TestLabourPowerPurchase_ExchangeAgainstValue(t *testing.T) {
	t.Parallel()
	value := agent.LabourPowerValue{Basket: marxAverageDay}.DailyValue()
	for _, tc := range []struct {
		wage agent.LabourMinutes
		want agent.LabourPowerExchange
	}{
		{value, agent.ExchangeAtValue},
		{value - 60, agent.ExchangeBelowValue},
		{value + 60, agent.ExchangeAboveValue},
	} {
		p := agent.LabourPowerPurchase{
			SellerID:           agent.NewAgentID(),
			BuyerID:            agent.NewAgentID(),
			WageMinutes:        tc.wage,
			SellerValueMinutes: value,
			ContractDays:       1,
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("wage %d: %v", tc.wage, err)
		}
		if got := p.Exchange(); got != tc.want {
			t.Errorf("wage %d against value %d: got %s, want %s", tc.wage, value, got, tc.want)
		}
	}
	unknown := agent.LabourPowerPurchase{WageMinutes: 360}
	if got := unknown.Exchange(); got != agent.ExchangeValueUnknown {
		t.Errorf("no recorded value: got %s, want value_unknown", got)
	}
}

// The worker's value of labour-power is derived from the basket (#526,
// R-842658): a missing value is filled in, a matching one is kept, and a
// contradicting one is refused.
func TestDeriveLabourPowerValue(t *testing.T) {
	t.Parallel()
	w := agent.Worker{LabourPower: agent.LabourPower{CapacityMinutesPerDay: 720}, SubsistenceBasket: marxAverageDay}
	got, err := agent.DeriveLabourPowerValue(w)
	if err != nil || got.LabourPowerValueMinutes != 360 {
		t.Fatalf("derived value = %d, %v; want 360", got.LabourPowerValueMinutes, err)
	}
	if err := got.Validate(); err != nil {
		t.Errorf("derived worker should validate: %v", err)
	}
	w.LabourPowerValueMinutes = 360
	if _, err := agent.DeriveLabourPowerValue(w); err != nil {
		t.Errorf("matching stated value: %v", err)
	}
	w.LabourPowerValueMinutes = 480
	if _, err := agent.DeriveLabourPowerValue(w); !errors.Is(err, agent.ErrLabourPowerValueMismatch) {
		t.Errorf("contradicting value: err = %v, want ErrLabourPowerValueMismatch", err)
	}
	if err := w.Validate(); !errors.Is(err, agent.ErrLabourPowerValueMismatch) {
		t.Errorf("Validate on contradicting value: err = %v, want ErrLabourPowerValueMismatch", err)
	}
}

// The value of labour-power is never a free input (#526, R-486fd9): a worker
// with no basket is refused, both when the value is derived and when the
// worker is validated, whatever value is stated.
func TestWorker_BasketRequired(t *testing.T) {
	t.Parallel()
	for _, stated := range []agent.LabourMinutes{0, 240} {
		noBasket := agent.Worker{LabourPower: agent.LabourPower{CapacityMinutesPerDay: 720}, LabourPowerValueMinutes: stated}
		if _, err := agent.DeriveLabourPowerValue(noBasket); !errors.Is(err, agent.ErrSubsistenceBasketRequired) {
			t.Errorf("derive, stated %d: err = %v, want ErrSubsistenceBasketRequired", stated, err)
		}
		if err := noBasket.Validate(); !errors.Is(err, agent.ErrSubsistenceBasketRequired) {
			t.Errorf("validate, stated %d: err = %v, want ErrSubsistenceBasketRequired", stated, err)
		}
	}
}

func TestSubsistenceBasketValidate(t *testing.T) {
	t.Parallel()
	for _, b := range []agent.SubsistenceBasket{
		{{Name: "", SNLTMinutes: 10}},
		{{Name: "bread", SNLTMinutes: -1}},
		{{Name: "bread", SNLTMinutes: agent.MaxItemSNLTMinutes + 1}},
		{{Name: strings.Repeat("b", agent.MaxItemNameLen+1), SNLTMinutes: 10}},
	} {
		if err := b.Validate(); !errors.Is(err, agent.ErrInvalidSubsistenceBasket) {
			t.Errorf("%+v: err = %v, want ErrInvalidSubsistenceBasket", b, err)
		}
	}
}

// Invariant: WageMinutes >= 0
func TestLabourPowerPurchase_NegativeWage_Invalid(t *testing.T) {
	t.Parallel()
	p := agent.LabourPowerPurchase{
		SellerID:     agent.NewAgentID(),
		BuyerID:      agent.NewAgentID(),
		WageMinutes:  -1,
		ContractDays: 1,
	}
	if err := p.Validate(); err == nil {
		t.Error("negative wage should fail validation")
	}
}

// NewAgentID produces a non-empty 24-char hex string
func TestNewAgentID(t *testing.T) {
	t.Parallel()
	id := agent.NewAgentID()
	if id.IsZero() {
		t.Error("NewAgentID should not produce zero ID")
	}
	if len(string(id)) != 24 {
		t.Errorf("AgentID should be 24 chars, got %d", len(string(id)))
	}
}

// NewPurchaseID produces a non-empty 24-char hex string
func TestNewPurchaseID(t *testing.T) {
	t.Parallel()
	id := agent.NewPurchaseID()
	if id.IsZero() {
		t.Error("NewPurchaseID should not produce zero ID")
	}
	if len(string(id)) != 24 {
		t.Errorf("PurchaseID should be 24 chars, got %d", len(string(id)))
	}
}

// TestCheckFreeLabourer applies the double freedom of Vol. I Ch. 6 §3–§4 as a
// precondition, not only a predicate (issue #526, R-d6bf9e): "free in the
// double sense, that as a free man he can dispose of his labour-power as
// his own commodity, and that on the other hand he has no other commodity
// for sale".
func TestCheckFreeLabourer(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		worker  agent.Worker
		wantErr bool
	}{
		{"Mary, free in both senses", agent.Worker{OwnsLabourPower: true, OwnsCommoditiesToSell: false}, false},
		{"slave: labour-power is the owner's, not his own", agent.Worker{OwnsLabourPower: false, OwnsCommoditiesToSell: false}, true},
		{"independent producer with commodities of his own to sell", agent.Worker{OwnsLabourPower: true, OwnsCommoditiesToSell: true}, true},
		{"neither condition", agent.Worker{OwnsLabourPower: false, OwnsCommoditiesToSell: true}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := agent.CheckFreeLabourer(tc.worker)
			if tc.wantErr && !errors.Is(err, agent.ErrNotFreeLabourer) {
				t.Fatalf("expected ErrNotFreeLabourer, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("free labourer rejected: %v", err)
			}
			if (err == nil) != agent.IsFreeLabourer(tc.worker) {
				t.Fatalf("CheckFreeLabourer and IsFreeLabourer disagree")
			}
		})
	}
}
