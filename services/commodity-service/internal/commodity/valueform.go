package commodity

import (
	"errors"
	"fmt"
)

// ValueForm models the four forms of value Marx develops in §3:
//
//	A. Simple, Isolated, or Accidental Form:    x A = y B
//	B. Total or Expanded Form:                  x A = y B = z C = ...
//	C. General Form:                            x A, y B, z C, ... = w D
//	D. Money Form:                              x A, y B, z C, ... = w gold
//
// The simulation builds these as derived views over a population of
// Commodities and a chosen relative or equivalent.
//
// In the Relative form, the commodity whose value is being expressed appears
// on the left; in the Equivalent form, the commodity expressing that value
// appears on the right and counts as immediately exchangeable for any other
// commodity.

// SimpleForm is "x of A = y of B": one commodity (the relative) has its
// value expressed in another (the equivalent).
type SimpleForm struct {
	Relative      Commodity     `json:"relative"`
	Equivalent    Commodity     `json:"equivalent"`
	RelativeQty   Quantity      `json:"relative_qty"`
	EquivalentQty Quantity      `json:"equivalent_qty"`
	CommonValue   LabourMinutes `json:"common_value"`
}

// MaxFormQuantity bounds the quantity a value-form is stated for, so that the
// labour-time of a form stays inside int64.
const MaxFormQuantity Quantity = 1e9

// ErrFormQuantity is returned for a quantity that is not a positive number up
// to MaxFormQuantity.
var ErrFormQuantity = errors.New("commodity: quantity must be positive and at most 1e9")

func checkFormQuantity(q Quantity) error {
	if !(q > 0 && q <= MaxFormQuantity) { // also rejects NaN
		return ErrFormQuantity
	}
	return nil
}

// SimpleFormOf builds the simple value-form "relativeQty of relative = y of
// equivalent": Marx's "20 yards of linen = 1 coat".
func SimpleFormOf(relative, equivalent Commodity, relativeQty Quantity) (SimpleForm, error) {
	if err := checkFormQuantity(relativeQty); err != nil {
		return SimpleForm{}, err
	}
	r, err := ExchangeRatioBetween(relative, equivalent, relativeQty)
	if err != nil {
		return SimpleForm{}, err
	}
	return SimpleForm{
		Relative:      r.Base,
		Equivalent:    r.Quote,
		RelativeQty:   r.BaseQty,
		EquivalentQty: r.QuoteQty,
		CommonValue:   r.CommonValue,
	}, nil
}

// ExpandedForm is "x A = y B = z C = ...": the value of one relative
// commodity expressed in many equivalents.
//
// Marx (§3 B): "By this form ... the commodity now appears to be in social
// relation, no longer with only one other kind of commodity, but with the
// whole world of commodities."
type ExpandedForm struct {
	Relative    Commodity     `json:"relative"`
	RelativeQty Quantity      `json:"relative_qty"`
	Equivalents []SimpleForm  `json:"equivalents"`
	CommonValue LabourMinutes `json:"common_value"`
}

// ExpandedFormOf builds the expanded value-form for relativeQty of relative
// against every other commodity in the population.
func ExpandedFormOf(relative Commodity, relativeQty Quantity, population []Commodity) (ExpandedForm, error) {
	if err := checkFormQuantity(relativeQty); err != nil {
		return ExpandedForm{}, err
	}
	out := ExpandedForm{
		Relative:    relative,
		RelativeQty: relativeQty,
		CommonValue: relative.Value(relativeQty),
	}
	for _, c := range population {
		if c.ID == relative.ID || c.ID.IsZero() && c.Name == relative.Name {
			continue
		}
		if c.SNLTPerUnit <= 0 {
			continue
		}
		sf, err := SimpleFormOf(relative, c, relativeQty)
		if err != nil {
			return ExpandedForm{}, err
		}
		out.Equivalents = append(out.Equivalents, sf)
	}
	return out, nil
}

// GeneralForm inverts the expanded form: many relatives, one equivalent.
// Marx (§3 C): "all commodities now express their value (1) in an elementary
// form, because in a single commodity; (2) with unity, because in one and the
// same commodity. This form of value is elementary and the same for all,
// therefore general."
type GeneralForm struct {
	Equivalent Commodity    `json:"equivalent"`
	Relatives  []SimpleForm `json:"relatives"`
}

// GeneralFormOf builds the general value-form: for every other commodity in the
// population, the quantity of it that equals equivalentQty of the general
// equivalent, so that all express one magnitude of value in one commodity
// ("1 coat, 10 lbs of tea, ... = 20 yards of linen").
func GeneralFormOf(equivalent Commodity, equivalentQty Quantity, population []Commodity) (GeneralForm, error) {
	if err := checkFormQuantity(equivalentQty); err != nil {
		return GeneralForm{}, err
	}
	if equivalent.SNLTPerUnit <= 0 {
		return GeneralForm{}, fmt.Errorf("commodity: equivalent %q has no value", equivalent.Name)
	}
	out := GeneralForm{Equivalent: equivalent}
	for _, c := range population {
		if c.ID == equivalent.ID || (c.ID.IsZero() && c.Name == equivalent.Name) {
			continue
		}
		if c.SNLTPerUnit <= 0 {
			continue
		}
		common := equivalent.Value(equivalentQty)
		out.Relatives = append(out.Relatives, SimpleForm{
			Relative:      c,
			Equivalent:    equivalent,
			RelativeQty:   Quantity(float64(common) / float64(c.SNLTPerUnit)),
			EquivalentQty: equivalentQty,
			CommonValue:   common,
		})
	}
	return out, nil
}

// MoneyForm is the General form with a designated money-commodity. Marx
// (§3 D): "The specific kind of commodity with whose natural form the
// equivalent form is socially identified now becomes the money-commodity,
// or serves as money."
//
// Modeling-wise it is a GeneralForm whose Equivalent has been crowned the
// money-commodity. The crown is a piece of social information rather than a
// computational difference - which is precisely Marx's point.
type MoneyForm struct {
	GeneralForm
	MoneyCommodity Commodity `json:"money_commodity"`
}

// MoneyFormOf builds the money-form: pick a commodity from the population to
// serve as money, and express every other commodity's value in it.
func MoneyFormOf(money Commodity, moneyQty Quantity, population []Commodity) (MoneyForm, error) {
	g, err := GeneralFormOf(money, moneyQty, population)
	if err != nil {
		return MoneyForm{}, err
	}
	return MoneyForm{GeneralForm: g, MoneyCommodity: money}, nil
}

// ValueFormKind identifies which of the four forms a caller wants rendered.
type ValueFormKind string

const (
	KindSimple   ValueFormKind = "simple"
	KindExpanded ValueFormKind = "expanded"
	KindGeneral  ValueFormKind = "general"
	KindMoney    ValueFormKind = "money"
)

// Validate reports whether k is one of the recognized value-form kinds.
func (k ValueFormKind) Validate() error {
	switch k {
	case KindSimple, KindExpanded, KindGeneral, KindMoney:
		return nil
	default:
		return errors.New("commodity: unknown value-form kind")
	}
}
