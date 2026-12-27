package simulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

// Ch. 27 — Expropriation of the Agricultural Population.
//
// The English enclosures (15th–18th c.) are Marx's paradigm case of how
// capital dispossesses the peasantry from the land. Each EnclosureEvent
// records one wave: the period, the acreage seized, the population driven
// off, and the beneficiary landlord class. Together they give substance to
// the abstract "expropriation of the agricultural producer" that underlies
// all subsequent capitalist development.

// EnclosureEventID is a 96-bit hex identifier for a persisted enclosure event.
type EnclosureEventID string

// IsZero reports whether the ID is unset.
func (id EnclosureEventID) IsZero() bool { return id == "" }

// NewEnclosureEventID generates a 96-bit hex identifier via crypto/rand.
func NewEnclosureEventID() EnclosureEventID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return EnclosureEventID(hex.EncodeToString(b))
}

var (
	// ErrAcresNonPositive — an enclosure event must seize a positive acreage.
	ErrAcresNonPositive = errors.New("simulation: acres_enclosed must be positive")

	// ErrPopulationNegative — population_displaced cannot be negative.
	ErrPopulationNegative = errors.New("simulation: population_displaced cannot be negative")

	// ErrBeneficiaryRequired — the beneficiary landlord class must be named.
	ErrBeneficiaryRequired = errors.New("simulation: beneficiary is required")

	// ErrPeriodRequired — the historical period must be named.
	ErrPeriodRequired = errors.New("simulation: period is required")
)

// ErrEnclosureExceedsStage — the population displaced by the enclosure events
// linked to a historical stage cannot exceed the labourers that stage records
// as expropriated (#582, R-f5a6f0).
var ErrEnclosureExceedsStage = errors.New("simulation: displaced population of linked enclosure events exceeds the stage's labourers_expropriated")

// EnclosureEvent records a single wave of agricultural expropriation: the
// period in which it occurred, the acreage of common or peasant land seized,
// the population of producers driven from the land, and the class of
// beneficiaries who appropriated it.
//
// HistoricalStageID optionally links the wave to the Ch. 26 stage it forms
// part of (R-f5a6f0); NewProletarians is the number of those displaced who
// became free wage-labourers (R-50f24d) — never more than PopulationDisplaced.
type EnclosureEvent struct {
	ID                  EnclosureEventID  `json:"id"`
	HistoricalStageID   HistoricalStageID `json:"historical_stage_id,omitempty"`
	Period              string            `json:"period"`
	AcresEnclosed       int64             `json:"acres_enclosed"`
	PopulationDisplaced int64             `json:"population_displaced"`
	NewProletarians     int64             `json:"new_proletarians"`
	Beneficiary         string            `json:"beneficiary"`
	CreatedAt           time.Time         `json:"created_at"`
}

// Enclosure projects the event onto the Ch. 27 acre-conservation record: the
// acres enclosed from the commons reappear, acre for acre, as private land.
func (e EnclosureEvent) Enclosure() Enclosure {
	return Enclosure{Period: e.Period, CommonAcres: e.AcresEnclosed, PrivateAcres: e.AcresEnclosed}
}

// Episode projects the event onto an ExpropriationEpisode: the population
// displaced are the peasants dispossessed.
func (e EnclosureEvent) Episode() ExpropriationEpisode {
	return ExpropriationEpisode{
		Period:               e.Period,
		PeasantsDispossessed: e.PopulationDisplaced,
		NewProletarians:      e.NewProletarians,
	}
}

// Validate enforces invariants on an enclosure event, including those of its
// Enclosure and ExpropriationEpisode projections.
func (e EnclosureEvent) Validate() error {
	if e.Period == "" {
		return ErrPeriodRequired
	}
	if e.AcresEnclosed <= 0 {
		return ErrAcresNonPositive
	}
	if e.PopulationDisplaced < 0 {
		return ErrPopulationNegative
	}
	if e.Beneficiary == "" {
		return ErrBeneficiaryRequired
	}
	if err := e.Enclosure().Validate(); err != nil {
		return err
	}
	return e.Episode().Validate()
}

// TransitionFromEvents folds enclosure events into the AgrarianTransition they
// jointly make: one episode per event, TotalProletarians their sum.
func TransitionFromEvents(events []EnclosureEvent) (AgrarianTransition, error) {
	t := AgrarianTransition{Episodes: make([]ExpropriationEpisode, 0, len(events))}
	for _, e := range events {
		ep := e.Episode()
		t.Episodes = append(t.Episodes, ep)
		t.TotalProletarians += ep.NewProletarians
	}
	if err := t.Validate(); err != nil {
		return AgrarianTransition{}, err
	}
	return t, nil
}

// CheckEnclosureWithinStage verifies that adding `next` to the events already
// linked to the stage keeps the total displaced population within
// stage.TotalLabourersExpropriated() (ErrEnclosureExceedsStage otherwise).
func CheckEnclosureWithinStage(stage HistoricalStage, linked []EnclosureEvent, next EnclosureEvent) error {
	displaced := next.PopulationDisplaced
	for _, e := range linked {
		displaced += e.PopulationDisplaced
	}
	if displaced > stage.TotalLabourersExpropriated() {
		return ErrEnclosureExceedsStage
	}
	return nil
}

// SeparationForStage is SeparationFromStage corrected by what Ch. 27 records:
// for the linked events that state how many of those displaced became free
// wage-labourers (NewProletarians > 0), the remainder is not counted among the
// free proletarians. NewProletarians == 0 means the figure is not recorded;
// those displaced, like the rest of the stage's expropriated, are all taken to
// become proletarians.
func SeparationForStage(h HistoricalStage, linked []EnclosureEvent, preCapitalistWorkers int64) (ProducerSeparation, error) {
	sep, err := SeparationFromStage(h, preCapitalistWorkers)
	if err != nil {
		return ProducerSeparation{}, err
	}
	recorded := make([]EnclosureEvent, 0, len(linked))
	for _, e := range linked {
		if e.NewProletarians > 0 {
			recorded = append(recorded, e)
		}
	}
	t, err := TransitionFromEvents(recorded)
	if err != nil {
		return ProducerSeparation{}, err
	}
	episodes, err := SeparationFromTransition(t, preCapitalistWorkers)
	if err != nil {
		return ProducerSeparation{}, err
	}
	sep.FreeProletarians -= episodes.DisplacedWorkers - episodes.FreeProletarians
	if err := sep.Validate(); err != nil {
		return ProducerSeparation{}, err
	}
	return sep, nil
}
