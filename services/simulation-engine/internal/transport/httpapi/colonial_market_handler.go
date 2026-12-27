package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Ch. 33 — The Modern Theory of Colonisation.

type colonialMarketRequest struct {
	Colony          string `json:"colony"`
	FreeLabourers   int64  `json:"free_labourers"`
	AnnualWagePence int64  `json:"annual_wage_pence"`
	LandAvailable   bool   `json:"land_available"`
}

type colonialMarketResponse struct {
	ID                       string `json:"id"`
	Colony                   string `json:"colony"`
	FreeLabourers            int64  `json:"free_labourers"`
	AnnualWagePence          int64  `json:"annual_wage_pence"`
	LandAvailable            bool   `json:"land_available"`
	WakefieldSchemeApplied   bool   `json:"wakefield_scheme_applied"`
	IndependenceYears        int64  `json:"independence_years"`
	SurplusLabourExtractable bool   `json:"surplus_labour_extractable"`
	PricePerAcrePence        int64  `json:"price_per_acre_pence"`
	DesiredAcres             int64  `json:"desired_acres"`
	ReplacementYears         int64  `json:"replacement_years"`
	LandSalesCompleted       int64  `json:"land_sales_completed"`
	LandFundPence            int64  `json:"land_fund_pence"`
	ImportedLabourers        int64  `json:"imported_labourers"`
	CreatedAt                string `json:"created_at,omitempty"`
}

type sufficientPriceRequest struct {
	PricePerAcrePence int64 `json:"price_per_acre_pence"`
	DesiredAcres      int64 `json:"desired_acres"`
}

type regulateRequest struct {
	SufficientPrice sufficientPriceRequest `json:"sufficient_price"`
	// ReplacementYears is how long until others follow to take a departing
	// labourer's place. Required: without it no price can be called
	// sufficient (Ch. 33).
	ReplacementYears int64 `json:"replacement_years"`
}

type independenceRequest struct {
	WorkerID        string                 `json:"worker_id"`
	SufficientPrice sufficientPriceRequest `json:"sufficient_price"`
	YearsLimit      int64                  `json:"years_limit,omitempty"`
}

type independenceResponse struct {
	WorkerID           string `json:"worker_id"`
	AnnualSavingsPence int64  `json:"annual_savings_pence"`
	YearsWorked        int64  `json:"years_worked"`
	SavingsPence       int64  `json:"savings_pence"`
	TargetRansomPence  int64  `json:"target_ransom_pence"`
	BecameLandowner    bool   `json:"became_landowner"`
}

func toColonialMarketResponse(m simulation.ColonialLabourMarket) colonialMarketResponse {
	resp := colonialMarketResponse{
		ID:                       string(m.ID),
		Colony:                   m.Colony,
		FreeLabourers:            m.FreeLabourers,
		AnnualWagePence:          int64(m.AnnualWagePence),
		LandAvailable:            m.LandAvailable,
		WakefieldSchemeApplied:   m.WakefieldSchemeApplied,
		IndependenceYears:        m.IndependenceYears,
		SurplusLabourExtractable: m.SurplusLabourExtractable,
		PricePerAcrePence:        int64(m.PricePerAcrePence),
		DesiredAcres:             m.DesiredAcres,
		ReplacementYears:         m.ReplacementYears,
		LandSalesCompleted:       m.LandSalesCompleted,
		LandFundPence:            int64(m.LandFundPence),
		ImportedLabourers:        m.ImportedLabourers,
	}
	if !m.CreatedAt.IsZero() {
		resp.CreatedAt = m.CreatedAt.Format(time.RFC3339Nano)
	}
	return resp
}

// CreateColonialMarket handles POST /v1/colonial-markets. Persists a new
// colonial labour market in its unregulated state: surplus_labour_extractable
// is true only when no land is available.
func (h *Handler) CreateColonialMarket(w http.ResponseWriter, r *http.Request) {
	var req colonialMarketRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	market := simulation.ColonialLabourMarket{
		Colony:          req.Colony,
		FreeLabourers:   req.FreeLabourers,
		AnnualWagePence: simulation.Pence(req.AnnualWagePence),
		LandAvailable:   req.LandAvailable,
		// Unregulated: surplus labour is extractable only where land is
		// closed and labour has nowhere to walk off to.
		SurplusLabourExtractable: !req.LandAvailable,
	}
	stored, err := h.ColonialMarkets.CreateColonialLabourMarket(r.Context(), market)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrAlreadyExists):
			writeError(w, http.StatusConflict, "colony already exists")
		case errors.Is(err, simulation.ErrColonyRequired),
			errors.Is(err, simulation.ErrFreeLabourersNonNegative),
			errors.Is(err, simulation.ErrAnnualWagePositive):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/v1/colonial-markets/%s", string(stored.ID)))
	writeJSON(w, http.StatusCreated, toColonialMarketResponse(stored))
}

