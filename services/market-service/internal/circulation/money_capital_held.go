// Vol. II Ch. 14 — the money-capital held for M—C, and the money-capital a
// change in the speed of circulation sets free or ties up (#526, R-87a02c,
// R-f03bc3).
//
// Ch. 14: "What must also be considered, and primarily so, is the amount of
// that part of the advanced capital which is always to be available in the
// form of money, in the condition of money-capital." The time of buying and
// the distance of the market make it "necessary to purchase raw material for
// a longer period and have it available in the form of a productive supply
// ... it increases the amount of capital to be advanced at one time, and the
// time for which it must be advanced". The part "reconverted into wages, is
// just as continually expended again at short intervals. But another portion,
// namely that which is to be reconverted into raw material, etc., must be
// accumulated for rather long periods, as a reserve fund for either buying or
// paying."
package circulation

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrInvalidMoneyCapitalAdvance is returned for a negative or
	// out-of-range outlay, interval or distance.
	ErrInvalidMoneyCapitalAdvance = errors.New("circulation: invalid money-capital advance")

	// ErrInvalidSpeedImprovement is returned for an improvement with no
	// market, an unknown reason or an out-of-range lag rate.
	ErrInvalidSpeedImprovement = errors.New("circulation: invalid circulation-speed improvement")

	// ErrSpeedImprovementMismatch is returned when an improvement is applied
	// to a relation of another market, whose rate is not the improvement's
	// old rate, or which came into force after the improvement.
	ErrSpeedImprovementMismatch = errors.New("circulation: speed improvement does not match the distance-lag relation")

	// ErrRelationSuperseded is returned when a relation that a later
	// improvement replaced is used for a phase opened after that improvement.
	ErrRelationSuperseded = errors.New("circulation: distance-lag relation was superseded by a speed improvement")
)

// Bounds that keep every product below int64. The tightest is
// MoneyCapitalEffect: 2 × MaxLagMinutesPerKm × MaxRouteMeters/1000 minutes
// × MaxDailyOutlayPence ≈ 8.0e18, under the int64 maximum of 9.22e18;
// raising any bound needs that product rechecked
// (TestSpeedImprovement_EffectExtremesDoNotOverflow).
const (
	MaxDailyOutlayPence Pence = 1_000_000_000 // about £4.2m a day
	MaxAdvanceDays      int64 = 36_500        // a century
	MaxRouteMeters      int64 = 40_075_000    // once round the earth
	MaxLagMinutesPerKm  int64 = 100_000
	// MaxMarketIDLength matches the VARCHAR(64) market_id columns.
	MaxMarketIDLength = 64

	minutesPerDay int64 = 24 * 60
)

// MoneyCapitalAdvance is a business's daily outlays and the intervals over
// which its money must be held or advanced. Days are whole calendar days.
type MoneyCapitalAdvance struct {
	// WagesPencePerDay is the variable capital laid out each day.
	WagesPencePerDay Pence `json:"wages_pence_per_day"`
	// MaterialsPencePerDay is the circulating constant capital (raw
	// material, etc.) consumed each day.
	MaterialsPencePerDay Pence `json:"materials_pence_per_day"`
	// WageIntervalDays is the interval at which wages are paid: the wage
	// money is "continually expended again at short intervals".
	WageIntervalDays int64 `json:"wage_interval_days"`
	// SupplyRenewalDays is the time between purchases of the productive
	// supply, set by "the times of the renewal of this supply" (London's
	// wool sales "every three months").
	SupplyRenewalDays int64 `json:"supply_renewal_days"`
	// ReturnDays is the time before the money returns: transit to the
	// market, the selling time, and the return of the money (India: four
	// months out and four back).
	ReturnDays int64 `json:"return_days"`
}

