package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Ch. 30 — Reaction of the Agricultural Revolution on Industry.

type createDomesticIndustryRequest struct {
	Name              string `json:"name"`
	HouseholdsEngaged int64  `json:"households_engaged"`
	AnnualOutputPence int64  `json:"annual_output_pence"`
}

type domesticIndustryResponse struct {
	ID                string `json:"id"`
	HistoricalStageID string `json:"historical_stage_id"`
	Name              string `json:"name"`
	HouseholdsEngaged int64  `json:"households_engaged"`
	AnnualOutputPence int64  `json:"annual_output_pence"`
	CreatedAt         string `json:"created_at"`
}

type marketFormationRequest struct {
	Name              string `json:"name"`
	HouseholdsEngaged int64  `json:"households_engaged"`
	AnnualOutputPence int64  `json:"annual_output_pence"`
	// Expropriated is the households turned out. Optional when
	// historical_stage_id is given (then defaults to min(stage free
	// proletarians, households_engaged)); otherwise absent means 0.
	Expropriated *int64 `json:"expropriated"`
	// HistoricalStageID optionally binds the formation by the stage's free
	// proletarians (#582, R-a69baf).
	HistoricalStageID string `json:"historical_stage_id"`
}

type marketFormationResponse struct {
	Period                    string `json:"period"`
	LabourersProletarianised  int64  `json:"labourers_proletarianised"`
	DomesticIndustryDestroyed bool   `json:"domestic_industry_destroyed"`
	NewWageLabourers          int64  `json:"new_wage_labourers"`
	MarketSizePence           int64  `json:"market_size_pence"`
	// StageFreeProletarians is present only when a historical_stage_id bound
	// the formation.
	StageFreeProletarians *int64 `json:"stage_free_proletarians,omitempty"`
}

type homeMarketSizeResponse struct {
	CommoditisedOutputPence int64 `json:"commoditised_output_pence"`
	WageLabourers           int64 `json:"wage_labourers"`
	HouseholdsEngaged       int64 `json:"households_engaged"`
	ExpropriatedAllocated   int64 `json:"expropriated_allocated"`
}

func toDomesticIndustryResponse(d simulation.DomesticIndustry) domesticIndustryResponse {
	return domesticIndustryResponse{
		ID:                string(d.ID),
		HistoricalStageID: string(d.HistoricalStageID),
		Name:              d.Name,
		HouseholdsEngaged: d.HouseholdsEngaged,
		AnnualOutputPence: int64(d.AnnualOutputPence),
		CreatedAt:         d.CreatedAt.Format(time.RFC3339Nano),
	}
}

// CreateDomesticIndustry handles POST /v1/historical-stages/{id}/domestic-industries.
func (h *Handler) CreateDomesticIndustry(w http.ResponseWriter, r *http.Request) {
	stageID := simulation.HistoricalStageID(r.PathValue("id"))
	if stageID.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	var req createDomesticIndustryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	d := simulation.DomesticIndustry{
		HistoricalStageID: stageID,
		Name:              req.Name,
		HouseholdsEngaged: req.HouseholdsEngaged,
		AnnualOutputPence: simulation.Pence(req.AnnualOutputPence),
	}
	if err := d.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.DomesticIndustries.CreateDomesticIndustry(r.Context(), d)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "domestic industry already exists")
			return
		}
		h.writeServerError(w, err)
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/v1/historical-stages/%s/domestic-industries", string(stageID)))
	writeJSON(w, http.StatusCreated, toDomesticIndustryResponse(created))
}

