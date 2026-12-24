// Vol. II Ch. 14 — The Time of Circulation (refined).
//
// This file deepens Ch. 5's two-span model by decomposing selling-time and
// buying-time into sub-spans, adding distance-lag relations, and introducing
// circulation-speed-improvement events (telegraph, steamship, railway,
// telephone).
//
// The sub-span partition is this simulation's modelling device, not Marx's:
// Ch. 14 names no such decomposition (#526, R-8328ae). What the chapter does
// say is that distance from the market lengthens the selling time — "During
// the entire trip to the market, capital finds itself fettered in the state
// of commodity-capital" — and that improved communication "cuts down
// absolutely the wandering period of the commodities but does not eliminate
// the relative difference in the time of circulation".
package circulation

import (
	"errors"
	"fmt"
	"math/big"
	"time"
)

// Sentinel errors for Ch. 14.
var (
	// ErrLagExceedsMaximum is returned when CommunicationLagMinutes exceeds
	// the bound implied by the DistanceLagRelation for the market.
	ErrLagExceedsMaximum = errors.New("circulation: communication lag exceeds maximum for distance")

	// ErrSubSpanMismatch is returned when the sub-span sum does not equal
	// the recorded total phase duration.
	ErrSubSpanMismatch = errors.New("circulation: sub-spans do not sum to total phase duration")

	// ErrPhaseNotClosed is returned when a detail is posted against a phase
	// that is still open: its duration is not yet a fact (#526, R-9a6534).
	ErrPhaseNotClosed = errors.New("circulation: parent phase is still open; its duration is not yet known")

	// ErrTotalDisagreesWithPhase is returned when a request states a
	// total_minutes other than the parent phase's elapsed duration.
	ErrTotalDisagreesWithPhase = errors.New("circulation: total_minutes disagrees with the parent phase's elapsed duration")

	// ErrInvalidAnnualSurplusPenalty is returned when a penalty record has a
	// negative rate or an actual annual rate above the ideal one: time spent
	// in circulation cannot raise the annual rate of surplus-value (Ch. 5).
	ErrInvalidAnnualSurplusPenalty = errors.New("circulation: invalid annual surplus penalty")
)

// spansWithin refuses any sub-span longer than the total, so the sum of
// non-negative spans cannot wrap around int64 and land on the total.
func spansWithin(total int64, spans ...int64) error {
	for _, v := range spans {
		if v > total {
			return fmt.Errorf("%w: a sub-span of %d min exceeds the %d-min total", ErrSubSpanMismatch, v, total)
		}
	}
	return nil
}

// PhaseMinutes returns the whole minutes from openedAt to closedAt, rounded
// to the nearest minute. It works in seconds rather than time.Duration so a
// span longer than ~292 years cannot saturate or wrap. The span must not be
// negative.
func PhaseMinutes(openedAt, closedAt time.Time) int64 {
	secs := closedAt.Unix() - openedAt.Unix()
	nanos := int64(closedAt.Nanosecond() - openedAt.Nanosecond())
	minutes := secs / 60
	rem := (secs%60)*int64(time.Second) + nanos
	if rem >= 30*int64(time.Second) {
		minutes++
	}
	return minutes
}

// bindTotal derives TotalMinutes from a closed phase. The Ch. 14 detail
// decomposes the Ch. 5 phase; it cannot assert a duration of its own.
// requested == 0 means the caller left total_minutes out.
func bindTotal(openedAt time.Time, closedAt *time.Time, requested int64) (int64, error) {
	if closedAt == nil {
		return 0, ErrPhaseNotClosed
	}
	if closedAt.Before(openedAt) {
		return 0, fmt.Errorf("%w: phase closed before it opened", ErrNegativeDuration)
	}
	derived := PhaseMinutes(openedAt, *closedAt)
	if requested != 0 && requested != derived {
		return 0, fmt.Errorf("%w: got %d min, phase lasted %d min", ErrTotalDisagreesWithPhase, requested, derived)
	}
	return derived, nil
}

// MarketID is an opaque reference to a market entity.
type MarketID string

// --- SellingPhaseDetailed ---------------------------------------------------

// SellingPhaseDetailedID is a 96-bit hex identifier.
type SellingPhaseDetailedID string