// MoneyCapitalAdvanceResult is what the advance requires.
type MoneyCapitalAdvanceResult struct {
	// WageFundPence is the money held for wages: one wage interval of v.
	WageFundPence Pence `json:"wage_fund_pence"`
	// MaterialReservePence is the reserve accumulated for the next lump-sum
	// purchase of the supply: one renewal interval of circulating c. It is
	// also the productive supply bought at one time.
	MaterialReservePence Pence `json:"material_reserve_pence"`
	// MoneyCapitalHeldPence is "the part always available as money-capital".
	MoneyCapitalHeldPence Pence `json:"money_capital_held_pence"`
	// AdvanceAgainstReturnPence is the daily outlay advanced over the
	// return time, before the first money comes back.
	AdvanceAgainstReturnPence Pence `json:"advance_against_return_pence"`
	// TotalAdvancePence is AdvanceAgainstReturnPence + MoneyCapitalHeldPence.
	TotalAdvancePence Pence `json:"total_advance_pence"`
}

// Validate refuses negative outlays, non-positive intervals and values past
// the bounds.
func (a MoneyCapitalAdvance) Validate() error {
	switch {
	case a.WagesPencePerDay < 0 || a.MaterialsPencePerDay < 0:
		return fmt.Errorf("%w: outlays cannot be negative", ErrInvalidMoneyCapitalAdvance)
	case a.WagesPencePerDay > MaxDailyOutlayPence || a.MaterialsPencePerDay > MaxDailyOutlayPence:
		return fmt.Errorf("%w: a daily outlay exceeds %d pence", ErrInvalidMoneyCapitalAdvance, MaxDailyOutlayPence)
	case a.WageIntervalDays < 1 || a.SupplyRenewalDays < 1:
		return fmt.Errorf("%w: the wage and renewal intervals must be at least one day", ErrInvalidMoneyCapitalAdvance)
	case a.ReturnDays < 0:
		return fmt.Errorf("%w: return time cannot be negative", ErrInvalidMoneyCapitalAdvance)
	case a.WageIntervalDays > MaxAdvanceDays || a.SupplyRenewalDays > MaxAdvanceDays || a.ReturnDays > MaxAdvanceDays:
		return fmt.Errorf("%w: an interval exceeds %d days", ErrInvalidMoneyCapitalAdvance, MaxAdvanceDays)
	}
	return nil
}

// Compute returns the money-capital the advance requires.
func (a MoneyCapitalAdvance) Compute() (MoneyCapitalAdvanceResult, error) {
	if err := a.Validate(); err != nil {
		return MoneyCapitalAdvanceResult{}, err
	}
	var r MoneyCapitalAdvanceResult
	r.WageFundPence = a.WagesPencePerDay * Pence(a.WageIntervalDays)
	r.MaterialReservePence = a.MaterialsPencePerDay * Pence(a.SupplyRenewalDays)
	r.MoneyCapitalHeldPence = r.WageFundPence + r.MaterialReservePence
	r.AdvanceAgainstReturnPence = (a.WagesPencePerDay + a.MaterialsPencePerDay) * Pence(a.ReturnDays)
	r.TotalAdvancePence = r.AdvanceAgainstReturnPence + r.MoneyCapitalHeldPence
	return r, nil
}

// MoneyCapitalChangeKind names the direction of a speed change's effect.
type MoneyCapitalChangeKind string

const (
	MoneyCapitalSetFree   MoneyCapitalChangeKind = "set_free"
	MoneyCapitalTiedUp    MoneyCapitalChangeKind = "tied_up"
	MoneyCapitalUnchanged MoneyCapitalChangeKind = "unchanged"
)

// MoneyCapitalChange is the money-capital a change in the lag rate sets free
// or ties up on one route.
type MoneyCapitalChange struct {
	Kind MoneyCapitalChangeKind `json:"kind"`
	// CirculationMinutesChange is the change in circulation time over both
	// legs, the commodity's trip out and the money's return; negative when
	// circulation is faster.
	CirculationMinutesChange int64 `json:"circulation_minutes_change"`
	// AmountPence is the money-capital set free or tied up (never negative).
	AmountPence Pence `json:"amount_pence"`
}

