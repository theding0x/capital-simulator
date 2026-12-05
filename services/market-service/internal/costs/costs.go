// Package costs models the costs of circulation from Capital Vol. II, Ch. 6.
// Circulation costs are sub-divided into:
//
//   - Five "faux frais" (spurious costs): purchase/sale time, book-keeping,
//     money-as-faux-frais, supply formation, and commodity-supply holding.
//     These are deductions from surplus-value and do NOT add to commodity-value.
//
//   - Transportation: the one productive cost of circulation that DOES add
//     value to the transported commodity (labour + wear of transport-MP +
//     surplus appropriated by the transport-capitalist).
package costs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"
)

// Pence is the canonical monetary unit (1 GBP = 240 pence).
//
// The 240/£ scale is ASSUMED (from the architecture.md table) and is not
// verified by any fixture: costs_test.go only checks the 5.5 ratio, which
// holds at any scale; seed 00006 stores no crate values; and the
// per-ton-mile tariff (in Centipence) is scale-neutral. For that reason this type
// is deliberately NOT aliased to money.Pence (ADR 0001, #449): no bridge or
// alias is added where the scale cannot be verified.
type Pence int64

// Centipence is a hundredth of a penny. Transport tariffs use it because
// Marx's Birmingham rate, 10s per ton over 50 miles, is 2.4d per ton-mile,
// which whole pence cannot carry (#526, R-fdde40).
type Centipence int64

// CentipencePerPenny is the number of Centipence in one Pence.
const CentipencePerPenny = 100

// Sentinel errors.
var (
	ErrInvalidCirculationCost = errors.New("costs: invalid circulation cost")
	ErrInvalidTransportLeg    = errors.New("costs: invalid transport leg")
	ErrInvalidCommoditySupply = errors.New("costs: invalid commodity supply")
	ErrInvalidTransportTariff = errors.New("costs: invalid transport tariff")
)

// --- ID types ---------------------------------------------------------------

// CirculationCostID is a 96-bit hex identifier for a CirculationCost record.
type CirculationCostID string

// NewCirculationCostID generates a 96-bit hex identifier via crypto/rand.
func NewCirculationCostID() CirculationCostID { return CirculationCostID(newHexID()) }

// CirculationAgentID is a 96-bit hex identifier for a CirculationAgent record.
type CirculationAgentID string

// NewCirculationAgentID generates a 96-bit hex identifier via crypto/rand.
func NewCirculationAgentID() CirculationAgentID { return CirculationAgentID(newHexID()) }

// CommoditySupplyID is a 96-bit hex identifier for a CommoditySupply record.
type CommoditySupplyID string

// NewCommoditySupplyID generates a 96-bit hex identifier via crypto/rand.
func NewCommoditySupplyID() CommoditySupplyID { return CommoditySupplyID(newHexID()) }

// StorageCostID is a 96-bit hex identifier for a StorageCost record.
type StorageCostID string

// NewStorageCostID generates a 96-bit hex identifier via crypto/rand.
func NewStorageCostID() StorageCostID { return StorageCostID(newHexID()) }

// TransportLegID is a 96-bit hex identifier for a TransportLeg record.
type TransportLegID string

// NewTransportLegID generates a 96-bit hex identifier via crypto/rand.
func NewTransportLegID() TransportLegID { return TransportLegID(newHexID()) }

// TransportTariffID is a 96-bit hex identifier for a TransportTariff record.
type TransportTariffID string

// NewTransportTariffID generates a 96-bit hex identifier via crypto/rand.
func NewTransportTariffID() TransportTariffID { return TransportTariffID(newHexID()) }

// MoneyAsFauxFraisID is a 96-bit hex identifier for a MoneyAsFauxFrais record.
type MoneyAsFauxFraisID string

// NewMoneyAsFauxFraisID generates a 96-bit hex identifier via crypto/rand.
func NewMoneyAsFauxFraisID() MoneyAsFauxFraisID { return MoneyAsFauxFraisID(newHexID()) }