func (id SellingPhaseDetailedID) IsZero() bool { return id == "" }

// NewSellingPhaseDetailedID generates a 96-bit hex identifier via crypto/rand.
func NewSellingPhaseDetailedID() SellingPhaseDetailedID {
	return SellingPhaseDetailedID(newHexID())
}

// SellingPhaseDetailed decomposes a Ch. 5 SellingPhase into sub-spans: the
// transit to the market, then four further spans.
// The sub-spans must sum to TotalMinutes (the elapsed duration of the parent
// SellingPhase). Transit is Marx's; the four-way split after it is a
// modelling choice; Marx treats the
// selling time as "the period during which capital exists in the state of
// commodity-capital" without dividing it so.
type SellingPhaseDetailed struct {
	ID                   SellingPhaseDetailedID `json:"id"`
	SellingPhaseID       SellingPhaseID         `json:"selling_phase_id"`
	TurnoverTimeID       TurnoverTimeID         `json:"turnover_time_id"`
	IndustrialCapitalID  IndustrialCapitalID    `json:"industrial_capital_id"`
	MarketID             MarketID               `json:"market_id"`
	MarketDistanceMeters int64                  `json:"market_distance_meters"`
	// TransitMinutes is the trip to the market, during which "capital finds
	// itself fettered in the state of commodity-capital" (#526, R-ee9ff6).
	TransitMinutes          int64 `json:"transit_minutes"`
	CommunicationLagMinutes int64 `json:"communication_lag_minutes"`
	BuyerSearchMinutes      int64 `json:"buyer_search_minutes"`
	BargainingMinutes       int64 `json:"bargaining_minutes"`
	LegalSettlementMinutes  int64 `json:"legal_settlement_minutes"`
	// TotalMinutes is the elapsed duration of the parent SellingPhase.
	// Sub-spans must sum to this value.
	TotalMinutes int64     `json:"total_minutes"`
	CreatedAt    time.Time `json:"created_at"`
}

// BindToPhase sets TotalMinutes to the elapsed duration of the parent
// SellingPhase. It returns ErrPhaseNotClosed for an open phase and
// ErrTotalDisagreesWithPhase when requested is non-zero and differs.
func (s *SellingPhaseDetailed) BindToPhase(sp SellingPhase, requested int64) error {
	total, err := bindTotal(sp.OpenedAt, sp.ClosedAt, requested)
	if err != nil {
		return err
	}
	s.TotalMinutes = total
	return nil
}

// ValidateSubSpans returns ErrSubSpanMismatch when the sub-spans do not sum
// to TotalMinutes.
func (s SellingPhaseDetailed) ValidateSubSpans() error {
	if s.TransitMinutes < 0 || s.BuyerSearchMinutes < 0 || s.BargainingMinutes < 0 ||
		s.CommunicationLagMinutes < 0 || s.LegalSettlementMinutes < 0 {
		return fmt.Errorf("%w: sub-spans cannot be negative", ErrSubSpanMismatch)
	}
	if err := spansWithin(s.TotalMinutes, s.TransitMinutes, s.BuyerSearchMinutes,
		s.BargainingMinutes, s.CommunicationLagMinutes, s.LegalSettlementMinutes); err != nil {
		return err
	}
	sum := s.TransitMinutes + s.BuyerSearchMinutes + s.BargainingMinutes +
		s.CommunicationLagMinutes + s.LegalSettlementMinutes
	if sum != s.TotalMinutes {
		return fmt.Errorf("%w: got %d min, want %d min", ErrSubSpanMismatch, sum, s.TotalMinutes)
	}
	return nil
}

// ValidateLagBound returns ErrLagExceedsMaximum when CommunicationLagMinutes
// exceeds lagMinutesPerKm × (MarketDistanceMeters / 1000).
func (s SellingPhaseDetailed) ValidateLagBound(lagMinutesPerKm int64) error {
	maxLag := lagMinutesPerKm * s.MarketDistanceMeters / 1000
	if s.CommunicationLagMinutes > maxLag {
		return fmt.Errorf("%w: lag %d min > max %d min (%.0f km × %d min/km)",
			ErrLagExceedsMaximum,
			s.CommunicationLagMinutes,
			maxLag,
			float64(s.MarketDistanceMeters)/1000,
			lagMinutesPerKm,
		)
	}
	return nil
}

