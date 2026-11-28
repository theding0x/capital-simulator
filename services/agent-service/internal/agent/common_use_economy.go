package agent

import (
	"errors"
	"math"
)

var (
	// ErrWorkplaceInvalid is returned for a workplace with fewer than one worker
	// or a non-positive means-of-production value, or for fewer than one
	// isolated workplace [Ch.13 §1].
	ErrWorkplaceInvalid = errors.New("cooperation: each workplace needs at least one worker and a positive means-of-production value, and there must be at least one isolated workplace")
	// ErrWorkerCountMismatch is returned when the isolated workplaces and the
	// common workplace do not employ the same number of workers: the comparison
	// is between the same labourers working apart and together [Ch.13 §1].
	ErrWorkerCountMismatch = errors.New("cooperation: the isolated workplaces and the common workplace must employ the same number of workers")
	// ErrNoEconomy is returned when common use costs no less than isolated use,
	// so there is no economy to report [Ch.13 §1].
	ErrNoEconomy = errors.New("cooperation: common use costs no less than isolated use, so there is no economy")
	// ErrEconomyOverflow is returned when a total, or the saving scaled to basis
	// points, would not fit in int64.
	ErrEconomyOverflow = errors.New("cooperation: means-of-production values are too large to compute")
)

// Workplace is one place of work: the buildings, store-houses, implements and
// utensils in it, and the workers it accommodates [Ch.13 §1]. MeansValue is the
// value, in LabourMinutes, those means of production transfer to a period's
// product; Marx's comparison of what it costs to build them is taken as
// proportional to it (the same lifespan either way).
type Workplace struct {
	Workers    CooperationSize `json:"workers"`
	MeansValue LabourMinutes   `json:"means_value"`
}

// CommonUseSaving is the fall in constant capital when the same labourers use
// their means of production in common rather than apart. Totals are exact; the
// per-worker shares and FallBasisPoints are half-up roundings, and FallPerWorker
// is the difference of the two rounded shares so the three always agree.
type CommonUseSaving struct {
	IsolatedTotal     LabourMinutes `json:"isolated_total"`
	CommonTotal       LabourMinutes `json:"common_total"`
	Saving            LabourMinutes `json:"saving"`
	IsolatedPerWorker LabourMinutes `json:"isolated_per_worker"`
	CommonPerWorker   LabourMinutes `json:"common_per_worker"`
	FallPerWorker     LabourMinutes `json:"fall_per_worker"`
	FallBasisPoints   int64         `json:"fall_basis_points"`
}

const basisPointsPerWhole = 10_000

// CommonUseEconomy compares the same labourers working in isolatedCount small
// workplaces with their working together in one large one [Ch.13 §1]: "it costs
// less labour to build one workshop for twenty persons than to build ten to
// accommodate two weavers each; thus the value of the means of production that
// are concentrated for use in common on a large scale does not increase in
// direct proportion to the expansion". Each product then carries a smaller part
// of their value, "the value of a part of the constant capital falls, and in
// proportion to the magnitude of the fall, the total value of the commodity also
// falls. The effect is the same as if the means of production had cost less."
//
// Only constant capital changes directly: the saving is the isolated outlay less
// the common one, and depends on nothing the workers produce, so variable
// capital and surplus-value are not themselves touched. What a cheaper product
// does to the rate of profit is a separate question (Ch. 12's relative
// surplus-value bridge, and Vol. III Ch. 5) that this function does not answer.
// Whether the one large workplace costs more than one small one ("absolutely
// greater") is not checked.
//
// isolatedCount may be 1, which compares one workplace with one of the same
// headcount and so reports whatever difference the two outlays show.
//
// It returns ErrWorkplaceInvalid, ErrWorkerCountMismatch (isolatedCount ×
// isolated.Workers must equal common.Workers; a product too large for int64
// cannot, so it is reported here too), ErrEconomyOverflow, or ErrNoEconomy
// (common use costs no less), in that order of precedence.
func CommonUseEconomy(isolated Workplace, isolatedCount int, common Workplace) (CommonUseSaving, error) {
	if isolatedCount < 1 || isolated.Workers < 1 || common.Workers < 1 ||
		isolated.MeansValue <= 0 || common.MeansValue <= 0 {
		return CommonUseSaving{}, ErrWorkplaceInvalid
	}

	count := int64(isolatedCount)
	// A product that does not fit in int64 cannot equal common.Workers, which does.
	if count > math.MaxInt64/int64(isolated.Workers) || count*int64(isolated.Workers) != int64(common.Workers) {
		return CommonUseSaving{}, ErrWorkerCountMismatch
	}
	if int64(isolated.MeansValue) > math.MaxInt64/count {
		return CommonUseSaving{}, ErrEconomyOverflow
	}
	isolatedTotal := count * int64(isolated.MeansValue)
	commonTotal := int64(common.MeansValue)
	if commonTotal >= isolatedTotal {
		return CommonUseSaving{}, ErrNoEconomy
	}
	saving := isolatedTotal - commonTotal
	if saving > math.MaxInt64/basisPointsPerWhole {
		return CommonUseSaving{}, ErrEconomyOverflow
	}

	isolatedShare := roundHalfUpDivChecked(int64(isolated.MeansValue), int64(isolated.Workers))
	commonShare := roundHalfUpDivChecked(commonTotal, int64(common.Workers))
	return CommonUseSaving{
		IsolatedTotal:     LabourMinutes(isolatedTotal),
		CommonTotal:       LabourMinutes(commonTotal),
		Saving:            LabourMinutes(saving),
		IsolatedPerWorker: LabourMinutes(isolatedShare),
		CommonPerWorker:   LabourMinutes(commonShare),
		FallPerWorker:     LabourMinutes(isolatedShare - commonShare),
		FallBasisPoints:   roundHalfUpDivChecked(saving*basisPointsPerWhole, isolatedTotal),
	}, nil
}

// roundHalfUpDivChecked returns num/den rounded half-up for num >= 0 and den > 0.
// Unlike roundHalfUpDiv, which adds den/2 to the numerator, it compares the
// remainder with den-remainder, so it cannot overflow for any operands; the
// outlays here may be close to the int64 limit.
func roundHalfUpDivChecked(num, den int64) int64 {
	q, r := num/den, num%den
	if r >= den-r {
		q++
	}
	return q
}
