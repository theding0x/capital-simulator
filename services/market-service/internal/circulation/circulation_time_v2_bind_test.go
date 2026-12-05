package circulation

import (
	"errors"
	"math"
	"testing"
	"time"
)

// England–India, 1850: the selling phase opens on 1 January 1850 and the
// return arrives a year later. 365 days = 525 600 minutes (#526, R-9a6534).
func englandIndia1850Selling(closed bool) SellingPhase {
	opened := time.Date(1850, 1, 1, 0, 0, 0, 0, time.UTC)
	sp := SellingPhase{ID: "5eed000000000000001411", TurnoverTimeID: "tt", OpenedAt: opened}
	if closed {
		c := opened.AddDate(1, 0, 0)
		sp.ClosedAt = &c
	}
	return sp
}

func TestPhaseMinutes_RoundsToNearestMinute(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		elapsed time.Duration
		want    int64
	}{
		{"zero", 0, 0},
		{"exact year", 365 * 24 * time.Hour, 525600},
		{"29s rounds down", time.Minute + 29*time.Second, 1},
		{"30s rounds up", time.Minute + 30*time.Second, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			opened := time.Date(1850, 1, 1, 0, 0, 0, 0, time.UTC)
			if got := PhaseMinutes(opened, opened.Add(c.elapsed)); got != c.want {
				t.Fatalf("PhaseMinutes(%v) = %d, want %d", c.elapsed, got, c.want)
			}
		})
	}
}

func TestPhaseMinutes_LongSpanDoesNotWrap(t *testing.T) {
	t.Parallel()
	// A phase opened in the year 1000 and closed in 1850 exceeds the ~292
	// years a time.Duration can hold; the minutes must stay positive.
	opened := time.Date(1000, 1, 1, 0, 0, 0, 0, time.UTC)
	closed := time.Date(1850, 1, 1, 0, 0, 0, 0, time.UTC)
	want := (closed.Unix() - opened.Unix()) / 60
	if got := PhaseMinutes(opened, closed); got != want {
		t.Fatalf("PhaseMinutes = %d, want %d", got, want)
	}
}

func TestValidateSubSpans_NegativeSpanRefused(t *testing.T) {
	t.Parallel()
	// -100 + 100 + 0 + 0 sums to the zero total but is no decomposition.
	s := SellingPhaseDetailed{BuyerSearchMinutes: -100, BargainingMinutes: 100}
	if err := s.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
		t.Fatalf("selling: expected ErrSubSpanMismatch, got %v", err)
	}
	b := BuyingPhaseDetailed{SupplierSearchMinutes: -100, OrderProcessingMinutes: 100}
	if err := b.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
		t.Fatalf("buying: expected ErrSubSpanMismatch, got %v", err)
	}
}

func TestSellingPhaseDetailed_BindToPhase(t *testing.T) {
	t.Parallel()

	t.Run("total derived from the closed phase when omitted", func(t *testing.T) {
		t.Parallel()
		var d SellingPhaseDetailed
		if err := d.BindToPhase(englandIndia1850Selling(true), 0); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.TotalMinutes != 525600 {
			t.Fatalf("TotalMinutes = %d, want 525600", d.TotalMinutes)
		}
	})

	t.Run("an agreeing total is accepted", func(t *testing.T) {
		t.Parallel()
		var d SellingPhaseDetailed
		if err := d.BindToPhase(englandIndia1850Selling(true), 525600); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("a disagreeing total is refused", func(t *testing.T) {
		t.Parallel()
		var d SellingPhaseDetailed
		err := d.BindToPhase(englandIndia1850Selling(true), 43200)
		if !errors.Is(err, ErrTotalDisagreesWithPhase) {
			t.Fatalf("expected ErrTotalDisagreesWithPhase, got %v", err)
		}
	})

	t.Run("an open phase has no duration yet", func(t *testing.T) {
		t.Parallel()
		var d SellingPhaseDetailed
		err := d.BindToPhase(englandIndia1850Selling(false), 0)
		if !errors.Is(err, ErrPhaseNotClosed) {
			t.Fatalf("expected ErrPhaseNotClosed, got %v", err)
		}
	})

	t.Run("a phase closed before it opened is refused", func(t *testing.T) {
		t.Parallel()
		sp := englandIndia1850Selling(false)
		before := sp.OpenedAt.Add(-time.Hour)
		sp.ClosedAt = &before
		var d SellingPhaseDetailed
		if err := d.BindToPhase(sp, 0); !errors.Is(err, ErrNegativeDuration) {
			t.Fatalf("expected ErrNegativeDuration, got %v", err)
		}
	})
}

func TestBuyingPhaseDetailed_BindToPhase(t *testing.T) {
	t.Parallel()
	opened := time.Date(1870, 6, 1, 0, 0, 0, 0, time.UTC)
	closed := opened.AddDate(0, 0, 30) // 30 days = 43 200 minutes

	t.Run("total derived from the closed phase", func(t *testing.T) {
		t.Parallel()
		var d BuyingPhaseDetailed
		if err := d.BindToPhase(BuyingPhase{OpenedAt: opened, ClosedAt: &closed}, 0); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.TotalMinutes != 43200 {
			t.Fatalf("TotalMinutes = %d, want 43200", d.TotalMinutes)
		}
	})

	t.Run("a disagreeing total is refused", func(t *testing.T) {
		t.Parallel()
		var d BuyingPhaseDetailed
		err := d.BindToPhase(BuyingPhase{OpenedAt: opened, ClosedAt: &closed}, 1)
		if !errors.Is(err, ErrTotalDisagreesWithPhase) {
			t.Fatalf("expected ErrTotalDisagreesWithPhase, got %v", err)
		}
	})

	t.Run("an open phase has no duration yet", func(t *testing.T) {
		t.Parallel()
		var d BuyingPhaseDetailed
		err := d.BindToPhase(BuyingPhase{OpenedAt: opened}, 0)
		if !errors.Is(err, ErrPhaseNotClosed) {
			t.Fatalf("expected ErrPhaseNotClosed, got %v", err)
		}
	})
}

func TestValidateSubSpans_WrapAroundRefused(t *testing.T) {
	t.Parallel()
	// MaxInt64 + MaxInt64 + (T+2) wraps to T; each span must be <= T.
	const total = 172800
	s := SellingPhaseDetailed{
		TransitMinutes:     math.MaxInt64,
		BuyerSearchMinutes: math.MaxInt64,
		BargainingMinutes:  total + 2,
		TotalMinutes:       total,
	}
	if err := s.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
		t.Fatalf("selling: expected ErrSubSpanMismatch, got %v", err)
	}
	b := BuyingPhaseDetailed{
		TransitMinutes:         math.MaxInt64,
		SupplierSearchMinutes:  math.MaxInt64,
		OrderProcessingMinutes: total + 2,
		TotalMinutes:           total,
	}
	if err := b.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
		t.Fatalf("buying: expected ErrSubSpanMismatch, got %v", err)
	}
}
