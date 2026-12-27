package httpapi

import (
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/rent"
)

// createSoilExclusionEventRequest is the body for POST /v1/rent/exclusion-events.
type createSoilExclusionEventRequest struct {
	ExcludedGrade          int   `json:"excluded_grade"`
	NewRegulatingGrade     int   `json:"new_regulating_grade"`
	OldPriceOfProductionBP int64 `json:"old_price_of_production_bp"`
	NewPriceOfProductionBP int64 `json:"new_price_of_production_bp"`
	// RegulatorTranches, for Variant III with soil A still cultivated, are the
	// investments on A's acre; the new price is their average and excluded_grade
	// is 0.
	RegulatorTranches []rent.RegulatorTranche `json:"regulator_tranches,omitempty"`
}

// CreateSoilExclusionEvent handles POST /v1/rent/exclusion-events.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateSoilExclusionEvent(w http.ResponseWriter, r *http.Request) {
	var req createSoilExclusionEventRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rejectOversize(w, req.OldPriceOfProductionBP, req.NewPriceOfProductionBP) {
		return
	}
	for _, x := range req.RegulatorTranches {
		if rejectOversize(w, x.PriceOfProductionBP, x.OutputQuarters) {
			return
		}
	}
	if len(req.RegulatorTranches) > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "at most 1000 regulator_tranches")
		return
	}
	var event rent.SoilExclusionEvent
	if len(req.RegulatorTranches) > 0 {
		for i, t := range req.RegulatorTranches {
			if t.PriceOfProductionBP <= 0 || t.OutputQuarters <= 0 {
				writeError(w, http.StatusUnprocessableEntity, "regulator_tranches["+itoa(i)+"]: price_of_production_bp and output_quarters must be > 0")
				return
			}
		}
		if req.ExcludedGrade != 0 || (req.NewRegulatingGrade != 0 && req.NewRegulatingGrade != int(rent.SoilGradeA)) {
			writeError(w, http.StatusUnprocessableEntity, "with regulator_tranches no soil is excluded: excluded_grade must be 0 and soil A regulates")
			return
		}
		event = rent.AveragedPriceEvent(req.OldPriceOfProductionBP, req.RegulatorTranches)
		if req.NewPriceOfProductionBP != 0 && req.NewPriceOfProductionBP != event.NewPriceOfProductionBP {
			writeError(w, http.StatusUnprocessableEntity, "new_price_of_production_bp disagrees with the average of the tranches")
			return
		}
	} else {
		excluded := rent.SoilGrade(req.ExcludedGrade)
		if !excluded.IsValid() {
			writeError(w, http.StatusUnprocessableEntity, "excluded_grade must be 1–4")
			return
		}
		newReg := rent.SoilGrade(req.NewRegulatingGrade)
		if !newReg.IsValid() {
			writeError(w, http.StatusUnprocessableEntity, "new_regulating_grade must be 1–4")
			return
		}
		if req.NewPriceOfProductionBP <= 0 {
			writeError(w, http.StatusUnprocessableEntity, "new_price_of_production_bp must be > 0")
			return
		}
		event = rent.SoilExclusionEvent{
			ExcludedGrade:          excluded,
			NewRegulatingGrade:     newReg,
			OldPriceOfProductionBP: req.OldPriceOfProductionBP,
			NewPriceOfProductionBP: req.NewPriceOfProductionBP,
		}
	}
	if err := event.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	saved, err := h.Store.CreateSoilExclusionEvent(r.Context(), event)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/exclusion-events")
	writeJSON(w, http.StatusCreated, saved)
}

