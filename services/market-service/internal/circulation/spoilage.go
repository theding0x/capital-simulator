package circulation

import "time"

// ValueLossID is a 96-bit hex identifier.
type ValueLossID string

func (id ValueLossID) IsZero() bool { return id == "" }

// NewValueLossID generates a 96-bit hex identifier via crypto/rand.
func NewValueLossID() ValueLossID { return ValueLossID(newHexID()) }

// ValueLoss records the destruction of a commodity-capital whose body spoiled
// before C—M was completed. The whole value of C′ is lost and no
// surplus-value is realised.
// §: "The limit of the circulation time of a commodity-capital imposed by
// the spoiling of the body of the commodity is the absolute limit of this
// part of the time of circulation."
type ValueLoss struct {
	ID                   ValueLossID         `json:"id"`
	SellingPhaseID       SellingPhaseID      `json:"selling_phase_id"`
	TurnoverTimeID       TurnoverTimeID      `json:"turnover_time_id"`
	IndustrialCapitalID  IndustrialCapitalID `json:"industrial_capital_id"`
	CommodityID          CommodityID         `json:"commodity_id"`
	ValueLostPence       Pence               `json:"value_lost_pence"`
	SurplusRealisedPence Pence               `json:"surplus_realised_pence"`
	ElapsedNanos         int64               `json:"elapsed_nanos"`
	WindowNanos          int64               `json:"window_nanos"`
	// Forced is true when the perishability window overrode the outcome the
	// seller asserted; false when the seller itself reported spoilage.
	Forced     bool      `json:"forced"`
	RecordedAt time.Time `json:"recorded_at"`
}

// CloseSelling closes sp at closedAt. The requested outcome is the seller's
// claim about C—M; the perishability window p is the material limit on it.
// Where the two contradict — the seller claims a sale after the body of the
// commodity has already spoiled — the material limit prevails: the outcome
// is forced to OutcomeSpoiled. Whenever the final outcome is spoiled, the
// entire commodity-capital is returned as a ValueLoss with zero
// surplus-value realised. A zero Perishability (no row, or WindowNanos == 0)
// imposes no limit.
func CloseSelling(sp SellingPhase, closedAt time.Time, requested SellingOutcome, p Perishability) (SellingPhase, *ValueLoss) {
	sp.ClosedAt = &closedAt
	sp.Outcome = requested
	elapsed := sp.ElapsedNanos()

	forced := false
	if p.Spoiled(elapsed) && requested != OutcomeSpoiled {
		sp.Outcome = OutcomeSpoiled
		forced = true
	}
	if sp.Outcome != OutcomeSpoiled {
		return sp, nil
	}
	return sp, &ValueLoss{
		SellingPhaseID:       sp.ID,
		TurnoverTimeID:       sp.TurnoverTimeID,
		IndustrialCapitalID:  sp.IndustrialCapitalID,
		CommodityID:          sp.CommodityID,
		ValueLostPence:       sp.CommodityValuePence,
		SurplusRealisedPence: 0,
		ElapsedNanos:         elapsed,
		WindowNanos:          p.WindowNanos,
		Forced:               forced,
		RecordedAt:           closedAt,
	}
}
