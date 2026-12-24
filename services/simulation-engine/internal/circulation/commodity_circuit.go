package circulation

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"time"
)

// Vol. II Ch. 3 — The Circuit of Commodity-Capital.

var (
	ErrNotCommodityCapital           = errors.New("circulation: opening extreme must carry surplus-value (C′ not C)")
	ErrInsufficientMaterialBase      = errors.New("circulation: capitalised surplus exceeds the additional means of production its MP sources furnish")
	ErrUnsourcedMeansOfProduction    = errors.New("circulation: means of production must trace to a producer circuit other than this one, a merchant, or an import")
	ErrNegativeAdditionalMeans       = errors.New("circulation: additional_means_pence must not be negative")
	ErrMaterialExceedsSurplusProduct = errors.New("circulation: additional means of production cannot exceed the supplying circuit's surplus-product")
	ErrIndivisibleCommodityCapital   = errors.New("circulation: C′ has no pounds_total, so it cannot be sold in aliquot parts")
	ErrSaleExceedsCommodityCapital   = errors.New("circulation: partial sales cannot realise more of C′ than pounds_total")
	ErrCommodityCapitalUnrealised    = errors.New("circulation: C′ must be wholly realised (Σ partial-sale value == W(C′)) before the circuit closes")
	ErrTerminalModeMismatch          = errors.New("circulation: terminal C′ contradicts the reproduction mode")
	ErrCapitalisedExceedsSurplus     = errors.New("circulation: capitalised pence cannot exceed the surplus-value realised in C′—M′")
	ErrCommodityCircuitClosed        = errors.New("circulation: the circuit is already closed; its terminal C′ cannot be rewritten")
	ErrTerminalOverflow              = errors.New("circulation: terminal c + v + s overflows")
	ErrNegativeCommodityComponent    = errors.New("circulation: c, v and s of C′ must each be non-negative")
	ErrOpeningOverflow               = errors.New("circulation: opening c + v + s overflows")
	// ErrTerminalCapitalUntraced: the terminal capital-value c″ + v″ must be
	// the opening c + v plus the surplus-value capitalised from this
	// circuit's own s (Vol. II Ch. 3, L-Cp1).
	ErrTerminalCapitalUntraced = errors.New("circulation: terminal c + v must equal the opening c + v plus the capitalised surplus-value")
	// ErrCommodityCapitalSpoiled: the body of C′ spoiled in circulation
	// (market-service recorded a value-loss), so C′—M′ never happened and
	// no circuit of the capital may record its realisation (Vol. II Ch. 5;
	// #564).
	ErrCommodityCapitalSpoiled = errors.New("circulation: C′ spoiled in circulation; its value is lost and it can no longer be realised")
)

// CommodityCircuitID is a 96-bit hex identifier.
type CommodityCircuitID string

func (id CommodityCircuitID) IsZero() bool { return id == "" }

// NewCommodityCircuitID generates a 96-bit hex identifier via crypto/rand.
func NewCommodityCircuitID() CommodityCircuitID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return CommodityCircuitID(hex.EncodeToString(b))
}

// SocialCapitalLens is a flag that enables aggregate-across-circuits endpoints.
type SocialCapitalLens bool

// MeansOfProductionSourceKind names the origin of the second-extreme C in M—C.
type MeansOfProductionSourceKind string

const (
	SourceProducerCircuit MeansOfProductionSourceKind = "producer_circuit"
	SourceMerchantHolding MeansOfProductionSourceKind = "merchant_holding"
	SourceImport          MeansOfProductionSourceKind = "import"
)

// OpeningCommodityCapital is the C′ that opens the circuit.
// Unlike Form I and Form II, this extreme already contains both capital-value
// (c + v) and surplus-value (s) in commodity-form.
type OpeningCommodityCapital struct {
	ConstantPence Pence `json:"constant_pence"`
	VariablePence Pence `json:"variable_pence"`
	SurplusPence  Pence `json:"surplus_pence"`
	PoundsTotal   int64 `json:"pounds_total"`
	// LivingLabourMinutes is the labour performed in the P that produced
	// this C′. SurplusPence is derived from it and VariablePence.
	LivingLabourMinutes int64 `json:"living_labour_minutes"`
}