// Validate refuses an improvement with no market, an unknown reason, a lag
// rate outside 0..MaxLagMinutesPerKm, or equal old and new rates.
func (c CirculationSpeedImprovement) Validate() error {
	if c.MarketID == "" || len(c.MarketID) > MaxMarketIDLength {
		return fmt.Errorf("%w: market_id must be 1..%d bytes", ErrInvalidSpeedImprovement, MaxMarketIDLength)
	}
	if c.OldLagMinutesPerKm == c.NewLagMinutesPerKm {
		return fmt.Errorf("%w: old and new lag rates are equal; nothing changed", ErrInvalidSpeedImprovement)
	}
	if !c.Reason.Valid() {
		return fmt.Errorf("%w: unknown reason %q", ErrInvalidSpeedImprovement, c.Reason)
	}
	return c.validateRates()
}

func (c CirculationSpeedImprovement) validateRates() error {
	for _, v := range []int64{c.OldLagMinutesPerKm, c.NewLagMinutesPerKm} {
		if v < 0 || v > MaxLagMinutesPerKm {
			return fmt.Errorf("%w: lag rate %d outside 0..%d min/km", ErrInvalidSpeedImprovement, v, MaxLagMinutesPerKm)
		}
	}
	return nil
}

// Valid reports whether r is one of the named reasons.
func (r CirculationSpeedReason) Valid() bool {
	switch r {
	case ReasonTelegraph, ReasonSteamship, ReasonTelephone, ReasonRailway, ReasonOther:
		return true
	}
	return false
}

// MoneyCapitalEffect returns the money-capital the change in lag sets free
// or ties up on a route of distanceMeters, for a business laying out
// outlayPerDay. The change applies to both legs, as in Marx's India case
// (four months out, four for the money's return). The minutes per leg are
// truncated to whole minutes, as in MaxLagMinutes; the amount is the outlay
// over the days gained or lost, rounded half-up to the penny.
func (c CirculationSpeedImprovement) MoneyCapitalEffect(distanceMeters int64, outlayPerDay Pence) (MoneyCapitalChange, error) {
	if err := c.validateRates(); err != nil {
		return MoneyCapitalChange{}, err
	}
	if distanceMeters < 0 || distanceMeters > MaxRouteMeters {
		return MoneyCapitalChange{}, fmt.Errorf("%w: distance outside 0..%d m", ErrInvalidMoneyCapitalAdvance, MaxRouteMeters)
	}
	if outlayPerDay < 0 || outlayPerDay > MaxDailyOutlayPence {
		return MoneyCapitalChange{}, fmt.Errorf("%w: daily outlay outside 0..%d pence", ErrInvalidMoneyCapitalAdvance, MaxDailyOutlayPence)
	}
	perLeg := (c.NewLagMinutesPerKm - c.OldLagMinutesPerKm) * distanceMeters / 1000
	change := MoneyCapitalChange{CirculationMinutesChange: 2 * perLeg}
	minutes := change.CirculationMinutesChange
	switch {
	case minutes < 0:
		change.Kind = MoneyCapitalSetFree
		minutes = -minutes
	case minutes > 0:
		change.Kind = MoneyCapitalTiedUp
	default:
		change.Kind = MoneyCapitalUnchanged
		return change, nil
	}
	change.AmountPence = Pence((int64(outlayPerDay)*minutes + minutesPerDay/2) / minutesPerDay)
	return change, nil
}

