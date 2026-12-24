// Vol. II Ch. 6 — HTTP handlers for costs of circulation.
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circuits"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/valuation"
)

// --- request/response types -------------------------------------------------

type createCirculationCostRequest struct {
	IndustrialCapitalID costs.IndustrialCapitalID `json:"industrial_capital_id"`
	Kind                costs.CirculationCostKind `json:"kind"`
	Pence               costs.Pence               `json:"pence"`
	IncurredAt          *time.Time                `json:"incurred_at,omitempty"`
	CommoditySupplyID   costs.CommoditySupplyID   `json:"commodity_supply_id,omitempty"`
}

type createCirculationAgentRequest struct {
	IndustrialCapitalID    costs.IndustrialCapitalID  `json:"industrial_capital_id"`
	AgentID                costs.AgentID              `json:"agent_id,omitempty"`
	Role                   costs.CirculationAgentRole `json:"role"`
	WageRatePence          costs.Pence                `json:"wage_rate_pence"`
	LabourMinutesNecessary int64                      `json:"labour_minutes_necessary"`
	LabourMinutesSurplus   int64                      `json:"labour_minutes_surplus"`
}

type createMoneyFauxFraisRequest struct {
	IndustrialCapitalID    costs.IndustrialCapitalID `json:"industrial_capital_id,omitempty"`
	Pence                  costs.Pence               `json:"pence"`
	AnnualReplacementPence costs.Pence               `json:"annual_replacement_pence"`
}

type createCommoditySupplyRequest struct {
	IndustrialCapitalID costs.IndustrialCapitalID `json:"industrial_capital_id"`
	CommodityID         costs.CommodityID         `json:"commodity_id,omitempty"`
	Pence               costs.Pence               `json:"pence"`
	IsVoluntary         bool                      `json:"is_voluntary"`
	StageBlockID        string                    `json:"stage_block_id,omitempty"`
}

type createStorageCostRequest struct {
	QuantitativeLossPence   costs.Pence `json:"quantitative_loss_pence"`
	QualitativeLossPence    costs.Pence `json:"qualitative_loss_pence"`
	BuildingPence           costs.Pence `json:"building_pence"`
	LabourPence             costs.Pence `json:"labour_pence"`
	PreservationLabourPence costs.Pence `json:"preservation_labour_pence"`
}

type setTransportTariffRequest struct {
	CommodityID                       costs.CommodityID `json:"commodity_id"`
	BaseCentipencePerTonMile          costs.Centipence  `json:"base_centipence_per_ton_mile"`
	FragilityMultiplierBasisPoints    int64             `json:"fragility_multiplier_basis_points"`
	BreakageRiskMultiplierBasisPoints int64             `json:"breakage_risk_multiplier_basis_points"`
}

type createTransportLegRequest struct {
	CommodityID            costs.CommodityID `json:"commodity_id"`
	Quantity               int64             `json:"quantity"`
	OriginID               string            `json:"origin_id"`
	DestinationID          string            `json:"destination_id"`
	DistanceMeters         int64             `json:"distance_meters"`
	WeightGrams            int64             `json:"weight_grams"`
	VolumeCubicMillimeters int64             `json:"volume_cubic_millimeters"`
	LabourCostPence        costs.Pence       `json:"labour_cost_pence"`
	MeansOfTransportPence  costs.Pence       `json:"means_of_transport_pence"`
	SurplusPence           costs.Pence       `json:"surplus_pence"`
}

// --- CirculationCost handlers -----------------------------------------------