// Total returns the full value of C′ = (c + v) + s.
func (o OpeningCommodityCapital) Total() Pence {
	return o.ConstantPence + o.VariablePence + o.SurplusPence
}

// ValueOriginalPence returns the capital-value portion c + v.
func (o OpeningCommodityCapital) ValueOriginalPence() Pence {
	return o.ConstantPence + o.VariablePence
}

// CommodityAugmented is the closing C′ produced by the P phase.
// Simple reproduction: Total() == opening Total().
// Extended reproduction: Total() > opening Total() and CapitalisedPence > 0.
type CommodityAugmented struct {
	CommodityCircuitID CommodityCircuitID `json:"commodity_circuit_id"`
	ConstantPence      Pence              `json:"constant_pence"`
	VariablePence      Pence              `json:"variable_pence"`
	SurplusPence       Pence              `json:"surplus_pence"`
	CapitalisedPence   Pence              `json:"capitalised_pence"`
	PoundsTotal        int64              `json:"pounds_total"`
	ClosedAt           time.Time          `json:"closed_at"`
	// LivingLabourMinutes is the labour performed in the P that produced
	// C′/C″.
	LivingLabourMinutes int64 `json:"living_labour_minutes"`
}

// Total returns the full value of the closing C′.
func (a CommodityAugmented) Total() Pence {
	return a.ConstantPence + a.VariablePence + a.SurplusPence
}

// IsExtended reports whether the closing circuit is larger than its opening.
func (a CommodityAugmented) IsExtended(openingTotal Pence) bool {
	return a.Total() > openingTotal
}

// ValueComposition holds the proportional c / v / s decomposition of the value
// contained in an aliquot part of C′. It is fixed in production, not in the sale:
// ConstantShare + VariableShare + SurplusShare == the value of the quantity sold,
// whatever price that quantity happens to fetch.
type ValueComposition struct {
	ConstantShare Pence `json:"constant_share"`
	VariableShare Pence `json:"variable_share"`
	SurplusShare  Pence `json:"surplus_share"`
}

// Total returns ConstantShare + VariableShare + SurplusShare.
func (v ValueComposition) Total() Pence {
	return v.ConstantShare + v.VariableShare + v.SurplusShare
}

// SuccessivePartialSale is one tranche of the piecemeal realisation of C′.
// Marx's worked example: 10,000 lbs yarn sold in three tranches whose
// Decomposition sums to the full C′ (c=£372, v=£50, s=£78).
type SuccessivePartialSale struct {
	CommodityCircuitID CommodityCircuitID `json:"commodity_circuit_id"`
	Quantity           int64              `json:"quantity"`
	RealisedPence      Pence              `json:"realised_pence"`
	Decomposition      ValueComposition   `json:"decomposition"`
	SoldAt             time.Time          `json:"sold_at"`
}

// PriceValueDivergence returns RealisedPence − Decomposition.Total(): the
// amount by which the sale's price departs from the value it realises.
//
// The divergence is not surplus-value. Circulation transfers value; it does not
// create it (Vol. II Ch. 3, law L-CM2). A positive divergence is value the buyer
// loses and the seller gains; a negative one runs the other way. In the social
// aggregate such transfers cancel, which is why they never enter the s-share:
// that share is the surplus-value produced in P.
func (s SuccessivePartialSale) PriceValueDivergence() Pence {
	return s.RealisedPence - s.Decomposition.Total()
}