// Apply closes rel at the improvement and returns it with the relation that
// replaces it: same market and distance, the new rate, in force from
// EffectiveAt. The old row is kept for backward queries.
func (c CirculationSpeedImprovement) Apply(rel DistanceLagRelation) (closed, next DistanceLagRelation, err error) {
	if rel.SupersededAt != nil {
		return rel, DistanceLagRelation{}, fmt.Errorf("%w: relation %s was closed at %s", ErrRelationSuperseded, rel.ID, rel.SupersededAt.Format(time.RFC3339))
	}
	if rel.MarketID != c.MarketID {
		return rel, DistanceLagRelation{}, fmt.Errorf("%w: relation is for %q, improvement for %q", ErrSpeedImprovementMismatch, rel.MarketID, c.MarketID)
	}
	if rel.LagMinutesPerKm != c.OldLagMinutesPerKm {
		return rel, DistanceLagRelation{}, fmt.Errorf("%w: relation rate %d min/km, improvement's old rate %d", ErrSpeedImprovementMismatch, rel.LagMinutesPerKm, c.OldLagMinutesPerKm)
	}
	if c.EffectiveAt.Before(rel.CreatedAt) {
		return rel, DistanceLagRelation{}, fmt.Errorf("%w: improvement predates the relation", ErrSpeedImprovementMismatch)
	}
	at := c.EffectiveAt
	closed = rel
	closed.SupersededAt = &at
	next = DistanceLagRelation{
		ID:              NewDistanceLagRelationID(),
		MarketID:        rel.MarketID,
		DistanceMeters:  rel.DistanceMeters,
		LagMinutesPerKm: c.NewLagMinutesPerKm,
		CreatedAt:       at,
	}
	return closed, next, nil
}

// InForceAt reports whether the relation's rate held at t: from CreatedAt
// until, not including, SupersededAt.
func (d DistanceLagRelation) InForceAt(t time.Time) bool {
	if t.Before(d.CreatedAt) {
		return false
	}
	return d.SupersededAt == nil || t.Before(*d.SupersededAt)
}

// CheckInForce returns ErrRelationSuperseded when a phase opened at or after
// the improvement that closed d. A phase opened before d came into force is
// not refused, since relations entered by hand carry their entry time.
func (d DistanceLagRelation) CheckInForce(openedAt time.Time) error {
	if d.SupersededAt != nil && !openedAt.Before(*d.SupersededAt) {
		return fmt.Errorf("%w: phase opened %s, relation closed %s", ErrRelationSuperseded,
			openedAt.Format(time.RFC3339), d.SupersededAt.Format(time.RFC3339))
	}
	return nil
}

// SpeedImprovementApplied is an improvement with the relations it closed and
// the relations that replace them.
type SpeedImprovementApplied struct {
	Improvement CirculationSpeedImprovement `json:"improvement"`
	Superseded  []DistanceLagRelation       `json:"superseded"`
	Created     []DistanceLagRelation       `json:"created"`
}

// ApplyToRelations applies c to every open relation of its market in rels,
// all or nothing: one open relation that the improvement does not match
// refuses the whole improvement. Relations of other markets are skipped. A
// market with no relations at all records the improvement alone; a market
// whose relations are all closed is refused, since every close inserts a
// replacement, so that state means another improvement got there first.
func (c CirculationSpeedImprovement) ApplyToRelations(rels []DistanceLagRelation) (SpeedImprovementApplied, error) {
	out := SpeedImprovementApplied{Improvement: c, Superseded: []DistanceLagRelation{}, Created: []DistanceLagRelation{}}
	if err := c.Validate(); err != nil {
		return out, err
	}
	closedOnly := false
	for _, rel := range rels {
		if rel.MarketID != c.MarketID {
			continue
		}
		if rel.SupersededAt != nil {
			closedOnly = true
			continue
		}
		closed, next, err := c.Apply(rel)
		if err != nil {
			return SpeedImprovementApplied{}, err
		}
		out.Superseded = append(out.Superseded, closed)
		out.Created = append(out.Created, next)
	}
	if closedOnly && len(out.Superseded) == 0 {
		return SpeedImprovementApplied{}, fmt.Errorf("%w: market %q has no open relation", ErrSpeedImprovementMismatch, c.MarketID)
	}
	return out, nil
}
