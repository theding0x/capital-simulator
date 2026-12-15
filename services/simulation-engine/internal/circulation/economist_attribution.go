// Vol. II Ch. 10–11, 19 — Theories of Fixed and Circulating Capital and
// Former Presentations of Reproduction:
// The Physiocrats, Adam Smith, and Ricardo.
//
// This file is documentation-only: no behavioural logic. The types surface
// pre-Marxian economists' fixed/circulating terminology and reproduction schemes,
// their anticipations of the correct distinctions (Ch. 8, 17–18), and the
// specific theoretical errors that Marx's analysis corrects.
package circulation

import (
	"crypto/rand"
	"encoding/hex"
)

// KnownEconomistError is an enumeration of documented theoretical errors in
// pre-Marxian political economy identified and refuted in Ch. 10.
type KnownEconomistError string

const (
	// ErrorSmithConflation: Smith conflates the fixed/circulating distinction
	// with the constant/variable distinction. Fixed capital ≠ constant capital;
	// circulating capital ≠ variable capital.
	ErrorSmithConflation KnownEconomistError = "error_smith_conflation"

	// ErrorSmithCirculationCapitalConflation: Smith treats money-capital and
	// commodity-capital (both circulation-forms) as sub-categories of
	// "circulating capital" — a category that belongs to productive capital
	// alone. The error collapses the circuit-form distinction into the
	// productive-capital distinction.
	ErrorSmithCirculationCapitalConflation KnownEconomistError = "error_smith_circulation_capital_conflation"

	// ErrorSmithRevenueInCapital: Smith imports revenue flows (wages, profit,
	// rent) back into the capital circuit, treating them as portions of capital
	// itself. This violates the RevenueCircuit invariant established in Ch. 2:
	// revenue exits from C′—M′ and does not re-enter as M—C(Lp+Mp).
	ErrorSmithRevenueInCapital KnownEconomistError = "error_smith_revenue_in_capital"

	// ErrorRicardoDurabilityCollapse: Ricardo reduces the fixed/circulating
	// distinction to mere physical durability — instruments of labour last many
	// periods (fixed); wage-goods and raw materials are consumed at once
	// (circulating). This collapses the form-of-circulation invariant
	// established in Ch. 8: the kind of a capital component is derived from its
	// role in the labour-process, not from the material durability of the object.
	ErrorRicardoDurabilityCollapse KnownEconomistError = "error_ricardo_durability_collapse"

	// ErrorRicardoConflation: Ricardo repeats Smith's fixed/circulating ↔
	// constant/variable conflation. Fixed capital (instruments of labour) ≠
	// constant capital; circulating capital (as Ricardo uses the term) ≠
	// variable capital. Refuted by Ch. 8 KindForRole invariant.
	ErrorRicardoConflation KnownEconomistError = "error_ricardo_conflation"

	// ErrorRicardoFixedCapitalPriceExplanation: Ricardo correctly observes that
	// differences in fixed-capital intensity affect relative prices when wages
	// change. He mis-locates the cause in the fixed/circulating ratio rather
	// than in the constant/variable ratio and the extraction of surplus-value.
	// The full resolution (prices of production, average rate of profit) is
	// deferred to Vol. III Part Two.
	ErrorRicardoFixedCapitalPriceExplanation KnownEconomistError = "error_ricardo_fixed_capital_price_explanation"

	// ErrorRicardoNoAggregateTurnover: Ricardo lacks the Ch. 9
	// aggregate-turnover formula. Without it he cannot derive the mean-average
	// number of turnovers across heterogeneous capital components and
	// therefore mis-states the periodicity of capital returns.
	ErrorRicardoNoAggregateTurnover KnownEconomistError = "error_ricardo_no_aggregate_turnover"

	// ErrorRicardoNoValueRevolution: Ricardo treats value as static within a
	// single turnover. He cannot account for a ValueRevolutionEvent (Ch. 4) —
	// a change in the value of means of production mid-turnover that alters
	// MoneyCapitalTiedUp without altering the physical volume of production.
	ErrorRicardoNoValueRevolution KnownEconomistError = "error_ricardo_no_value_revolution"

	// Ch. 19 — Former Presentations of the Subject
	// (Quesnay, Smith, and Ricardo on total social reproduction)

	// ErrorQuesnayProductiveSterileDivision: Quesnay divides social labour into
	// a "productive class" (agriculture) and a "sterile class" (manufacture and
	// trade). Only agricultural labour produces a net product (produit net). Marx
	// shows this is the Physiocratic form of the surplus-value concept — correct
	// in grasping that surplus arises in production, but mistaken in limiting
	// production to agriculture. Manufacture creates value too; the productive/
	// sterile divide must be replaced by the constant/variable decomposition.
	ErrorQuesnayProductiveSterileDivision KnownEconomistError = "error_quesnay_productive_sterile_division"

	// ErrorSmithRevenueDogma: Smith resolves the entire annual product into wages,
	// profit, and rent — the "revenue dogma" (V. II, Ch. 19). He omits constant
	// capital entirely: the component of value that merely replaces the means of
	// production consumed. Without a constant-capital term there is no balancing
	// equation for the two departments (I(v+s) = II(c) cannot be derived).
	ErrorSmithRevenueDogma KnownEconomistError = "error_smith_revenue_dogma"

	// ErrorSmithMissingConstantReplacement: Consequence of the revenue dogma. If
	// the entire product resolves into revenue, there is no fund for replacing the
	// means of production consumed during the year. Smith cannot explain how
	// constant capital reproduces itself: it appears to dissolve into air.
	// The attribution of this to a conflation of individual capital with total
	// social capital belongs to Say (Vol. II Ch. 19 §III, text l.1353), not to
	// Smith; for Smith the error is the missing replacement fund itself.
	ErrorSmithMissingConstantReplacement KnownEconomistError = "error_smith_missing_constant_replacement"

	// ErrorSmithLabourRegress: Smith attempts to escape the revenue-dogma impasse
	// by reducing the value of every means of production to the wages, profit, and
	// rent paid to produce it — and those inputs in turn to earlier wages, profit,
	// and rent, ad infinitum. The regress never terminates. Marx shows this makes
	// no logical or historical sense: constant capital cannot be eliminated by an
	// infinite historical decomposition; it is a present, synchronic component of
	// every act of production.
	ErrorSmithLabourRegress KnownEconomistError = "error_smith_labour_regress"

	// ErrorSmithValueProductConfusion: Smith equates the value of the annual
	// product with the newly produced annual value. The latter is only the
	// product of the past year's labour; the former also contains the value of
	// means of production produced in earlier years, which merely re-appears
	// (Vol. II Ch. 19 §II, text l.762-776). The confusion rests on failing to
	// distinguish the twofold nature of labour.
	ErrorSmithValueProductConfusion KnownEconomistError = "error_smith_value_product_confusion"

	// ErrorRicardoIncompleteReproduction: Ricardo does not overcome Smith's
	// revenue dogma; he inherits it. Marx (Ch. 19 §III): "Ricardo reproduces the
	// theory of Adam Smith almost verbatim" and "fully accepted" the resolution of
	// commodity price into wages and surplus-value. His quarrels with Smith lie
	// elsewhere: he drops ground-rent as an essential part of surplus-value, and
	// he treats the magnitude of value as the prius that is split into revenues.
	// The missing replacement of constant capital is named not by Ricardo but by
	// Ramsay, against him: he "seems always to consider the whole produce as
	// divided between wages and profits, forgetting the part necessary for
	// replacing fixed capital". With no c term, Ricardo's account of reproduction
	// stays incomplete and cannot reach the two-department balance condition
	// I(v+s) = II(c) that Chs. 20–21 will establish.
	ErrorRicardoIncompleteReproduction KnownEconomistError = "error_ricardo_incomplete_reproduction"
)