// MeansOfProductionSource records the external dependency for M—C(L+MP).
// C (= L + MP) must come from outside this circuit — another producer, a merchant,
// or an import — because this circuit's opening C′ already contains produced value.
//
// AdditionalMeansPence is the value of the material elements of additional
// productive capital that the source holds ready for this circuit's
// accumulation (#559, R-39f5a6). Extended reproduction "can take place only
// when the part of the surplus-product to be capitalised already contains the
// material elements of the additional productive capital" (Vol. II Ch. 3);
// for a producer source those elements are part of the supplier's own
// surplus-product, so they are bounded by its s. Balancing the claims of
// several buyers on one supplier is the social-capital question of Ch. 20–21.
type MeansOfProductionSource struct {
	CommodityCircuitID       CommodityCircuitID          `json:"commodity_circuit_id"`
	SourceCommodityCircuitID string                      `json:"source_commodity_circuit_id,omitempty"`
	SourceKind               MeansOfProductionSourceKind `json:"source_kind"`
	AdditionalMeansPence     Pence                       `json:"additional_means_pence"`
}

// Validate checks the source's own fields: a known kind, a supplier circuit
// named for a producer source, and non-negative additional means.
func (s MeansOfProductionSource) Validate() error {
	switch s.SourceKind {
	case SourceProducerCircuit:
		if s.SourceCommodityCircuitID == "" {
			return ErrUnsourcedMeansOfProduction
		}
	case SourceMerchantHolding, SourceImport:
	default:
		return ErrUnsourcedMeansOfProduction
	}
	if s.AdditionalMeansPence < 0 {
		return ErrNegativeAdditionalMeans
	}
	return nil
}

// CheckMPSource checks a source about to be linked to this circuit. supplier
// is the circuit SourceCommodityCircuitID names, or nil when no such circuit
// exists. A producer source must name an existing circuit other than this
// one — "C is presupposed twice outside the circuit" — and the additional
// means it furnishes, together with those already linked from the same
// supplier, cannot exceed that circuit's surplus-product
// (ErrMaterialExceedsSurplusProduct). Merchant and import sources stand
// outside the simulated circuits and are taken at their stated magnitude.
func (c CommodityCircuit) CheckMPSource(src MeansOfProductionSource, supplier *CommodityCircuit) error {
	if err := src.Validate(); err != nil {
		return err
	}
	if src.SourceKind != SourceProducerCircuit {
		return nil
	}
	if supplier == nil || string(supplier.ID) != src.SourceCommodityCircuitID || supplier.ID == c.ID {
		return ErrUnsourcedMeansOfProduction
	}
	// The supplier's surplus-product bounds everything it furnishes this
	// circuit, across all links, not each link on its own.
	committed := src.AdditionalMeansPence
	for _, s := range c.MPSources {
		if s.SourceKind == SourceProducerCircuit && s.SourceCommodityCircuitID == src.SourceCommodityCircuitID && s.AdditionalMeansPence > 0 {
			if committed > supplier.Initial.SurplusPence-s.AdditionalMeansPence {
				return ErrMaterialExceedsSurplusProduct
			}
			committed += s.AdditionalMeansPence
		}
	}
	if committed > supplier.Initial.SurplusPence {
		return ErrMaterialExceedsSurplusProduct
	}
	return nil
}

// AdditionalMeansPence returns the additional means of production that the
// linked sources furnish together, saturating at math.MaxInt64.
func (c CommodityCircuit) AdditionalMeansPence() Pence {
	var sum Pence
	for _, s := range c.MPSources {
		if s.AdditionalMeansPence <= 0 {
			continue
		}
		if sum > math.MaxInt64-s.AdditionalMeansPence {
			return math.MaxInt64
		}
		sum += s.AdditionalMeansPence
	}
	return sum
}

// CommodityCircuit is the C′—M′—C…P…C′ form of the capital circuit.
// Capital opens and closes in commodity-form; surplus-value is present at the
// starting extreme, distinguishing this form from Form I (M…M′) and Form II (P…P).
type CommodityCircuit struct {
	ID                CommodityCircuitID        `json:"id"`
	AgentID           string                    `json:"agent_id,omitempty"`
	Initial           OpeningCommodityCapital   `json:"initial"`
	Mode              ReproductionMode          `json:"mode"`
	IsFirstInvestment bool                      `json:"is_first_investment"`
	SocialCapitalLens SocialCapitalLens         `json:"social_capital_lens"`
	PartialSales      []SuccessivePartialSale   `json:"partial_sales"`
	MPSources         []MeansOfProductionSource `json:"mp_sources"`
	Terminal          *CommodityAugmented       `json:"terminal,omitempty"`
	CreatedAt         time.Time                 `json:"created_at"`
}

