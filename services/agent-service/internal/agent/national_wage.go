package agent

import (
	"errors"
	"math"
	"time"
)

// CountryCode is an ISO 3166-1 alpha-2 country identifier.
type CountryCode string

// NationalIntensity is the intensity of labour in a country relative to the
// international average (1.0 = average). Greater intensity produces more value
// in the same duration.
type NationalIntensity struct {
	CountryCode CountryCode `json:"country_code"`
	Factor      float64     `json:"factor"`
	CreatedAt   time.Time   `json:"created_at"`
}

// DayWage is the nominal day wage as paid in the domestic market.
type DayWage struct {
	CountryCode       CountryCode `json:"country_code"`
	NominalPence      int64       `json:"nominal_pence"`
	WorkingDayMinutes int64       `json:"working_day_minutes"`
	CreatedAt         time.Time   `json:"created_at"`
}

// StandardisedWage is a day wage reduced to a common working-day length for
// cross-national comparison.
type StandardisedWage struct {
	CountryCode CountryCode `json:"country_code"`
	Amount      int64       `json:"amount"`
}

// RelativeLabourPrice is the price of labour relative to the value it creates,
// in pence per intensity-weighted hour of product. Inversely related to
// national intensity and to the length of the day.
type RelativeLabourPrice struct {
	CountryCode CountryCode `json:"country_code"`
	Ratio       float64     `json:"ratio"`
}

// SpindleRatio is the number of spindles per worker — a productivity proxy
// from Redgrave's 1866 factory inspectorate data.
type SpindleRatio struct {
	CountryCode       CountryCode `json:"country_code"`
	SpindlesPerWorker int64       `json:"spindles_per_worker"`
}

// WageComparison aggregates all per-country wage metrics for cross-national
// comparison.
type WageComparison struct {
	Countries         []CountryCode         `json:"countries"`
	DayWages          []DayWage             `json:"day_wages"`
	StandardisedWages []StandardisedWage    `json:"standardised_wages"`
	RelativePrices    []RelativeLabourPrice `json:"relative_prices"`
	SpindleRatios     []SpindleRatio        `json:"spindle_ratios"`
}

var (
	ErrNationalIntensityFactor       = errors.New("national_intensity: factor must be positive")
	ErrDayWageNominalPence           = errors.New("day_wage: nominal_pence must be positive and at most 1e9")
	ErrDayWageWorkingDayMinutes      = errors.New("day_wage: working_day_minutes must be between 1 and 1440")
	ErrSpindleRatioSpindlesPerWorker = errors.New("spindle_ratio: spindles_per_worker must be positive")
)

// Bounds that keep ComputeRelativePrice finite: a factor near zero would
// overflow the ratio to +Inf, which encoding/json cannot encode, and a day is
// at most 24 hours.
const (
	MinIntensityFactor   = 1e-6
	MaxIntensityFactor   = 1e6
	MaxWorkingDayMinutes = 24 * 60
	MaxDayWagePence      = 1_000_000_000
)

func (ni NationalIntensity) Validate() error {
	if math.IsNaN(ni.Factor) || ni.Factor < MinIntensityFactor || ni.Factor > MaxIntensityFactor {
		return ErrNationalIntensityFactor
	}
	return nil
}

func (w DayWage) Validate() error {
	if w.NominalPence <= 0 || w.NominalPence > MaxDayWagePence {
		return ErrDayWageNominalPence
	}
	if w.WorkingDayMinutes <= 0 || w.WorkingDayMinutes > MaxWorkingDayMinutes {
		return ErrDayWageWorkingDayMinutes
	}
	return nil
}

func (sr SpindleRatio) Validate() error {
	if sr.SpindlesPerWorker <= 0 {
		return ErrSpindleRatioSpindlesPerWorker
	}
	return nil
}

// StandardiseWage reduces a day wage to a uniform reference working-day length.
// Invariant: Amount == NominalPence * referenceDayMinutes / WorkingDayMinutes.
func StandardiseWage(w DayWage, referenceDayMinutes int64) StandardisedWage {
	return StandardisedWage{
		CountryCode: w.CountryCode,
		Amount:      w.NominalPence * referenceDayMinutes / w.WorkingDayMinutes,
	}
}

// ComputeRelativePrice returns the relative price of labour: "the price of
// labour as compared both with surplus-value and with the value of the
// product" (Ch. 22). The value of a day's product is its duration weighted by
// national intensity, WorkingDayMinutes × Factor, so the ratio is the day wage
// over that product, in pence per intensity-weighted hour:
//
//	Ratio = NominalPence × 60 / (WorkingDayMinutes × Factor)
//
// A longer day or a higher intensity at the same wage lowers the ratio, which
// is how a higher nominal wage can still be "virtually lower to the
// capitalist" (Cowell, 1833). Before #526 (R-e254b1) the ratio was
// NominalPence / Factor and ignored the length of the day.
func ComputeRelativePrice(w DayWage, ni NationalIntensity) RelativeLabourPrice {
	return RelativeLabourPrice{
		CountryCode: w.CountryCode,
		Ratio:       float64(w.NominalPence) * 60 / (float64(w.WorkingDayMinutes) * ni.Factor),
	}
}
