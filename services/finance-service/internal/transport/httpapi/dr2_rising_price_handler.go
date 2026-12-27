package httpapi

import (
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/rent"
)

// createRisingPriceDR2OutcomeRequest is the body for POST /v1/rent/rising-price-outcomes.
type createRisingPriceDR2OutcomeRequest struct {
	Variant               int   `json:"variant"`
	TotalCapitalShillings int64 `json:"total_capital_shillings"`
	TotalRentPence        int64 `json:"total_rent_pence"`
	TotalOutputBushels    int64 `json:"total_output_bushels"`
	PricePerBushelPence   int64 `json:"price_per_bushel_pence"`
	// Soils, when given, are the table's rows: the totals of capital, output and
	// rent are derived from them, and any total also given must agree.
	Soils []rent.RisingPriceSoil `json:"soils,omitempty"`
}

// CreateRisingPriceDR2Outcome handles POST /v1/rent/rising-price-outcomes.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateRisingPriceDR2Outcome(w http.ResponseWriter, r *http.Request) {
	var req createRisingPriceDR2OutcomeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rejectOversize(w, req.PricePerBushelPence) {
		return
	}
	for _, x := range req.Soils {
		if rejectOversize(w, x.OutputBushels, x.CapitalShillings) {
			return
		}
	}
	variant := rent.RisingPriceVariant(req.Variant)
	if !variant.IsValid() {
		writeError(w, http.StatusUnprocessableEntity, "variant must be 1–6")
		return
	}
	if len(req.Soils) > 0 {
		if req.PricePerBushelPence <= 0 {
			writeError(w, http.StatusUnprocessableEntity, "price_per_bushel_pence must be > 0")
			return
		}
		var capital, output int64
		for i, soil := range req.Soils {
			if soil.OutputBushels <= 0 || soil.CapitalShillings <= 0 {
				writeError(w, http.StatusUnprocessableEntity, "soils["+itoa(i)+"]: output_bushels and capital_shillings must be > 0")
				return
			}
			capital += soil.CapitalShillings
			output += soil.OutputBushels
		}
		_, total, err := rent.ComputeRisingPriceRents(req.Soils, variant.RegulatingLabel(), req.PricePerBushelPence)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if (req.TotalCapitalShillings != 0 && req.TotalCapitalShillings != capital) ||
			(req.TotalOutputBushels != 0 && req.TotalOutputBushels != output) ||
			(req.TotalRentPence != 0 && req.TotalRentPence != total) {
			writeError(w, http.StatusUnprocessableEntity, "a total given disagrees with the soils")
			return
		}
		req.TotalCapitalShillings, req.TotalOutputBushels, req.TotalRentPence = capital, output, total
	}
	if req.TotalCapitalShillings <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "total_capital_shillings must be > 0")
		return
	}
	if req.TotalOutputBushels <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "total_output_bushels must be > 0")
		return
	}
	if req.PricePerBushelPence <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "price_per_bushel_pence must be > 0")
		return
	}
	if req.TotalRentPence < 0 {
		writeError(w, http.StatusUnprocessableEntity, "total_rent_pence must be >= 0")
		return
	}
	o := rent.RisingPriceDR2Outcome{
		Variant:               variant,
		TotalCapitalShillings: req.TotalCapitalShillings,
		TotalRentPence:        req.TotalRentPence,
		TotalOutputBushels:    req.TotalOutputBushels,
		PricePerBushelPence:   req.PricePerBushelPence,
	}
	saved, err := h.Store.CreateRisingPriceDR2Outcome(r.Context(), o)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/rising-price-outcomes")
	writeJSON(w, http.StatusCreated, saved)
}

