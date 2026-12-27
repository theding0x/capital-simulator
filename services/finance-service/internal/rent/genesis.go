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

	// ErrOutcomeBranchOnlyAtMoneyRent is returned when a transition names an
	// outcome branch but is not one of the two ways out of money-rent.
	ErrOutcomeBranchOnlyAtMoneyRent = errors.New("rent: outcome_branch applies only to money-rent (from_stage 3): capitalist_tenancy to stage 4, or peasant_freehold with to_stage 0")

	// ErrInvalidOutcomeBranch is returned when a transition's outcome branch is
	// neither capitalist_tenancy nor peasant_freehold.
	ErrInvalidOutcomeBranch = errors.New("rent: outcome_branch must be capitalist_tenancy or peasant_freehold")

	// ErrClassesNotSeparated is returned when the landowner, capitalist and
	// labourer of a capitalist-rent record are not three distinct, named parties.
	ErrClassesNotSeparated = errors.New("rent: capitalist ground-rent requires landowner, capitalist and labourer to be three distinct classes")

	// ErrInvalidPeasantIncome is returned when a small peasant's income
	// components are negative, do not sum to 10000 basis points, or disagree
	// with the total.
	ErrInvalidPeasantIncome = errors.New("rent: rent, profit and wages components must be >= 0 and sum to total_income_bp = 10000")

	// ErrPeasantClassesMissing is returned when a small-peasant record does not
	// name who owns, who is the capitalist and who labours.
	ErrPeasantClassesMissing = errors.New("rent: landowner_id, capitalist_id and labourer_id are required (at most 64 bytes each)")

	// ErrConflationMismatch is returned when is_conflated disagrees with the
	// three identities.
	ErrConflationMismatch = errors.New("rent: is_conflated must be true exactly when landowner, capitalist and labourer are the same person")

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

// RentFormNone is the ToStage of the transition into peasant freehold: the
// producer buys himself free of the rent obligation, so no rent form follows.
// It is not a stage (IsValid reports false).
const RentFormNone RentFormStage = 0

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

// Outcome branches of money-rent. In its further development money-rent "must
// lead" either to peasants' freehold or to rent paid by the capitalist tenant
// farmer (Vol. III Ch. 47, section IV). The two are alternatives: freehold is
// not a way of arriving at capitalist rent. No other transition has a branch.
const (
	// OutcomeCapitalistTenancy: money-rent (3) to capitalist ground-rent (4).
	OutcomeCapitalistTenancy = "capitalist_tenancy"
	// OutcomePeasantFreehold: money-rent (3) to no further rent form
	// (ToStage RentFormNone); the producer owns the land he tills.
	OutcomePeasantFreehold = "peasant_freehold"
)

// HistoricalRentTransition records a progressive movement from one rent form to
// the next, or the exit of money-rent into peasant freehold. OutcomeBranch is set
// only on the two ways out of money-rent and is empty everywhere else.
type HistoricalRentTransition struct {
	ID            HistoricalRentTransitionID `json:"id"`
	FromStage     RentFormStage              `json:"from_stage"`
	ToStage       RentFormStage              `json:"to_stage"`
	Preconditions string                     `json:"preconditions"`
	DrivingForce  string                     `json:"driving_force"`
	OutcomeBranch string                     `json:"outcome_branch"`
	CreatedAt     time.Time                  `json:"created_at"`
}

// Validate enforces that a transition is well-formed. Between rent forms both
// stages must be defined (1..4) and FromStage < ToStage: rent evolves one way.
// Peasant freehold is the one transition with no rent form after it: FromStage
// money-rent, ToStage RentFormNone, OutcomeBranch named explicitly.
// capitalist_tenancy is accepted only from money-rent to capitalist rent.
func (tr HistoricalRentTransition) Validate() error {
	switch tr.OutcomeBranch {
	case "", OutcomeCapitalistTenancy, OutcomePeasantFreehold:
	default:
		return ErrInvalidOutcomeBranch
	}
	if tr.OutcomeBranch == OutcomePeasantFreehold {
		if tr.FromStage != RentFormMoney || tr.ToStage != RentFormNone {
			return ErrOutcomeBranchOnlyAtMoneyRent
		}
		return nil
	}
	if !tr.FromStage.IsValid() || !tr.ToStage.IsValid() {
		return ErrInvalidRentFormStage
	}
	if tr.FromStage >= tr.ToStage {
		return ErrRentTransitionNotProgressive
	}
	if tr.OutcomeBranch == OutcomeCapitalistTenancy && !tr.isMoneyToCapitalist() {
		return ErrOutcomeBranchOnlyAtMoneyRent
	}
	return nil
}

