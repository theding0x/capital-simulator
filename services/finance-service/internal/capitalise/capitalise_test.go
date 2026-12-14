package capitalise_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/capitalise"
)

func TestCapitalise_MarxConsol(t *testing.T) {
	t.Parallel()
	// Vol. III Ch. 25: a revenue of £5 at 5% capitalises to £100.
	got, err := capitalise.Capitalise(500, 500)
	if err != nil || got != 10000 {
		t.Fatalf("got %d, %v; want 10000, nil", got, err)
	}
}

func TestCapitalise_HalfwayTieRoundsUp(t *testing.T) {
	t.Parallel()
	// 1 x 10000 / 800 = 12.5; a floor division gives 12.
	got, err := capitalise.Capitalise(1, 800)
	if err != nil || got != 13 {
		t.Fatalf("got %d, %v; want 13, nil", got, err)
	}
}

func TestCapitalise_RejectsNonPositiveRate(t *testing.T) {
	t.Parallel()
	for _, r := range []int64{0, -1} {
		if _, err := capitalise.Capitalise(500, r); !errors.Is(err, capitalise.ErrNonPositiveRate) {
			t.Errorf("rate %d: err = %v, want ErrNonPositiveRate", r, err)
		}
	}
}

func TestCapitalise_RejectsNegativeIncome(t *testing.T) {
	t.Parallel()
	if _, err := capitalise.Capitalise(-1, 500); !errors.Is(err, capitalise.ErrNegativeIncome) {
		t.Errorf("err = %v, want ErrNegativeIncome", err)
	}
}

func TestCapitalise_Overflow(t *testing.T) {
	t.Parallel()
	income := int64(math.MaxInt64/capitalise.BasisPoints) + 1
	if _, err := capitalise.Capitalise(income, 500); !errors.Is(err, capitalise.ErrOverflow) {
		t.Errorf("err = %v, want ErrOverflow", err)
	}
}

func TestRoundHalfUp_Table(t *testing.T) {
	t.Parallel()
	cases := []struct{ n, d, want int64 }{
		{0, 3, 0}, {1, 3, 0}, {2, 3, 1}, {5, 2, 3}, {4, 2, 2}, {10000, 300, 33}, {125, 10, 13},
	}
	for _, c := range cases {
		if got := capitalise.RoundHalfUp(c.n, c.d); got != c.want {
			t.Errorf("RoundHalfUp(%d,%d) = %d, want %d", c.n, c.d, got, c.want)
		}
	}
}
