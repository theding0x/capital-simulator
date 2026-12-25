package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/commodityvalue"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/labourpower"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Vol. II Ch. 1 — The Circuit of Money-Capital.

type moneyAdvanceResponse struct {
	Amount     int64  `json:"amount"`
	AgentID    string `json:"agent_id,omitempty"`
	AdvancedAt string `json:"advanced_at"`
}

type labourLegResponse struct {
	Amount                int64  `json:"amount"`
	LabourPowerHours      int64  `json:"labour_power_hours"`
	LabourPowerPurchaseID string `json:"labour_power_purchase_id,omitempty"`
	VariableMinutes       int64  `json:"variable_minutes,omitempty"`
	Exchange              string `json:"exchange,omitempty"`
	SellerValueMinutes    int64  `json:"seller_value_minutes,omitempty"`
}

type meansLegResponse struct {
	Amount             int64   `json:"amount"`
	MeansCapacityHours int64   `json:"means_capacity_hours"`
	CommodityID        string  `json:"means_commodity_id,omitempty"`
	Quantity           float64 `json:"means_quantity,omitempty"`
	ConstantMinutes    int64   `json:"constant_minutes,omitempty"`
}

type purchasePhaseResponse struct {
	MoneyCircuitID string            `json:"money_circuit_id"`
	LabourLeg      labourLegResponse `json:"labour_leg"`
	MeansLeg       meansLegResponse  `json:"means_leg"`
	Total          int64             `json:"total"`
}

type productiveStateResponse struct {
	MoneyCircuitID string `json:"money_circuit_id"`
	EnteredAt      string `json:"entered_at"`
	ConstantPence  int64  `json:"constant_pence"`
	VariablePence  int64  `json:"variable_pence"`
	TotalAdvance   int64  `json:"total_advance"`
}

type commodityCapitalResponse struct {
	MoneyCircuitID string `json:"money_circuit_id"`
	CommodityID    string `json:"commodity_id,omitempty"`
	ValueOriginal  int64  `json:"value_original"`
	ValueSurplus   int64  `json:"value_surplus"`
	Total          int64  `json:"total"`
}

type realisationResponse struct {
	MoneyCircuitID  string `json:"money_circuit_id"`
	SoldAt          string `json:"sold_at"`
	RealisedPence   int64  `json:"realised_pence"`
	SurplusRealised int64  `json:"surplus_realised"`
	// UnrealisedPence is W(C′) less the cumulative realised: the value still
	// held in commodity-form (commodity-capital), not a loss.
	UnrealisedPence int64 `json:"unrealised_pence"`
	// Closed is true once the cumulative proceeds equal W(C′) and the circuit
	// has returned to money-form at M′.
	Closed bool `json:"closed"`
}

type moneyCircuitResponse struct {
	ID          string                    `json:"id"`
	Advance     moneyAdvanceResponse      `json:"advance"`
	Moment      string                    `json:"moment"`
	Purchase    *purchasePhaseResponse    `json:"purchase,omitempty"`
	Productive  *productiveStateResponse  `json:"productive,omitempty"`
	Commodity   *commodityCapitalResponse `json:"commodity,omitempty"`
	Realisation *realisationResponse      `json:"realisation,omitempty"`
	CreatedAt   string                    `json:"created_at"`
}

