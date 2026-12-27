package store_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	repro "github.com/theding0x/capital-simulator/services/simulation-engine/internal/reproduction"
)

// The rows of 00175 are what the domain reckons for the five years of Marx's
// first illustration (#630, R-43cbf0).
func TestSeed00175MatchesProjection(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("migrations/00175_v2_ch21_seed_five_years.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")

	dept := func(d repro.CapitalDepartment, c, v int64) *repro.DepartmentalCapital {
		return &repro.DepartmentalCapital{Department: d, ConstantPence: c, VariablePence: v, SurplusPence: v, TotalPence: c + 2*v}
	}
	prev := repro.ExtendedReproductionScheme{
		AccumulationRateIBps: 5000,
		DepartmentI:          dept(repro.DepartmentI, 4000, 1000),
		DepartmentII:         dept(repro.DepartmentII, 1500, 750),
	}
	years, err := repro.ProjectExtendedYears(prev, 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, y := range years {
		s := y.Next
		want := []string{fmt.Sprintf("'%s', 5000, %d, 1, %d,", s.Period, s.AccumulationRateIIBps, s.TickCount)}
		for _, d := range []*repro.DepartmentalCapital{s.DepartmentI, s.DepartmentII} {
			want = append(want, fmt.Sprintf("'%s', %d, %d, %d, %d, 10000,", d.Department, d.ConstantPence, d.VariablePence, d.SurplusPence, d.TotalPence))
		}
		for _, r := range []repro.Reinvestment{y.ReinvestmentI, y.ReinvestmentII} {
			want = append(want, fmt.Sprintf("'%s', %d, %d, %d, %d,", r.Department, r.DeltaConstantPence, r.DeltaVariablePence, r.ConsumedSurplusPence, r.CycleNumber))
		}
		gl := repro.ComputeGrowthLead(prev, s)
		lead := 0
		if gl.LeadConfirmed {
			lead = 1
		}
		want = append(want,
			fmt.Sprintf("%d, %d, %d, %d, CURRENT", s.TickCount,
				repro.ComputeCompositionBps(*s.DepartmentI), repro.ComputeCompositionBps(*s.DepartmentII),
				repro.ComputeSocialCompositionBps(s.DepartmentI, s.DepartmentII)),
			fmt.Sprintf("%d, %d, %d, %d, CURRENT", s.TickCount, gl.DeptIGrowthBps, gl.DeptIIGrowthBps, lead))
		for _, w := range want {
			if !strings.Contains(up, w) {
				t.Errorf("year %d: 00175 has no row with %q", s.TickCount, w)
			}
		}
		prev = s
	}
}
