// Package rent — Ch. 47 types: Genesis of Capitalist Ground-Rent.
// Traces rent's historical evolution through three pre-capitalist forms —
// labour-rent (direct surplus-labour on the lord's land), product-rent
// (a portion of the product delivered), and money-rent (a money sum; the
// transitional form) — to fully developed capitalist ground-rent, which
// requires the three-class separation of landowner, capitalist, and labourer.
// The small peasant proprietor conflates rent, profit, and wages into one
// undifferentiated income.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Ch. 47 sentinel errors.
var (
	// ErrInvalidRentFormStage is returned when a stage is outside 1..4.
	ErrInvalidRentFormStage = errors.New("rent: stage must be 1..4")

	// ErrRentTransitionNotProgressive is returned when a transition is not strictly
	// progressive (FromStage < ToStage). Rent evolves one way through history.
	ErrRentTransitionNotProgressive = errors.New("rent: rent-form transition must be progressive (from_stage < to_stage)")

	// ErrInvalidOutcomeBranch is returned when a transition's outcome branch is
	// neither capitalist_tenancy nor peasant_freehold.
	ErrInvalidOutcomeBranch = errors.New("rent: outcome_branch must be capitalist_tenancy or peasant_freehold")

	// ErrClassesNotSeparated is returned when the landowner, capitalist and
	// labourer of a capitalist-rent record are not three distinct, named parties.
	ErrClassesNotSeparated = errors.New("rent: capitalist ground-rent requires landowner, capitalist and labourer to be three distinct classes")

	// ErrCapitalistRentSurplusForm is returned when a stage-4 record gives any
	// surplus form but surplus_profit.
	ErrCapitalistRentSurplusForm = errors.New("rent: capitalist ground-rent is an excess over the average profit: surplus_form must be surplus_profit")
)

// SurplusFormSurplusProfit is the surplus form of capitalist ground-rent: the
// excess of the surplus-labour over the part the capitalist keeps as average
// profit (Ch. 47). It is not a deduction from that profit; a payment that cuts
// into it "does not constitute rent" (section I).
const SurplusFormSurplusProfit = "surplus_profit"

// RentFormStage enumerates the historically ordered stages of rent.
type RentFormStage int

const (
	RentFormLabour     RentFormStage = 1 // direct labour service on the lord's land
	RentFormProduct    RentFormStage = 2 // delivery of a portion of the product
	RentFormMoney      RentFormStage = 3 // money payment; transitional to capitalism
	RentFormCapitalist RentFormStage = 4 // fully developed capitalist ground-rent
)

// IsValid reports whether s is a defined RentFormStage.
func (s RentFormStage) IsValid() bool {
	return s >= RentFormLabour && s <= RentFormCapitalist
}

// RentHistoricalFormID identifies a rent-historical-form record.
type RentHistoricalFormID string

// NewRentHistoricalFormID returns a fresh 96-bit hex ID.
func NewRentHistoricalFormID() RentHistoricalFormID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return RentHistoricalFormID(hex.EncodeToString(b[:]))
}

// ThreeClassSeparation names the three parties that capitalist ground-rent
// presupposes (Vol. III Ch. 47): the landowner who receives the rent, the
// capitalist farmer who pays it out of surplus profit, and the wage-labourer who
// works the land. Where one party plays two roles (the small peasant proprietor)
// the separation does not hold and the income is conflated.
type ThreeClassSeparation struct {
	LandownerID  string `json:"landowner_id"`
	CapitalistID string `json:"capitalist_id"`
	LabourerID   string `json:"labourer_id"`
}

// Validate reports ErrClassesNotSeparated unless all three IDs are non-empty and
// pairwise distinct.
func (c ThreeClassSeparation) Validate() error {
	if c.LandownerID == "" || c.CapitalistID == "" || c.LabourerID == "" {
		return ErrClassesNotSeparated
	}
	if c.LandownerID == c.CapitalistID || c.LandownerID == c.LabourerID || c.CapitalistID == c.LabourerID {
		return ErrClassesNotSeparated
	}
	return nil
}

// ValidateCapitalistRentSeparation checks the three-class precondition of stage 4
// (spec invariant 5).
func ValidateCapitalistRentSeparation(sep ThreeClassSeparation) error {
	return sep.Validate()
}

// RentHistoricalForm records one stage of rent's historical development.
type RentHistoricalForm struct {
	ID            RentHistoricalFormID `json:"id"`
	Stage         RentFormStage        `json:"stage"`
	Name          string               `json:"name"`
	CoercionKind  string               `json:"coercion_kind"`
	SurplusForm   string               `json:"surplus_form"`
	ExampleRegion string               `json:"example_region"`
	ExamplePeriod string               `json:"example_period"`
	CreatedAt     time.Time            `json:"created_at"`
}

