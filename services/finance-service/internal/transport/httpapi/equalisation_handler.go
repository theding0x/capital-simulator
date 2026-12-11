package httpapi

import (
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// capitalFlowRequest is the body for POST /v1/avgprofit/capital-flow.
// sphere_capital, unit_cost_price and flow_share_bp describe the sphere the
// simulated equalisation runs on; market_price and market_value feed the
// CapitalFlow signal only.
type capitalFlowRequest struct {
	SphereName        string `json:"sphere_name"`
	CurrentSphereRate int64  `json:"current_sphere_rate"`
	GeneralRate       int64  `json:"general_rate"`
	MarketPrice       int64  `json:"market_price"`
	MarketValue       int64  `json:"market_value"`
	SphereCapital     int64  `json:"sphere_capital"`
	UnitCostPrice     int64  `json:"unit_cost_price"`
	FlowShareBP       int64  `json:"flow_share_bp"`
}

// CreateCapitalFlow handles POST /v1/avgprofit/capital-flow.
// It simulates the sphere's capital moving toward the general rate
// (SimulateEqualisation), attaches the fuller CapitalFlow (with market
// price/value), persists the Equalisation, and returns 201 + Location.
// Returns 400 on bad JSON and 422 on inputs the simulation refuses.
func (h *Handler) CreateCapitalFlow(w http.ResponseWriter, r *http.Request) {
	var req capitalFlowRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	eq, err := avgprofit.SimulateEqualisation(avgprofit.EqualisationInput{
		SphereName:    req.SphereName,
		InitialRate:   avgprofit.SphereProfitRate(req.CurrentSphereRate),
		TargetRate:    avgprofit.SphereProfitRate(req.GeneralRate),
		SphereCapital: avgprofit.TotalCapital(req.SphereCapital),
		UnitCostPrice: avgprofit.CostPrice(req.UnitCostPrice),
		FlowShareBP:   req.FlowShareBP,
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	// The richer CapitalFlow carries market price/value. When general_rate is
	// 0 its direction comes from the market-price-vs-value path, which the
	// rate-only simulation would otherwise miss; keep Direction consistent.
	eq.Flow = avgprofit.ComputeCapitalFlow(
		req.SphereName,
		avgprofit.SphereProfitRate(req.CurrentSphereRate),
		avgprofit.SphereProfitRate(req.GeneralRate),
		avgprofit.MarketPriceAmount(req.MarketPrice),
		avgprofit.CommodityValue(req.MarketValue),
	)
	eq.Direction = eq.Flow.Direction

	saved, err := h.Store.CreateEqualisation(r.Context(), eq)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/avgprofit/equalisation/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// GetEqualisation handles GET /v1/avgprofit/equalisation/{id}.
func (h *Handler) GetEqualisation(w http.ResponseWriter, r *http.Request) {
	id := avgprofit.EqualisationID(r.PathValue("id"))
	eq, err := h.Store.GetEqualisation(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, eq)
}
