package httpapi

import (
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/rent"
)

// createAgriculturalCompositionRequest is the body for POST /v1/rent/compositions.
type createAgriculturalCompositionRequest struct {
	ConstantCapitalBP    int64 `json:"constant_capital_bp"`
	VariableCapitalBP    int64 `json:"variable_capital_bp"`
	SocialAverageRatioBP int64 `json:"social_average_ratio_bp"`
}

// CreateAgriculturalComposition handles POST /v1/rent/compositions.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateAgriculturalComposition(w http.ResponseWriter, r *http.Request) {
	var req createAgriculturalCompositionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.VariableCapitalBP <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "variable_capital_bp must be > 0")
		return
	}
	if req.SocialAverageRatioBP <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "social_average_ratio_bp must be > 0")
		return
	}
	if req.ConstantCapitalBP < 0 {
		writeError(w, http.StatusUnprocessableEntity, "constant_capital_bp must be >= 0")
		return
	}
	ratio := rent.ComputeCompositionRatioBP(req.ConstantCapitalBP, req.VariableCapitalBP)
	rec := rent.AgriculturalComposition{
		ConstantCapitalBP:    req.ConstantCapitalBP,
		VariableCapitalBP:    req.VariableCapitalBP,
		CompositionRatioBP:   ratio,
		SocialAverageRatioBP: req.SocialAverageRatioBP,
		IsBelowAverage:       rent.ComputeIsBelowAverage(ratio, req.SocialAverageRatioBP),
	}
	saved, err := h.Store.CreateAgriculturalComposition(r.Context(), rec)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/compositions")
	writeJSON(w, http.StatusCreated, saved)
}

// ListAgriculturalCompositions handles GET /v1/rent/compositions.
// Returns {"items":[...]} — never null.
func (h *Handler) ListAgriculturalCompositions(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListAgriculturalCompositions(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.AgriculturalComposition{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// createValuePriceGapRequest is the body for POST /v1/rent/value-gaps.
type createValuePriceGapRequest struct {
	ProductID                      string `json:"product_id"`
	ValueLabourMinutes             int64  `json:"value_labour_minutes"`
	PriceOfProductionLabourMinutes int64  `json:"price_of_production_labour_minutes"`
}

// CreateValuePriceGap handles POST /v1/rent/value-gaps.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateValuePriceGap(w http.ResponseWriter, r *http.Request) {
	var req createValuePriceGapRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ProductID == "" {
		writeError(w, http.StatusUnprocessableEntity, "product_id must not be empty")
		return
	}
	if req.ValueLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "value_labour_minutes must be >= 0")
		return
	}
	if req.PriceOfProductionLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "price_of_production_labour_minutes must be >= 0")
		return
	}
	gap := rent.ComputeValuePriceGap(req.ValueLabourMinutes, req.PriceOfProductionLabourMinutes)
	rec := rent.ValuePriceGap{
		ProductID:                      req.ProductID,
		ValueLabourMinutes:             req.ValueLabourMinutes,
		PriceOfProductionLabourMinutes: req.PriceOfProductionLabourMinutes,
		GapLabourMinutes:               gap,
	}
	saved, err := h.Store.CreateValuePriceGap(r.Context(), rec)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/value-gaps")
	writeJSON(w, http.StatusCreated, saved)
}

// ListValuePriceGaps handles GET /v1/rent/value-gaps.
// Returns {"items":[...]} — never null.
func (h *Handler) ListValuePriceGaps(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListValuePriceGaps(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.ValuePriceGap{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// createAbsoluteRentRequest is the body for POST /v1/rent/absolute-rents.
type createAbsoluteRentRequest struct {
	ParcelID                   string `json:"parcel_id"`
	ValuePriceGapID            string `json:"value_price_gap_id"`
	AgriculturalCompositionID  string `json:"agricultural_composition_id"`
	SurplusValueLabourMinutes  int64  `json:"surplus_value_labour_minutes"`
	AverageProfitLabourMinutes int64  `json:"average_profit_labour_minutes"`
	// AbsoluteRentLabourMinutes is the part of the excess taken as rent; when
	// omitted, the whole excess is.
	AbsoluteRentLabourMinutes *int64 `json:"absolute_rent_labour_minutes,omitempty"`
}

// CreateAbsoluteRent handles POST /v1/rent/absolute-rents. It loads the referenced
// composition and value–price gap, and rejects a rent above what they allow.
// Returns 400 on bad JSON, 422 on invalid fields, 404 if either reference is
// missing, 201 + Location on success.
func (h *Handler) CreateAbsoluteRent(w http.ResponseWriter, r *http.Request) {
	var req createAbsoluteRentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ParcelID == "" {
		writeError(w, http.StatusUnprocessableEntity, "parcel_id must not be empty")
		return
	}
	if req.ValuePriceGapID == "" {
		writeError(w, http.StatusUnprocessableEntity, "value_price_gap_id must not be empty")
		return
	}
	if req.AgriculturalCompositionID == "" {
		writeError(w, http.StatusUnprocessableEntity, "agricultural_composition_id must not be empty")
		return
	}
	if req.SurplusValueLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "surplus_value_labour_minutes must be >= 0")
		return
	}
	if req.AverageProfitLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "average_profit_labour_minutes must be >= 0")
		return
	}
	if req.AbsoluteRentLabourMinutes != nil && *req.AbsoluteRentLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "absolute_rent_labour_minutes must be >= 0")
		return
	}
	composition, err := h.Store.GetAgriculturalComposition(r.Context(), rent.AgriculturalCompositionID(req.AgriculturalCompositionID))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	gap, err := h.Store.GetValuePriceGap(r.Context(), rent.ValuePriceGapID(req.ValuePriceGapID))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	rec, err := rent.NewAbsoluteRent(req.ParcelID, composition, gap,
		req.SurplusValueLabourMinutes, req.AverageProfitLabourMinutes, req.AbsoluteRentLabourMinutes)
	if err != nil {
		writeAbsoluteRentError(w, err)
		return
	}
	saved, err := h.Store.CreateAbsoluteRent(r.Context(), rec)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/absolute-rents")
	writeJSON(w, http.StatusCreated, saved)
}