// Validate reports whether the historical form names a defined stage (1..4).
func (f RentHistoricalForm) Validate() error {
	if !f.Stage.IsValid() {
		return ErrInvalidRentFormStage
	}
	return nil
}

// ValidateWithClasses validates the form and, for the capitalist stage (4),
// requires a valid ThreeClassSeparation and the surplus form surplus_profit;
// earlier stages ignore sep.
func (f RentHistoricalForm) ValidateWithClasses(sep *ThreeClassSeparation) error {
	if err := f.Validate(); err != nil {
		return err
	}
	if f.Stage != RentFormCapitalist {
		return nil
	}
	if sep == nil {
		return ErrClassesNotSeparated
	}
	if err := ValidateCapitalistRentSeparation(*sep); err != nil {
		return err
	}
	if f.SurplusForm != SurplusFormSurplusProfit {
		return ErrCapitalistRentSurplusForm
	}
	return nil
}

// HistoricalRentTransitionID identifies a historical-rent-transition record.
type HistoricalRentTransitionID string

// NewHistoricalRentTransitionID returns a fresh 96-bit hex ID.
func NewHistoricalRentTransitionID() HistoricalRentTransitionID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return HistoricalRentTransitionID(hex.EncodeToString(b[:]))
}

// Outcome branches of a rent transition (Vol. III Ch. 47 text l.607-615).
const (
	// OutcomeCapitalistTenancy: land passes to capitalist farmers renting from
	// landowners (the English path); the persisted default.
	OutcomeCapitalistTenancy = "capitalist_tenancy"
	// OutcomePeasantFreehold: the producer becomes free proprietor of the land.
	// PARTIAL: this branch, and the metayer form between money-rent and
	// capitalist rent, are recorded only as an outcome label and in the spec; the
	// stage model stays 1..4 with one-way progression.
	OutcomePeasantFreehold = "peasant_freehold"
)

// HistoricalRentTransition records a progressive movement from one rent form to
// the next. Transitions are always progressive: FromStage < ToStage. OutcomeBranch
// says which way the dissolution of money-rent went (see OutcomeCapitalistTenancy,
// OutcomePeasantFreehold); empty means the default, capitalist_tenancy.
type HistoricalRentTransition struct {
	ID            HistoricalRentTransitionID `json:"id"`
	FromStage     RentFormStage              `json:"from_stage"`
	ToStage       RentFormStage              `json:"to_stage"`
	Preconditions string                     `json:"preconditions"`
	DrivingForce  string                     `json:"driving_force"`
	OutcomeBranch string                     `json:"outcome_branch"`
	CreatedAt     time.Time                  `json:"created_at"`
}

// Validate enforces that a transition is well-formed and progressive: both stages
// must be defined (1..4) and the movement must advance (FromStage < ToStage). Rent
// evolves one way — labour → product → money → capitalist — so a transition that
// stays put or regresses is not a historical-rent transition.
func (tr HistoricalRentTransition) Validate() error {
	if !tr.FromStage.IsValid() || !tr.ToStage.IsValid() {
		return ErrInvalidRentFormStage
	}
	if tr.FromStage >= tr.ToStage {
		return ErrRentTransitionNotProgressive
	}
	switch tr.OutcomeBranch {
	case "", OutcomeCapitalistTenancy, OutcomePeasantFreehold:
		return nil
	default:
		return ErrInvalidOutcomeBranch
	}
}

// SmallPeasantProductionID identifies a small-peasant-production record.
type SmallPeasantProductionID string

// NewSmallPeasantProductionID returns a fresh 96-bit hex ID.
func NewSmallPeasantProductionID() SmallPeasantProductionID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return SmallPeasantProductionID(hex.EncodeToString(b[:]))
}

// SmallPeasantProduction models the peasant proprietor who is simultaneously
// labourer, capitalist, and landowner. Rent, profit, and wages are conflated
// into one undifferentiated income: TotalIncomeBP = Rent + Profit + Wages.
//
// Units: the *_bp components are basis points of the peasant's total income and
// sum to 10000 (100%). Marx gives no peasant figures; the seed split is
// illustrative.
type SmallPeasantProduction struct {
	ID                SmallPeasantProductionID `json:"id"`
	ParcelID          string                   `json:"parcel_id"`
	TotalIncomeBP     int64                    `json:"total_income_bp"`
	RentComponentBP   int64                    `json:"rent_component_bp"`
	ProfitComponentBP int64                    `json:"profit_component_bp"`
	WagesComponentBP  int64                    `json:"wages_component_bp"`
	IsConflated       bool                     `json:"is_conflated"`
	CreatedAt         time.Time                `json:"created_at"`
}

// ComputeTotalIncome returns the sum of the rent, profit, and wage components —
// the undifferentiated income of the small peasant proprietor.
func ComputeTotalIncome(rentComponentBP, profitComponentBP, wagesComponentBP int64) int64 {
	return rentComponentBP + profitComponentBP + wagesComponentBP
}