func toMoneyCircuitResponse(mc circulation.MoneyCircuit) moneyCircuitResponse {
	resp := moneyCircuitResponse{
		ID: string(mc.ID),
		Advance: moneyAdvanceResponse{
			Amount:     int64(mc.Advance.Amount),
			AgentID:    mc.Advance.AgentID,
			AdvancedAt: mc.Advance.AdvancedAt.UTC().Format(time.RFC3339),
		},
		Moment:    string(mc.Moment),
		CreatedAt: mc.CreatedAt.UTC().Format(time.RFC3339),
	}
	if mc.Purchase != nil {
		p := mc.Purchase
		resp.Purchase = &purchasePhaseResponse{
			MoneyCircuitID: string(p.MoneyCircuitID),
			LabourLeg: labourLegResponse{
				Amount:                int64(p.LabourLeg.Amount),
				LabourPowerHours:      p.LabourLeg.LabourPowerHours,
				LabourPowerPurchaseID: p.LabourLeg.LabourPowerPurchaseID,
				VariableMinutes:       int64(p.LabourLeg.VariableMinutes),
				Exchange:              p.LabourLeg.Exchange,
				SellerValueMinutes:    int64(p.LabourLeg.SellerValueMinutes),
			},
			MeansLeg: meansLegResponse{
				Amount: int64(p.MeansLeg.Amount), MeansCapacityHours: p.MeansLeg.MeansCapacityHours,
				CommodityID: p.MeansLeg.CommodityID, Quantity: p.MeansLeg.Quantity,
				ConstantMinutes: int64(p.MeansLeg.ConstantMinutes),
			},
			Total: int64(p.Total()),
		}
	}
	if mc.Productive != nil {
		ps := mc.Productive
		resp.Productive = &productiveStateResponse{
			MoneyCircuitID: string(ps.MoneyCircuitID),
			EnteredAt:      ps.EnteredAt.UTC().Format(time.RFC3339),
			ConstantPence:  int64(ps.ConstantPence),
			VariablePence:  int64(ps.VariablePence),
			TotalAdvance:   int64(ps.TotalAdvance()),
		}
	}
	if mc.Commodity != nil {
		cc := mc.Commodity
		resp.Commodity = &commodityCapitalResponse{
			MoneyCircuitID: string(cc.MoneyCircuitID),
			CommodityID:    cc.CommodityID,
			ValueOriginal:  int64(cc.ValueOriginal),
			ValueSurplus:   int64(cc.ValueSurplus),
			Total:          int64(cc.Total()),
		}
	}
	if mc.Realisation != nil {
		rl := mc.Realisation
		resp.Realisation = &realisationResponse{
			MoneyCircuitID:  string(rl.MoneyCircuitID),
			SoldAt:          rl.SoldAt.UTC().Format(time.RFC3339),
			RealisedPence:   int64(rl.RealisedPence),
			SurplusRealised: int64(mc.SurplusRealised()),
			UnrealisedPence: int64(mc.UnrealisedPence()),
			Closed:          mc.Moment == circulation.MomentMPrime,
		}
	}
	return resp
}

