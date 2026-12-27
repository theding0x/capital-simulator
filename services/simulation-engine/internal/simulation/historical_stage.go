package simulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"time"
)

// Ch. 26 — The Secret of Primitive Accumulation.
//
// Primitive accumulation is the historical pre-condition of capitalist
// production: a process that separates producers from the means of
// production, generating on one side a free wage-labourer class and on
// the other a concentrated ownership of capital. The types below let the
// simulation seed a starting CapitalStock and a free-proletarian supply
// from a named historical stage rather than treating them as given.

// HistoricalStageID is a 96-bit hex identifier for a persisted stage.
type HistoricalStageID string

// IsZero reports whether the ID is unset.
func (id HistoricalStageID) IsZero() bool { return id == "" }

// NewHistoricalStageID generates a 96-bit hex identifier via crypto/rand.
func NewHistoricalStageID() HistoricalStageID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return HistoricalStageID(hex.EncodeToString(b))
}

// PrimitiveAccumulation records a single historical episode: a period,
// the method by which producers were separated from their means
// (enclosure, expropriation, colonial seizure), the count of labourers
// affected, and the resulting concentration of capital.
type PrimitiveAccumulation struct {
	Period                string `json:"period"`
	Method                string `json:"method"`
	LabourersExpropriated int64  `json:"labourers_expropriated"`
	CapitalFormed         Pence  `json:"capital_formed"`
}

// ErrCapitalFormedNonPositive — primitive accumulation always results in
// a positive capital stock, however it was obtained.
var ErrCapitalFormedNonPositive = errors.New("simulation: primitive accumulation must form positive capital")

// ErrLabourersNegative — labourers_expropriated cannot be negative.
var ErrLabourersNegative = errors.New("simulation: labourers_expropriated cannot be negative")

// ErrSeparationMismatch — the proletariat cannot be larger than the number
// dispossessed: free_proletarians must not exceed displaced_workers (not
// every dispossessed producer becomes a free wage-labourer — Ch. 27 l.43ff,
// Ch. 28 — but no free proletarian appears from nowhere).
var ErrSeparationMismatch = errors.New("simulation: free_proletarians cannot exceed displaced_workers")

// ErrDisplacedExceedsPreCapitalist — a stage cannot dispossess more
// producers than the pre-capitalist population contained (#582, R-44f336).
var ErrDisplacedExceedsPreCapitalist = errors.New("simulation: displaced_workers cannot exceed pre_capitalist_workers")

// ErrCompositionRatioOutOfRange — the organic composition ratio must lie in
// [0, 1); out-of-range ratios are rejected, never silently clamped
// (#582, R-8338b1).
var ErrCompositionRatioOutOfRange = errors.New("simulation: composition_ratio must be in [0, 1)")

// ErrNoSeparation — capital with a variable part cannot be seeded where no
// producer has been separated from the means of production: there is no free
// labourer to buy labour-power from (Ch. 26).
var ErrNoSeparation = errors.New("simulation: cannot seed variable capital: the stage has no free proletarians")

// ErrStageEmpty — a historical stage must include at least one episode.
var ErrStageEmpty = errors.New("simulation: historical stage must include at least one primitive accumulation")

// Validate enforces invariants on a single primitive-accumulation episode.
func (p PrimitiveAccumulation) Validate() error {
	if p.CapitalFormed <= 0 {
		return ErrCapitalFormedNonPositive
	}
	if p.LabourersExpropriated < 0 {
		return ErrLabourersNegative
	}
	return nil
}

// ProducerSeparation records the structural divide on which wage-labour
// rests: a pre-capitalist population of working producers is reduced by
// dispossession, and the dispossessed reappear on the labour market as free
// proletarians. The invariant is a chain of inequalities,
//
//	FreeProletarians <= DisplacedWorkers <= PreCapitalistWorkers
//
// (#582, R-29a14e, R-44f336): no more can be dispossessed than existed, and
// not every dispossessed producer becomes a free wage-labourer — some
// emigrate, turn vagabond, or perish under the bloody legislation of Ch. 28.
type ProducerSeparation struct {
	PreCapitalistWorkers int64 `json:"pre_capitalist_workers"`
	DisplacedWorkers     int64 `json:"displaced_workers"`
	FreeProletarians     int64 `json:"free_proletarians"`
}

// Validate enforces FreeProletarians <= DisplacedWorkers <= PreCapitalistWorkers.
func (s ProducerSeparation) Validate() error {
	if s.PreCapitalistWorkers < 0 || s.DisplacedWorkers < 0 || s.FreeProletarians < 0 {
		return ErrLabourersNegative
	}
	if s.DisplacedWorkers > s.PreCapitalistWorkers {
		return ErrDisplacedExceedsPreCapitalist
	}
	if s.FreeProletarians > s.DisplacedWorkers {
		return ErrSeparationMismatch
	}
	return nil
}