// --- Cross-service reference types ------------------------------------------

// IndustrialCapitalID is an opaque reference to an IndustrialCapital record
// managed by simulation-engine (Vol. II Ch. 4).
type IndustrialCapitalID string

// AgentID is an opaque reference to an agent record in agent-service.
type AgentID string

// CommodityID is an opaque reference to a Commodity in commodity-service.
type CommodityID string

// --- Circulation cost kind and nature ---------------------------------------

// CirculationCostKind names one of Marx's six categories of circulation cost.
// Only CostTransportation is value-adding; the other five are faux frais.
type CirculationCostKind string

const (
	// CostPurchaseSaleTime is the labour-time spent buying and selling
	// (excluding transportation). It is a faux frais. [§I(a)]
	CostPurchaseSaleTime CirculationCostKind = "purchase_sale_time"
	// CostBookKeeping covers book-keeping labour and stationery. [§I(b)]
	CostBookKeeping CirculationCostKind = "book_keeping"
	// CostMoneyAsFauxFrais covers the gold/silver mass tied up in circulation
	// and its annual replacement burden. [§I(c)]
	CostMoneyAsFauxFraisKind CirculationCostKind = "money_as_faux_frais"
	// CostSupplyFormation covers the costs of forming and maintaining a
	// commodity supply (storage, preservation). [§II]
	CostSupplyFormation CirculationCostKind = "supply_formation"
	// CostCommoditySupply covers the capital tied up as unsold stock. [§II]
	CostCommoditySupply CirculationCostKind = "commodity_supply"
	// CostTransportation is the ONE productive cost: it adds value. [§III]
	CostTransportation CirculationCostKind = "transportation"
)

// NatureOf returns the CostNature that always accompanies the given kind.
// Only transportation is value-adding; all others are value-preserving faux frais.
func NatureOf(kind CirculationCostKind) CostNature {
	if kind == CostTransportation {
		return NatureValueAdding
	}
	return NatureValuePreserving
}

// CostNature records whether a cost adds to commodity-value or merely
// deducts from surplus-value without adding to social wealth.
type CostNature string

const (
	// NatureValuePreserving — faux frais; deducted from surplus-value, not
	// added to commodity-value.
	NatureValuePreserving CostNature = "value_preserving"
	// NatureValueAdding — transportation labour + MP wear + transport-surplus;
	// added to the transported commodity's value.
	NatureValueAdding CostNature = "value_adding"
)

// --- CirculationCost --------------------------------------------------------

