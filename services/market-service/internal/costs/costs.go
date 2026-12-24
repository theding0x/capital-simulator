// Package costs models the costs of circulation from Capital Vol. II, Ch. 6.
// Circulation costs are sub-divided as Marx divides them:
//
//   - §I, the genuine costs of circulation (purchase/sale time, book-keeping,
//     money): costs of a mere change of form, which "do not enter into the
//     value of commodities" and are deductions from surplus-value.
//
//   - §II, costs of storage (supply formation, commodity-supply): for a normal
//     supply they "enter to a certain extent into the value of the
//     commodities, i.e., they increase the prices", distributed pro rata,
//     though they stay deductions from social wealth; for a supply formed by
//     a stagnation of circulation they "do not enter into the values … but
//     constitute deductions, losses of value in the realisation of the value".
//
//   - §III, transportation: the productive cost of circulation that adds value
//     to the transported commodity (labour + wear of transport-MP + surplus
//     appropriated by the transport-capitalist).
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
	ErrInvalidStorageCost     = errors.New("costs: invalid storage cost")
	ErrAggregateOverflow      = errors.New("costs: aggregate exceeds int64 pence")
	ErrInvalidSurplusValue    = errors.New("costs: surplus-value cannot be negative")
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

// IsValid reports whether kind is one of the six kinds.
func (k CirculationCostKind) IsValid() bool {
	switch k {
	case CostPurchaseSaleTime, CostBookKeeping, CostMoneyAsFauxFraisKind,
		CostSupplyFormation, CostCommoditySupply, CostTransportation:
		return true
	}
	return false
}

// IsStorage reports whether kind is one of the two §II costs of storage.
func (k CirculationCostKind) IsStorage() bool {
	return k == CostSupplyFormation || k == CostCommoditySupply
}

// NatureOf returns the CostNature of a kind recorded without reference to a
// particular supply. Transportation adds value (§III); the §I kinds are
// deductions; a storage kind is taken in its normal case, entering price
// (§II). Use NatureFor when the supply is known.
func NatureOf(kind CirculationCostKind) CostNature {
	switch {
	case kind == CostTransportation:
		return NatureValueAdding
	case kind.IsStorage():
		return NaturePriceAdding
	}
	return NatureValuePreserving
}

// StorageNature is the nature of a cost of storing a supply. A supply held as
// "a premise of commodity circulation" is normal and its costs increase prices
// pro rata; a supply swollen by "the impossibility of selling the goods" is a
// stagnation, and "the costs are the same, but … they do not enter into the
// values of the commodities but constitute deductions, losses of value in the
// realisation of the value" [§II(b)] (#526, R-b33d3b).
func StorageNature(isVoluntary bool) CostNature {
	if isVoluntary {
		return NaturePriceAdding
	}
	return NatureRealisationLoss
}

// NatureFor returns the nature of a cost of kind incurred on supply. A storage
// kind on a known supply follows the supply; every other kind, or a storage
// kind with no supply, falls back to NatureOf.
func NatureFor(kind CirculationCostKind, supply *CommoditySupply) CostNature {
	if kind.IsStorage() && supply != nil {
		return StorageNature(supply.IsVoluntary)
	}
	return NatureOf(kind)
}

// CostNature records where a cost of circulation goes: into the commodity's
// value, into its price only, or out of surplus-value.
type CostNature string

const (
	// NatureValuePreserving — §I faux frais of a mere change of form; deducted
	// from surplus-value, not added to commodity-value. (The wire value is
	// kept from before #526; "preserving" means it adds nothing.)
	NatureValuePreserving CostNature = "value_preserving"
	// NatureValueAdding — transportation labour + MP wear + transport-surplus;
	// added to the transported commodity's value.
	NatureValueAdding CostNature = "value_adding"
	// NaturePriceAdding — §II storage of a normal supply: "they increase the
	// prices of commodities", distributed pro rata, while remaining
	// "deductions from the social wealth".
	NaturePriceAdding CostNature = "price_adding"
	// NatureRealisationLoss — §II storage of a supply formed by stagnation:
	// "deductions, losses of value in the realisation of the value".
	NatureRealisationLoss CostNature = "realisation_loss"
)

// IsDeduction reports whether a cost of this nature is deducted from the
// surplus-value of the capital that bears it.
func (n CostNature) IsDeduction() bool {
	return n == NatureValuePreserving || n == NatureRealisationLoss
}

// --- CirculationCost --------------------------------------------------------