func (tr HistoricalRentTransition) isMoneyToCapitalist() bool {
	return tr.FromStage == RentFormMoney && tr.ToStage == RentFormCapitalist
}

// WithDefaultOutcome names capitalist_tenancy on a money-rent to capitalist-rent
// transition that leaves the branch empty. Other transitions are unchanged.
func (tr HistoricalRentTransition) WithDefaultOutcome() HistoricalRentTransition {
	if tr.OutcomeBranch == "" && tr.isMoneyToCapitalist() {
		tr.OutcomeBranch = OutcomeCapitalistTenancy
	}
	return tr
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

// PeasantIncomeWholeBP is the whole of a small peasant's income in basis points.
const PeasantIncomeWholeBP int64 = 10_000

// SmallPeasantProduction models the income of a small producer on a parcel,
// analysed into rent, profit and wages. The embedded identities say who owns the
// land, who is the capitalist and who labours; where all three are one person
// (the peasant proprietor) the three revenues are conflated into one
// undifferentiated income and IsConflated is true, otherwise it is false.
//
// Units: the *_bp components are basis points of total income and sum to 10000
// (100%). Marx gives no peasant figures; the seed split is illustrative.
type SmallPeasantProduction struct {
	ID       SmallPeasantProductionID `json:"id"`
	ParcelID string                   `json:"parcel_id"`
	ThreeClassSeparation
	TotalIncomeBP     int64     `json:"total_income_bp"`
	RentComponentBP   int64     `json:"rent_component_bp"`
	ProfitComponentBP int64     `json:"profit_component_bp"`
	WagesComponentBP  int64     `json:"wages_component_bp"`
	IsConflated       bool      `json:"is_conflated"`
	CreatedAt         time.Time `json:"created_at"`
}

// Conflated reports whether one person is at once landowner, capitalist and
// labourer. Unnamed parties are never conflated.
func (c ThreeClassSeparation) Conflated() bool {
	return c.LandownerID != "" && c.LandownerID == c.CapitalistID && c.LandownerID == c.LabourerID
}

// Validate enforces the Ch. 47 invariants: the three parties are named, the
// components are non-negative shares summing to the whole (10000 bp) and equal
// to the total, and IsConflated holds iff the three parties are one person.
func (p SmallPeasantProduction) Validate() error {
	for _, id := range []string{p.LandownerID, p.CapitalistID, p.LabourerID} {
		if id == "" || len(id) > 64 {
			return ErrPeasantClassesMissing
		}
	}
	for _, c := range []int64{p.RentComponentBP, p.ProfitComponentBP, p.WagesComponentBP} {
		if c < 0 || c > PeasantIncomeWholeBP {
			return ErrInvalidPeasantIncome
		}
	}
	total := ComputeTotalIncome(p.RentComponentBP, p.ProfitComponentBP, p.WagesComponentBP)
	if total != PeasantIncomeWholeBP || p.TotalIncomeBP != total {
		return ErrInvalidPeasantIncome
	}
	if p.IsConflated != p.Conflated() {
		return ErrConflationMismatch
	}
	return nil
}

// ComputeTotalIncome returns the sum of the rent, profit, and wage components —
// the undifferentiated income of the small peasant proprietor.
func ComputeTotalIncome(rentComponentBP, profitComponentBP, wagesComponentBP int64) int64 {
	return rentComponentBP + profitComponentBP + wagesComponentBP
}
