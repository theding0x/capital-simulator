// Package surplus implements the rate and mass of surplus-value from
// Capital Vol. I, Ch. 11. All functions are pure; no persistence is needed.
package surplus

import (
	"errors"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/labour"
)

// AbsoluteWorkdayLimit is the physical ceiling of any working day: 24 h × 60 min.
const AbsoluteWorkdayLimit labour.LabourMinutes = 24 * 60

// ErrExceedsWorkdayLimit is returned when necessary + surplus labour reaches or
// exceeds AbsoluteWorkdayLimit. Marx, Ch. 11 second law: the absolute limit of
// the working day "sets an absolute limit to the compensation of a reduction of
// variable capital by a higher rate of surplus-value".
var ErrExceedsWorkdayLimit = errors.New("surplus: necessary + surplus labour must be less than the 24-hour absolute workday limit")

// SurplusValueMass is the total surplus-value extracted from all simultaneously
// employed workers. Expressed in the same abstract unit as VariableCapital (§1).
type SurplusValueMass int64

// SurplusValueRate is the ratio of surplus-labour to necessary-labour, both in
// LabourMinutes. Corresponds to Marx's s/v or a′/a notation [§1].
type SurplusValueRate struct {
	SurplusLabour   int64 `json:"surplus_labour"`
	NecessaryLabour int64 `json:"necessary_labour"`
}

// Validate enforces necessary + surplus < AbsoluteWorkdayLimit [§1, second law].
func (r SurplusValueRate) Validate() error {
	if labour.LabourMinutes(r.NecessaryLabour+r.SurplusLabour) >= AbsoluteWorkdayLimit {
		return ErrExceedsWorkdayLimit
	}
	return nil
}

// Rate returns the dimensionless ratio s/v as a float64.
func (r SurplusValueRate) Rate() float64 {
	v, _ := surplusrate.Ratio(r.SurplusLabour, r.NecessaryLabour)
	return v
}

// VariableCapital is the total money-value advanced for labour-power across all
// simultaneously employed workers [§1]. Expressed in the same integer unit as
// SurplusValueMass so that S = rate × V holds exactly.
//
// Ch. 11's laws are ratios, so this calculator is unit-free: Marx states them
// in shillings, and the caller's unit comes back out. It is not the circuit's
// v, which is sourced from agent-service's purchase of labour-power into the
// money circuit's labour leg (#526, R-60a603); the name is allow-listed in
// pkg/value/decl_test.go for that reason.
type VariableCapital int64

// LabourPowerValue is the daily cost of reproducing a single worker [§1].
type LabourPowerValue int64

// WorkerCount is the number of simultaneously employed workers [§1].
type WorkerCount int

// IndividualSurplus returns the surplus-value produced by a single worker
// given the rate and the value of their labour-power [§1], rounded half-up.
// s_individual = v × (a′/a) = v × SurplusLabour / NecessaryLabour
func IndividualSurplus(rate SurplusValueRate, v LabourPowerValue) SurplusValueMass {
	return SurplusValueMass(surplusrate.RoundHalfUpDiv(int64(v)*rate.SurplusLabour, rate.NecessaryLabour))
}

// MassByRate computes S = (s/v) × V — total surplus-value from total variable
// capital and the rate of surplus-value [§1, formula I], rounded half-up.
func MassByRate(rate SurplusValueRate, totalVariableCapital VariableCapital) SurplusValueMass {
	return SurplusValueMass(surplusrate.RoundHalfUpDiv(rate.SurplusLabour*int64(totalVariableCapital), rate.NecessaryLabour))
}

// MassByWorkers computes S = P × (a′/a) × n — total surplus-value from per-worker
// labour-power value, the rate, and the number of workers [§1, formula II],
// rounded half-up once over the whole mass (not per worker).
func MassByWorkers(v LabourPowerValue, rate SurplusValueRate, n WorkerCount) SurplusValueMass {
	return SurplusValueMass(surplusrate.RoundHalfUpDiv(int64(v)*rate.SurplusLabour*int64(n), rate.NecessaryLabour))
}

// MinimumCapital returns the minimum variable capital required to employ n workers
// each at daily reproduction cost v [§1].
// V_min = v × n
func MinimumCapital(v LabourPowerValue, n WorkerCount) VariableCapital {
	return VariableCapital(int64(v) * int64(n))
}

// WorkersToLiveOnSurplus returns how many workers a capitalist must employ so
// that the daily surplus labour they yield equals the necessary labour he needs
// to live as well as a labourer: ceil(necessary / surplus) [§1]. Marx: a
// labourer needing 8 h works 12 h, so 4 h of surplus each; he must employ two.
// It returns 0 when surplusLabour is not positive.
func WorkersToLiveOnSurplus(necessaryLabour, surplusLabour labour.LabourMinutes) WorkerCount {
	if surplusLabour <= 0 {
		return 0
	}
	return WorkerCount((int64(necessaryLabour) + int64(surplusLabour) - 1) / int64(surplusLabour))
}