// ListRisingPriceDR2Outcomes handles GET /v1/rent/rising-price-outcomes.
// Returns {"items":[...]} — never null.
func (h *Handler) ListRisingPriceDR2Outcomes(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListRisingPriceDR2Outcomes(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.RisingPriceDR2Outcome{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// createRentSequenceRequest is the body for POST /v1/rent/rent-sequences.
type createRentSequenceRequest struct {
	BaseRent  int64 `json:"base_rent"`
	Increment int64 `json:"increment"`
	NumGrades int   `json:"num_grades"`
}

// rentSequenceResponse embeds a stored RentSequence and adds the computed sequence slice.
type rentSequenceResponse struct {
	rent.RentSequence
	Sequence []int64 `json:"sequence"`
}

// CreateRentSequence handles POST /v1/rent/rent-sequences.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
// Response includes the stored record fields plus a "sequence" array of computed rents.
func (h *Handler) CreateRentSequence(w http.ResponseWriter, r *http.Request) {
	var req createRentSequenceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rejectOversize(w, req.BaseRent, req.Increment) {
		return
	}
	if req.NumGrades > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "num_grades must be <= 1000")
		return
	}
	if req.NumGrades < 1 {
		writeError(w, http.StatusUnprocessableEntity, "num_grades must be >= 1")
		return
	}
	if req.Increment < 0 {
		writeError(w, http.StatusUnprocessableEntity, "increment must be >= 0")
		return
	}
	seq := rent.ComputeRentSequence(req.BaseRent, req.Increment, req.NumGrades)
	rs := rent.RentSequence{
		BaseRent:  req.BaseRent,
		Increment: req.Increment,
		NumGrades: req.NumGrades,
	}
	saved, err := h.Store.CreateRentSequence(r.Context(), rs)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/rent-sequences")
	writeJSON(w, http.StatusCreated, rentSequenceResponse{RentSequence: saved, Sequence: seq})
}

// ListRentSequences handles GET /v1/rent/rent-sequences.
// Returns {"items":[...]} — never null. Items are bare RentSequence records.
func (h *Handler) ListRentSequences(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListRentSequences(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.RentSequence{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// createEngelsTableEntryRequest is the body for POST /v1/rent/engels-tables.
type createEngelsTableEntryRequest struct {
	TableNumber      int    `json:"table_number"`
	SoilGradeLabel   string `json:"soil_grade_label"`
	OutputBushels    int64  `json:"output_bushels"`
	RentPence        int64  `json:"rent_pence"`
	CapitalShillings int64  `json:"capital_shillings"`
}

// CreateEngelsTableEntry handles POST /v1/rent/engels-tables.
// Returns 400 on bad JSON, 422 on invalid fields, 201 + Location on success.
func (h *Handler) CreateEngelsTableEntry(w http.ResponseWriter, r *http.Request) {
	var req createEngelsTableEntryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.TableNumber < 1 {
		writeError(w, http.StatusUnprocessableEntity, "table_number must be >= 1")
		return
	}
	if req.SoilGradeLabel == "" {
		writeError(w, http.StatusUnprocessableEntity, "soil_grade_label must not be empty")
		return
	}
	if req.OutputBushels <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "output_bushels must be > 0")
		return
	}
	if req.CapitalShillings <= 0 {
		writeError(w, http.StatusUnprocessableEntity, "capital_shillings must be > 0")
		return
	}
	if req.RentPence < 0 {
		writeError(w, http.StatusUnprocessableEntity, "rent_pence must be >= 0")
		return
	}
	// Soil a enters only to regulate the price, and the regulator pays no rent.
	if req.SoilGradeLabel == "a" && req.RentPence != 0 {
		writeError(w, http.StatusUnprocessableEntity, "soil a regulates the price and yields no rent")
		return
	}
	e := rent.EngelsTableEntry{
		TableNumber:      req.TableNumber,
		SoilGradeLabel:   req.SoilGradeLabel,
		OutputBushels:    req.OutputBushels,
		RentPence:        req.RentPence,
		CapitalShillings: req.CapitalShillings,
	}
	saved, err := h.Store.CreateEngelsTableEntry(r.Context(), e)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/rent/engels-tables")
	writeJSON(w, http.StatusCreated, saved)
}

// ListEngelsTableEntries handles GET /v1/rent/engels-tables.
// Returns {"items":[...]} — never null.
func (h *Handler) ListEngelsTableEntries(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListEngelsTableEntries(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []rent.EngelsTableEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
