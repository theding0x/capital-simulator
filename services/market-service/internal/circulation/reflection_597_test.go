package circulation

import (
	"errors"
	"testing"
)

// R-2d306e: the penalty follows from the turnover's circulation time. "A
// capital's time of circulation therefore limits, generally speaking, its
// time of production" (Ch. 5). Four months out and four back against eight
// months of production halve the annual rate.
func TestDeriveAnnualSurplusPenalty(t *testing.T) {
	t.Parallel()
	const day = int64(86_400_000_000_000)
	got, err := DeriveAnnualSurplusPenalty("5eed000000000000001414", "1850", 240*day, 240*day)
	if err != nil {
		t.Fatal(err)
	}
	if got.IdealAnnualRateBasisPoints != 10000 || got.ActualAnnualRateBasisPoints != 5000 || got.PenaltyBasisPoints != 5000 {
		t.Errorf("got %+v", got)
	}
	zero, err := DeriveAnnualSurplusPenalty("x", "p", day, 0)
	if err != nil || zero.PenaltyBasisPoints != 0 {
		t.Errorf("no circulation: %+v, %v", zero, err)
	}
	if _, err := DeriveAnnualSurplusPenalty("x", "p", 0, day); !errors.Is(err, ErrNoProductionTime) {
		t.Errorf("no production: %v", err)
	}
}