// ListSoilExclusionEvents handles GET /v1/rent/exclusion-events.
// Returns {"items":[...]} — never null.
func (h *Handler) ListSoilExclusionEvents(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListSoilExclusionEvents(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.SoilExclusionEvent{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// fallingDR2InvestmentItem is one investment in the POST /v1/rent/dr2-falling-outcomes body.
type fallingDR2InvestmentItem struct {
	ParcelID       string `json:"parcel_id"`
	CapitalBP      int64  `json:"capital_bp"`
	OutputQuarters int64  `json:"output_quarters"`
	GrainRentQtrs  int64  `json:"grain_rent_qtrs"`
}

// createFallingPriceDR2OutcomeRequest is the body for POST /v1/rent/dr2-falling-outcomes.
type createFallingPriceDR2OutcomeRequest struct {
	Variant          int                        `json:"variant"`
	ExclusionEventID string                     `json:"exclusion_event_id"`
	Investments      []fallingDR2InvestmentItem `json:"investments"`
	// BaselineGrainRentQtrs is the grain-rent before the fall, to compare with.
	BaselineGrainRentQtrs int64 `json:"baseline_grain_rent_qtrs,omitempty"`
}

// CreateFallingPriceDR2Outcome handles POST /v1/rent/dr2-falling-outcomes.
// Returns 400 on bad JSON, 422 on invalid fields, 404 if exclusion event missing, 201 + Location on success.
func (h *Handler) CreateFallingPriceDR2Outcome(w http.ResponseWriter, r *http.Request) {
	var req createFallingPriceDR2OutcomeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rejectOversize(w, req.BaselineGrainRentQtrs) {
		return
	}
	for _, x := range req.Investments {
		if rejectOversize(w, x.CapitalBP, x.OutputQuarters, x.GrainRentQtrs) {
			return
		}
	}
	if len(req.Investments) > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "at most 1000 investments")
		return
	}
	variant := rent.FallingPriceVariant(req.Variant)
	if !variant.IsValid() {
		writeError(w, http.StatusUnprocessableEntity, "variant must be 1–3")
		return
	}
	if req.ExclusionEventID == "" {
		writeError(w, http.StatusUnprocessableEntity, "exclusion_event_id must not be empty")
		return
	}
	if len(req.Investments) < 1 {
		writeError(w, http.StatusUnprocessableEntity, "investments must have at least 1 item")
		return
	}
	if req.BaselineGrainRentQtrs < 0 {
		writeError(w, http.StatusUnprocessableEntity, "baseline_grain_rent_qtrs must be >= 0")
		return
	}
	invs := make([]rent.FallingPriceInvestment, 0, len(req.Investments))
	for i, item := range req.Investments {
		if item.ParcelID == "" {
			writeError(w, http.StatusUnprocessableEntity, "investments["+itoa(i)+"]: parcel_id must not be empty")
			return
		}
		if item.CapitalBP <= 0 {
			writeError(w, http.StatusUnprocessableEntity, "investments["+itoa(i)+"]: capital_bp must be > 0")
			return
		}
		if item.OutputQuarters <= 0 {
			writeError(w, http.StatusUnprocessableEntity, "investments["+itoa(i)+"]: output_quarters must be > 0")
			return
		}
		if item.GrainRentQtrs < 0 {
			writeError(w, http.StatusUnprocessableEntity, "investments["+itoa(i)+"]: grain_rent_qtrs must be >= 0")
			return
		}
		invs = append(invs, rent.FallingPriceInvestment{
			ParcelID:       item.ParcelID,
			CapitalBP:      item.CapitalBP,
			OutputQuarters: item.OutputQuarters,
			GrainRentQtrs:  item.GrainRentQtrs,
		})
	}
	excl, err := h.Store.GetSoilExclusionEvent(r.Context(), rent.SoilExclusionEventID(req.ExclusionEventID))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	// An event from before the old price was kept cannot show that the price fell.
	if err := excl.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "exclusion event: "+err.Error())
		return
	}
	out, err := rent.ComputeFallingPriceDR2(variant, excl, invs, req.BaselineGrainRentQtrs)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	saved, err := h.Store.CreateFallingPriceDR2Outcome(r.Context(), out)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/dr2-falling-outcomes")
	writeJSON(w, http.StatusCreated, saved)
}

// ListFallingPriceDR2Outcomes handles GET /v1/rent/dr2-falling-outcomes.
// Returns {"items":[...]} — never null.
func (h *Handler) ListFallingPriceDR2Outcomes(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListFallingPriceDR2Outcomes(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.FallingPriceDR2Outcome{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// createNormalCapitalPerAcreRequest is the body for POST /v1/rent/normal-capital.
type createNormalCapitalPerAcreRequest struct {
	PeriodLabel      string `json:"period_label"`
	CapitalPerAcreBP int64  `json:"capital_per_acre_bp"`
}

// CreateNormalCapitalPerAcre handles POST /v1/rent/normal-capital.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateNormalCapitalPerAcre(w http.ResponseWriter, r *http.Request) {
	var req createNormalCapitalPerAcreRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.PeriodLabel == "" {
		writeError(w, http.StatusUnprocessableEntity, "period_label must not be empty")
		return
	}
	if req.CapitalPerAcreBP <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "capital_per_acre_bp must be > 0")
		return
	}
	n := rent.NormalCapitalPerAcre{
		PeriodLabel:      req.PeriodLabel,
		CapitalPerAcreBP: req.CapitalPerAcreBP,
	}
	saved, err := h.Store.CreateNormalCapitalPerAcre(r.Context(), n)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/normal-capital")
	writeJSON(w, http.StatusCreated, saved)
}

// ListNormalCapitalPerAcre handles GET /v1/rent/normal-capital.
// Returns {"items":[...]} — never null.
func (h *Handler) ListNormalCapitalPerAcre(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListNormalCapitalPerAcre(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.NormalCapitalPerAcre{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