// CreateMoneyCircuit handles POST /v1/money-circuits.
func (h *Handler) CreateMoneyCircuit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID    string `json:"agent_id,omitempty"`
		Amount     int64  `json:"amount"`
		AdvancedAt string `json:"advanced_at,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "amount must be positive")
		return
	}
	advance := circulation.MoneyAdvance{
		Amount:  circulation.Pence(req.Amount),
		AgentID: req.AgentID,
	}
	if req.AdvancedAt != "" {
		t, err := time.Parse(time.RFC3339, req.AdvancedAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid advanced_at: "+err.Error())
			return
		}
		advance.AdvancedAt = t
	}
	mc := circulation.MoneyCircuit{Advance: advance}
	created, err := h.MoneyCircuits.CreateMoneyCircuit(r.Context(), mc)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/money-circuits/"+string(created.ID))
	writeJSON(w, http.StatusCreated, toMoneyCircuitResponse(created))
}

// GetMoneyCircuit handles GET /v1/money-circuits/{id}.
func (h *Handler) GetMoneyCircuit(w http.ResponseWriter, r *http.Request) {
	id := circulation.MoneyCircuitID(r.PathValue("id"))
	mc, err := h.MoneyCircuits.GetMoneyCircuit(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "money circuit not found")
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMoneyCircuitResponse(mc))
}

// ListMoneyCircuits handles GET /v1/money-circuits.
func (h *Handler) ListMoneyCircuits(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	moment := circulation.CircuitMoment(r.URL.Query().Get("moment"))
	list, err := h.MoneyCircuits.ListMoneyCircuits(r.Context(), agentID, moment)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	out := make([]moneyCircuitResponse, len(list))
	for i, mc := range list {
		out[i] = toMoneyCircuitResponse(mc)
	}
	writeJSON(w, http.StatusOK, out)
}

// RecordMoneyPurchase handles POST /v1/money-circuits/{id}/purchase.
func (h *Handler) RecordMoneyPurchase(w http.ResponseWriter, r *http.Request) {
	id := circulation.MoneyCircuitID(r.PathValue("id"))
	var req struct {
		LabourAmount          int64   `json:"labour_amount"`
		LabourPowerHours      int64   `json:"labour_power_hours"`
		MeansAmount           int64   `json:"means_amount"`
		MeansCapacityHours    int64   `json:"means_capacity_hours"`
		LabourPowerPurchaseID string  `json:"labour_power_purchase_id,omitempty"`
		MeansCommodityID      string  `json:"means_commodity_id,omitempty"`
		MeansQuantity         float64 `json:"means_quantity,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	labourLeg := circulation.LabourLeg{Amount: circulation.Pence(req.LabourAmount), LabourPowerHours: req.LabourPowerHours}
	// The labour leg sourced from agent-service: M—L spends the v the
	// purchase of labour-power advanced (#526, R-60a603).
	if req.LabourPowerPurchaseID != "" {
		leg, status, err := h.labourLegFromPurchase(r, req.LabourPowerPurchaseID, req.LabourPowerHours)
		if err != nil {
			writeError(w, status, err.Error())
			return
		}
		if req.LabourAmount != 0 && circulation.Pence(req.LabourAmount) != leg.Amount {
			writeError(w, http.StatusBadRequest, circulation.ErrLabourLegNotWageBill.Error())
			return
		}
		labourLeg = leg
	}
	meansLeg := circulation.MeansLeg{Amount: circulation.Pence(req.MeansAmount), MeansCapacityHours: req.MeansCapacityHours}
	// The means leg sourced from commodity-service: M—MP buys a quantity of a
	// commodity, and c is its value (#597, R-0a8cac).
	if req.MeansCommodityID != "" || req.MeansQuantity != 0 {
		sourced, status, err := h.meansLegFromCommodity(r, req.MeansCommodityID, req.MeansQuantity, req.MeansCapacityHours)
		if err != nil {
			writeError(w, status, err.Error())
			return
		}
		if req.MeansAmount != 0 && circulation.Pence(req.MeansAmount) != sourced.Amount {
			writeError(w, http.StatusBadRequest, "means_amount must be empty or the value of the quantity bought")
			return
		}
		meansLeg = sourced
	}
	if labourLeg.Amount <= 0 || meansLeg.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "labour_amount and means_amount must be positive")
		return
	}
	p := circulation.PurchasePhase{
		LabourLeg: labourLeg,
		MeansLeg:  meansLeg,
	}
	mc, err := h.MoneyCircuits.RecordPurchase(r.Context(), id, p)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "money circuit not found")
			return
		}
		if errors.Is(err, circulation.ErrLabourPowerPurchaseUsed) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if isMoneyCircuitValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMoneyCircuitResponse(mc))
}

