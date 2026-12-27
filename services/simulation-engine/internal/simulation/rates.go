// Package simulation implements Marx's three formulae for the rate of
// surplus-value from Capital Vol. I, Ch. 18. All functions are pure;
// no persistence is required.
package simulation

import (
	"github.com/theding0x/capital-simulator/pkg/surplusrate"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/labour"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/production"
)

// NecessaryLabour is the paid portion of the working day — the time the
// labourer needs to reproduce the value of their labour-power.
type NecessaryLabour struct {
	Minutes labour.LabourMinutes `json:"minutes"`
}

// SurplusLabour is the unpaid portion — time worked beyond necessary
// labour, appropriated by capital as surplus-value.
type SurplusLabour struct {
	Minutes labour.LabourMinutes `json:"minutes"`
}

// RateScenario is the input to all three rate formulae: the two
// labour-time partitions of a working day.
type RateScenario struct {
	NecessaryLabour NecessaryLabour `json:"necessary_labour"`
	SurplusLabour   SurplusLabour   `json:"surplus_labour"`
}

// FormulaIINote states the chapter's point about the second formula, for any
// surface that shows its figure beside the other two.
const FormulaIINote = "Formula II falsely expresses the rate of surplus-value: it is a derivative formula giving only the share of the working day, or of the value produced in it, that goes to capital (Vol. I Ch. 18)."

// RateResult holds the three formulae of Ch. 18 computed by ComputeRates.
// Formulae I and III express the rate of surplus-value; Formula II does not
// (see FormulaIINote) — it is the proportion in which the day is divided.
//
// The Formula fields are dimensionless ratios (1.0 = 100% exploitation). The
// BP fields state the same rates in basis points, rounded half-up
// (pkg/surplusrate), which is the form finance-service takes.
type RateResult struct {
	FormulaI   float64 `json:"formula_i"`
	FormulaII  float64 `json:"formula_ii"`
	FormulaIII float64 `json:"formula_iii"`

	FormulaIBP   int64 `json:"formula_i_bp"`
	FormulaIIBP  int64 `json:"formula_ii_bp"`
	FormulaIIIBP int64 `json:"formula_iii_bp"`
}

// FormulaI returns surplus-labour divided by necessary-labour: s/v.
// Unbounded above 1.0 — a 300% rate of exploitation is possible
// (English agricultural labourer, §).
func FormulaI(s SurplusLabour, v NecessaryLabour) float64 {
	r, _ := surplusrate.Ratio(int64(s.Minutes), int64(v.Minutes))
	return r
}

// FormulaII returns surplus-labour divided by the total working day:
// s/(s+v), the derivative formula of classical political economy, in which
// "the rate of surplus-value, is falsely expressed". Always less than 1.0,
// because surplus-labour is always less than the full working day.
//
// The working day is production.WorkingDay, the one definition of the day and
// its L-P1 partition in simulation-engine.
func FormulaII(s SurplusLabour, wd production.WorkingDay) float64 {
	if wd.Total == 0 {
		return 0
	}
	return float64(s.Minutes) / float64(wd.Total)
}

// FormulaIII returns unpaid labour divided by paid labour. Renames
// Formula I's ratio (unpaid = surplus, paid = necessary) but the
// arithmetic is identical.
func FormulaIII(unpaid, paid labour.LabourMinutes) float64 {
	r, _ := surplusrate.Ratio(int64(unpaid), int64(paid))
	return r
}

// ComputeRates applies all three formulae to scenario and returns the
// results. The working day is derived from the two partitions.
func ComputeRates(s RateScenario) RateResult {
	wd := production.WorkingDay{
		Total:           s.NecessaryLabour.Minutes + s.SurplusLabour.Minutes,
		NecessaryLabour: production.NecessaryLabour(s.NecessaryLabour.Minutes),
		SurplusLabour:   production.SurplusLabour(s.SurplusLabour.Minutes),
	}
	// A zero denominator reads as a zero rate, as in the float form.
	s1, _ := surplusrate.BasisPoints(int64(s.SurplusLabour.Minutes), int64(s.NecessaryLabour.Minutes))
	s2, _ := surplusrate.BasisPoints(int64(s.SurplusLabour.Minutes), int64(wd.Total))
	return RateResult{
		FormulaIBP:   s1,
		FormulaIIBP:  s2,
		FormulaIIIBP: s1,
		FormulaI:     FormulaI(s.SurplusLabour, s.NecessaryLabour),
		FormulaII:    FormulaII(s.SurplusLabour, wd),
		FormulaIII:   FormulaIII(s.SurplusLabour.Minutes, s.NecessaryLabour.Minutes),
	}
}
