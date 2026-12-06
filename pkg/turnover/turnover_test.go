package turnover

import (
	"errors"
	"testing"
	"time"
)

// Ch. 16: "a year of 50 weeks". Capital A turns over in 5 weeks (n = 10),
// capital B in 50 (n = 1).
func TestNumberBP_MarxYear(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		weeks, wantBP int64
	}{{5, 100_000}, {50, 10_000}, {1, 500_000}} {
		got, err := NumberBP(MarxYear, tc.weeks*MinutesPerWeek)
		if err != nil || got != tc.wantBP {
			t.Errorf("%d weeks: got %d, %v; want %d", tc.weeks, got, err, tc.wantBP)
		}
	}
}

// Ch. 16's locomotive works: 12 weeks of 50, n = 4 1/6 = 41,666.67 bp, which
// rounds half-up to 41,667 (the seeded value), not down to 41,666.
func TestNumberBP_RoundsHalfUp(t *testing.T) {
	t.Parallel()
	got, err := NumberBP(MarxYear, 12*MinutesPerWeek)
	if err != nil || got != 41_667 {
		t.Errorf("got %d, %v; want 41667", got, err)
	}
}

// Ch. 7 measures against the calendar year: a turnover of one 365-day year is n = 1.
func TestNumberBP_CalendarYear(t *testing.T) {
	t.Parallel()
	got, err := NumberBP(CalendarYear, 525_600)
	if err != nil || got != 10_000 {
		t.Errorf("got %d, %v; want 10000", got, err)
	}
}

func TestNumberBP_Refusals(t *testing.T) {
	t.Parallel()
	if _, err := NumberBP(MarxYear, 0); !errors.Is(err, ErrNonPositiveTurnoverTime) {
		t.Errorf("zero turnover time: err = %v", err)
	}
	if _, err := NumberBP(Year(123), 10); !errors.Is(err, ErrUnknownYear) {
		t.Errorf("unnamed year: err = %v", err)
	}
	if _, err := NumberBP(MarxYear, MaxTurnoverMinutes+1); !errors.Is(err, ErrNonPositiveTurnoverTime) {
		t.Errorf("too long: err = %v", err)
	}
}

func TestYear_Parse(t *testing.T) {
	t.Parallel()
	for in, want := range map[int64]Year{504_000: MarxYear, 525_600: CalendarYear} {
		got, err := ParseYear(in)
		if err != nil || got != want {
			t.Errorf("ParseYear(%d) = %v, %v", in, got, err)
		}
	}
	if _, err := ParseYear(500_000); !errors.Is(err, ErrUnknownYear) {
		t.Errorf("unnamed year accepted: %v", err)
	}
}

// Manchester's 8 1/2 turnovers (Vol. III Ch. 4): 85 tenths = 85,000 bp.
func TestTenthsAndBasisPoints(t *testing.T) {
	t.Parallel()
	if got := TenthsToBP(85); got != 85_000 {
		t.Errorf("TenthsToBP(85) = %d", got)
	}
	if got := BPToTenths(85_000); got != 85 {
		t.Errorf("BPToTenths(85000) = %d", got)
	}
	// 4 1/6 turnovers: 41,667 bp is 41.667 tenths, rounding half-up to 42.
	if got := BPToTenths(41_667); got != 42 {
		t.Errorf("BPToTenths(41667) = %d, want 42", got)
	}
	if got := BPToTenths(500); got != 1 {
		t.Errorf("half a tenth should round up: got %d", got)
	}
}

// market-service measures spans in nanoseconds, simulation-engine in whole
// minutes: the conversion rounds to the nearest minute.
func TestMinutesFromNanos(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		d    time.Duration
		want int64
	}{
		{0, 0},
		{29 * time.Second, 0},
		{30 * time.Second, 1},
		{4 * 30 * 24 * time.Hour, 172_800}, // Marx's four months to India
	} {
		if got := MinutesFromNanos(int64(tc.d)); got != tc.want {
			t.Errorf("MinutesFromNanos(%v) = %d, want %d", tc.d, got, tc.want)
		}
	}
	if got := MinutesFromNanos(-int64(time.Minute)); got != 0 {
		t.Errorf("negative span = %d, want 0", got)
	}
}
