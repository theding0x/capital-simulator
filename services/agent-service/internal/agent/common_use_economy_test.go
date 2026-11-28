package agent_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// Capital Vol. I, Ch. 13, §1: "A room where twenty weavers work at twenty looms
// must be larger than the room of a single weaver with two assistants. But it
// costs less labour to build one workshop for twenty persons than to build ten
// to accommodate two weavers each."
//
// Marx gives the counts, not the labour costs, so these minutes are
// ILLUSTRATIVE: a workshop for two costs 7,200, so ten cost 72,000, while the
// one for twenty costs 36,000.
var (
	weaversApart    = agent.Workplace{Workers: 2, MeansValue: 7_200}
	weaversTogether = agent.Workplace{Workers: 20, MeansValue: 36_000}
)

func TestCommonUseEconomy_Ch13WeaversOneWorkshopForTwentyAgainstTenForTwo(t *testing.T) {
	t.Parallel()
	got, err := agent.CommonUseEconomy(weaversApart, 10, weaversTogether)
	if err != nil {
		t.Fatalf("CommonUseEconomy: %v", err)
	}
	want := agent.CommonUseSaving{
		IsolatedTotal:     72_000,
		CommonTotal:       36_000,
		Saving:            36_000,
		IsolatedPerWorker: 3_600,
		CommonPerWorker:   1_800,
		FallPerWorker:     1_800,
		FallBasisPoints:   5_000,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The fixture has Marx's shape: the one big workshop is "absolutely greater"
// than a single small one, yet "does not increase in direct proportion" (it
// costs less than ten).
func TestCommonUseEconomy_Ch13FixtureHasMarxsShape(t *testing.T) {
	t.Parallel()
	if weaversTogether.MeansValue <= weaversApart.MeansValue {
		t.Errorf("the workshop for twenty (%d) should cost more than one for two (%d)", weaversTogether.MeansValue, weaversApart.MeansValue)
	}
	if weaversTogether.MeansValue >= 10*weaversApart.MeansValue {
		t.Errorf("the workshop for twenty (%d) should cost less than ten for two (%d)", weaversTogether.MeansValue, 10*weaversApart.MeansValue)
	}
}

// The saving is the difference of the two outlays and every figure is derived
// from those alone (the function has no input for what the workers produce), so
// it is a fall in constant capital and nothing else. The per-worker share falls
// too, even after rounding.
func TestCommonUseEconomy_Invariants(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		isolated agent.Workplace
		count    int
		common   agent.Workplace
	}{
		{"weavers", weaversApart, 10, weaversTogether},
		{"five pairs in one room", agent.Workplace{Workers: 2, MeansValue: 1_000}, 5, agent.Workplace{Workers: 10, MeansValue: 3_500}},
		{"two lone weavers", agent.Workplace{Workers: 1, MeansValue: 600}, 2, agent.Workplace{Workers: 2, MeansValue: 599}},
		{"a single isolated workplace made cheaper", agent.Workplace{Workers: 12, MeansValue: 2_400}, 1, agent.Workplace{Workers: 12, MeansValue: 1_200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := agent.CommonUseEconomy(tc.isolated, tc.count, tc.common)
			if err != nil {
				t.Fatalf("CommonUseEconomy: %v", err)
			}
			if got.IsolatedTotal != agent.LabourMinutes(tc.count)*tc.isolated.MeansValue || got.CommonTotal != tc.common.MeansValue {
				t.Errorf("totals = %d and %d, want %d and %d", got.IsolatedTotal, got.CommonTotal,
					agent.LabourMinutes(tc.count)*tc.isolated.MeansValue, tc.common.MeansValue)
			}
			if got.Saving != got.IsolatedTotal-got.CommonTotal || got.Saving <= 0 {
				t.Errorf("saving = %d, want isolated - common = %d and positive", got.Saving, got.IsolatedTotal-got.CommonTotal)
			}
			if got.CommonPerWorker >= got.IsolatedPerWorker {
				t.Errorf("common per worker %d should be below isolated per worker %d", got.CommonPerWorker, got.IsolatedPerWorker)
			}
			if got.FallPerWorker != got.IsolatedPerWorker-got.CommonPerWorker {
				t.Errorf("fall per worker %d != %d - %d", got.FallPerWorker, got.IsolatedPerWorker, got.CommonPerWorker)
			}
			if got.FallBasisPoints <= 0 || got.FallBasisPoints >= 10_000 {
				t.Errorf("fall = %d bp, want strictly between 0 and 10,000", got.FallBasisPoints)
			}
		})
	}
}

// Shares and the fall are rounded half-up, never truncated; the totals stay exact.
func TestCommonUseEconomy_SharesAndFallRoundHalfUp(t *testing.T) {
	t.Parallel()
	// 5 over 2 workers is 2.5 a head, so 3; 4 over 2 is 2. The saving is 1 of 5,
	// which is 2000 bp.
	got, err := agent.CommonUseEconomy(agent.Workplace{Workers: 2, MeansValue: 5}, 1, agent.Workplace{Workers: 2, MeansValue: 4})
	if err != nil {
		t.Fatalf("CommonUseEconomy: %v", err)
	}
	if got.IsolatedPerWorker != 3 || got.CommonPerWorker != 2 || got.FallPerWorker != 1 || got.FallBasisPoints != 2_000 {
		t.Errorf("got %+v, want per worker 3 and 2, fall 1, 2000 bp", got)
	}

	// A third of the outlay saved is 3333.33 bp, which rounds down; two thirds is
	// 6666.67, which rounds up.
	for _, tc := range []struct {
		common agent.LabourMinutes
		want   int64
	}{{2, 3_333}, {1, 6_667}} {
		g, err := agent.CommonUseEconomy(agent.Workplace{Workers: 1, MeansValue: 3}, 1, agent.Workplace{Workers: 1, MeansValue: tc.common})
		if err != nil {
			t.Fatalf("common %d: %v", tc.common, err)
		}
		if g.FallBasisPoints != tc.want {
			t.Errorf("common %d: fall = %d bp, want %d", tc.common, g.FallBasisPoints, tc.want)
		}
	}

	// The shares are display roundings: 10/3 and 17/6 both come to 3 a head, so
	// no fall shows per worker even though 3 of 20 is saved in total.
	g, err := agent.CommonUseEconomy(agent.Workplace{Workers: 3, MeansValue: 10}, 2, agent.Workplace{Workers: 6, MeansValue: 17})
	if err != nil {
		t.Fatalf("CommonUseEconomy: %v", err)
	}
	if g.Saving != 3 || g.FallPerWorker != 0 || g.FallBasisPoints != 1_500 {
		t.Errorf("got %+v, want saving 3, fall per worker 0, 1500 bp", g)
	}
}

func TestCommonUseEconomy_Rejects(t *testing.T) {
	t.Parallel()
	small := agent.Workplace{Workers: 2, MeansValue: 100}
	big := agent.Workplace{Workers: 20, MeansValue: 500}
	for _, tc := range []struct {
		name     string
		isolated agent.Workplace
		count    int
		common   agent.Workplace
		want     error
	}{
		{"no isolated workplaces", small, 0, big, agent.ErrWorkplaceInvalid},
		{"negative count", small, -1, big, agent.ErrWorkplaceInvalid},
		{"isolated workplace with no workers", agent.Workplace{Workers: 0, MeansValue: 100}, 10, big, agent.ErrWorkplaceInvalid},
		{"common workplace with no workers", small, 10, agent.Workplace{Workers: 0, MeansValue: 500}, agent.ErrWorkplaceInvalid},
		{"isolated workplace worth nothing", agent.Workplace{Workers: 2, MeansValue: 0}, 10, big, agent.ErrWorkplaceInvalid},
		{"common workplace worth nothing", small, 10, agent.Workplace{Workers: 20, MeansValue: 0}, agent.ErrWorkplaceInvalid},
		{"negative value", agent.Workplace{Workers: 2, MeansValue: -100}, 10, big, agent.ErrWorkplaceInvalid},
		{"not the same labourers", small, 10, agent.Workplace{Workers: 19, MeansValue: 500}, agent.ErrWorkerCountMismatch},
		{"common use costs the same", small, 10, agent.Workplace{Workers: 20, MeansValue: 1_000}, agent.ErrNoEconomy},
		{"common use costs more", small, 10, agent.Workplace{Workers: 20, MeansValue: 1_500}, agent.ErrNoEconomy},
		{"total of the isolated outlays overflows",
			agent.Workplace{Workers: 1, MeansValue: math.MaxInt64/2 + 1}, 2, agent.Workplace{Workers: 2, MeansValue: 1}, agent.ErrEconomyOverflow},
		{"saving too large to scale to basis points",
			agent.Workplace{Workers: 1, MeansValue: 1_000_000_000_000_000}, 1, agent.Workplace{Workers: 1, MeansValue: 1}, agent.ErrEconomyOverflow},
		// 5 x 2^62 wraps to 2^62 in int64, which a careless product would take for
		// a match with the common workplace's 2^62 workers.
		{"worker product wraps round to a match",
			agent.Workplace{Workers: 1 << 62, MeansValue: 10}, 5, agent.Workplace{Workers: 1 << 62, MeansValue: 1}, agent.ErrWorkerCountMismatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := agent.CommonUseEconomy(tc.isolated, tc.count, tc.common); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// The basis-point scaling multiplies the saving by 10,000, so the largest saving
// it accepts is MaxInt64/10,000: exactly that passes, one more overflows.
func TestCommonUseEconomy_ScalingGuardIsExactAtTheBoundary(t *testing.T) {
	t.Parallel()
	limit := agent.LabourMinutes(math.MaxInt64 / 10_000)
	one := agent.Workplace{Workers: 1, MeansValue: 1}
	if _, err := agent.CommonUseEconomy(agent.Workplace{Workers: 1, MeansValue: limit + 1}, 1, one); err != nil {
		t.Errorf("a saving of MaxInt64/10000 should be accepted: %v", err)
	}
	if _, err := agent.CommonUseEconomy(agent.Workplace{Workers: 1, MeansValue: limit + 2}, 1, one); !errors.Is(err, agent.ErrEconomyOverflow) {
		t.Errorf("a saving of MaxInt64/10000 + 1: err = %v, want ErrEconomyOverflow", err)
	}
}

// Outlays at the very top of int64 must not wrap the half-up rounding. A
// rounding helper that adds half the divisor to the numerator, (num + den/2) /
// den, overflows here and returns negative shares with no error; the real one
// gives 3,074,457,345,618,258,602 a head on both sides.
func TestCommonUseEconomy_RoundingCannotWrapAtTheInt64Limit(t *testing.T) {
	t.Parallel()
	got, err := agent.CommonUseEconomy(
		agent.Workplace{Workers: 3, MeansValue: math.MaxInt64}, 1,
		agent.Workplace{Workers: 3, MeansValue: math.MaxInt64 - 1})
	if err != nil {
		t.Fatalf("CommonUseEconomy: %v", err)
	}
	const share = 3_074_457_345_618_258_602
	if got.IsolatedPerWorker != share || got.CommonPerWorker != share || got.FallPerWorker != 0 {
		t.Errorf("per worker = %d and %d, fall %d; want %d on both sides and 0", got.IsolatedPerWorker, got.CommonPerWorker, got.FallPerWorker, int64(share))
	}
	if got.Saving != 1 || got.FallBasisPoints != 0 {
		t.Errorf("saving %d, %d bp; want 1 and 0", got.Saving, got.FallBasisPoints)
	}
}

// The worker product is accepted right up to MaxInt64 and refused the moment it
// would wrap: 7 x 1317624576693539401 is exactly MaxInt64.
func TestCommonUseEconomy_WorkerProductIsExactAtTheBoundary(t *testing.T) {
	t.Parallel()
	const perShop = 1_317_624_576_693_539_401
	if _, err := agent.CommonUseEconomy(
		agent.Workplace{Workers: perShop, MeansValue: 1}, 7,
		agent.Workplace{Workers: math.MaxInt64, MeansValue: 6}); err != nil {
		t.Errorf("7 x %d workers equals MaxInt64 and should be accepted: %v", int64(perShop), err)
	}
	if _, err := agent.CommonUseEconomy(
		agent.Workplace{Workers: perShop + 1, MeansValue: 1}, 7,
		agent.Workplace{Workers: math.MaxInt64, MeansValue: 6}); !errors.Is(err, agent.ErrWorkerCountMismatch) {
		t.Errorf("one more worker a shop wraps the product: err = %v, want ErrWorkerCountMismatch", err)
	}
}

// When more than one thing is wrong the caller is told about the first of:
// invalid workplace, worker-count mismatch, overflow, no economy.
func TestCommonUseEconomy_ErrorPrecedence(t *testing.T) {
	t.Parallel()
	small := agent.Workplace{Workers: 2, MeansValue: 100}
	for _, tc := range []struct {
		name     string
		isolated agent.Workplace
		count    int
		common   agent.Workplace
		want     error
	}{
		{"invalid before mismatch", agent.Workplace{Workers: 0, MeansValue: 100}, 10, agent.Workplace{Workers: 19, MeansValue: 5_000}, agent.ErrWorkplaceInvalid},
		{"mismatch before no economy", small, 10, agent.Workplace{Workers: 19, MeansValue: 5_000}, agent.ErrWorkerCountMismatch},
		{"overflow before no economy",
			agent.Workplace{Workers: 1, MeansValue: math.MaxInt64/2 + 1}, 2, agent.Workplace{Workers: 2, MeansValue: math.MaxInt64}, agent.ErrEconomyOverflow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := agent.CommonUseEconomy(tc.isolated, tc.count, tc.common); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// A saving too small to register rounds to 0 basis points (the other end of the
// 0..10,000 range) while the exact saving is still reported.
func TestCommonUseEconomy_TinySavingRoundsToZeroBasisPoints(t *testing.T) {
	t.Parallel()
	got, err := agent.CommonUseEconomy(
		agent.Workplace{Workers: 1, MeansValue: 1_000_000_000_000}, 1,
		agent.Workplace{Workers: 1, MeansValue: 999_999_999_999})
	if err != nil {
		t.Fatalf("CommonUseEconomy: %v", err)
	}
	if got.Saving != 1 || got.FallBasisPoints != 0 {
		t.Errorf("saving %d, %d bp; want 1 and 0", got.Saving, got.FallBasisPoints)
	}
}

// A saving that is almost the whole outlay rounds to 10,000 basis points (the
// top of the range) without wrapping.
func TestCommonUseEconomy_NearTotalSavingRoundsToTenThousandBasisPoints(t *testing.T) {
	t.Parallel()
	got, err := agent.CommonUseEconomy(agent.Workplace{Workers: 1, MeansValue: 900_000_000_000_000}, 1, agent.Workplace{Workers: 1, MeansValue: 1})
	if err != nil {
		t.Fatalf("CommonUseEconomy: %v", err)
	}
	if got.Saving != 899_999_999_999_999 || got.FallBasisPoints != 10_000 {
		t.Errorf("got saving %d, %d bp; want 899999999999999 and 10000", got.Saving, got.FallBasisPoints)
	}
}