// Validate checks the opening extreme. W(C′) = c + v + s is a sum of
// labour-value magnitudes, so each component is non-negative and the sum is
// representable. A C′ carries surplus-value; only a first investment, whose
// opening extreme is C rather than C′, may open with s == 0 (#580, R-5a3543,
// R-b407ed). The s must be what the living labour of the preceding P yields
// over v (ErrSurplusNotFromLabour; #599, R-6311b8): C′ is the product of P,
// and Form III beginning with it does not make its s a free magnitude. Only a
// first investment with neither s nor labour has no preceding P to answer to.
func (c CommodityCircuit) Validate() error {
	o := c.Initial
	if o.ConstantPence < 0 || o.VariablePence < 0 || o.SurplusPence < 0 {
		return ErrNegativeCommodityComponent
	}
	if o.ConstantPence > math.MaxInt64-o.VariablePence ||
		o.ConstantPence+o.VariablePence > math.MaxInt64-o.SurplusPence {
		return ErrOpeningOverflow
	}
	if !c.IsFirstInvestment && o.SurplusPence == 0 {
		return ErrNotCommodityCapital
	}
	if c.Mode != ReproductionSimple && c.Mode != ReproductionExtended && c.Mode != ReproductionMixed {
		return errors.New("circulation: mode must be simple, extended, or mixed")
	}
	if c.IsFirstInvestment && o.SurplusPence == 0 && o.LivingLabourMinutes == 0 {
		return nil
	}
	return checkSurplusFromLabour(o.LivingLabourMinutes, o.VariablePence, o.SurplusPence)
}

// EnsureMaterialAdequacy returns ErrInsufficientMaterialBase unless the linked
// MP sources together furnish additional means of production worth at least
// the surplus-value to be capitalised (#559, R-39f5a6). "Reproduction on an
// extended scale, productivity remaining otherwise constant, can take place
// only when the part of the surplus-product to be capitalised already contains
// the material elements of the additional productive capital" (Vol. II
// Ch. 3): money surplus without those elements cannot become capital.
func (c CommodityCircuit) EnsureMaterialAdequacy(capitalisedAmount Pence) error {
	if capitalisedAmount <= 0 {
		return nil
	}
	if c.AdditionalMeansPence() < capitalisedAmount {
		return ErrInsufficientMaterialBase
	}
	return nil
}

// ValueOf returns the value contained in quantity pounds of C′, the aliquot
// share Initial.Total() × quantity / PoundsTotal, truncated to whole pence.
func (c CommodityCircuit) ValueOf(quantity int64) Pence {
	if c.Initial.PoundsTotal <= 0 || quantity <= 0 {
		return 0
	}
	return aliquot(c.Initial.Total(), quantity, c.Initial.PoundsTotal)
}

// aliquot returns whole × part / of, truncated toward zero. The product is taken
// in arbitrary precision so large pence amounts and quantities cannot overflow;
// with 0 ≤ part ≤ of the result never exceeds whole.
func aliquot(whole Pence, part, of int64) Pence {
	n := new(big.Int).Mul(big.NewInt(int64(whole)), big.NewInt(part))
	return Pence(n.Quo(n, big.NewInt(of)).Int64())
}

// SoldQuantity returns the pounds of C′ already realised by PartialSales.
func (c CommodityCircuit) SoldQuantity() int64 {
	var sold int64
	for _, s := range c.PartialSales {
		sold += s.Quantity
	}
	return sold
}

