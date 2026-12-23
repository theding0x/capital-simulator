package observatory

import (
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

func levers(surplusBP, wage, alphaBP int64) simulation.LeverUpdate {
	return simulation.LeverUpdate{SurplusRateBaseBP: &surplusBP, BaseWagePence: &wage, AccumulationRateBP: &alphaBP}
}

func TestEconomyOpening(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	a := e.assess()
	if a.GeneralRateBP < 1030 || a.GeneralRateBP > 1050 {
		t.Errorf("opening general rate = %d bp, want about 1040", a.GeneralRateBP)
	}
	if oc := a.Readout.OrganicCompositionBP; oc < 88000 || oc > 90000 {
		t.Errorf("opening c/v = %d bp, want about 89000", oc)
	}
	if a.Readout.EmployedCount != 169 || e.abode.WorkerSupply != 211 {
		t.Errorf("employed/supply = %d/%d, want 169/211", a.Readout.EmployedCount, e.abode.WorkerSupply)
	}
	if e.abode.SurplusRateBaseBP < 10700 || e.abode.SurplusRateBaseBP > 10900 {
		t.Errorf("average own rate = %d bp, want about 10800", e.abode.SurplusRateBaseBP)
	}
}

// The total social capital is the sum of the capitals, in every period.
func TestEconomyTotalsAreSumsOfCapitals(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	for period := 0; period <= 60; period++ {
		a := e.assess()
		var c, v, s, profit, advanced int64
		lowest, highest := a.Capitals[0].SurplusRateBP, a.Capitals[0].SurplusRateBP
		for _, k := range a.Capitals {
			c += k.ConstantPence
			v += k.VariablePence
			s += int64(k.SurplusPence)
			profit += k.ProfitPence
			advanced += int64(k.TotalPence)
			lowest, highest = min(lowest, k.SurplusRateBP), max(highest, k.SurplusRateBP)
			if k.ConstantPence+k.VariablePence != int64(k.CostPricePence) {
				t.Fatalf("period %d: %s c+v ≠ cost-price", period, k.ID)
			}
			// S × advance ÷ total advance, and the seeded proportions of M and P
			if share := mulDiv(a.S, int64(k.TotalPence), a.Advanced); abs(k.ProfitPence-share) > 1 {
				t.Fatalf("period %d: %s draws %d, want the average profit %d", period, k.ID, k.ProfitPence, share)
			}
			if m, p := RateBP(int64(k.MoneyPence), int64(k.TotalPence)), RateBP(int64(k.ProductionPence), int64(k.TotalPence)); m < 1990 || m > 2510 || p < 4990 || p > 6010 {
				t.Fatalf("period %d: %s has M, P = %d, %d bp of its total", period, k.ID, m, p)
			}
			if k.MoneyPence+k.ProductionPence+k.CommodityPence != k.TotalPence {
				t.Fatalf("period %d: %s M+P+C ≠ total", period, k.ID)
			}
		}
		r := a.Readout
		if int64(e.abode.ConstantPence) != c || r.TotalVariablePence != v || r.TotalSurplusPence != s {
			t.Fatalf("period %d: abode c/v/s = %d/%d/%d, capitals sum to %d/%d/%d", period,
				e.abode.ConstantPence, r.TotalVariablePence, r.TotalSurplusPence, c, v, s)
		}
		if profit != s {
			t.Fatalf("period %d: Σ profit = %d, Σ s = %d", period, profit, s)
		}
		if r.RateOfExploitationBP != RateBP(s, v) || r.RateOfExploitationBP <= lowest || r.RateOfExploitationBP >= highest {
			t.Fatalf("period %d: average s′ = %d, want Σs÷Σv within (%d, %d)", period, r.RateOfExploitationBP, lowest, highest)
		}
		if r.NecessaryLabourMinutes != 600*10000/(10000+r.RateOfExploitationBP) || r.NecessaryLabourMinutes+r.SurplusLabourMinutes != 600 {
			t.Fatalf("period %d: working day %d + %d", period, r.NecessaryLabourMinutes, r.SurplusLabourMinutes)
		}
		if a.GeneralRateBP != RateBP(s, advanced) {
			t.Fatalf("period %d: general rate = %d, want %d", period, a.GeneralRateBP, RateBP(s, advanced))
		}
		e = e.advance(a)
	}
}

// Accumulated surplus-value yields further surplus-value (#627). With labour
// scarce there is no reserve army, so every rate stays constant.
func TestEconomyAccumulatedSurplusYieldsSurplus(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	e.openingSupply = 1
	e.abode.WorkerSupply = e.supply()
	before := e.assess()
	after := e.advance(before).assess()
	for i := range before.Capitals {
		if before.Capitals[i].SurplusRateBP != after.Capitals[i].SurplusRateBP {
			t.Fatalf("%s: rate moved, so the comparison proves nothing", before.Capitals[i].ID)
		}
	}
	if after.S <= before.S {
		t.Errorf("s = %d after accumulation, want above %d", after.S, before.S)
	}
}

// Vol. III Ch. 13: the rate of profit falls while its mass rises.
func TestEconomyRateFallsMassRises(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	open := e.assess()
	for i := 0; i < 60; i++ {
		e = e.advance(e.assess())
	}
	end := e.assess()
	t.Logf("period 60: p′ %d, S %d, c/v %d, pressure %d", end.GeneralRateBP, end.S, end.Readout.OrganicCompositionBP, end.Readout.ReserveArmyPressureBP)
	if end.GeneralRateBP >= open.GeneralRateBP {
		t.Errorf("rate at period 60 = %d, want below %d", end.GeneralRateBP, open.GeneralRateBP)
	}
	if end.S <= open.S {
		t.Errorf("mass at period 60 = %d, want above %d", end.S, open.S)
	}
	if end.Readout.OrganicCompositionBP <= open.Readout.OrganicCompositionBP {
		t.Error("the organic composition should have risen")
	}
}

// Pins the calibration: displacement 10%, mechanisation 3%, labour supply growing
// with capital, and new capital invested at each capital's own composition.
func TestEconomyCalibration(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	for i := 0; i < 60; i++ {
		e = e.advance(e.assess())
	}
	a := e.assess()
	for _, tc := range []struct {
		name           string
		got, low, high int64
	}{
		{"p′ bp", a.GeneralRateBP, 545, 555},
		{"c/v bp", a.Readout.OrganicCompositionBP, 326000, 333000},
		{"supply", e.abode.WorkerSupply, 3450, 3530},
	} {
		if tc.got < tc.low || tc.got > tc.high {
			t.Errorf("%s at period 60 = %d, want %d to %d", tc.name, tc.got, tc.low, tc.high)
		}
	}
	for i := 0; i < 700; i++ {
		e = e.advance(e.assess())
	}
	if e.abode.WorkerSupply != simulation.LondonWorkingPopulation {
		t.Errorf("supply = %d, want the ceiling %d", e.abode.WorkerSupply, simulation.LondonWorkingPopulation)
	}
}

func TestEconomySimpleReproductionAddsNoCapital(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	zero := int64(0)
	e = e.applyLevers(simulation.LeverUpdate{AccumulationRateBP: &zero})
	open := e.assess()
	for i := 0; i < 10; i++ {
		e = e.advance(e.assess())
	}
	if got := e.assess().Advanced; got != open.Advanced {
		t.Errorf("advanced = %d, want %d", got, open.Advanced)
	}
}

// The lever sets the average; each capital keeps its ratio to it, even after a
// working day with no surplus labour at all.
func TestEconomyWorkingDayLeverKeepsRatios(t *testing.T) {
	t.Parallel()
	e := seedEconomy()
	for i := 0; i < 20; i++ {
		e = e.advance(e.assess())
	}
	zero, double := int64(0), int64(20000)
	e = e.applyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &zero})
	if a := e.assess(); a.S != 0 || a.GeneralRateBP != 0 {
		t.Errorf("s = %d, p′ = %d with no surplus labour, want 0", a.S, a.GeneralRateBP)
	}
	e = e.applyLevers(simulation.LeverUpdate{SurplusRateBaseBP: &double})
	a := e.assess()
	want := double * (10000 + a.Readout.ReserveArmyPressureBP) / 10000
	if got := a.Readout.RateOfExploitationBP; got < want-3 || got > want+3 {
		t.Errorf("average s′ = %d, want %d", got, want)
	}
	byID := map[circulation.IndustrialCapitalID]int64{}
	for _, c := range a.Capitals {
		byID[c.ID] = c.SurplusRateBP
	}
	// matches 170% against tannery 100%
	got := RateBP(byID["5eed000000000000009111"], byID["5eed000000000000009001"])
	if got < 16998 || got > 17002 {
		t.Errorf("ratio of matches to tannery = %d, want 17000", got)
	}
}