// CreateCirculationCost handles POST /v1/circulation-costs.
func (h *Handler) CreateCirculationCost(w http.ResponseWriter, r *http.Request) {
	var req createCirculationCostRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	at := time.Now().UTC()
	if req.IncurredAt != nil {
		at = *req.IncurredAt
	}
	var c costs.CirculationCost
	var err error
	if req.CommoditySupplyID != "" {
		// §II: a storage cost on a known supply takes the supply's nature
		// (#526, R-b33d3b).
		supply, gerr := h.Store.GetCommoditySupply(r.Context(), req.CommoditySupplyID)
		if gerr != nil {
			writeStoreError(w, gerr)
			return
		}
		if req.IndustrialCapitalID != "" && req.IndustrialCapitalID != supply.IndustrialCapitalID {
			writeError(w, http.StatusBadRequest, "commodity_supply_id belongs to another industrial capital")
			return
		}
		c, err = costs.NewStorageCirculationCost(supply, req.Kind, req.Pence, at)
	} else {
		c, err = costs.NewCirculationCost(req.IndustrialCapitalID, req.Kind, req.Pence, at)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.Store.CreateCirculationCost(r.Context(), c)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Location", "/v1/circulation-costs/"+string(created.ID))
	writeJSON(w, http.StatusCreated, created)
}

// GetCirculationCost handles GET /v1/circulation-costs/{id}.
func (h *Handler) GetCirculationCost(w http.ResponseWriter, r *http.Request) {
	id := costs.CirculationCostID(r.PathValue("id"))
	c, err := h.Store.GetCirculationCost(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// ListCirculationCosts handles GET /v1/circulation-costs.
// Optional query params: industrial_capital_id, kind, nature.
func (h *Handler) ListCirculationCosts(w http.ResponseWriter, r *http.Request) {
	icID := costs.IndustrialCapitalID(r.URL.Query().Get("industrial_capital_id"))
	kind := costs.CirculationCostKind(r.URL.Query().Get("kind"))
	nature := costs.CostNature(r.URL.Query().Get("nature"))
	out, err := h.Store.ListCirculationCosts(r.Context(), icID, kind, nature)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		out = []costs.CirculationCost{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// AggregateCirculationCosts handles GET /v1/circulation-costs/aggregate.
// The deductions come out of surplus-value: surplus_value_pence states it in
// this service's pence (240 per £), and surplus_source=circuit reads instead
// the s of the capital's own commodity circuit in simulation-engine. That s is
// the circuit's opening C′, whatever period the deductions are summed over.
func (h *Handler) AggregateCirculationCosts(w http.ResponseWriter, r *http.Request) {
	icID := costs.IndustrialCapitalID(r.URL.Query().Get("industrial_capital_id"))
	if icID == "" {
		writeError(w, http.StatusBadRequest, "industrial_capital_id is required")
		return
	}
	period := r.URL.Query().Get("period")
	var surplus *costs.Pence
	source := r.URL.Query().Get("surplus_source")
	raw := r.URL.Query().Get("surplus_value_pence")
	switch {
	case source != "" && source != "circuit":
		writeError(w, http.StatusBadRequest, "surplus_source must be \"circuit\"")
		return
	case source != "" && raw != "":
		writeError(w, http.StatusBadRequest, "give surplus_source or surplus_value_pence, not both")
		return
	case source != "":
		p, ok := h.circuitSurplus(w, r, icID)
		if !ok {
			return
		}
		surplus = &p
	}
	if raw != "" {
		v, perr := strconv.ParseInt(raw, 10, 64)
		if perr != nil || v < 0 {
			writeError(w, http.StatusBadRequest, "surplus_value_pence must be a non-negative integer")
			return
		}
		p := costs.Pence(v)
		surplus = &p
	}
	res, err := h.Store.AggregateForCapital(r.Context(), icID, period)
	if err != nil {
		if errors.Is(err, costs.ErrAggregateOverflow) || errors.Is(err, costs.ErrInvalidStorageCost) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if surplus != nil {
		// R-87dab0: §I costs and stagnant storage come out of surplus-value.
		net, nerr := costs.NetSurplusValue(*surplus, res)
		if nerr != nil {
			writeError(w, http.StatusBadRequest, nerr.Error())
			return
		}
		res.SurplusValuePence = surplus
		res.NetSurplusValuePence = &net
	}
	writeJSON(w, http.StatusOK, res)
}

// SystemFauxFrais handles GET /v1/circulation-costs/system-faux-frais.
func (h *Handler) SystemFauxFrais(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	res, err := h.Store.SystemFauxFrais(r.Context(), period)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// --- CirculationAgent handler -----------------------------------------------

// CreateCirculationAgent handles POST /v1/circulation-agents.
func (h *Handler) CreateCirculationAgent(w http.ResponseWriter, r *http.Request) {
	var req createCirculationAgentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	a := costs.CirculationAgent{
		ID:                     costs.NewCirculationAgentID(),
		IndustrialCapitalID:    req.IndustrialCapitalID,
		AgentID:                req.AgentID,
		Role:                   req.Role,
		WageRatePence:          req.WageRatePence,
		LabourMinutesNecessary: req.LabourMinutesNecessary,
		LabourMinutesSurplus:   req.LabourMinutesSurplus,
	}
	created, err := h.Store.CreateCirculationAgent(r.Context(), a)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// --- MoneyAsFauxFrais handler -----------------------------------------------

// CreateMoneyAsFauxFrais handles POST /v1/money-as-faux-frais.
func (h *Handler) CreateMoneyAsFauxFrais(w http.ResponseWriter, r *http.Request) {
	var req createMoneyFauxFraisRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mf := costs.MoneyAsFauxFrais{
		IndustrialCapitalID:    req.IndustrialCapitalID,
		Pence:                  req.Pence,
		AnnualReplacementPence: req.AnnualReplacementPence,
	}
	created, err := h.Store.CreateMoneyAsFauxFrais(r.Context(), mf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// --- CommoditySupply handlers -----------------------------------------------

// CreateCommoditySupply handles POST /v1/commodity-supplies.
func (h *Handler) CreateCommoditySupply(w http.ResponseWriter, r *http.Request) {
	var req createCommoditySupplyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.IndustrialCapitalID == "" {
		writeError(w, http.StatusBadRequest, "industrial_capital_id is required")
		return
	}
	s := costs.CommoditySupply{
		IndustrialCapitalID: req.IndustrialCapitalID,
		CommodityID:         req.CommodityID,
		Pence:               req.Pence,
		HeldSince:           time.Now().UTC(),
		IsVoluntary:         req.IsVoluntary,
		StageBlockID:        req.StageBlockID,
	}
	if err := s.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.Store.CreateCommoditySupply(r.Context(), s)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Location", "/v1/commodity-supplies/"+string(created.ID))
	writeJSON(w, http.StatusCreated, created)
}

// AddStorageCost handles POST /v1/commodity-supplies/{id}/storage-cost.
func (h *Handler) AddStorageCost(w http.ResponseWriter, r *http.Request) {
	supplyID := costs.CommoditySupplyID(r.PathValue("id"))
	supply, err := h.Store.GetCommoditySupply(r.Context(), supplyID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var req createStorageCostRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sc := costs.StorageCost{
		CommoditySupplyID:       supplyID,
		QuantitativeLossPence:   req.QuantitativeLossPence,
		QualitativeLossPence:    req.QualitativeLossPence,
		BuildingPence:           req.BuildingPence,
		LabourPence:             req.LabourPence,
		PreservationLabourPence: req.PreservationLabourPence,
	}
	if err := sc.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.Store.CreateStorageCost(r.Context(), sc)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// §II(b): normal storage enters price; stagnant storage is a loss.
	created.Nature = costs.StorageNature(supply.IsVoluntary)
	writeJSON(w, http.StatusCreated, created)
}

// --- TransportTariff handler ------------------------------------------------

// SetTransportTariff handles POST /v1/transport-tariffs.
func (h *Handler) SetTransportTariff(w http.ResponseWriter, r *http.Request) {
	var req setTransportTariffRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	t := costs.TransportTariff{
		CommodityID:                       req.CommodityID,
		BaseCentipencePerTonMile:          req.BaseCentipencePerTonMile,
		FragilityMultiplierBasisPoints:    req.FragilityMultiplierBasisPoints,
		BreakageRiskMultiplierBasisPoints: req.BreakageRiskMultiplierBasisPoints,
	}
	if err := t.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.Store.SetTransportTariff(r.Context(), t)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// --- TransportLeg handler ---------------------------------------------------

// CreateTransportLeg handles POST /v1/transport-legs.
//
// The leg is priced by the commodity's TransportTariff (422 if none is set):
// the stored components keep the caller's proportions but sum to the value
// the §III law assigns to the leg's distance and weight.
func (h *Handler) CreateTransportLeg(w http.ResponseWriter, r *http.Request) {
	var req createTransportLegRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "quantity must be positive")
		return
	}
	leg := costs.TransportLeg{
		CommodityID:            req.CommodityID,
		Quantity:               req.Quantity,
		OriginID:               req.OriginID,
		DestinationID:          req.DestinationID,
		DistanceMeters:         req.DistanceMeters,
		WeightGrams:            req.WeightGrams,
		VolumeCubicMillimeters: req.VolumeCubicMillimeters,
		LabourCostPence:        req.LabourCostPence,
		MeansOfTransportPence:  req.MeansOfTransportPence,
		SurplusPence:           req.SurplusPence,
	}
	// §III: the server, not the caller, determines the magnitude of the value
	// transport adds — from distance, weight and the commodity's tariff. The
	// caller's components supply only the composition of that value.
	tariff, err := h.Store.GetTransportTariff(r.Context(), req.CommodityID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnprocessableEntity, "no transport tariff for commodity "+string(req.CommodityID))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	leg, err = leg.PricedBy(tariff)
	if err != nil {
		if errors.Is(err, costs.ErrInvalidTransportLeg) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The value of the carried quantity where it was produced, so that the
	// value transport adds can be seen to enter it. A commodity that
	// commodity-service does not know has no derivable value.
	if h.Valuer != nil {
		v, err := h.Valuer.ValueOf(r.Context(), market.CommodityID(req.CommodityID), float64(req.Quantity))
		switch {
		case err == nil:
			leg.OriginValuePence = costs.Pence(money.FromLabourMinutes(int64(v)))
		case !errors.Is(err, valuation.ErrUnknownCommodity):
			h.Logger.Warn("commodity valuation failed", "commodity_id", req.CommodityID, "err", err)
			writeError(w, http.StatusBadGateway, "commodity valuation failed")
			return
		}
	}
	created, err := h.Store.CreateTransportLeg(r.Context(), leg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Location", "/v1/transport-legs/"+string(created.ID))
	writeJSON(w, http.StatusCreated, transportLegResponse{TransportLeg: created, DeliveredValuePence: created.DeliveredValuePence()})
}

type transportLegResponse struct {
	costs.TransportLeg
	DeliveredValuePence costs.Pence `json:"delivered_value_pence"`
}

// ListTransportLegs handles GET /v1/transport-legs, optionally filtered by
// commodity_id.
func (h *Handler) ListTransportLegs(w http.ResponseWriter, r *http.Request) {
	legs, err := h.Store.ListTransportLegs(r.Context(), costs.CommodityID(r.URL.Query().Get("commodity_id")))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	items := make([]transportLegResponse, len(legs))
	for i, l := range legs {
		items[i] = transportLegResponse{TransportLeg: l, DeliveredValuePence: l.DeliveredValuePence()}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// circuitSurplus reads the s of the commodity circuit that the capital names,
// writing the error response itself when it cannot.
func (h *Handler) circuitSurplus(w http.ResponseWriter, r *http.Request, icID costs.IndustrialCapitalID) (costs.Pence, bool) {
	reader, ok := h.Circuits.(surplusResolver)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "surplus_source=circuit needs simulation-engine, which is not configured")
		return 0, false
	}
	fail := func(err error) (costs.Pence, bool) {
		if errors.Is(err, circuits.ErrUnknownCommodityCircuit) || errors.Is(err, circuits.ErrUnknownIndustrialCapital) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return 0, false
		}
		h.Logger.Warn("read circuit surplus", "industrial_capital_id", icID, "err", err)
		writeError(w, http.StatusBadGateway, "could not read the circuit from simulation-engine")
		return 0, false
	}
	circuit, err := h.Circuits.CommodityCircuitOf(r.Context(), circulation.IndustrialCapitalID(icID))
	if err != nil {
		return fail(err)
	}
	if circuit == "" {
		writeError(w, http.StatusUnprocessableEntity, "the capital names no commodity circuit")
		return 0, false
	}
	s, err := reader.SurplusValueOf(r.Context(), circuit)
	if err != nil {
		return fail(err)
	}
	return costs.Pence(s), true
}

// surplusResolver is the part of a CircuitResolver that reads the s of C′.
type surplusResolver interface {
	SurplusValueOf(ctx context.Context, id circulation.CommodityCircuitID) (circulation.Pence, error)
}
