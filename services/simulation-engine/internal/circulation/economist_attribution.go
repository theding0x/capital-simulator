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
// pre-Marxian political economy identified and refuted by Marx in Vol. II
// Chs. 10, 11 and 19. EconomistErrorCitations says where each charge is made.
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

	// ErrorSmithRevenueInCapital: having resolved the whole price into wages,
	// profit and rent, Smith lets capital back in as "revenue" by
	// distinguishing gross from net revenue. Ch. 19 §II.1: the eliminated thing
	// "is brought back through a side door — the ambiguity of the word
	// “revenue.”". Ch. 10 makes no such charge.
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

	// ErrorRicardoMaterialCapitalOmitted: Ch. 11: "the part of the
	// capital-value laid out in material of labour (raw and auxiliary materials)
	// does not appear on either side in Ricardo. It disappears entirely".
	ErrorRicardoMaterialCapitalOmitted KnownEconomistError = "error_ricardo_material_capital_omitted"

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
	ErrorRicardoMaterialCapitalOmitted,
	// Ch. 19: former presentations of reproduction
	ErrorQuesnayProductiveSterileDivision,
	ErrorSmithRevenueDogma,
	ErrorSmithValueProductConfusion,
	ErrorSmithMissingConstantReplacement,
	ErrorSmithLabourRegress,
	ErrorRicardoIncompleteReproduction,
}

// EconomistErrorCitations locates each documented error in Marx's text
// (Vol. II, texts/10-*, 11-*, 19-35-former-presentations). Chs. 10 and 11 have
// no numbered sections.
var EconomistErrorCitations = map[KnownEconomistError]string{
	ErrorSmithConflation:                     "Vol. II Ch. 10 (Smith, fixed/circulating vs constant/variable)",
	ErrorSmithCirculationCapitalConflation:   "Vol. II Ch. 10 (Smith, circulation-forms as circulating capital)",
	ErrorSmithRevenueInCapital:               "Vol. II Ch. 19 §II.1 (Smith, capital brought back as revenue)",
	ErrorRicardoDurabilityCollapse:           "Vol. II Ch. 11 (Ricardo, durability)",
	ErrorRicardoConflation:                   "Vol. II Ch. 11 (Ricardo, conflation)",
	ErrorRicardoFixedCapitalPriceExplanation: "Vol. II Ch. 11 (Ricardo, fixed capital and prices)",
	ErrorRicardoMaterialCapitalOmitted:       "Vol. II Ch. 11 (Ricardo, raw and auxiliary materials vanish)",
	ErrorQuesnayProductiveSterileDivision:    "Vol. II Ch. 19 §I (Quesnay, productive/sterile)",
	ErrorSmithRevenueDogma:                   "Vol. II Ch. 19 §II.2 (Smith, revenue dogma)",
	ErrorSmithValueProductConfusion:          "Vol. II Ch. 19 §II.3, l.762-776 (value of product vs new value)",
	ErrorSmithMissingConstantReplacement:     "Vol. II Ch. 19 §II.3 (Smith, replacement of constant capital)",
	ErrorSmithLabourRegress:                  "Vol. II Ch. 19 §II.3 (Smith, regress)",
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