func TestEconomyEmptyField(t *testing.T) {
	t.Parallel()
	e := newEconomy(simulation.NewAbodeState(), nil)
	e = e.advance(e.assess())
	a := e.assess()
	if a.S != 0 || a.GeneralRateBP != 0 || a.Readout.TotalVariablePence != 0 {
		t.Errorf("empty field yields s=%d p′=%d v=%d, want zeros", a.S, a.GeneralRateBP, a.Readout.TotalVariablePence)
	}
}

func TestEconomyLongRunStaysInRange(t *testing.T) {
	t.Parallel()
	cases := map[string]*simulation.LeverUpdate{
		"as seeded": nil,
		"extreme":   ptr(levers(100000, 1_000_000_000, 10000)),
		"cheap":     ptr(levers(100000, 1, 10000)),
	}
	for name, u := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := seedEconomy()
			if u != nil {
				e = e.applyLevers(*u)
			}
			for period := 0; period < 10000; period++ {
				a := e.assess()
				r := a.Readout
				if a.C < 0 || a.V <= 0 || a.S < 0 || a.Advanced <= 0 || a.Advanced > maxAdvancedPence ||
					a.GeneralRateBP < 0 || r.EmployedCount < 0 || r.ReserveArmyCount < 0 || r.SurplusLabourMinutes < 0 {
					t.Fatalf("period %d out of range: %+v", period, r)
				}
				e = e.advance(a)
			}
			a := e.assess()
			t.Logf("p′ %d, advanced %d, c/v %d, pressure %d", a.GeneralRateBP, a.Advanced, a.Readout.OrganicCompositionBP, a.Readout.ReserveArmyPressureBP)
		})
	}
}

func ptr[T any](v T) *T { return &v }
