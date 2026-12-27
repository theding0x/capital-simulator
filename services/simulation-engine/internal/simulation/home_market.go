package simulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"time"
)

// Ch. 30 — Reaction of the Agricultural Revolution on Industry.
//
// The displacement of agricultural labourers and the destruction of rural
// domestic industry freed both labour and purchasing power, creating the home
// market that industrial capital required. Formerly self-produced subsistence
// goods became commodities; former peasants became wage workers who must now
// buy what they once made.

// DomesticIndustryID is a 96-bit hex identifier for a persisted domestic industry.
type DomesticIndustryID string

// IsZero reports whether the ID is unset.
func (id DomesticIndustryID) IsZero() bool { return id == "" }

// NewDomesticIndustryID generates a 96-bit hex identifier via crypto/rand.
func NewDomesticIndustryID() DomesticIndustryID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return DomesticIndustryID(hex.EncodeToString(b))
}

var (
	// ErrDomesticIndustryNameRequired — the industry must be named.
	ErrDomesticIndustryNameRequired = errors.New("simulation: domestic industry name is required")

	// ErrHouseholdsNonPositive — there must be at least one household engaged.
	ErrHouseholdsNonPositive = errors.New("simulation: households_engaged must be positive")

	// ErrExpropriatedExceedsSeparation — more households cannot be turned out
	// than the stage's separation freed as proletarians (#582, R-a69baf).
	ErrExpropriatedExceedsSeparation = errors.New("simulation: expropriated exceeds the stage's free proletarians")

	// ErrConcentrationGainNegative — concentration under one master cannot
	// reduce output below that of the same workers working apart.
	ErrConcentrationGainNegative = errors.New("simulation: concentration_gain_bp cannot be negative")

	// ErrAnnualOutputNonPositive — the annual output value must be positive.
	ErrAnnualOutputNonPositive = errors.New("simulation: annual_output_pence must be positive")
)

// DomesticIndustry records a pre-capitalist household production unit —
// spinning, weaving, flax work, or other rural putting-out labour.
// When proletarianisation sweeps a region these households are dissolved;
// their output becomes a commodity and their members join the wage-labour market.
type DomesticIndustry struct {
	ID                DomesticIndustryID `json:"id"`
	HistoricalStageID HistoricalStageID  `json:"historical_stage_id"`
	Name              string             `json:"name"`
	HouseholdsEngaged int64              `json:"households_engaged"`
	AnnualOutputPence Pence              `json:"annual_output_pence"`
	CreatedAt         time.Time          `json:"created_at"`
}

// Validate enforces invariants on a DomesticIndustry record.
func (d DomesticIndustry) Validate() error {
	if d.Name == "" {
		return ErrDomesticIndustryNameRequired
	}
	if d.HouseholdsEngaged <= 0 {
		return ErrHouseholdsNonPositive
	}
	if d.AnnualOutputPence <= 0 {
		return ErrAnnualOutputNonPositive
	}
	return nil
}

// ManufactureReunie is Mirabeau's "grand manufactory" — hundreds of workers
// concentrated under a single direction. Concentration disciplines labour and
// captures the full productive advantages of co-operation.
type ManufactureReunie struct {
	Workers     int64 `json:"workers"`
	OutputPence Pence `json:"output_pence"`
}

// ManufactureSeparee is Mirabeau's preferred "discrete workshop" — scattered
// independent producers, each working on their own account. Politically stable
// for petty property but economically inferior to concentrated manufacture.
type ManufactureSeparee struct {
	IndependentProducers int64 `json:"independent_producers"`
	OutputPence          Pence `json:"output_pence"`
}

// HomeMarketFormation records the quantitative result of proletarianisation:
// domestic producers become wage workers, and their formerly self-consumed
// output enters the commodity market.
type HomeMarketFormation struct {
	Period                    string `json:"period"`
	LabourersProletarianised  int64  `json:"labourers_proletarianised"`
	DomesticIndustryDestroyed bool   `json:"domestic_industry_destroyed"`
	NewWageLabourers          int64  `json:"new_wage_labourers"`
	MarketSizePence           Pence  `json:"market_size_pence"`
}

// HomeMarketSize is the aggregate home market created by proletarianisation
// within a historical stage.
type HomeMarketSize struct {
	CommoditisedOutputPence Pence `json:"commoditised_output_pence"`
	WageLabourers           int64 `json:"wage_labourers"`
	HouseholdsEngaged       int64 `json:"households_engaged"`
	ExpropriatedAllocated   int64 `json:"expropriated_allocated"`
}

