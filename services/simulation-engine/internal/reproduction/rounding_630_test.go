package reproduction

import (
	"errors"
	"testing"
)

// s' comes from pkg/surplusrate, rounded half up: 2/3 is 6667 bps, not 6666
// (#630, R-3080be).
func TestComputeNextPeriodCapital_SurplusRateRoundsHalfUp(t *testing.T) {
	t.Parallel()
	dept := DepartmentalCapital{ConstantPence: 30_000, VariablePence: 30_000, SurplusPence: 20_000}
	got := ComputeNextPeriodCapital(dept, Reinvestment{})
	if got.SurplusPence != 20_001 {
		t.Fatalf("surplus = %d, want 30,000 x 6667 bps = 20,001", got.SurplusPence)
	}
}

// Year 1 of the first illustration: I grows by 600/6,000 and II by 200/3,000,
// 1000 and 667 bps (#630, R-5e8c04).
func TestComputeGrowthLead_FirstIllustrationRoundsHalfUp(t *testing.T) {
	t.Parallel()
	s := illustration(4000, 1000, 1500, 750)
	y, err := AdvanceExtendedYear(s)
	if err != nil {
		t.Fatal(err)
	}
	gl := ComputeGrowthLead(s, y.Next)
	if gl.DeptIGrowthBps != 1000 || gl.DeptIIGrowthBps != 667 {
		t.Fatalf("growth = %d and %d bps, want 1000 and 667", gl.DeptIGrowthBps, gl.DeptIIGrowthBps)
	}
	if got := ComputeCompositionBps(DepartmentalCapital{ConstantPence: 2, VariablePence: 3}); got != 6667 {
		t.Fatalf("composition 2 : 3 = %d bps, want 6667", got)
	}
}

// Marx's five years: the capital rises from 5,500c + 1,750v to 8,784c +
// 2,782v; in whole pounds the fifth year is within £1 (#630, R-43cbf0).
func TestProjectExtendedYears_FirstIllustration(t *testing.T) {
	t.Parallel()
	initial := illustration(4000, 1000, 1500, 750)
	initial.Period = "Year I"
	years, err := ProjectExtendedYears(initial, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(years) != 5 {
		t.Fatalf("got %d years, want 5", len(years))
	}
	want := [5][2]int64{{6000, 1900}, {6600, 2090}, {7260, 2300}, {7986, 2530}, {8785, 2783}}
	seen := map[ExtendedReproductionSchemeID]bool{initial.ID: true}
	for i, y := range years {
		s := y.Next
		c := s.DepartmentI.ConstantPence + s.DepartmentII.ConstantPence
		v := s.DepartmentI.VariablePence + s.DepartmentII.VariablePence
		if c != want[i][0] || v != want[i][1] || !s.IsBalanced || s.TickCount != int64(i+1) {
			t.Errorf("year %d: %dc + %dv balanced=%v tick=%d, want %dc + %dv", i+1, c, v, s.IsBalanced, s.TickCount, want[i][0], want[i][1])
		}
		if seen[s.ID] || s.DepartmentI.ID == initial.DepartmentI.ID || y.ReinvestmentI.SchemeID != s.ID || y.ReinvestmentII.SchemeID != s.ID {
			t.Errorf("year %d: not a new scheme of its own: %+v", i+1, s)
		}
		seen[s.ID] = true
	}
	if initial.DepartmentI.ConstantPence != 4000 || initial.TickCount != 0 {
		t.Errorf("initial scheme was changed: %+v", initial)
	}
}

func TestProjectExtendedYears_RefusesLength(t *testing.T) {
	t.Parallel()
	for _, n := range []int64{0, -1, MaxProjectionYears + 1} {
		if _, err := ProjectExtendedYears(illustration(4000, 1000, 1500, 750), n); !errors.Is(err, ErrProjectionLength) {
			t.Errorf("length %d: err = %v, want ErrProjectionLength", n, err)
		}
	}
}