// ComputeDecomposition derives the c/v/s breakdown of the value contained in
// the next quantity pounds of C′ to be sold, from the circuit's opening ratios.
//
// The decomposition takes no price. "These proportions have nothing to do with
// the sale as such" (Vol. II Ch. 3): every aliquot part of C′ carries c, v and s
// in the ratio fixed in P, so the shares sum to the value of the quantity sold.
// Whatever the sale realises above or below that value is a transfer between
// buyer and seller (SuccessivePartialSale.PriceValueDivergence), never
// surplus-value arising in C′—M′.
//
// Shares are allocated cumulatively over the sales already recorded: each
// component's share is its truncated aliquot of everything sold so far, less
// its truncated aliquot of everything sold before. Rounding therefore never
// accumulates, and once the whole C′ is sold the shares sum exactly to the
// opening c, v and s. The s-share is the cumulative value less the cumulative
// c and v, so it is surplus-value produced in P and nothing else.
func (c CommodityCircuit) ComputeDecomposition(quantity int64) (ValueComposition, error) {
	total := c.Initial.PoundsTotal
	if total <= 0 {
		return ValueComposition{}, ErrIndivisibleCommodityCapital
	}
	before := c.SoldQuantity()
	after := before + quantity
	if quantity <= 0 || after > total {
		return ValueComposition{}, ErrSaleExceedsCommodityCapital
	}
	cumulative := func(q int64) ValueComposition {
		cShare := aliquot(c.Initial.ConstantPence, q, total)
		vShare := aliquot(c.Initial.VariablePence, q, total)
		return ValueComposition{
			ConstantShare: cShare,
			VariableShare: vShare,
			SurplusShare:  c.ValueOf(q) - cShare - vShare,
		}
	}
	upTo, prior := cumulative(after), cumulative(before)
	return ValueComposition{
		ConstantShare: upTo.ConstantShare - prior.ConstantShare,
		VariableShare: upTo.VariableShare - prior.VariableShare,
		SurplusShare:  upTo.SurplusShare - prior.SurplusShare,
	}, nil
}

// CommodityRealisation is the account of C′—M′ drawn from the recorded partial sales.
//
// Two magnitudes meet in it and must not be confused (Vol. II Ch. 3, L-CM1 and
// L-CM2). ValueRealisedPence is the value of the commodities sold, fixed in P;
// once C′ is wholly sold it equals W(C′). RealisedMoneyPence is the money the
// sales actually fetched. Under equivalent exchange the two coincide, which is
// L-CM1: realised money ≙ W(C′). Where prices depart from values the
// difference, PriceValueDivergencePence, is value transferred between buyer
// and seller, not value created in circulation, so the identity
//
//	RealisedMoneyPence == ValueRealisedPence + PriceValueDivergencePence
//
// always holds, and WhollyRealised reports whether ValueRealisedPence has
// reached W(C′).
type CommodityRealisation struct {
	CommodityValuePence       Pence `json:"commodity_value_pence"`
	ValueRealisedPence        Pence `json:"value_realised_pence"`
	RealisedMoneyPence        Pence `json:"realised_money_pence"`
	PriceValueDivergencePence Pence `json:"price_value_divergence_pence"`
	QuantitySold              int64 `json:"quantity_sold"`
	WhollyRealised            bool  `json:"wholly_realised"`
}

// IsEquivalentExchange reports whether the money realised equals the value
// realised, the case in which L-CM1 states M′ == W(C′).
func (r CommodityRealisation) IsEquivalentExchange() bool {
	return r.PriceValueDivergencePence == 0
}

// Realisation derives the C′—M′ account from PartialSales. Nothing in it is
// taken on trust from the caller: value and money are both summed from the
// recorded tranches and compared to W(C′) = Initial.Total().
func (c CommodityCircuit) Realisation() CommodityRealisation {
	r := CommodityRealisation{CommodityValuePence: c.Initial.Total()}
	for _, s := range c.PartialSales {
		r.ValueRealisedPence += s.Decomposition.Total()
		r.RealisedMoneyPence += s.RealisedPence
		r.QuantitySold += s.Quantity
	}
	r.PriceValueDivergencePence = r.RealisedMoneyPence - r.ValueRealisedPence
	r.WhollyRealised = c.Initial.PoundsTotal > 0 &&
		r.QuantitySold == c.Initial.PoundsTotal &&
		r.ValueRealisedPence == r.CommodityValuePence
	return r
}