// RecordMoneyProduce handles POST /v1/money-circuits/{id}/produce.
func (h *Handler) RecordMoneyProduce(w http.ResponseWriter, r *http.Request) {
	id := circulation.MoneyCircuitID(r.PathValue("id"))
	var req struct {
		ConstantPence int64  `json:"constant_pence"`
		VariablePence int64  `json:"variable_pence"`
		EnteredAt     string `json:"entered_at,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ConstantPence < 0 || req.VariablePence < 0 {
		writeError(w, http.StatusBadRequest, "constant_pence and variable_pence cannot be negative")
		return
	}
	ps := circulation.ProductiveState{
		ConstantPence: circulation.Pence(req.ConstantPence),
		VariablePence: circulation.Pence(req.VariablePence),
	}
	if req.EnteredAt != "" {
		t, err := time.Parse(time.RFC3339, req.EnteredAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid entered_at: "+err.Error())
			return
		}
		ps.EnteredAt = t
	}
	mc, err := h.MoneyCircuits.RecordProductive(r.Context(), id, ps)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "money circuit not found")
			return
		}
		if isMoneyCircuitValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMoneyCircuitResponse(mc))
}

// RecordMoneyCommodity handles POST /v1/money-circuits/{id}/commodity.
func (h *Handler) RecordMoneyCommodity(w http.ResponseWriter, r *http.Request) {
	id := circulation.MoneyCircuitID(r.PathValue("id"))
	var req struct {
		CommodityID   string `json:"commodity_id,omitempty"`
		ValueOriginal int64  `json:"value_original"`
		ValueSurplus  int64  `json:"value_surplus"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ValueOriginal <= 0 {
		writeError(w, http.StatusBadRequest, "value_original must be positive")
		return
	}
	cc := circulation.CommodityCapital{
		CommodityID:   req.CommodityID,
		ValueOriginal: circulation.Pence(req.ValueOriginal),
		ValueSurplus:  circulation.Pence(req.ValueSurplus),
	}
	if h.refuseDivergentCPrime(w, r, moneyForm, string(id), circulation.CommodityCapitalView{CapitalValuePence: cc.ValueOriginal, SurplusPence: cc.ValueSurplus}) {
		return
	}
	mc, err := h.MoneyCircuits.RecordCommodity(r.Context(), id, cc)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "money circuit not found")
			return
		}
		if isMoneyCircuitValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMoneyCircuitResponse(mc))
}