// --- BuyingPhaseDetailed ----------------------------------------------------

// BuyingPhaseDetailedID is a 96-bit hex identifier.
type BuyingPhaseDetailedID string

func (id BuyingPhaseDetailedID) IsZero() bool { return id == "" }

// NewBuyingPhaseDetailedID generates a 96-bit hex identifier via crypto/rand.
func NewBuyingPhaseDetailedID() BuyingPhaseDetailedID {
	return BuyingPhaseDetailedID(newHexID())
}

// BuyingPhaseDetailed decomposes a Ch. 5 BuyingPhase into transit and four
// further sub-spans; the four-way split is again a modelling choice. Marx
// ties buying time to distance: "the greater
// or smaller distance from the main sources of the raw material, makes it
// necessary to purchase raw material for a longer period".
type BuyingPhaseDetailed struct {
	ID                   BuyingPhaseDetailedID `json:"id"`
	BuyingPhaseID        BuyingPhaseID         `json:"buying_phase_id"`
	TurnoverTimeID       TurnoverTimeID        `json:"turnover_time_id"`
	IndustrialCapitalID  IndustrialCapitalID   `json:"industrial_capital_id"`
	MarketID             MarketID              `json:"market_id"`
	MarketDistanceMeters int64                 `json:"market_distance_meters"`
	// TransitMinutes is the carriage of money or means of production over
	// the distance: in Marx's India example, "the return of the money ...
	// requires another four months".
	TransitMinutes          int64     `json:"transit_minutes"`
	CommunicationLagMinutes int64     `json:"communication_lag_minutes"`
	SupplierSearchMinutes   int64     `json:"supplier_search_minutes"`
	OrderProcessingMinutes  int64     `json:"order_processing_minutes"`
	LegalSettlementMinutes  int64     `json:"legal_settlement_minutes"`
	TotalMinutes            int64     `json:"total_minutes"`
	CreatedAt               time.Time `json:"created_at"`
}

// BindToPhase sets TotalMinutes to the elapsed duration of the parent
// BuyingPhase, with the same refusals as SellingPhaseDetailed.BindToPhase.
func (b *BuyingPhaseDetailed) BindToPhase(bp BuyingPhase, requested int64) error {
	total, err := bindTotal(bp.OpenedAt, bp.ClosedAt, requested)
	if err != nil {
		return err
	}
	b.TotalMinutes = total
	return nil
}

// ValidateSubSpans returns ErrSubSpanMismatch when the sub-spans do not sum
// to TotalMinutes.
func (b BuyingPhaseDetailed) ValidateSubSpans() error {
	if b.TransitMinutes < 0 || b.SupplierSearchMinutes < 0 || b.OrderProcessingMinutes < 0 ||
		b.CommunicationLagMinutes < 0 || b.LegalSettlementMinutes < 0 {
		return fmt.Errorf("%w: sub-spans cannot be negative", ErrSubSpanMismatch)
	}
	if err := spansWithin(b.TotalMinutes, b.TransitMinutes, b.SupplierSearchMinutes,
		b.OrderProcessingMinutes, b.CommunicationLagMinutes, b.LegalSettlementMinutes); err != nil {
		return err
	}
	sum := b.TransitMinutes + b.SupplierSearchMinutes + b.OrderProcessingMinutes +
		b.CommunicationLagMinutes + b.LegalSettlementMinutes
	if sum != b.TotalMinutes {
		return fmt.Errorf("%w: got %d min, want %d min", ErrSubSpanMismatch, sum, b.TotalMinutes)
	}
	return nil
}

// ValidateLagBound returns ErrLagExceedsMaximum when CommunicationLagMinutes
// exceeds lagMinutesPerKm × (MarketDistanceMeters / 1000).
func (b BuyingPhaseDetailed) ValidateLagBound(lagMinutesPerKm int64) error {
	maxLag := lagMinutesPerKm * b.MarketDistanceMeters / 1000
	if b.CommunicationLagMinutes > maxLag {
		return fmt.Errorf("%w: lag %d min > max %d min (%.0f km × %d min/km)",
			ErrLagExceedsMaximum,
			b.CommunicationLagMinutes,
			maxLag,
			float64(b.MarketDistanceMeters)/1000,
			lagMinutesPerKm,
		)
	}
	return nil
}