// EnsureRealised returns ErrCommodityCapitalUnrealised unless the whole of C′
// has passed through C′—M′: every pound sold and the value of the sales equal
// to W(C′). "Not until its transformation into money has been accomplished"
// can the circuit run on to M—C…P…C′, so a circuit cannot close before it.
func (c CommodityCircuit) EnsureRealised() error {
	if !c.Realisation().WhollyRealised {
		return ErrCommodityCapitalUnrealised
	}
	return nil
}

// ValidateTerminal checks the closing C′ against the reproduction mode.
//
//   - simple:   terminal Total == W(C′) and nothing is capitalised;
//   - extended: terminal Total > W(C′) and CapitalisedPence > 0 (C″);
//   - mixed:    C″ when something is capitalised, otherwise C′ again.
//
// In every mode the capitalised portion is drawn from the realised
// surplus-value, so 0 ≤ CapitalisedPence ≤ Initial.SurplusPence, and the
// enlargement is caused by it: "If a part of the surplus-value enters into the
// capital circuit, C″, an enlarged C′, appears at the close" (Vol. II Ch. 3,
// L-Cp1). The terminal capital-value therefore traces to the opening one,
// c″ + v″ == c + v + CapitalisedPence (#580, R-a1d1c7). Its surplus-value
// traces to the P that produced it: s″ is what that P's living labour yields
// over v″ (ErrSurplusNotFromLabour; #599, R-0ed288).
func (c CommodityCircuit) ValidateTerminal(aug CommodityAugmented) error {
	if aug.ConstantPence < 0 || aug.VariablePence < 0 || aug.SurplusPence < 0 {
		return ErrTerminalModeMismatch
	}
	if aug.ConstantPence > math.MaxInt64-aug.VariablePence ||
		aug.ConstantPence+aug.VariablePence > math.MaxInt64-aug.SurplusPence {
		return ErrTerminalOverflow
	}
	if aug.CapitalisedPence < 0 || aug.CapitalisedPence > c.Initial.SurplusPence {
		return ErrCapitalisedExceedsSurplus
	}
	opening := c.Initial.Total()
	switch c.Mode {
	case ReproductionSimple:
		if aug.Total() != opening || aug.CapitalisedPence != 0 {
			return ErrTerminalModeMismatch
		}
	case ReproductionExtended:
		if aug.Total() <= opening || aug.CapitalisedPence <= 0 {
			return ErrTerminalModeMismatch
		}
	case ReproductionMixed:
		if aug.CapitalisedPence > 0 && aug.Total() <= opening ||
			aug.CapitalisedPence == 0 && aug.Total() != opening {
			return ErrTerminalModeMismatch
		}
	default:
		return ErrTerminalModeMismatch
	}
	// Opening c + v and the capitalised amount are bounded by the opening
	// total, which Validate keeps representable, so this sum cannot overflow.
	if aug.ConstantPence+aug.VariablePence != c.Initial.ValueOriginalPence()+aug.CapitalisedPence {
		return ErrTerminalCapitalUntraced
	}
	return checkSurplusFromLabour(aug.LivingLabourMinutes, aug.VariablePence, aug.SurplusPence)
}

// Close checks that C′ has been wholly realised, that the terminal C′
// agrees with the reproduction mode, and that any capitalised surplus finds
// its material elements in the MP sources, then returns the circuit with Terminal
// set. It is the single gate both stores apply inside their write.
func (c CommodityCircuit) Close(aug CommodityAugmented) (CommodityCircuit, error) {
	if c.Terminal != nil {
		return CommodityCircuit{}, ErrCommodityCircuitClosed
	}
	if err := c.EnsureRealised(); err != nil {
		return CommodityCircuit{}, err
	}
	if err := c.ValidateTerminal(aug); err != nil {
		return CommodityCircuit{}, err
	}
	// Material adequacy precedes value adequacy: capitalised surplus-value
	// must find its material elements in the MP sources (spec invariant).
	if err := c.EnsureMaterialAdequacy(aug.CapitalisedPence); err != nil {
		return CommodityCircuit{}, err
	}
	aug.CommodityCircuitID = c.ID
	c.Terminal = &aug
	return c, nil
}