// HistoricalStage is a named epoch grouping primitive-accumulation
// episodes. England 15th–18th c. is the canonical example: enclosure,
// statutory wage-fixing, and colonial plunder together build up the
// initial capital and free-proletarian supply that the Ch. 23/24
// reproduction loop then takes as its starting point.
type HistoricalStage struct {
	ID                     HistoricalStageID       `json:"id"`
	Name                   string                  `json:"name"`
	Description            string                  `json:"description"`
	PrimitiveAccumulations []PrimitiveAccumulation `json:"primitive_accumulations"`
	CreatedAt              time.Time               `json:"created_at"`
}

// Validate enforces invariants on the stage and every episode it contains.
func (h HistoricalStage) Validate() error {
	if h.Name == "" {
		return errors.New("simulation: historical stage name is required")
	}
	if len(h.PrimitiveAccumulations) == 0 {
		return ErrStageEmpty
	}
	for _, p := range h.PrimitiveAccumulations {
		if err := p.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// TotalCapitalFormed sums the capital formed across every episode in the stage.
func (h HistoricalStage) TotalCapitalFormed() Pence {
	var total Pence
	for _, p := range h.PrimitiveAccumulations {
		total += p.CapitalFormed
	}
	return total
}

// TotalLabourersExpropriated sums the labourers dispossessed across every
// episode in the stage — these become the supply side of the labour market.
func (h HistoricalStage) TotalLabourersExpropriated() int64 {
	var total int64
	for _, p := range h.PrimitiveAccumulations {
		total += p.LabourersExpropriated
	}
	return total
}

// SeparationFromStage projects a HistoricalStage onto a ProducerSeparation,
// given the pre-capitalist working population the stage acts upon. Every
// dispossessed producer is taken to become a free proletarian (the stage
// records labourers expropriated, not those lost on the way — use
// SeparationForStage, which applies the Ch. 27 episodes that distinguish
// them). A stage that
// dispossesses more workers than the pre-capitalist population holds is an
// error (ErrDisplacedExceedsPreCapitalist), not clamped.
func SeparationFromStage(h HistoricalStage, preCapitalistWorkers int64) (ProducerSeparation, error) {
	displaced := h.TotalLabourersExpropriated()
	sep := ProducerSeparation{
		PreCapitalistWorkers: preCapitalistWorkers,
		DisplacedWorkers:     displaced,
		FreeProletarians:     displaced,
	}
	if err := sep.Validate(); err != nil {
		return ProducerSeparation{}, err
	}
	return sep, nil
}

// SeparationFromTransition projects an AgrarianTransition (Ch. 27) onto a
// ProducerSeparation: the peasants dispossessed across its episodes are the
// displaced workers, and the proletariat it produced (TotalProletarians) are
// the free proletarians (#582, R-29a14e).
func SeparationFromTransition(t AgrarianTransition, preCapitalistWorkers int64) (ProducerSeparation, error) {
	sep := ProducerSeparation{
		PreCapitalistWorkers: preCapitalistWorkers,
		DisplacedWorkers:     t.SumPeasantsDispossessed(),
		FreeProletarians:     t.TotalProletarians,
	}
	if err := sep.Validate(); err != nil {
		return ProducerSeparation{}, err
	}
	return sep, nil
}

// SeedCapitalStock derives a starting CapitalStock from a historical stage,
// given the organic composition ratio applied to the aggregate capital
// formed. Constant capital takes round(ratio * total); variable capital takes
// the complement, so constant + variable == total in all cases. A ratio
// outside [0, 1) is ErrCompositionRatioOutOfRange. A non-zero variable part
// with no free proletarians in sep is ErrNoSeparation.
func SeedCapitalStock(h HistoricalStage, sep ProducerSeparation, compositionRatio float64) (CapitalStock, error) {
	if compositionRatio < 0 || compositionRatio >= 1 || math.IsNaN(compositionRatio) {
		return CapitalStock{}, ErrCompositionRatioOutOfRange
	}
	total := h.TotalCapitalFormed()
	if total <= 0 {
		return CapitalStock{}, nil
	}
	constant := Pence(math.Round(float64(total) * compositionRatio))
	if total > constant && sep.FreeProletarians <= 0 {
		return CapitalStock{}, ErrNoSeparation
	}
	return CapitalStock{ConstantCapital: constant, VariableCapital: total - constant}, nil
}

// SeedCapitalStockByWage derives a starting CapitalStock from the stage when
// the wage is known: variable capital is the wage bill of the free
// proletarians, v = min(total, freeProletarians x wagePence), and constant
// capital is the remainder c = total - v (#582, R-8338b1). The composition
// is thereby a result of the stage's own labour supply, not an input.
//
// The stage's capital and labourer magnitudes are illustrative and are not
// commensurable with one another, so v may saturate at the total capital
// (leaving c = 0) when the free proletarians' wage bill exceeds it.
func SeedCapitalStockByWage(h HistoricalStage, freeProletarians, wagePence int64) CapitalStock {
	total := h.TotalCapitalFormed()
	if total <= 0 || freeProletarians <= 0 || wagePence <= 0 {
		return CapitalStock{ConstantCapital: max(total, 0)}
	}
	variable := total
	if freeProletarians <= int64(total)/wagePence {
		variable = Pence(freeProletarians * wagePence)
	}
	return CapitalStock{ConstantCapital: total - variable, VariableCapital: variable}
}
