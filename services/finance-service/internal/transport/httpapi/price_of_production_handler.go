package httpapi

import (
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// priceOfProductionRequest is the body for POST /v1/avgprofit/price-of-production.
// The caller supplies sphere name, cost-price k, general rate p̄′, and
// commodity value (0 = unknown; composition will then be ""). capital_advanced
// may be omitted where the whole capital is used up; it then equals cost_price.
type priceOfProductionRequest struct {
	SphereName      string `json:"sphere_name"`
	CostPrice       int64  `json:"cost_price"`
	CapitalAdvanced *int64 `json:"capital_advanced"`
	GeneralRate     int64  `json:"general_rate"`
	CommodityValue  int64  `json:"commodity_value"`
	// Optional, all three or none: this capital's v and the social v and C,
	// from which composition is judged instead of from the deviation.
	VariableCapital       *int64 `json:"variable_capital"`
	SocialVariableCapital *int64 `json:"social_variable_capital"`
	SocialTotalCapital    *int64 `json:"social_total_capital"`
}

// CreatePriceOfProduction handles POST /v1/avgprofit/price-of-production.
// Returns 400 on bad JSON, 422 on negative magnitude, 201 + Location on success.
func (h *Handler) CreatePriceOfProduction(w http.ResponseWriter, r *http.Request) {
	var req priceOfProductionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CostPrice < 0 || req.GeneralRate < 0 || req.CommodityValue < 0 {
		writeError(w, http.StatusUnprocessableEntity, "cost_price, general_rate, and commodity_value must be non-negative")
		return
	}

	advanced := req.CostPrice
	if req.CapitalAdvanced != nil {
		advanced = *req.CapitalAdvanced
	}
	if advanced < 0 {
		writeError(w, http.StatusUnprocessableEntity, "capital_advanced must be non-negative")
		return
	}

	v, socialV, socialC := req.VariableCapital, req.SocialVariableCapital, req.SocialTotalCapital
	byCapital := v != nil || socialV != nil || socialC != nil
	if byCapital && (v == nil || socialV == nil || socialC == nil ||
		*v < 0 || *v > advanced || advanced == 0 ||
		*socialV < 0 || *socialC <= 0 || *socialV > *socialC) {
		writeError(w, http.StatusUnprocessableEntity,
			"variable_capital, social_variable_capital and social_total_capital go together, with 0 <= v <= capital_advanced and 0 <= social v <= social total > 0")
		return
	}

	pop := avgprofit.ComputePriceOfProduction(
		req.SphereName,
		avgprofit.CostPrice(req.CostPrice),
		avgprofit.TotalCapital(advanced),
		avgprofit.SphereProfitRate(req.GeneralRate),
		avgprofit.CommodityValue(req.CommodityValue),
	)
	if byCapital {
		pop.Composition = avgprofit.ClassifyByCapital(
			avgprofit.VariableCapital(*v), avgprofit.TotalCapital(advanced),
			avgprofit.VariableCapital(*socialV), avgprofit.TotalCapital(*socialC))
	}
	saved, err := h.Store.CreatePriceOfProduction(r.Context(), pop)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/avgprofit/price-of-production/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// GetPriceOfProduction handles GET /v1/avgprofit/price-of-production/{id}.
func (h *Handler) GetPriceOfProduction(w http.ResponseWriter, r *http.Request) {
	id := avgprofit.PriceOfProductionID(r.PathValue("id"))
	p, err := h.Store.GetPriceOfProduction(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// ListPricesOfProduction handles GET /v1/avgprofit/price-of-production —
// returns all stored records newest first. The items slice is normalised to
// non-nil so the JSON wire format always carries an array, never null.
func (h *Handler) ListPricesOfProduction(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListPricesOfProduction(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []avgprofit.PriceOfProduction{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
