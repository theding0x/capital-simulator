package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
)

// commercialProfitRequest is the body for POST /v1/merchant/commercial-profit.
// The caller supplies productive_capital and commercial_capital (pence, both > 0)
// and surplus_value (pence, >= 0). With money_circuit_id, surplus_value is the
// s that circuit produced in P (a stated one must equal it) and an omitted
// productive_capital is its c + v.
type commercialProfitRequest struct {
	ProductiveCapital merchant.Pence `json:"productive_capital"`
	CommercialCapital merchant.Pence `json:"commercial_capital"`
	SurplusValue      merchant.Pence `json:"surplus_value"`
	MoneyCircuitID    string         `json:"money_circuit_id"`
}

// CreateCommercialProfit handles POST /v1/merchant/commercial-profit. Returns
// 400 on bad JSON, 422 on ErrNonPositiveCapital or ErrNegativeSurplusValue,
// 201 + Location on success.
func (h *Handler) CreateCommercialProfit(w http.ResponseWriter, r *http.Request) {
	var req commercialProfitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.MoneyCircuitID != "" {
		c, ok := h.circuitCapital(w, r, req.MoneyCircuitID)
		if !ok {
			return
		}
		s := circuitPence(c.S)
		if req.SurplusValue != 0 && req.SurplusValue != s {
			writeError(w, http.StatusUnprocessableEntity,
				fmt.Sprintf("surplus_value %d disagrees with the %d produced in the money circuit", req.SurplusValue, s))
			return
		}
		req.SurplusValue = s
		if req.ProductiveCapital == 0 {
			req.ProductiveCapital = circuitPence(c.C) + circuitPence(c.V)
		}
	}

	cp, err := merchant.NewCommercialProfit(
		req.ProductiveCapital,
		req.CommercialCapital,
		req.SurplusValue,
	)
	if err != nil {
		if errors.Is(err, merchant.ErrNonPositiveCapital) || errors.Is(err, merchant.ErrNegativeSurplusValue) ||
			errors.Is(err, merchant.ErrMagnitudeTooLarge) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cp.MoneyCircuitID = req.MoneyCircuitID
	if err := h.checkClaimAgainstSurplus(r.Context(), cp.MoneyCircuitID, decpence.Pence(cp.MerchantShare())); err != nil {
		writeProvenanceError(w, err)
		return
	}

	saved, err := h.Store.CreateCommercialProfit(r.Context(), cp)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/merchant/commercial-profit/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// ListCommercialProfits handles GET /v1/merchant/commercial-profit. Returns a
// JSON object with an "items" array — never null.
func (h *Handler) ListCommercialProfits(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListCommercialProfits(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []merchant.CommercialProfit{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetCommercialProfit handles GET /v1/merchant/commercial-profit/{id}.
func (h *Handler) GetCommercialProfit(w http.ResponseWriter, r *http.Request) {
	id := merchant.CommercialProfitID(r.PathValue("id"))
	cp, err := h.Store.GetCommercialProfit(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cp)
}

// priceFormationRequest is the body for POST /v1/merchant/price-formation:
// the c, v, s of the industrial product, the merchant's capital and the
// circulation costs he advances besides it (optional, default 0), all in the
// merchant package's decimal pence (100 per £).
type priceFormationRequest struct {
	ConstantCapital  merchant.Pence `json:"constant_capital"`
	VariableCapital  merchant.Pence `json:"variable_capital"`
	SurplusValue     merchant.Pence `json:"surplus_value"`
	MerchantCapital  merchant.Pence `json:"merchant_capital"`
	CirculationCosts merchant.Pence `json:"circulation_costs"`
	// MoneyCircuitID takes c, v and s from a money circuit; then none may be
	// stated.
	MoneyCircuitID string `json:"money_circuit_id"`
}

// ComputeCommercialPriceFormation handles POST /v1/merchant/price-formation
// (Vol. III Ch. 17). It is a pure calculator: nothing is stored. It returns the
// adjusted general rate, the split of s between industrial and merchant's
// capital, the industrial price (below value) and the merchant's price (value
// plus any circulation costs). 400 on bad JSON, 422 on a refused magnitude, 200 otherwise.
func (h *Handler) ComputeCommercialPriceFormation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req priceFormationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.MoneyCircuitID != "" {
		if req.ConstantCapital != 0 || req.VariableCapital != 0 || req.SurplusValue != 0 {
			writeError(w, http.StatusUnprocessableEntity, "give money_circuit_id or constant_capital, variable_capital and surplus_value, not both")
			return
		}
		c, ok := h.circuitCapital(w, r, req.MoneyCircuitID)
		if !ok {
			return
		}
		req.ConstantCapital, req.VariableCapital, req.SurplusValue = circuitPence(c.C), circuitPence(c.V), circuitPence(c.S)
	}
	f, err := merchant.NewCommodityCapitalForm(req.ConstantCapital, req.VariableCapital, req.SurplusValue)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	pf, err := merchant.NewCommercialPriceFormation(f, req.MerchantCapital, req.CirculationCosts)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, pf)
}