// --- DistanceLagRelation ----------------------------------------------------

// DistanceLagRelationID is a 96-bit hex identifier.
type DistanceLagRelationID string

func (id DistanceLagRelationID) IsZero() bool { return id == "" }

// NewDistanceLagRelationID generates a 96-bit hex identifier via crypto/rand.
func NewDistanceLagRelationID() DistanceLagRelationID {
	return DistanceLagRelationID(newHexID())
}

// DistanceLagRelation records the median communication lag per kilometre for a
// market route, given the dominant transmission medium of the era.
// Ch. 14: "One cause which acts permanently in differentiating the times of
// selling, and thus the periods of turnover in general, is the distance of
// the market in which a commodity is sold from its place of production."
type DistanceLagRelation struct {
	ID              DistanceLagRelationID `json:"id"`
	MarketID        MarketID              `json:"market_id"`
	DistanceMeters  int64                 `json:"distance_meters"`
	LagMinutesPerKm int64                 `json:"lag_minutes_per_km"`
	// CreatedAt is also the moment the rate comes into force.
	CreatedAt time.Time `json:"created_at"`
	// SupersededAt is set when a CirculationSpeedImprovement replaced this
	// rate; the row is kept for backward queries (#526, R-f03bc3).
	SupersededAt *time.Time `json:"superseded_at,omitempty"`
}

// MaxLagMinutes returns LagMinutesPerKm × (DistanceMeters / 1000).
func (d DistanceLagRelation) MaxLagMinutes() int64 {
	return d.LagMinutesPerKm * d.DistanceMeters / 1000
}

// --- CirculationSpeedImprovement --------------------------------------------

// CirculationSpeedImprovementID is a 96-bit hex identifier.
type CirculationSpeedImprovementID string

func (id CirculationSpeedImprovementID) IsZero() bool { return id == "" }

// NewCirculationSpeedImprovementID generates a 96-bit hex identifier via crypto/rand.
func NewCirculationSpeedImprovementID() CirculationSpeedImprovementID {
	return CirculationSpeedImprovementID(newHexID())
}

// CirculationSpeedReason names the means of transport or communication that
// caused a change in the lag per kilometre.
type CirculationSpeedReason string

const (
	ReasonTelegraph CirculationSpeedReason = "telegraph"
	ReasonSteamship CirculationSpeedReason = "steamship"
	ReasonTelephone CirculationSpeedReason = "telephone"
	ReasonRailway   CirculationSpeedReason = "railway"
	ReasonOther     CirculationSpeedReason = "other"
)

// CirculationSpeedImprovement records a historical event that changed the
// communication-lag rate for a market route.
// Ch. 14: "The improvement of the means of communication and transportation
// cuts down absolutely the wandering period of the commodities but does not
// eliminate the relative difference in the time of circulation".
type CirculationSpeedImprovement struct {
	ID                 CirculationSpeedImprovementID `json:"id"`
	MarketID           MarketID                      `json:"market_id"`
	OldLagMinutesPerKm int64                         `json:"old_lag_minutes_per_km"`
	NewLagMinutesPerKm int64                         `json:"new_lag_minutes_per_km"`
	Reason             CirculationSpeedReason        `json:"reason"`
	EffectiveAt        time.Time                     `json:"effective_at"`
	CreatedAt          time.Time                     `json:"created_at"`
}

// LagReduction returns OldLagMinutesPerKm - NewLagMinutesPerKm. A positive
// result means circulation time decreased; MoneyCapitalEffect prices it as
// money-capital set free, and Apply carries the new rate into the market's
// distance-lag relations.
func (c CirculationSpeedImprovement) LagReduction() int64 {
	return c.OldLagMinutesPerKm - c.NewLagMinutesPerKm
}

// --- AnnualSurplusPenalty ---------------------------------------------------

// AnnualSurplusPenaltyID is a 96-bit hex identifier.
type AnnualSurplusPenaltyID string

func (id AnnualSurplusPenaltyID) IsZero() bool { return id == "" }

