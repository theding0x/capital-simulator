package circulation

import (
	"errors"
	"math"
	"time"
)

// NaturalProcessKind names the kinds of natural-process production span.
type NaturalProcessKind string

const (
	NaturalRipening     NaturalProcessKind = "ripening"
	NaturalFermentation NaturalProcessKind = "fermentation"
	NaturalTanning      NaturalProcessKind = "tanning"
	NaturalDrying       NaturalProcessKind = "drying"
	NaturalOther        NaturalProcessKind = "other"

	// Ch. 13 (Vol. II) additions — extend the enum with the five long-production-time kinds.
	NaturalAgriculturalGrowth NaturalProcessKind = "agricultural_growth" // corn: seeding → harvest (~280 days)
	NaturalForestGrowth       NaturalProcessKind = "forest_growth"       // timber: 12–100 years
	NaturalAnimalMaturation   NaturalProcessKind = "animal_maturation"   // cattle / horses / wine ageing
	NaturalChemical           NaturalProcessKind = "chemical"            // porcelain firing, bleaching
	NaturalSeasonalRest       NaturalProcessKind = "seasonal_rest"       // winter fallow
)

// NaturalProcessSpanID is a 96-bit hex identifier.
type NaturalProcessSpanID string

func (id NaturalProcessSpanID) IsZero() bool { return id == "" }

// NewNaturalProcessSpanID generates a 96-bit hex identifier via crypto/rand.
func NewNaturalProcessSpanID() NaturalProcessSpanID { return NaturalProcessSpanID(newHexID()) }

// NaturalProcessSpan represents a production sub-span during which the labour
// process has stopped but the natural process continues (grain ripening, wine
// fermenting, leather tanning). Labour is absent; no surplus-value is created.
// §: "grain, wine fermenting in the cellar, tanneries … exposed to chemical processes."
type NaturalProcessSpan struct {
	ID                  NaturalProcessSpanID `json:"id"`
	TurnoverTimeID      TurnoverTimeID       `json:"turnover_time_id"`
	IndustrialCapitalID IndustrialCapitalID  `json:"industrial_capital_id"`
	Process             NaturalProcessKind   `json:"process"`
	DurationNanos       int64                `json:"duration_nanos"`
	StartedAt           time.Time            `json:"started_at"`
}

// LatentProductiveCapitalID is a 96-bit hex identifier.
type LatentProductiveCapitalID string

func (id LatentProductiveCapitalID) IsZero() bool { return id == "" }

// NewLatentProductiveCapitalID generates a 96-bit hex identifier via crypto/rand.
func NewLatentProductiveCapitalID() LatentProductiveCapitalID {
	return LatentProductiveCapitalID(newHexID())
}

// LatentProductiveCapital is means-of-production held in readiness at the
// production site but not yet entering the production process. While
// EnteredProductionAt is nil, this capital creates neither product nor value.
// §: "That part of the latent productive capital held in readiness only as a
// requisite for the productive process acts as a creator of neither products
// nor value. It is fallow capital."
type LatentProductiveCapital struct {
	ID                  LatentProductiveCapitalID `json:"id"`
	TurnoverTimeID      TurnoverTimeID            `json:"turnover_time_id"`
	IndustrialCapitalID IndustrialCapitalID       `json:"industrial_capital_id"`
	Pence               Pence                     `json:"pence"`
	HeldAt              time.Time                 `json:"held_at"`
	// EnteredProductionAt is nil while the capital is still latent.
	EnteredProductionAt *time.Time `json:"entered_production_at,omitempty"`
}

// ErrLatentEntryBeforeHeld is returned when latent capital is said to enter
// production before it was held in readiness: a negative latent span.
var ErrLatentEntryBeforeHeld = errors.New("circulation: entered_production_at cannot precede held_at")

// ErrLatentAlreadyEntered is returned when latent capital that has already
// entered production is entered again; its latent span is closed.
var ErrLatentAlreadyEntered = errors.New("circulation: latent productive capital has already entered production")

// ErrSpanTooLong is returned when a span is too long to count in int64
// nanoseconds (about 292 years): time.Time.Sub would saturate silently.
var ErrSpanTooLong = errors.New("circulation: span exceeds the representable duration")

// ErrNegativeDuration is returned for a natural-process span with negative
// duration_nanos, which would subtract production time.
var ErrNegativeDuration = errors.New("circulation: duration_nanos cannot be negative")

// Validate refuses a latent span that would be negative or that saturates.
func (l LatentProductiveCapital) Validate() error {
	if l.EnteredProductionAt == nil {
		return nil
	}
	if l.EnteredProductionAt.Before(l.HeldAt) {
		return ErrLatentEntryBeforeHeld
	}
	if l.EnteredProductionAt.Sub(l.HeldAt) == time.Duration(math.MaxInt64) {
		return ErrSpanTooLong
	}
	return nil
}

// Validate refuses a negative natural-process span.
func (n NaturalProcessSpan) Validate() error {
	if n.DurationNanos < 0 {
		return ErrNegativeDuration
	}
	return nil
}

// LatentNanos is this capital's contribution to ProductionTime.LatentNanos:
// the time it lay "held in readiness", EnteredProductionAt − HeldAt. While
// the capital is still latent the span is open and contributes nothing yet;
// it is counted once, when the capital enters production (#526, R-930b05).
func (l LatentProductiveCapital) LatentNanos() int64 {
	if l.EnteredProductionAt == nil {
		return 0
	}
	return l.EnteredProductionAt.Sub(l.HeldAt).Nanoseconds()
}

// IsLatent reports whether this capital has not yet entered the production process.
func (l LatentProductiveCapital) IsLatent() bool { return l.EnteredProductionAt == nil }
