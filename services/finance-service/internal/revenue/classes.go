// classes.go — Vol. III Ch. 52 types: Classes. The final, incomplete chapter of
// Capital — the manuscript breaks off after identifying the three great classes of
// capitalist society (wage-labourers → wages, capitalists → profit, landowners →
// rent) and posing, but not answering, the question "what constitutes a class?".
// A class is defined by a shared relation to the means of production, not by the
// form of income alone — the answer Marx never wrote.
package revenue

import (
	"errors"
	"time"
)

// Ch. 52 sentinel errors.
var (
	// ErrWagesCarrySurplus is returned when a wages source has a non-zero
	// surplus-value component: wages recover variable capital.
	ErrWagesCarrySurplus = errors.New("revenue: wages must carry no surplus-value component")

	// ErrSurplusSourceNotPositive is returned when a profit or rent source has a
	// surplus-value component <= 0.
	ErrSurplusSourceNotPositive = errors.New("revenue: profit and rent must carry a positive surplus-value component")

	// ErrUnknownRevenueForm is returned for a revenue form other than wages,
	// profit or rent.
	ErrUnknownRevenueForm = errors.New("revenue: revenue form must be wages, profit or rent")

	// ErrClassPartitionMismatch is returned when profit + rent != surplus-value.
	ErrClassPartitionMismatch = errors.New("revenue: profit + rent must equal the surplus-value")

	// ErrClassPartitionForms is returned unless there is exactly one source for
	// each of the three revenue forms.
	ErrClassPartitionForms = errors.New("revenue: a class partition needs one source each of wages, profit and rent")

	// ErrUnknownTendencyDirection is returned for an unrecognised direction.
	ErrUnknownTendencyDirection = errors.New("revenue: unknown class-tendency direction")
)

// SocialClassID identifies a social-class record.
type SocialClassID string

// NewSocialClassID returns a fresh 96-bit hex ID.
func NewSocialClassID() SocialClassID {
	return SocialClassID(newID())
}

// SocialClass is one of the three great classes, defined by its relation to the
// means of production and the revenue form that flows to it.
type SocialClass struct {
	ID                          SocialClassID `json:"id"`
	Name                        string        `json:"name"`
	RelationToMeansOfProduction string        `json:"relation_to_means_of_production"`
	PrimaryRevenueForm          string        `json:"primary_revenue_form"`
	HistoricalPrecondition      string        `json:"historical_precondition"`
	CreatedAt                   time.Time     `json:"created_at"`
}

// ClassIncomeSourceID identifies a class-income-source record.
type ClassIncomeSourceID string

// NewClassIncomeSourceID returns a fresh 96-bit hex ID.
func NewClassIncomeSourceID() ClassIncomeSourceID {
	return ClassIncomeSourceID(newID())
}

// ClassIncomeSource is the revenue form flowing to a class. Wages recover variable
// capital (SurplusValueComponentBP == 0); profit and rent are portions of surplus-
// value (SurplusValueComponentBP > 0).
type ClassIncomeSource struct {
	ID                      ClassIncomeSourceID `json:"id"`
	ClassID                 string              `json:"class_id"`
	RevenueForm             string              `json:"revenue_form"`
	SurplusValueComponentBP int64               `json:"surplus_value_component_bp"`
	CreatedAt               time.Time           `json:"created_at"`
}

// Validate enforces the Ch. 52 income-form invariant: wages carry no
// surplus-value component; profit and rent carry a positive one.
func (c ClassIncomeSource) Validate() error {
	switch c.RevenueForm {
	case "wages":
		if c.SurplusValueComponentBP != 0 {
			return ErrWagesCarrySurplus
		}
	case "profit", "rent":
		if c.SurplusValueComponentBP <= 0 {
			return ErrSurplusSourceNotPositive
		}
	default:
		return ErrUnknownRevenueForm
	}
	return nil
}

// ValidateClassPartition checks that there are exactly three sources, one each
// of wages, profit and rent, each individually valid, and that the surplus-value
// components of profit and rent partition surplusValue exactly (the wages source
// recovers v and contributes nothing; its magnitude is not recorded, so
// "wages = v" is not checked). The component is in the same unit as surplusValue
// (the seeds are illustrative magnitudes).
func ValidateClassPartition(sources []ClassIncomeSource, surplusValue int64) error {
	var sum int64
	seen := make(map[string]bool, 3)
	for _, src := range sources {
		if err := src.Validate(); err != nil {
			return err
		}
		if seen[src.RevenueForm] {
			return ErrClassPartitionForms
		}
		seen[src.RevenueForm] = true
		sum += src.SurplusValueComponentBP
	}
	if len(seen) != 3 {
		return ErrClassPartitionForms
	}
	if sum != surplusValue {
		return ErrClassPartitionMismatch
	}
	return nil
}

// ClassTendencyID identifies a class-tendency record.
type ClassTendencyID string

// NewClassTendencyID returns a fresh 96-bit hex ID.
func NewClassTendencyID() ClassTendencyID {
	return ClassTendencyID(newID())
}

// ClassTendency records the observed direction of capitalist development for a class.
type ClassTendency struct {
	ID          ClassTendencyID `json:"id"`
	ClassID     string          `json:"class_id"`
	Description string          `json:"description"`
	Direction   string          `json:"direction"`
	CreatedAt   time.Time       `json:"created_at"`
}

// ClassAmbiguityID identifies a class-ambiguity record.
type ClassAmbiguityID string

// NewClassAmbiguityID returns a fresh 96-bit hex ID.
func NewClassAmbiguityID() ClassAmbiguityID {
	return ClassAmbiguityID(newID())
}

// ClassAmbiguity records an intermediate stratum that blurs the pure class lines.
// WhyNotAClass holds Marx's answer — seeded with "manuscript_breaks_off" to mark
// faithfully that the chapter (and Capital) ends before it is given.
type ClassAmbiguity struct {
	ID                ClassAmbiguityID `json:"id"`
	IntermediateGroup string           `json:"intermediate_group"`
	IncomeSource      string           `json:"income_source"`
	WhyNotAClass      string           `json:"why_not_a_class"`
	CreatedAt         time.Time        `json:"created_at"`
}

// ValidClassTendencyDirection reports whether d is a recognised direction of class
// development under capitalism.
func ValidClassTendencyDirection(d string) bool {
	switch d {
	case "expansion", "concentration", "dissolution", "subordination":
		return true
	default:
		return false
	}
}
