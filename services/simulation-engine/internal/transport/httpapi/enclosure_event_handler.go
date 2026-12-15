package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Ch. 27 — Expropriation of the Agricultural Population.

type enclosureEventResponse struct {
	ID                  string `json:"id"`
	HistoricalStageID   string `json:"historical_stage_id,omitempty"`
	Period              string `json:"period"`
	AcresEnclosed       int64  `json:"acres_enclosed"`
	PopulationDisplaced int64  `json:"population_displaced"`
	NewProletarians     int64  `json:"new_proletarians"`
	Beneficiary         string `json:"beneficiary"`
	CreatedAt           string `json:"created_at"`
}

type createEnclosureEventRequest struct {
	HistoricalStageID   string `json:"historical_stage_id"`
	Period              string `json:"period"`
	AcresEnclosed       int64  `json:"acres_enclosed"`
	PopulationDisplaced int64  `json:"population_displaced"`
	NewProletarians     int64  `json:"new_proletarians"`
	Beneficiary         string `json:"beneficiary"`
}

type expropriationEpisodesResponse struct {
	StageID                    string                            `json:"stage_id"`
	StageLabourersExpropriated int64                             `json:"stage_labourers_expropriated"`
	Episodes                   []simulation.ExpropriationEpisode `json:"episodes"`
	Transition                 simulation.AgrarianTransition     `json:"transition"`
	Enclosures                 []simulation.Enclosure            `json:"enclosures"`
	TotalPeasantsDispossessed  int64                             `json:"total_peasants_dispossessed"`
	TotalProletarians          int64                             `json:"total_proletarians"`
	TotalAcresEnclosed         int64                             `json:"total_acres_enclosed"`
}

func toEnclosureEventResponse(e simulation.EnclosureEvent) enclosureEventResponse {
	return enclosureEventResponse{
		ID:                  string(e.ID),
		HistoricalStageID:   string(e.HistoricalStageID),
		Period:              e.Period,
		AcresEnclosed:       e.AcresEnclosed,
		PopulationDisplaced: e.PopulationDisplaced,
		NewProletarians:     e.NewProletarians,
		Beneficiary:         e.Beneficiary,
		CreatedAt:           e.CreatedAt.Format(time.RFC3339Nano),
	}
}

// CreateEnclosureEvent handles POST /v1/enclosure-events.
func (h *Handler) CreateEnclosureEvent(w http.ResponseWriter, r *http.Request) {
	var req createEnclosureEventRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	e := simulation.EnclosureEvent{
		HistoricalStageID:   simulation.HistoricalStageID(req.HistoricalStageID),
		Period:              req.Period,
		AcresEnclosed:       req.AcresEnclosed,
		PopulationDisplaced: req.PopulationDisplaced,
		NewProletarians:     req.NewProletarians,
		Beneficiary:         req.Beneficiary,
	}
	if err := e.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if status, err := h.checkEnclosureAgainstStage(r, e); err != nil {
		if status == http.StatusInternalServerError {
			h.writeServerError(w, err)
			return
		}
		writeError(w, status, err.Error())
		return
	}

	created, err := h.EnclosureEvents.CreateEnclosureEvent(r.Context(), e)
	if err != nil {
		h.writeServerError(w, err)
		return
	}

	w.Header().Set("Location", "/v1/enclosure-events/"+string(created.ID))
	writeJSON(w, http.StatusCreated, toEnclosureEventResponse(created))
}

// ListEnclosureEvents handles GET /v1/enclosure-events.
func (h *Handler) ListEnclosureEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.EnclosureEvents.ListEnclosureEvents(r.Context())
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	out := make([]enclosureEventResponse, 0, len(events))
	for _, e := range events {
		out = append(out, toEnclosureEventResponse(e))
	}
	writeJSON(w, http.StatusOK, out)
}

// checkEnclosureAgainstStage verifies a stage-linked event against the stage
// it claims to belong to: the stage must exist (404) and the linked events'
// displaced population must stay within the stage's labourers_expropriated
// (400, simulation.ErrEnclosureExceedsStage). Unlinked events pass untouched.
func (h *Handler) checkEnclosureAgainstStage(r *http.Request, e simulation.EnclosureEvent) (int, error) {
	if e.HistoricalStageID.IsZero() {
		return http.StatusOK, nil
	}
	stage, err := h.HistoricalStages.GetHistoricalStage(r.Context(), e.HistoricalStageID)
	if errors.Is(err, store.ErrNotFound) {
		return http.StatusNotFound, errors.New("historical stage not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	linked, err := h.enclosureEventsForStage(r.Context(), stage.ID)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if err := simulation.CheckEnclosureWithinStage(stage, linked, e); err != nil {
		return http.StatusBadRequest, err
	}
	return http.StatusOK, nil
}

// ListExpropriationEpisodes handles GET /v1/historical-stages/{id}/expropriation-episodes.
// It returns the Ch. 27 episodes, enclosures and AgrarianTransition totals
// derived from the enclosure events linked to the stage, beside the stage's
// own labourers_expropriated for comparison.
func (h *Handler) ListExpropriationEpisodes(w http.ResponseWriter, r *http.Request) {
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
	events, err := h.enclosureEventsForStage(r.Context(), stage.ID)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	transition, err := simulation.TransitionFromEvents(events)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	enclosures := make([]simulation.Enclosure, 0, len(events))
	var acres int64
	for _, e := range events {
		enclosures = append(enclosures, e.Enclosure())
		acres += e.AcresEnclosed
	}
	writeJSON(w, http.StatusOK, expropriationEpisodesResponse{
		StageID:                    string(stage.ID),
		StageLabourersExpropriated: stage.TotalLabourersExpropriated(),
		Episodes:                   transition.Episodes,
		Transition:                 transition,
		Enclosures:                 enclosures,
		TotalPeasantsDispossessed:  transition.SumPeasantsDispossessed(),
		TotalProletarians:          transition.TotalProletarians,
		TotalAcresEnclosed:         acres,
	})
}