// ComputeMarketFormation handles POST /v1/market-formation.
// Stateless apart from an optional read of the historical stage: derives a
// HomeMarketFormation from an inline domestic industry definition and an
// expropriated count without persisting anything. With historical_stage_id the
// count is bound by the stage's free proletarians (400 when exceeded).
func (h *Handler) ComputeMarketFormation(w http.ResponseWriter, r *http.Request) {
	var req marketFormationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	di := simulation.DomesticIndustry{
		Name:              req.Name,
		HouseholdsEngaged: req.HouseholdsEngaged,
		AnnualOutputPence: simulation.Pence(req.AnnualOutputPence),
	}
	if err := di.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Expropriated != nil && *req.Expropriated < 0 {
		writeError(w, http.StatusBadRequest, "expropriated cannot be negative")
		return
	}

	var (
		formation simulation.HomeMarketFormation
		free      *int64
	)
	if req.HistoricalStageID == "" {
		var expropriated int64
		if req.Expropriated != nil {
			expropriated = *req.Expropriated
		}
		formation = simulation.ComputeMarketFormation(di, expropriated)
	} else {
		var ok bool
		if formation, free, ok = h.formationWithinStage(w, r, di, req); !ok {
			return
		}
	}
	writeJSON(w, http.StatusOK, marketFormationResponse{
		Period:                    formation.Period,
		LabourersProletarianised:  formation.LabourersProletarianised,
		DomesticIndustryDestroyed: formation.DomesticIndustryDestroyed,
		NewWageLabourers:          formation.NewWageLabourers,
		MarketSizePence:           int64(formation.MarketSizePence),
		StageFreeProletarians:     free,
	})
}

// formationWithinStage loads the stage and computes the formation bound by
// its separation. On failure it has already written the response (ok false).
func (h *Handler) formationWithinStage(w http.ResponseWriter, r *http.Request, di simulation.DomesticIndustry, req marketFormationRequest) (simulation.HomeMarketFormation, *int64, bool) {
	stage, err := h.HistoricalStages.GetHistoricalStage(r.Context(), simulation.HistoricalStageID(req.HistoricalStageID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "historical stage not found")
			return simulation.HomeMarketFormation{}, nil, false
		}
		h.writeServerError(w, err)
		return simulation.HomeMarketFormation{}, nil, false
	}
	// The pre-capitalist population is not an input here: take it as the
	// stage's own dispossessed, so only Free <= Displaced is exercised.
	linked, err := h.enclosureEventsForStage(r.Context(), stage.ID)
	if err != nil {
		h.writeServerError(w, err)
		return simulation.HomeMarketFormation{}, nil, false
	}
	sep, err := simulation.SeparationForStage(stage, linked, stage.TotalLabourersExpropriated())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return simulation.HomeMarketFormation{}, nil, false
	}
	expropriated := min(sep.FreeProletarians, di.HouseholdsEngaged)
	if req.Expropriated != nil {
		expropriated = *req.Expropriated
	}
	formation, err := simulation.ComputeMarketFormationWithinSeparation(di, expropriated, sep)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return simulation.HomeMarketFormation{}, nil, false
	}
	return formation, &sep.FreeProletarians, true
}

// GetHomeMarket handles GET /v1/historical-stages/{id}/home-market.
// Returns the aggregate home market created across the domestic industries
// registered for the stage by the households expropriated. The count defaults
// to the stage's free proletarians; ?expropriated=N overrides it with no more
// than that number (400 otherwise).
func (h *Handler) GetHomeMarket(w http.ResponseWriter, r *http.Request) {
	stageID := simulation.HistoricalStageID(r.PathValue("id"))
	if stageID.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	stage, err := h.HistoricalStages.GetHistoricalStage(r.Context(), stageID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "historical stage not found")
			return
		}
		h.writeServerError(w, err)
		return
	}

	linked, err := h.enclosureEventsForStage(r.Context(), stage.ID)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	sep, err := simulation.SeparationForStage(stage, linked, stage.TotalLabourersExpropriated())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	expropriated := sep.FreeProletarians
	if q := r.URL.Query().Get("expropriated"); q != "" {
		n, perr := strconv.ParseInt(q, 10, 64)
		if perr != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "expropriated must be a non-negative integer")
			return
		}
		if n > expropriated {
			writeError(w, http.StatusBadRequest, simulation.ErrExpropriatedExceedsSeparation.Error())
			return
		}
		expropriated = n
	}

	industries, err := h.DomesticIndustries.ListDomesticIndustriesByStage(r.Context(), stageID)
	if err != nil {
		h.writeServerError(w, err)
		return
	}

	size := simulation.AggregateHomeMarket(industries, expropriated)
	writeJSON(w, http.StatusOK, homeMarketSizeResponse{
		CommoditisedOutputPence: int64(size.CommoditisedOutputPence),
		WageLabourers:           size.WageLabourers,
		HouseholdsEngaged:       size.HouseholdsEngaged,
		ExpropriatedAllocated:   size.ExpropriatedAllocated,
	})
}