// NewAnnualSurplusPenaltyID generates a 96-bit hex identifier via crypto/rand.
func NewAnnualSurplusPenaltyID() AnnualSurplusPenaltyID {
	return AnnualSurplusPenaltyID(newHexID())
}

// AnnualSurplusPenalty records the penalty in surplus-value production caused
// by circulation time. IdealAnnualRateBasisPoints is the rate achievable with
// zero circulation time; ActualAnnualRateBasisPoints is the realised rate given
// actual circulation time. Full calculation is deferred to Vol. II Ch. 16.
// The effect of circulation time on the annual rate of surplus-value is
// worked out in Vol. II Ch. 16, not quoted from Ch. 14.
type AnnualSurplusPenalty struct {
	ID                  AnnualSurplusPenaltyID `json:"id"`
	IndustrialCapitalID IndustrialCapitalID    `json:"industrial_capital_id"`
	// Period is a label for the annual accounting period (e.g. "1871").
	Period                      string `json:"period"`
	IdealAnnualRateBasisPoints  int64  `json:"ideal_annual_rate_basis_points"`
	ActualAnnualRateBasisPoints int64  `json:"actual_annual_rate_basis_points"`
	PenaltyBasisPoints          int64  `json:"penalty_basis_points"`
}

// Validate refuses negative rates and an actual annual rate above the ideal
// one. Circulation time "limits, generally speaking, its time of production
// and hence its process of generating surplus-value" (Ch. 5, cited by
// the Ch. 14 spec), so any positive circulation time gives Ideal ≥ Actual; a record
// that says otherwise is a law violation, not a zero penalty.
func (a AnnualSurplusPenalty) Validate() error {
	switch {
	case a.IdealAnnualRateBasisPoints < 0 || a.ActualAnnualRateBasisPoints < 0:
		return fmt.Errorf("%w: rates must be non-negative", ErrInvalidAnnualSurplusPenalty)
	case a.ActualAnnualRateBasisPoints > a.IdealAnnualRateBasisPoints:
		return fmt.Errorf("%w: actual rate %d bp exceeds ideal %d bp; circulation time cannot raise the annual rate",
			ErrInvalidAnnualSurplusPenalty, a.ActualAnnualRateBasisPoints, a.IdealAnnualRateBasisPoints)
	}
	return nil
}

// ComputePenalty returns IdealAnnualRateBasisPoints - ActualAnnualRateBasisPoints.
// It is ≥ 0 for any record that passes Validate. Full annual-rate calculation
// lives in Ch. 16.
func (a AnnualSurplusPenalty) ComputePenalty() int64 {
	return a.IdealAnnualRateBasisPoints - a.ActualAnnualRateBasisPoints
}

// ErrNoProductionTime is returned when a turnover records no time of
// production: there is then no production for circulation to interrupt, and
// no annual rate to compare.
var ErrNoProductionTime = errors.New("circulation: the turnover records no time of production")

// DeriveAnnualSurplusPenalty derives the penalty from a turnover's own times
// (Ch. 14 with Ch. 5 and Ch. 16). The number of turnovers in a year is
// inversely proportional to production + circulation time, and the annual
// surplus-value to that number; so against the ideal of no circulation time
// (10,000 bp) the actual annual rate is production / (production +
// circulation), rounded half-up (#597, R-2d306e).
func DeriveAnnualSurplusPenalty(icID IndustrialCapitalID, period string, productionNanos, circulationNanos int64) (AnnualSurplusPenalty, error) {
	if productionNanos <= 0 || circulationNanos < 0 {
		return AnnualSurplusPenalty{}, ErrNoProductionTime
	}
	total := new(big.Int).Add(big.NewInt(productionNanos), big.NewInt(circulationNanos))
	num := new(big.Int).Mul(big.NewInt(productionNanos), big.NewInt(10000))
	num.Add(num, new(big.Int).Rsh(total, 1))
	actual := num.Quo(num, total).Int64()
	return AnnualSurplusPenalty{
		IndustrialCapitalID:         icID,
		Period:                      period,
		IdealAnnualRateBasisPoints:  10000,
		ActualAnnualRateBasisPoints: actual,
		PenaltyBasisPoints:          10000 - actual,
	}, nil
}