// ListColonialMarkets handles GET /v1/colonial-markets.
func (h *Handler) ListColonialMarkets(w http.ResponseWriter, r *http.Request) {
	markets, err := h.ColonialMarkets.ListColonialLabourMarkets(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]colonialMarketResponse, len(markets))
	for i, m := range markets {
		out[i] = toColonialMarketResponse(m)
	}
	writeJSON(w, http.StatusOK, out)
}

// GetColonialMarket handles GET /v1/colonial-markets/{id}.
func (h *Handler) GetColonialMarket(w http.ResponseWriter, r *http.Request) {
	id := simulation.ColonialLabourMarketID(r.PathValue("id"))
	if id.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	market, err := h.ColonialMarkets.GetColonialLabourMarket(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "colonial market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toColonialMarketResponse(market))
}

// RegulateColonialMarket handles POST /v1/colonial-markets/{id}/regulate.
// Applies a SystematicColonisation scheme: computes the independence
// period at the colonial wage given the sufficient price, then persists
// the regulated state.
func (h *Handler) RegulateColonialMarket(w http.ResponseWriter, r *http.Request) {
	id := simulation.ColonialLabourMarketID(r.PathValue("id"))
	if id.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	var req regulateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	price := simulation.SufficientPrice{
		PricePerAcrePence: simulation.Pence(req.SufficientPrice.PricePerAcrePence),
		DesiredAcres:      req.SufficientPrice.DesiredAcres,
	}
	if err := price.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ReplacementYears < 1 {
		writeError(w, http.StatusBadRequest, simulation.ErrReplacementYearsRequired.Error())
		return
	}
	scheme := simulation.SystematicColonisation{
		SufficientPrice:  price,
		ReplacementYears: req.ReplacementYears,
	}
	updated, err := h.ColonialMarkets.RegulateColonialLabourMarket(r.Context(), id, scheme)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "colonial market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toColonialMarketResponse(updated))
}

// RecordColonialLandSale handles POST /v1/colonial-markets/{id}/land-sales.
// One labourer buys himself out at the sufficient price in force; the ransom
// is added to the land fund, which imports his replacement. 409 where no
// price is in force or no land is open.
func (h *Handler) RecordColonialLandSale(w http.ResponseWriter, r *http.Request) {
	id := simulation.ColonialLabourMarketID(r.PathValue("id"))
	if id.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	market, err := h.ColonialMarkets.RecordColonialLandSale(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "colonial market not found")
		case errors.Is(err, simulation.ErrNoSufficientPrice), errors.Is(err, simulation.ErrLandClosed):
			writeError(w, http.StatusConflict, err.Error())
		default:
			h.writeServerError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, toColonialMarketResponse(market))
}

// ComputeIndependence handles POST /v1/colonial-markets/{id}/independence.
// Projects how many wage-years a labourer must work at the colonial wage
// to save enough for the sufficient price; reports whether independence
// is reachable within the optional yearsLimit.
func (h *Handler) ComputeIndependence(w http.ResponseWriter, r *http.Request) {
	id := simulation.ColonialLabourMarketID(r.PathValue("id"))
	if id.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	var req independenceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WorkerID == "" {
		writeError(w, http.StatusBadRequest, "worker_id is required")
		return
	}
	price := simulation.SufficientPrice{
		PricePerAcrePence: simulation.Pence(req.SufficientPrice.PricePerAcrePence),
		DesiredAcres:      req.SufficientPrice.DesiredAcres,
	}
	if err := price.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.YearsLimit < 0 {
		writeError(w, http.StatusBadRequest, "years_limit cannot be negative")
		return
	}
	market, err := h.ColonialMarkets.GetColonialLabourMarket(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "colonial market not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	indep := simulation.ComputeWageWorkerIndependence(req.WorkerID, market, price, req.YearsLimit)
	writeJSON(w, http.StatusOK, independenceResponse{
		WorkerID:           indep.WorkerID,
		AnnualSavingsPence: int64(indep.AnnualSavingsPence),
		YearsWorked:        indep.YearsWorked,
		SavingsPence:       int64(indep.SavingsPence),
		TargetRansomPence:  int64(indep.TargetRansomPence),
		BecameLandowner:    indep.BecameLandowner,
	})
}
