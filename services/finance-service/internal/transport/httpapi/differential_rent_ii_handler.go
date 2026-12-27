package httpapi

import (
	"net/http"
	"strconv"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/rent"
)

// createSuccessiveInvestmentRequest is the body for POST /v1/rent/successive-investments.
type createSuccessiveInvestmentRequest struct {
	ParcelID string `json:"parcel_id"`
	// DR1TableID names the DR I table whose regulating soil the tranche is
	// measured against.
	DR1TableID     string `json:"dr1_table_id"`
	TrancheNumber  int    `json:"tranche_number"`
	CapitalBP      int64  `json:"capital_bp"`
	OutputQuarters int64  `json:"output_quarters"`
	// SurplusProfitBP is derived; a value given must agree.
	SurplusProfitBP *int64 `json:"surplus_profit_bp,omitempty"`
}

// CreateSuccessiveInvestment handles POST /v1/rent/successive-investments.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateSuccessiveInvestment(w http.ResponseWriter, r *http.Request) {
	var req createSuccessiveInvestmentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rejectOversize(w, req.CapitalBP, req.OutputQuarters) {
		return
	}
	if req.ParcelID == "" {
		writeError(w, http.StatusUnprocessableEntity, "parcel_id must not be empty")
		return
	}
	if req.TrancheNumber < 1 {
		writeError(w, http.StatusUnprocessableEntity, "tranche_number must be >= 1")
		return
	}
	if req.CapitalBP <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "capital_bp must be > 0")
		return
	}
	if req.OutputQuarters <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "output_quarters must be > 0")
		return
	}
	if req.DR1TableID == "" {
		writeError(w, http.StatusUnprocessableEntity, "dr1_table_id must not be empty: differential rent II presupposes differential rent I")
		return
	}
	table, entries, err := h.Store.GetDifferentialRentITable(r.Context(), rent.DifferentialRentITableID(req.DR1TableID))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var regulating rent.DifferentialRentIEntry
	for _, e := range entries {
		if e.Grade != table.RegulatingGrade {
			continue
		}
		// A grade may be listed twice; the least productive row regulates.
		if regulating.CapitalAdvancedBP == 0 || e.OutputQuarters < regulating.OutputQuarters {
			regulating = e
		}
	}
	surplus, err := rent.TrancheSurplusProfit(req.CapitalBP, req.OutputQuarters, regulating)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if req.SurplusProfitBP != nil && *req.SurplusProfitBP != surplus {
		writeError(w, http.StatusUnprocessableEntity, "surplus_profit_bp disagrees with the regulating soil: it is "+strconv.FormatInt(surplus, 10))
		return
	}
	inv := rent.SuccessiveInvestment{
		ParcelID:        req.ParcelID,
		TrancheNumber:   req.TrancheNumber,
		CapitalBP:       req.CapitalBP,
		OutputQuarters:  req.OutputQuarters,
		SurplusProfitBP: surplus,
	}
	saved, err := h.Store.CreateSuccessiveInvestment(r.Context(), inv)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/successive-investments/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// ListSuccessiveInvestments handles GET /v1/rent/successive-investments.
// Returns {"items":[...]} — never null.
func (h *Handler) ListSuccessiveInvestments(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListSuccessiveInvestments(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.SuccessiveInvestment{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetDR2Table handles GET /v1/rent/dr2-tables/{parcel_id}[?year=].
// Fetches all successive investments for the parcel, computes the DR II aggregate,
// and returns {"table":..., "investments":[...]}. Unknown parcel yields a zero table
// with an empty investments array — no 404.
func (h *Handler) GetDR2Table(w http.ResponseWriter, r *http.Request) {
	parcelID := r.PathValue("parcel_id")
	year := 0
	if q := r.URL.Query().Get("year"); q != "" {
		y, err := strconv.Atoi(q)
		if err != nil || y <= 0 {
			writeError(w, http.StatusBadRequest, "year must be a positive integer")
			return
		}
		year = y
	}
	leases, err := h.Store.ListLeaseTerms(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	invs, err := h.Store.ListSuccessiveInvestmentsByParcel(r.Context(), parcelID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if invs == nil {
		invs = []rent.SuccessiveInvestment{}
	}
	tbl := rent.ComputeDifferentialRentII(parcelID, invs, rent.LeaseInForce(leases, parcelID, year), 1)
	tbl.ID = rent.NewDifferentialRentIITableID()
	writeJSON(w, http.StatusOK, map[string]any{
		"table":       tbl,
		"investments": invs,
	})
}

// createLeaseTermRequest is the body for POST /v1/rent/lease-terms.
type createLeaseTermRequest struct {
	ParcelID      string `json:"parcel_id"`
	StartYear     int    `json:"start_year"`
	DurationYears int    `json:"duration_years"`
	FixedRentBP   int64  `json:"fixed_rent_bp"`
}

// CreateLeaseTerm handles POST /v1/rent/lease-terms.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateLeaseTerm(w http.ResponseWriter, r *http.Request) {
	var req createLeaseTermRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ParcelID == "" {
		writeError(w, http.StatusUnprocessableEntity, "parcel_id must not be empty")
		return
	}
	if req.StartYear <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "start_year must be > 0")
		return
	}
	if req.DurationYears <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "duration_years must be > 0")
		return
	}
	if req.FixedRentBP < 0 {
		writeError(w, http.StatusUnprocessableEntity, "fixed_rent_bp must be >= 0")
		return
	}
	lt := rent.LeaseTerm{
		ParcelID:      req.ParcelID,
		StartYear:     req.StartYear,
		DurationYears: req.DurationYears,
		FixedRentBP:   req.FixedRentBP,
	}
	saved, err := h.Store.CreateLeaseTerm(r.Context(), lt)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/lease-terms/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// ListLeaseTerms handles GET /v1/rent/lease-terms.
// Returns {"items":[...]} — never null.
func (h *Handler) ListLeaseTerms(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListLeaseTerms(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.LeaseTerm{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