// CirculationCost records one incurred cost of circulation for an industrial
// capital. Its Nature is derived deterministically from its Kind.
type CirculationCost struct {
	ID                  CirculationCostID   `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	Kind                CirculationCostKind `json:"kind"`
	Nature              CostNature          `json:"nature"`
	Pence               Pence               `json:"pence"`
	IncurredAt          time.Time           `json:"incurred_at"`
}

// NewCirculationCost constructs a CirculationCost with Nature derived from Kind.
func NewCirculationCost(icID IndustrialCapitalID, kind CirculationCostKind, pence Pence, at time.Time) (CirculationCost, error) {
	if icID == "" {
		return CirculationCost{}, ErrInvalidCirculationCost
	}
	if pence < 0 {
		return CirculationCost{}, ErrInvalidCirculationCost
	}
	return CirculationCost{
		ID:                  NewCirculationCostID(),
		IndustrialCapitalID: icID,
		Kind:                kind,
		Nature:              NatureOf(kind),
		Pence:               pence,
		IncurredAt:          at,
	}, nil
}

// --- CirculationAgent -------------------------------------------------------

// CirculationAgentRole names the function a circulation labourer performs.
type CirculationAgentRole string

const (
	RoleBuyer       CirculationAgentRole = "buyer"
	RoleSeller      CirculationAgentRole = "seller"
	RoleBookKeeper  CirculationAgentRole = "book_keeper"
	RoleCashier     CirculationAgentRole = "cashier"
	RoleStorekeeper CirculationAgentRole = "storekeeper"
)

// CirculationAgent is a wage-labourer employed in buying, selling, or
// book-keeping functions. Neither their necessary nor their surplus labour
// adds value to commodities — both are deductions from social wealth.
//
// [§I(a): "in the first place, looking at it from the standpoint of society,
// labour-power is used up now as before for ten hours in a mere function of
// circulation. It cannot be used for anything else."]
type CirculationAgent struct {
	ID                     CirculationAgentID   `json:"id"`
	IndustrialCapitalID    IndustrialCapitalID  `json:"industrial_capital_id"`
	AgentID                AgentID              `json:"agent_id,omitempty"`
	Role                   CirculationAgentRole `json:"role"`
	WageRatePence          Pence                `json:"wage_rate_pence"`
	// LabourMinutesNecessary is the portion of the working day for which the
	// agent receives their wage equivalent. It creates no value.
	LabourMinutesNecessary int64 `json:"labour_minutes_necessary"`
	// LabourMinutesSurplus is the unpaid portion of the working day. It reduces
	// the capitalist's faux-frais burden but creates no new social value.
	LabourMinutesSurplus int64 `json:"labour_minutes_surplus"`
}

// WageEffectivePence returns the actual wage cost to the employing capitalist
// after the surplus portion of the agent's labour compresses the per-minute
// effective wage.
func (a CirculationAgent) WageEffectivePence() Pence {
	total := a.LabourMinutesNecessary + a.LabourMinutesSurplus
	if total == 0 {
		return 0
	}
	return Pence(int64(a.WageRatePence) * a.LabourMinutesNecessary / total)
}

// ValueContribution is always zero: neither necessary nor surplus labour of a
// circulation agent adds to commodity-value.
func (CirculationAgent) ValueContribution() Pence { return 0 }

// --- MoneyAsFauxFrais -------------------------------------------------------

// MoneyAsFauxFrais records the gold/silver mass tied up in circulation.
// This may be system-wide (IndustrialCapitalID empty) or per-capital.
// [§I(c): "Gold and silver as money-commodities mean circulation costs to
// society which arise solely out of the social form of production."]
type MoneyAsFauxFrais struct {
	ID                     MoneyAsFauxFraisID  `json:"id"`
	IndustrialCapitalID    IndustrialCapitalID `json:"industrial_capital_id,omitempty"`
	Pence                  Pence               `json:"pence"`
	AnnualReplacementPence Pence               `json:"annual_replacement_pence"`
}

// --- CommoditySupply --------------------------------------------------------

// CommoditySupply records capital held in commodity-form as unsold stock.
// When IsVoluntary=true, this is a normal buffer held for steady sale.
// When IsVoluntary=false, the supply exists because of sales resistance
// (stagnation) — both cases incur identical storage costs, but the latter
// is a pure loss.
//
// [§II(a): "Whether the formation of a supply is voluntary or involuntary…
// cannot effect the matter essentially."]
type CommoditySupply struct {
	ID                  CommoditySupplyID   `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	CommodityID         CommodityID         `json:"commodity_id,omitempty"`
	Pence               Pence               `json:"pence"`
	HeldSince           time.Time           `json:"held_since"`
	IsVoluntary         bool                `json:"is_voluntary"`
}

// SupplyDeteriorationKind names one of Marx's three modes of supply
// deterioration cost. [§II(a)]
type SupplyDeteriorationKind string

const (
	// DeteriorationQuantitative: mass loss (e.g. flour dust, evaporation).
	DeteriorationQuantitative SupplyDeteriorationKind = "quantitative"
	// DeteriorationQualitative: spoilage, quality degradation.
	DeteriorationQualitative SupplyDeteriorationKind = "qualitative"
	// DeteriorationLabour: preservation outlay.
	DeteriorationLabour SupplyDeteriorationKind = "labour"
)

