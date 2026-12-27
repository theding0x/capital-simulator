package tendency

import (
	"errors"
	"testing"
)

func TestDeriveCrisisSignal(t *testing.T) {
	t.Parallel()
	over := func(x, r int64) *Overproduction { return &Overproduction{ExcessCommodityValue: x, RealisableValue: r} }
	// Ch. 15 §III: a capital of 1,000 yielding 100 is increased to 1,500 and
	// still yields 100: the additional 500 yields nothing.
	absolute := &Overaccumulation{ExcessCapital: 500, AverageProfitRate: 1000, ActualProfitRate: 0}
	cases := []struct {
		name            string
		op              *Overproduction
		oa              *Overaccumulation
		kind            CrisisSignalKind
		excess, unsold  int64
		writedownAmount int64
	}{
		{"nothing given", nil, nil, SignalNone, 0, 0, 0},
		{"all realised", over(100, 100), nil, SignalNone, 0, 0, 0},
		{"unsold commodities", over(50000, 40000), nil, SignalRealisationFailure, 0, 10000, 10000},
		{"no excess capital", nil, &Overaccumulation{AverageProfitRate: 1000}, SignalNone, 0, 0, 0},
		{"excess at the average rate", nil, &Overaccumulation{ExcessCapital: 500, AverageProfitRate: 1000, ActualProfitRate: 1000}, SignalNone, 0, 0, 0},
		{"excess below the average rate", nil, &Overaccumulation{ExcessCapital: 500, AverageProfitRate: 1000, ActualProfitRate: 600}, SignalRelativeOveraccumulation, 500, 0, 500},
		{"absolute", nil, absolute, SignalAbsoluteOveraccumulation, 500, 0, 500},
		// Over-production of capital includes over-production of commodities:
		// the two are not added, the larger is written off.
		{"both", over(900, 100), absolute, SignalAbsoluteOveraccumulation, 500, 800, 800},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := DeriveCrisisSignal(tc.op, tc.oa)
			if err != nil {
				t.Fatal(err)
			}
			want := CrisisSignal{Kind: tc.kind, UnrealisedValue: tc.unsold, ExcessCapital: tc.excess}
			if got != want || got.Depreciated() != tc.writedownAmount {
				t.Fatalf("got %+v depreciated %d", got, got.Depreciated())
			}
		})
	}
}

func TestNewCrisisFromContradiction(t *testing.T) {
	t.Parallel()
	signal, err := DeriveCrisisSignal(nil, &Overaccumulation{ExcessCapital: 500, AverageProfitRate: 1000})
	if err != nil {
		t.Fatal(err)
	}
	// Illustrative composition of the 1,500: 1,200c + 300v, s = 100.
	got, err := NewCrisisFromSignal(signal, 1200, 300, 100)
	if err != nil {
		t.Fatal(err)
	}
	if got.ConstantCapitalWritedown != 42 || got.PreCrisisProfitRate != 667 || got.PostCrisisProfitRate != 1004 {
		t.Fatalf("got %+v", got)
	}
	if got.Signal != SignalAbsoluteOveraccumulation || got.ExcessCapital != 500 {
		t.Fatalf("got %+v", got)
	}
}

func TestNewCrisisFromSignalBounds(t *testing.T) {
	t.Parallel()
	signal := func(n int64) CrisisSignal { return CrisisSignal{Kind: SignalRealisationFailure, UnrealisedValue: n} }
	for _, tc := range []struct{ amount, c, want int64 }{
		{1, 1000, 1},    // rounds to 0, raised to the least writedown
		{1000, 100, 99}, // more than c, capped
		{1 << 62, 1 << 62, 99},
	} {
		got, err := NewCrisisFromSignal(signal(tc.amount), tc.c, 20, 10)
		if err != nil || got.ConstantCapitalWritedown != tc.want {
			t.Errorf("%+v: w=%d err=%v", tc, got.ConstantCapitalWritedown, err)
		}
	}
	if _, err := NewCrisisFromSignal(CrisisSignal{}, 80, 20, 10); !errors.Is(err, ErrNoCrisisSignal) {
		t.Errorf("no signal: %v", err)
	}
	if _, err := NewCrisisFromSignal(signal(5), 0, 20, 10); !errors.Is(err, ErrNoConstantCapital) {
		t.Errorf("no c: %v", err)
	}
}