// AllKnownEconomistErrors lists every defined error constant. Tests use this
// to verify that every value has at least one EconomistAttribution row citing it.
var AllKnownEconomistErrors = []KnownEconomistError{
	// Ch. 10–11: fixed/circulating capital theories
	ErrorSmithConflation,
	ErrorSmithCirculationCapitalConflation,
	ErrorSmithRevenueInCapital,
	ErrorRicardoDurabilityCollapse,
	ErrorRicardoConflation,
	ErrorRicardoFixedCapitalPriceExplanation,
	ErrorRicardoNoAggregateTurnover,
	ErrorRicardoNoValueRevolution,
	// Ch. 19: former presentations of reproduction
	ErrorQuesnayProductiveSterileDivision,
	ErrorSmithRevenueDogma,
	ErrorSmithValueProductConfusion,
	ErrorSmithMissingConstantReplacement,
	ErrorSmithLabourRegress,
	ErrorRicardoIncompleteReproduction,
}

// EconomistErrorCitations locates each documented error in Marx's text
// (section and line of Vol. II, texts/10-*, 11-*, 19-35-former-presentations).
// Tests assert every KnownEconomistError has a citation and a seeded row.
var EconomistErrorCitations = map[KnownEconomistError]string{
	ErrorSmithConflation:                     "Vol. II Ch. 10 §II (Smith, fixed/circulating vs constant/variable)",
	ErrorSmithCirculationCapitalConflation:   "Vol. II Ch. 10 §II (Smith, circulation-forms as circulating capital)",
	ErrorSmithRevenueInCapital:               "Vol. II Ch. 10 §II (Smith, revenue in capital)",
	ErrorRicardoDurabilityCollapse:           "Vol. II Ch. 11 (Ricardo, durability)",
	ErrorRicardoConflation:                   "Vol. II Ch. 11 (Ricardo, conflation)",
	ErrorRicardoFixedCapitalPriceExplanation: "Vol. II Ch. 11 (Ricardo, fixed capital and prices)",
	ErrorRicardoNoAggregateTurnover:          "Vol. II Ch. 11 (Ricardo, turnover)",
	ErrorRicardoNoValueRevolution:            "Vol. II Ch. 11 (Ricardo, value revolution)",
	ErrorQuesnayProductiveSterileDivision:    "Vol. II Ch. 19 §II (Quesnay, productive/sterile)",
	ErrorSmithRevenueDogma:                   "Vol. II Ch. 19 §III (Smith, revenue dogma)",
	ErrorSmithValueProductConfusion:          "Vol. II Ch. 19 §II, l.762-776 (value of product vs new value)",
	ErrorSmithMissingConstantReplacement:     "Vol. II Ch. 19 §III (Smith, replacement of constant capital)",
	ErrorSmithLabourRegress:                  "Vol. II Ch. 19 §III (Smith, regress)",
	ErrorRicardoIncompleteReproduction:       "Vol. II Ch. 19 §III (Ricardo, Ramsay's criticism)",
}

// EconomistAttributionID is a 96-bit hex identifier for an EconomistAttribution.
type EconomistAttributionID string

// IsZero reports whether the ID is the zero value.
func (id EconomistAttributionID) IsZero() bool { return id == "" }

// NewEconomistAttributionID generates a 96-bit hex identifier via crypto/rand.
func NewEconomistAttributionID() EconomistAttributionID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return EconomistAttributionID(hex.EncodeToString(b))
}

// EconomistAttribution documents a pre-Marxian political economist's
// fixed/circulating terminology, its anticipations of Marx's own distinction,
// and any known theoretical errors.
//
// Records are static reference data seeded at migration time; no behaviour is
// defined on this type — it is used for the Ch. 10 React display panel only.
type EconomistAttribution struct {
	ID          EconomistAttributionID `json:"id"`
	Concept     string                 `json:"concept"`
	Theorist    string                 `json:"theorist"`
	EditionYear int64                  `json:"edition_year"`
	Anticipates string                 `json:"anticipates"`
	Errors      []KnownEconomistError  `json:"errors"`
}