// --- StorageCost ------------------------------------------------------------

// StorageCost records the three Marx-ian cost buckets of holding a
// CommoditySupply. All three are faux frais.
type StorageCost struct {
	ID                      StorageCostID     `json:"id"`
	CommoditySupplyID       CommoditySupplyID `json:"commodity_supply_id"`
	BuildingPence           Pence             `json:"building_pence"`
	LabourPence             Pence             `json:"labour_pence"`
	PreservationLabourPence Pence             `json:"preservation_labour_pence"`
}

// Total returns the aggregate storage cost.
func (sc StorageCost) Total() Pence {
	return sc.BuildingPence + sc.LabourPence + sc.PreservationLabourPence
}

// --- TransportTariff --------------------------------------------------------

// TransportTariff defines the per-ton-mile rate model for a commodity, in
// Centipence. Fragility and breakage-risk multipliers are in basis points
// (10000 bp = 1×).
//
// The two multipliers are not alike. Fragility stands for the labour of
// careful handling, so it enters the value transport adds. Breakage risk is
// what the carrier charges on top: Marx gives the Birmingham glass case,
// where "the rate to cover risk of breakage is three times that amount",
// among the "routine pretexts for fraudulent charges". It raises
// TransportCharge, never TransportValue (#526, R-fdde40).
type TransportTariff struct {
	ID                                TransportTariffID `json:"id"`
	CommodityID                       CommodityID       `json:"commodity_id"`
	BaseCentipencePerTonMile          Centipence        `json:"base_centipence_per_ton_mile"`
	FragilityMultiplierBasisPoints    int64             `json:"fragility_multiplier_basis_points"`
	BreakageRiskMultiplierBasisPoints int64             `json:"breakage_risk_multiplier_basis_points"`
}

// Validate rejects a negative base rate or multiplier. A zero multiplier
// means 1× (no multiplier).
func (t TransportTariff) Validate() error {
	if t.BaseCentipencePerTonMile < 0 || t.FragilityMultiplierBasisPoints < 0 || t.BreakageRiskMultiplierBasisPoints < 0 {
		return fmt.Errorf("%w: base rate and multipliers must be non-negative", ErrInvalidTransportTariff)
	}
	return nil
}

// basisPoints treats a zero (or negative) multiplier as 1×.
func basisPoints(mul int64) int64 {
	if mul <= 0 {
		return 10000
	}
	return mul
}

// valueMultiplier is the fragility multiplier only.
func (t TransportTariff) valueMultiplier() int64 {
	return basisPoints(t.FragilityMultiplierBasisPoints)
}

// chargeMultiplier is the higher of the two multipliers.
func (t TransportTariff) chargeMultiplier() int64 {
	mul := t.FragilityMultiplierBasisPoints
	if t.BreakageRiskMultiplierBasisPoints > mul {
		mul = t.BreakageRiskMultiplierBasisPoints
	}
	return basisPoints(mul)
}

// scaledRate returns base × mul / 10000, saturating rather than wrapping.
func (t TransportTariff) scaledRate(mul int64) Centipence {
	r := new(big.Int).Mul(big.NewInt(int64(t.BaseCentipencePerTonMile)), big.NewInt(mul))
	r.Quo(r, big.NewInt(10000))
	if !r.IsInt64() {
		return Centipence(math.MaxInt64)
	}
	return Centipence(r.Int64())
}

// ValueRateCentipencePerTonMile is the rate at which carriage adds value:
// the base rate times the fragility multiplier only.
func (t TransportTariff) ValueRateCentipencePerTonMile() Centipence {
	return t.scaledRate(t.valueMultiplier())
}

// EffectiveRateCentipencePerTonMile is the rate the carrier charges: the
// base rate times the higher of the two multipliers.
func (t TransportTariff) EffectiveRateCentipencePerTonMile() Centipence {
	return t.scaledRate(t.chargeMultiplier())
}