// ComputeMarketFormation converts domestic producers into wage workers and
// subsistence goods into commodities. Every expropriated household reappears
// as a new wage worker (never more than the industry engaged), and only the expropriated households' share of the
// annual output becomes the commoditised market: "With the setting free of a
// part of the agricultural population, therefore, their former means of
// nourishment were also set free" (Ch. 30). The peasant still on the land
// consumes what he makes; the one cast adrift "must buy their value in the
// form of wages". The home market is created by expropriation, in proportion
// to it — none at zero expropriation, the whole output when the domestic
// industry is destroyed.
// DomesticIndustryDestroyed is true when expropriated >= engaged households.
//
// Invariants:
//   - NewWageLabourers == LabourersProletarianised (conservation law).
//   - LabourersProletarianised == min(expropriated, engaged).
//   - MarketSizePence == AnnualOutputPence × min(expropriated, engaged) / engaged.
func ComputeMarketFormation(di DomesticIndustry, expropriated int64) HomeMarketFormation {
	if expropriated < 0 {
		expropriated = 0
	}
	released := min(expropriated, max(di.HouseholdsEngaged, 0))
	return HomeMarketFormation{
		Period:                    di.Name,
		LabourersProletarianised:  released,
		DomesticIndustryDestroyed: expropriated >= di.HouseholdsEngaged,
		NewWageLabourers:          released,
		MarketSizePence:           commoditisedShare(di, expropriated),
	}
}

// commoditisedShare is the part of a domestic industry's annual output set
// free by expropriating `expropriated` of its households — the means of
// subsistence that now return as commodities. It is capped at the whole
// output, and is zero for an industry with no households.
func commoditisedShare(di DomesticIndustry, expropriated int64) Pence {
	households := di.HouseholdsEngaged
	if households <= 0 || expropriated <= 0 {
		return 0
	}
	if expropriated >= households {
		return di.AnnualOutputPence
	}
	// Split the division so output × expropriated cannot overflow int64.
	per := di.AnnualOutputPence / Pence(households)
	rem := di.AnnualOutputPence % Pence(households)
	return per*Pence(expropriated) + rem*Pence(expropriated)/Pence(households)
}

// ComputeMarketFormationWithinSeparation is ComputeMarketFormation bound by a
// Ch. 26 ProducerSeparation: the households turned out of domestic industry
// are proletarians the stage freed, so their number cannot exceed
// sep.FreeProletarians (ErrExpropriatedExceedsSeparation). The separation
// itself must be valid.
func ComputeMarketFormationWithinSeparation(di DomesticIndustry, expropriated int64, sep ProducerSeparation) (HomeMarketFormation, error) {
	if err := sep.Validate(); err != nil {
		return HomeMarketFormation{}, err
	}
	if expropriated > sep.FreeProletarians {
		return HomeMarketFormation{}, ErrExpropriatedExceedsSeparation
	}
	return ComputeMarketFormation(di, expropriated), nil
}

// AggregateHomeMarket sums the home market created across the domestic
// industries of a historical stage by `expropriated` households turned out.
// Expropriated households are allocated across industries in registration
// order, each industry taking at most its HouseholdsEngaged, and each
// allocation goes through ComputeMarketFormation, so an industry's market is
// its output share in proportion to the households expropriated from it.
//
// One expropriated household is taken as one proletarianised labourer (a
// household supplies one wage-labourer to the market; Ch. 30 gives no
// ratio) — the equivalence the stage's labourers_expropriated is compared
// against. Marx's further split of the market into the v and c materials of
// the new capitalist (Ch. 30 passim) is not modelled: the text gives no
// magnitudes (PARTIAL, #582 R-6722aa).
func AggregateHomeMarket(industries []DomesticIndustry, expropriated int64) HomeMarketSize {
	remaining := max(expropriated, 0)
	var size HomeMarketSize
	for _, d := range industries {
		size.HouseholdsEngaged += d.HouseholdsEngaged
		take := min(remaining, max(d.HouseholdsEngaged, 0))
		remaining -= take
		f := ComputeMarketFormation(d, take)
		size.CommoditisedOutputPence += f.MarketSizePence
		size.WageLabourers += f.NewWageLabourers
	}
	size.ExpropriatedAllocated = size.WageLabourers
	return size
}

// ManufactureOutputs compares the same workers brought under one roof
// (ManufactureReunie, Mirabeau's "manufacture réunie") with the same workers
// working apart (ManufactureSeparee). Separate output is workers x
// perWorkerOutput; concentrated output adds concentrationGainBP basis points
// of gain: workers x perWorkerOutput x (10000 + gain) / 10000, rounded.
//
// The gain is the model's own parameter. Marx's Ch. 30 footnote (l.35) reports
// Mirabeau as in fact favouring the separate workshops, so the direction
// reunie >= separee at gain >= 0 is the simulation's claim about capitalist
// concentration, not Marx's quotation (PARTIAL, #582 R-6cba5c).
func ManufactureOutputs(workers int64, perWorkerOutput Pence, concentrationGainBP int64) (ManufactureReunie, ManufactureSeparee, error) {
	if workers <= 0 {
		return ManufactureReunie{}, ManufactureSeparee{}, ErrHouseholdsNonPositive
	}
	if perWorkerOutput <= 0 {
		return ManufactureReunie{}, ManufactureSeparee{}, ErrAnnualOutputNonPositive
	}
	if concentrationGainBP < 0 {
		return ManufactureReunie{}, ManufactureSeparee{}, ErrConcentrationGainNegative
	}
	apart := Pence(workers) * perWorkerOutput
	together := Pence(math.Round(float64(apart) * float64(10000+concentrationGainBP) / 10000))
	return ManufactureReunie{Workers: workers, OutputPence: together},
		ManufactureSeparee{IndependentProducers: workers, OutputPence: apart}, nil
}