// RecordMoneyRealise handles POST /v1/money-circuits/{id}/realise.
// realised_pence is the proceeds of this sale; they accumulate, and the
// circuit closes at M′ only when the cumulative total equals W(C′).
func (h *Handler) RecordMoneyRealise(w http.ResponseWriter, r *http.Request) {
	id := circulation.MoneyCircuitID(r.PathValue("id"))
	var req struct {
		RealisedPence int64  `json:"realised_pence"`
		SoldAt        string `json:"sold_at,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.RealisedPence <= 0 {
		writeError(w, http.StatusBadRequest, "realised_pence must be positive")
		return
	}
	rl := circulation.Realisation{RealisedPence: circulation.Pence(req.RealisedPence)}
	if req.SoldAt != "" {
		t, err := time.Parse(time.RFC3339, req.SoldAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid sold_at: "+err.Error())
			return
		}
		rl.SoldAt = t
	}
	if h.refuseSpoiledCPrime(w, r, func(ic circulation.IndustrialCapital) bool { return ic.MoneyCircuitID == id }) {
		return
	}
	mc, err := h.MoneyCircuits.RecordRealisation(r.Context(), id, rl)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "money circuit not found")
			return
		}
		if isMoneyCircuitValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMoneyCircuitResponse(mc))
}

func isMoneyCircuitValidationError(err error) bool {
	return errors.Is(err, circulation.ErrLabourMeansMismatch) ||
		errors.Is(err, circulation.ErrNoProductionPhase) ||
		errors.Is(err, circulation.ErrInvalidPhaseTransition) ||
		errors.Is(err, circulation.ErrMagnitudeNotPreserved) ||
		errors.Is(err, circulation.ErrPurchaseNotEquivalent) ||
		errors.Is(err, circulation.ErrCompositionNotPreserved) ||
		errors.Is(err, circulation.ErrCapitalValueNotCarried) ||
		errors.Is(err, circulation.ErrSurplusNotFromLabour) ||
		errors.Is(err, circulation.ErrRealisationExceedsValue) ||
		errors.Is(err, circulation.ErrNoCommodityCapital) ||
		errors.Is(err, circulation.ErrNothingRealised) ||
		isValidationError(err)
}

// LabourPowerPurchaseSource reads agent-service's purchases of labour-power
// (labourpower.Client in production, a fake in tests).
type LabourPowerPurchaseSource interface {
	GetPurchase(ctx context.Context, id string) (labourpower.Purchase, error)
}

// labourLegFromPurchase fetches the purchase and builds the labour leg from
// the v it advanced, with the HTTP status for each failure.
//
// The hours that fix s in P come from the purchase too (#601, R-0905ef): a
// stated labour_power_hours may be omitted (0) but may not differ.
//
// Not checked: that the purchase's buyer is the circuit's agent_id (the
// circuit's agent is the Ch. 4 circulation agent, a separate record from
// agent-service's Ch. 6 capitalist who bought the labour-power).
func (h *Handler) labourLegFromPurchase(r *http.Request, purchaseID string, hours int64) (circulation.LabourLeg, int, error) {
	if h.LabourPowerPurchases == nil {
		return circulation.LabourLeg{}, http.StatusServiceUnavailable, errors.New("labour_power_purchase_id needs agent-service, which is not configured")
	}
	pur, err := h.LabourPowerPurchases.GetPurchase(r.Context(), purchaseID)
	switch {
	case errors.Is(err, labourpower.ErrPurchaseNotFound), errors.Is(err, labourpower.ErrInvalidPurchaseID):
		return circulation.LabourLeg{}, http.StatusBadRequest, err
	case err != nil:
		h.Logger.Error("fetch labour-power purchase", "err", err)
		return circulation.LabourLeg{}, http.StatusBadGateway, errors.New("could not read the labour-power purchase from agent-service")
	}
	v, err := pur.VariableCapital()
	if err != nil {
		return circulation.LabourLeg{}, http.StatusBadRequest, err
	}
	if _, err := circulation.MoneyFormOf(int64(v)); err != nil {
		return circulation.LabourLeg{}, http.StatusBadRequest, err
	}
	bought, err := pur.LabourPowerHours()
	if err != nil {
		return circulation.LabourLeg{}, http.StatusBadRequest, err
	}
	if hours != 0 && hours != bought {
		return circulation.LabourLeg{}, http.StatusBadRequest,
			fmt.Errorf("labour_power_hours must be empty or the %d hours the purchase bought", bought)
	}
	leg := circulation.LabourLegFromPurchase(purchaseID, v, bought)
	leg.Exchange, leg.SellerValueMinutes = pur.Exchange, pur.SellerValueMinutes
	if leg.Amount <= 0 {
		// A zero wage, or a wage bill under half a penny, advances no v.
		return circulation.LabourLeg{}, http.StatusBadRequest, labourpower.ErrInvalidPurchase
	}
	return leg, 0, nil
}

// CommodityValueSource reads commodity-service's value of a quantity of a
// commodity (commodityvalue.Client in production, a fake in tests).
type CommodityValueSource interface {
	ValueOf(ctx context.Context, id string, qty float64) (value.ConstantCapital, error)
}

// meansLegFromCommodity builds the means leg from the value of the quantity
// bought, with the HTTP status for each failure.
func (h *Handler) meansLegFromCommodity(r *http.Request, commodityID string, qty float64, hours int64) (circulation.MeansLeg, int, error) {
	if h.CommodityValues == nil {
		return circulation.MeansLeg{}, http.StatusServiceUnavailable, errors.New("means_commodity_id needs commodity-service, which is not configured")
	}
	c, err := h.CommodityValues.ValueOf(r.Context(), commodityID, qty)
	switch {
	case errors.Is(err, commodityvalue.ErrUnknownCommodity), errors.Is(err, commodityvalue.ErrInvalidRequest):
		return circulation.MeansLeg{}, http.StatusBadRequest, err
	case err != nil:
		h.Logger.Error("value means of production", "err", err)
		return circulation.MeansLeg{}, http.StatusBadGateway, errors.New("could not value the means of production in commodity-service")
	}
	amount, err := circulation.MoneyFormOf(int64(c))
	if err != nil {
		return circulation.MeansLeg{}, http.StatusBadRequest, err
	}
	return circulation.MeansLeg{
		Amount: amount, MeansCapacityHours: hours,
		CommodityID: commodityID, Quantity: qty, ConstantMinutes: c,
	}, 0, nil
}