// --- TransportLeg -----------------------------------------------------------

// GramsPerTonne is the number of grams in one metric tonne.
const GramsPerTonne = 1_000_000

// MetersPerMile is the number of metres in one statute mile (approximate).
const MetersPerMile = 1609

// TransportLeg records one real spatial movement of a commodity from origin
// to destination. Unlike all other circulation costs, transport adds value.
//
// [§III: "The productive capital invested in this industry imparts value to
// the transported products, partly by transferring value from the means of
// transportation, partly by adding value through the labour performed in
// transport."]
type TransportLeg struct {
	ID                     TransportLegID `json:"id"`
	CommodityID            CommodityID    `json:"commodity_id"`
	Quantity               int64          `json:"quantity"`
	OriginID               string         `json:"origin_id"`
	DestinationID          string         `json:"destination_id"`
	DistanceMeters         int64          `json:"distance_meters"`
	WeightGrams            int64          `json:"weight_grams"`
	VolumeCubicMillimeters int64          `json:"volume_cubic_millimeters"`
	// LabourCostPence is the labour newly added during transport.
	LabourCostPence Pence `json:"labour_cost_pence"`
	// MeansOfTransportPence is the wear transferred from transport-MP.
	MeansOfTransportPence Pence `json:"means_of_transport_pence"`
	// SurplusPence is the surplus-value appropriated by the transport-capitalist.
	SurplusPence Pence `json:"surplus_pence"`
}

// AddedValue returns the total value added to the commodity by this transport
// leg: the sum of its composition (wear transferred from the means of
// transport, labour newly added, surplus appropriated). This is the only
// circulation cost that enters the commodity's value.
//
// AddedValue() reports the composition; it does not determine the magnitude.
// The magnitude is fixed by the law of §III in TransportValue, and a leg
// acquires a lawful composition through PricedBy. Once priced:
//   - Monotonic in DistanceMeters: doubling distance doubles AddedValue().
//   - Antitonic in productivity: halving productivity (doubling
//     BaseCentipencePerTonMile) doubles AddedValue().
func (tl TransportLeg) AddedValue() Pence {
	return tl.LabourCostPence + tl.MeansOfTransportPence + tl.SurplusPence
}

// TransportValue is the law of §III: "The absolute magnitude of the value
// which transportation adds to the commodities stands in inverse proportion
// to the productive power of the transport industry and in direct proportion
// to the distance traveled."
//
// It returns value rate × tonnes × miles, rounded half-up to the penny.
// The tariff's per-ton-mile rate is the inverse of productivity: a less
// productive transport industry spends more labour per ton-mile. The product
// is computed with arbitrary precision, so long, heavy legs do not overflow.
// The breakage-risk surcharge is excluded; see TransportCharge.
func TransportValue(distanceMeters, weightGrams int64, t TransportTariff) (Pence, error) {
	return tonMiles(distanceMeters, weightGrams, t, t.valueMultiplier())
}

// TransportCharge is what the carrier asks for the leg: the effective rate,
// breakage-risk surcharge included, × tonnes × miles. The excess of the
// charge over TransportValue adds no value to the commodity.
func TransportCharge(distanceMeters, weightGrams int64, t TransportTariff) (Pence, error) {
	return tonMiles(distanceMeters, weightGrams, t, t.chargeMultiplier())
}