// CirculationCost records one incurred cost of circulation for an industrial
// capital. Its Nature is derived deterministically from its Kind and, for a
// storage kind, from the supply it was incurred on (CommoditySupplyID).
type CirculationCost struct {
	ID                  CirculationCostID   `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	Kind                CirculationCostKind `json:"kind"`
	Nature              CostNature          `json:"nature"`
	Pence               Pence               `json:"pence"`
	IncurredAt          time.Time           `json:"incurred_at"`
	CommoditySupplyID   CommoditySupplyID   `json:"commodity_supply_id,omitempty"`
}

// NewCirculationCost constructs a CirculationCost with Nature derived from
// Kind (NatureOf). A storage cost on a known supply uses
// NewStorageCirculationCost instead.
func NewCirculationCost(icID IndustrialCapitalID, kind CirculationCostKind, pence Pence, at time.Time) (CirculationCost, error) {
	if icID == "" || !kind.IsValid() {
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

// Validate checks the cost's capital, kind, magnitude and nature: a cost on a
// supply must be a storage kind with a storage nature; any other cost has the
// nature of its kind (NatureOf).
func (c CirculationCost) Validate() error {
	if c.IndustrialCapitalID == "" || !c.Kind.IsValid() || c.Pence < 0 {
		return ErrInvalidCirculationCost
	}
	if c.CommoditySupplyID == "" {
		if c.Nature != NatureOf(c.Kind) {
			return fmt.Errorf("%w: nature %q does not follow kind %q", ErrInvalidCirculationCost, c.Nature, c.Kind)
		}
		return nil
	}
	if !c.Kind.IsStorage() {
		return fmt.Errorf("%w: only a storage cost can name a commodity supply", ErrInvalidCirculationCost)
	}
	if len(c.CommoditySupplyID) > 24 {
		return fmt.Errorf("%w: commodity_supply_id is too long", ErrInvalidCirculationCost)
	}
	if c.Nature != NaturePriceAdding && c.Nature != NatureRealisationLoss {
		return fmt.Errorf("%w: a storage cost on a supply takes the supply's nature", ErrInvalidCirculationCost)
	}
	return nil
}

// NewStorageCirculationCost constructs a §II storage cost incurred on supply:
// it belongs to the supply's capital and its nature follows the supply
// (StorageNature).
func NewStorageCirculationCost(supply CommoditySupply, kind CirculationCostKind, pence Pence, at time.Time) (CirculationCost, error) {
	if !kind.IsStorage() || supply.ID == "" {
		return CirculationCost{}, ErrInvalidCirculationCost
	}
	c, err := NewCirculationCost(supply.IndustrialCapitalID, kind, pence, at)
	if err != nil {
		return CirculationCost{}, err
	}
	c.CommoditySupplyID = supply.ID
	c.Nature = StorageNature(supply.IsVoluntary)
	return c, nil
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
	ID                  CirculationAgentID   `json:"id"`
	IndustrialCapitalID IndustrialCapitalID  `json:"industrial_capital_id"`
	AgentID             AgentID              `json:"agent_id,omitempty"`
	Role                CirculationAgentRole `json:"role"`
	// WageRatePence is the whole wage the capitalist pays for the day. It is
	// the value of the necessary labour, and it buys necessary and surplus
	// minutes alike; no further fraction is taken off it (#597, R-352f16).
	WageRatePence Pence `json:"wage_rate_pence"`
	// LabourMinutesNecessary is the portion of the working day for which the
	// agent receives their wage equivalent. It creates no value.
	LabourMinutesNecessary int64 `json:"labour_minutes_necessary"`
	// LabourMinutesSurplus is the unpaid portion of the working day. It reduces
	// the capitalist's faux-frais burden but creates no new social value.
	LabourMinutesSurplus int64 `json:"labour_minutes_surplus"`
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
// When IsVoluntary=true, this is a normal supply, "a premise of commodity
// circulation", and its storage costs increase prices. When
// IsVoluntary=false, it is swollen by a stagnation of circulation: the
// storage costs are the same, but they are losses of value in realisation
// (StorageNature).
//
// Marx raises the question only to reject it: whether the supply is voluntary
// or involuntary "cannot effect the matter essentially, it would seem. But
// for the solution of this problem it is useful to know what distinguishes
// voluntary from involuntary supply formation" [§II(b)] (#526, R-b33d3b).
//
// StageBlockID optionally names the Vol. II Ch. 4 StageBlock (owned by
// simulation-engine; not checked across services) that holds the capital in
// commodity-form. Only an involuntary supply can have one (R-5a7842).
type CommoditySupply struct {
	ID                  CommoditySupplyID   `json:"id"`
	IndustrialCapitalID IndustrialCapitalID `json:"industrial_capital_id"`
	CommodityID         CommodityID         `json:"commodity_id,omitempty"`
	Pence               Pence               `json:"pence"`
	HeldSince           time.Time           `json:"held_since"`
	IsVoluntary         bool                `json:"is_voluntary"`
	StageBlockID        string              `json:"stage_block_id,omitempty"`
}

// isHexID reports whether id is a 24-character lowercase hex id, the shape
// newHexID and the 5eed… seed ids share.
func isHexID(id string) bool {
	if len(id) != 24 {
		return false
	}
	for _, r := range id {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// Validate checks the supply's capital, magnitude and stagnation link.
func (s CommoditySupply) Validate() error {
	if s.IndustrialCapitalID == "" || s.Pence < 0 {
		return ErrInvalidCommoditySupply
	}
	if s.StageBlockID != "" && !isHexID(s.StageBlockID) {
		return fmt.Errorf("%w: stage_block_id must be a 24-character hex id", ErrInvalidCommoditySupply)
	}
	if s.IsVoluntary && s.StageBlockID != "" {
		return fmt.Errorf("%w: a voluntary supply is no stagnation and cannot name a stage block", ErrInvalidCommoditySupply)
	}
	return nil
}

// SupplyDeteriorationKind names one of Marx's three components of the costs
// of supply formation: "1) of a quantitative diminution of the mass of the
// products …; 2) of a deterioration of quality; 3) of the materialised and
// living labour required for the preservation of the supply" [§II(b)].
type SupplyDeteriorationKind string

const (
	// DeteriorationQuantitative: mass loss (e.g. flour dust, evaporation).
	DeteriorationQuantitative SupplyDeteriorationKind = "quantitative"
	// DeteriorationQualitative: spoilage, quality degradation.
	DeteriorationQualitative SupplyDeteriorationKind = "qualitative"
	// DeteriorationLabour: the materialised and living labour of preservation
	// (StorageCost's building, storing labour and preservation labour).
	DeteriorationLabour SupplyDeteriorationKind = "labour"
)

// --- StorageCost ------------------------------------------------------------

// StorageCost records the costs of holding a CommoditySupply in Marx's three
// components (SupplyDeteriorationKind): the mass lost, the quality lost, and
// the materialised and living labour of preservation. The third is kept in
// the parts Marx names: "buildings, stores, storage places, warehouses …
// constant capital", "labour-power for placing the commodities in storage",
// and the labour that protects them since "commodities spoil" (#526,
// R-5a7842).
//
// Nature is not stored: it is the supply's StorageNature, filled in when the
// cost is returned.
type StorageCost struct {
	ID                      StorageCostID     `json:"id"`
	CommoditySupplyID       CommoditySupplyID `json:"commodity_supply_id"`
	QuantitativeLossPence   Pence             `json:"quantitative_loss_pence"`
	QualitativeLossPence    Pence             `json:"qualitative_loss_pence"`
	BuildingPence           Pence             `json:"building_pence"`
	LabourPence             Pence             `json:"labour_pence"`
	PreservationLabourPence Pence             `json:"preservation_labour_pence"`
	Nature                  CostNature        `json:"nature,omitempty"`
}

// Validate refuses a negative component or a total that overflows.
func (sc StorageCost) Validate() error {
	var sum Pence
	for _, p := range []Pence{sc.QuantitativeLossPence, sc.QualitativeLossPence, sc.BuildingPence, sc.LabourPence, sc.PreservationLabourPence} {
		if p < 0 || sum > Pence(math.MaxInt64)-p {
			return ErrInvalidStorageCost
		}
		sum += p
	}
	return nil
}

// Bucket returns the cost under one of Marx's three components.
func (sc StorageCost) Bucket(kind SupplyDeteriorationKind) Pence {
	switch kind {
	case DeteriorationQuantitative:
		return sc.QuantitativeLossPence
	case DeteriorationQualitative:
		return sc.QualitativeLossPence
	case DeteriorationLabour:
		return sc.BuildingPence + sc.LabourPence + sc.PreservationLabourPence
	}
	return 0
}

// Total returns the aggregate storage cost. Callers Validate first.
func (sc StorageCost) Total() Pence {
	return sc.QuantitativeLossPence + sc.QualitativeLossPence +
		sc.BuildingPence + sc.LabourPence + sc.PreservationLabourPence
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
	// OriginValuePence is the value of the carried quantity where it was
	// produced, from commodity-service; 0 when the commodity is unknown there.
	OriginValuePence Pence `json:"origin_value_pence"`
}

// DeliveredValuePence is the value of the carried product at its destination:
// the value it had at the place of origin plus the value transport adds, which
// enters this quantity of the product and not every product of its kind (§III;
// #597, R-0016fd). It is 0 while the origin value is unknown.
func (tl TransportLeg) DeliveredValuePence() Pence {
	if tl.OriginValuePence <= 0 {
		return 0
	}
	return tl.OriginValuePence + tl.AddedValue()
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
//
// TotalFauxFraisPence is every cost that adds nothing to social wealth (all
// but transport); it splits into DeductionFromSurplusValuePence (§I costs and
// stagnation storage) and PriceAdditionPence (normal storage, which enters
// price pro rata). Storage costs recorded on the capital's supplies count
// with the CirculationCost items (#526, R-87dab0).
type AggregateResult struct {
	IndustrialCapitalID            IndustrialCapitalID `json:"industrial_capital_id"`
	Period                         string              `json:"period"`
	TotalFauxFraisPence            Pence               `json:"total_faux_frais_pence"`
	DeductionFromSurplusValuePence Pence               `json:"deduction_from_surplus_value_pence"`
	PriceAdditionPence             Pence               `json:"price_addition_pence"`
	TotalTransportPence            Pence               `json:"total_transport_pence"`
	SurplusValuePence              *Pence              `json:"surplus_value_pence,omitempty"`
	NetSurplusValuePence           *Pence              `json:"net_surplus_value_pence,omitempty"`
	Items                          []CirculationCost   `json:"items"`
	StorageCosts                   []StorageCost       `json:"storage_costs"`
}

// addChecked adds b to *a, refusing overflow.
func addChecked(a *Pence, b Pence) error {
	if b < 0 || *a > Pence(math.MaxInt64)-b {
		return ErrAggregateOverflow
	}
	*a += b
	return nil
}

// Aggregate totals a capital's costs of circulation by where they go. Each
// storage cost must belong to one of supplies; its nature is the supply's
// StorageNature and is filled in on the returned copy.
//
// A storage-kind CirculationCost naming a supply and a StorageCost on that
// supply are separate records and both count: the first is a lump cost of
// keeping the supply, the second its itemised components. Record a given
// outlay one way, not both.
func Aggregate(icID IndustrialCapitalID, period string, items []CirculationCost, supplies []CommoditySupply, storage []StorageCost) (AggregateResult, error) {
	res := AggregateResult{
		IndustrialCapitalID: icID,
		Period:              period,
		Items:               append([]CirculationCost{}, items...),
		StorageCosts:        make([]StorageCost, 0, len(storage)),
	}
	add := func(n CostNature, p Pence) error {
		switch {
		case n == NatureValueAdding:
			return addChecked(&res.TotalTransportPence, p)
		case n.IsDeduction():
			if err := addChecked(&res.DeductionFromSurplusValuePence, p); err != nil {
				return err
			}
		case n == NaturePriceAdding:
			if err := addChecked(&res.PriceAdditionPence, p); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%w: unknown nature %q", ErrInvalidCirculationCost, n)
		}
		return addChecked(&res.TotalFauxFraisPence, p)
	}
	for _, c := range items {
		if err := add(c.Nature, c.Pence); err != nil {
			return AggregateResult{}, err
		}
	}
	byID := make(map[CommoditySupplyID]CommoditySupply, len(supplies))
	for _, s := range supplies {
		byID[s.ID] = s
	}
	for _, sc := range storage {
		s, ok := byID[sc.CommoditySupplyID]
		if !ok {
			return AggregateResult{}, fmt.Errorf("%w: supply %s is not the capital's", ErrInvalidStorageCost, sc.CommoditySupplyID)
		}
		if err := sc.Validate(); err != nil {
			return AggregateResult{}, err
		}
		sc.Nature = StorageNature(s.IsVoluntary)
		if err := add(sc.Nature, sc.Total()); err != nil {
			return AggregateResult{}, err
		}
		res.StorageCosts = append(res.StorageCosts, sc)
	}
	return res, nil
}

// NetSurplusValue deducts the aggregate's deductions from a capital's
// surplus-value: §I's costs are "merely deductions from the productively
// expended capital", and stagnation storage is a loss in realisation. The
// result may be negative (the costs exceed the surplus-value).
func NetSurplusValue(surplus Pence, agg AggregateResult) (Pence, error) {
	if surplus < 0 || agg.DeductionFromSurplusValuePence < 0 {
		return 0, ErrInvalidSurplusValue
	}
	return surplus - agg.DeductionFromSurplusValuePence, nil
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