// writeAbsoluteRentError maps the Ch. 45 bounds to 422.
func writeAbsoluteRentError(w http.ResponseWriter, err error) {
	if errors.Is(err, rent.ErrAbsoluteRentAboveGap) ||
		errors.Is(err, rent.ErrAbsoluteRentAboveExcess) ||
		errors.Is(err, rent.ErrAbsoluteRentAboveLimit) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error())
}

// GetAbsoluteRent handles GET /v1/rent/absolute-rents/{id}.
// Returns 200 or 404 via writeStoreError.
func (h *Handler) GetAbsoluteRent(w http.ResponseWriter, r *http.Request) {
	id := rent.AbsoluteRentID(r.PathValue("id"))
	ar, err := h.Store.GetAbsoluteRent(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ar)
}

// ListAbsoluteRents handles GET /v1/rent/absolute-rents.
// Returns {"items":[...]} — never null.
func (h *Handler) ListAbsoluteRents(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListAbsoluteRents(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.AbsoluteRent{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// createAbsoluteRentLimitRequest is the body for POST /v1/rent/rent-limits.
type createAbsoluteRentLimitRequest struct {
	MaxRentLabourMinutes    int64 `json:"max_rent_labour_minutes"`
	ActualRentLabourMinutes int64 `json:"actual_rent_labour_minutes"`
}

// CreateAbsoluteRentLimit handles POST /v1/rent/rent-limits.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateAbsoluteRentLimit(w http.ResponseWriter, r *http.Request) {
	var req createAbsoluteRentLimitRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.MaxRentLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "max_rent_labour_minutes must be >= 0")
		return
	}
	if req.ActualRentLabourMinutes < 0 {
		writeError(w, http.StatusUnprocessableEntity, "actual_rent_labour_minutes must be >= 0")
		return
	}
	rec, err := rent.NewAbsoluteRentLimit(req.MaxRentLabourMinutes, req.ActualRentLabourMinutes)
	if err != nil {
		writeAbsoluteRentError(w, err)
		return
	}
	saved, err := h.Store.CreateAbsoluteRentLimit(r.Context(), rec)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/rent-limits")
	writeJSON(w, http.StatusCreated, saved)
}

// ListAbsoluteRentLimits handles GET /v1/rent/rent-limits.
// Returns {"items":[...]} — never null.
func (h *Handler) ListAbsoluteRentLimits(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListAbsoluteRentLimits(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.AbsoluteRentLimit{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// generalRateExclusionSphere is one non-agricultural capital: c + v and s′.
type generalRateExclusionSphere struct {
	Name    string `json:"name"`
	C       int64  `json:"c"`
	V       int64  `json:"v"`
	SRateBP int64  `json:"s_rate"`
}

type generalRateExclusionRequest struct {
	Spheres                  []generalRateExclusionSphere `json:"spheres"`
	AgriculturalCapital      int64                        `json:"agricultural_capital"`
	AgriculturalSurplusValue int64                        `json:"agricultural_surplus_value"`
	// RentTaken is the part of the excess taken as rent; omitted, all of it.
	RentTaken *int64 `json:"rent_taken,omitempty"`
}

// ComputeGeneralRateExclusion handles POST /v1/rent/general-rate-exclusions. It
// computes, and stores nothing: how much of agriculture's excess surplus-value
// is withdrawn as rent, how much is left to the general equalisation, and the
// general rate that results.
func (h *Handler) ComputeGeneralRateExclusion(w http.ResponseWriter, r *http.Request) {
	var req generalRateExclusionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// The bound keeps every product and sum far inside int64.
	const maxFigure = 1_000_000_000
	if len(req.Spheres) == 0 || len(req.Spheres) > 100 {
		writeError(w, http.StatusUnprocessableEntity, "spheres must hold 1 to 100 capitals")
		return
	}
	if req.AgriculturalCapital <= 0 || req.AgriculturalCapital > maxFigure ||
		req.AgriculturalSurplusValue < 0 || req.AgriculturalSurplusValue > maxFigure ||
		(req.RentTaken != nil && *req.RentTaken < 0) {
		writeError(w, http.StatusUnprocessableEntity, "agricultural_capital must be > 0, and no figure may be negative or above 1000000000")
		return
	}
	spheres := make([]avgprofit.ProductionSphere, len(req.Spheres))
	for i, s := range req.Spheres {
		if s.C <= 0 || s.C > maxFigure || s.V < 0 || s.V > s.C || s.SRateBP < 0 || s.SRateBP > 100*10000 {
			writeError(w, http.StatusUnprocessableEntity, "spheres["+itoa(i)+"]: need 0 < c <= 1000000000, 0 <= v <= c and 0 <= s_rate <= 1000000")
			return
		}
		spheres[i] = avgprofit.ComputeProductionSphere(s.Name, avgprofit.TotalCapital(s.C), avgprofit.VariableCapital(s.V), avgprofit.RateOfSurplusValue(s.SRateBP))
	}
	out, err := rent.ComputeGeneralRateExclusion(spheres, req.AgriculturalCapital, req.AgriculturalSurplusValue, req.RentTaken)
	if err != nil {
		writeAbsoluteRentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