// tonMiles computes base × mul/10000 × tonnes × miles in pence, rounded
// half-up once at the end, wholly in arbitrary precision.
func tonMiles(distanceMeters, weightGrams int64, t TransportTariff, mul int64) (Pence, error) {
	if distanceMeters < 0 || weightGrams < 0 || t.Validate() != nil {
		return 0, fmt.Errorf("%w: distance, weight, rate and multipliers must be non-negative", ErrInvalidTransportLeg)
	}
	num := big.NewInt(int64(t.BaseCentipencePerTonMile))
	num.Mul(num, big.NewInt(mul))
	num.Mul(num, big.NewInt(weightGrams))
	num.Mul(num, big.NewInt(distanceMeters))
	den := new(big.Int).Mul(big.NewInt(GramsPerTonne*MetersPerMile*CentipencePerPenny), big.NewInt(10000))
	// Round half-up: (num + den/2) / den.
	num.Add(num, new(big.Int).Rsh(den, 1))
	num.Quo(num, den)
	if !num.IsInt64() {
		return 0, fmt.Errorf("%w: transport value overflows", ErrInvalidTransportLeg)
	}
	return Pence(num.Int64()), nil
}

// PricedBy resolves the contradiction between the leg's two determinations.
// The tariff, distance and weight determine HOW MUCH value transport adds
// (TransportValue); the leg's components state only HOW that value divides
// into transferred wear, new labour and surplus. PricedBy returns a copy of
// the leg whose components keep the caller's proportions but sum exactly to
// the lawful magnitude (largest-remainder apportionment).
//
// A leg with no composition (all components zero) or a negative component is
// rejected with ErrInvalidTransportLeg.
func (tl TransportLeg) PricedBy(t TransportTariff) (TransportLeg, error) {
	parts := []Pence{tl.MeansOfTransportPence, tl.LabourCostPence, tl.SurplusPence}
	var weight int64
	for _, p := range parts {
		if p < 0 {
			return TransportLeg{}, fmt.Errorf("%w: components must be non-negative", ErrInvalidTransportLeg)
		}
		weight += int64(p)
	}
	if weight == 0 {
		return TransportLeg{}, fmt.Errorf("%w: components must give a composition (non-zero sum)", ErrInvalidTransportLeg)
	}
	total, err := TransportValue(tl.DistanceMeters, tl.WeightGrams, t)
	if err != nil {
		return TransportLeg{}, err
	}
	shares := apportion(total, parts, weight)
	out := tl
	out.MeansOfTransportPence, out.LabourCostPence, out.SurplusPence = shares[0], shares[1], shares[2]
	return out, nil
}

// apportion splits total across parts in proportion to their weights, using
// the largest-remainder method so the shares sum exactly to total. Ties go to
// the earlier part.
func apportion(total Pence, parts []Pence, weight int64) []Pence {
	shares := make([]Pence, len(parts))
	rems := make([]*big.Int, len(parts))
	bigTotal := big.NewInt(int64(total))
	bigWeight := big.NewInt(weight)
	var assigned Pence
	for i, p := range parts {
		q, r := new(big.Int).QuoRem(new(big.Int).Mul(bigTotal, big.NewInt(int64(p))), bigWeight, new(big.Int))
		shares[i] = Pence(q.Int64())
		rems[i] = r
		assigned += shares[i]
	}
	for left := total - assigned; left > 0; left-- {
		best := 0
		for i := 1; i < len(rems); i++ {
			if rems[i].Cmp(rems[best]) > 0 {
				best = i
			}
		}
		shares[best]++
		rems[best].SetInt64(-1)
	}
	return shares
}

// --- AggregateResult --------------------------------------------------------

// AggregateResult is the response body for GET /v1/circulation-costs/aggregate.
type AggregateResult struct {
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	Period              string              `json:"period"`
	TotalFauxFraisPence Pence               `json:"total_faux_frais_pence"`
	TotalTransportPence Pence               `json:"total_transport_pence"`
	Items               []CirculationCost   `json:"items"`
}

// SystemFauxFraisResult is the response body for GET /v1/circulation-costs/system-faux-frais.
type SystemFauxFraisResult struct {
	Period                      string             `json:"period"`
	TotalReservePence           Pence              `json:"total_reserve_pence"`
	TotalAnnualReplacementPence Pence              `json:"total_annual_replacement_pence"`
	Items                       []MoneyAsFauxFrais `json:"items"`
}

// --- helpers ----------------------------------------------------------------

func newHexID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}
