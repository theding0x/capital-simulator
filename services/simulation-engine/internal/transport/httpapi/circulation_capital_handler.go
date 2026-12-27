package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Vol. II Ch. 15 §§I-IV: the capital a time of circulation calls for, and the
// capital it periodically sets free.

type circulationCapitalResponse struct {
	circulation.CirculationCapital
	Schedule circulation.CirculationSchedule `json:"schedule"`
}

func toCirculationCapitalResponse(c circulation.CirculationCapital) (circulationCapitalResponse, error) {
	s, err := c.Schedule()
	return circulationCapitalResponse{CirculationCapital: c, Schedule: s}, err
}

// CreateCirculationCapital handles POST /v1/circulation-capitals.
func (h *Handler) CreateCirculationCapital(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label                    string `json:"label,omitempty"`
		WeeklyOutlayPence        int64  `json:"weekly_outlay_pence"`
		WeeklyVariablePence      int64  `json:"weekly_variable_pence,omitempty"`
		WorkingPeriodMinutes     int64  `json:"working_period_minutes"`
		CirculationPeriodMinutes int64  `json:"circulation_period_minutes"`
		YearMinutes              int64  `json:"year_minutes,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.YearMinutes == 0 {
		req.YearMinutes = 50 * circulation.MinutesPerWeek // the chapter's year of 50 weeks
	}
	if len([]rune(req.Label)) > 160 {
		writeError(w, http.StatusBadRequest, "label must be at most 160 characters")
		return
	}
	c := circulation.CirculationCapital{
		Label:                    req.Label,
		WeeklyOutlayPence:        circulation.Pence(req.WeeklyOutlayPence),
		WeeklyVariablePence:      circulation.Pence(req.WeeklyVariablePence),
		WorkingPeriodMinutes:     req.WorkingPeriodMinutes,
		CirculationPeriodMinutes: req.CirculationPeriodMinutes,
		YearMinutes:              req.YearMinutes,
	}
	if err := c.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.CirculationCapitals.CreateCirculationCapital(r.Context(), c)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	resp, err := toCirculationCapitalResponse(created)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/circulation-capitals/"+string(created.ID))
	writeJSON(w, http.StatusCreated, resp)
}

// ListCirculationCapitals handles GET /v1/circulation-capitals.
func (h *Handler) ListCirculationCapitals(w http.ResponseWriter, r *http.Request) {
	list, err := h.CirculationCapitals.ListCirculationCapitals(r.Context())
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	out := []circulationCapitalResponse{}
	for _, c := range list {
		resp, err := toCirculationCapitalResponse(c)
		if err != nil {
			h.writeServerError(w, err)
			return
		}
		out = append(out, resp)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) circulationCapital(w http.ResponseWriter, r *http.Request) (circulation.CirculationCapital, bool) {
	c, err := h.CirculationCapitals.GetCirculationCapital(r.Context(), circulation.CirculationCapitalID(r.PathValue("id")))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "circulation capital not found")
		return c, false
	}
	if err != nil {
		h.writeServerError(w, err)
		return c, false
	}
	return c, true
}

// GetCirculationCapital handles GET /v1/circulation-capitals/{id}.
func (h *Handler) GetCirculationCapital(w http.ResponseWriter, r *http.Request) {
	c, ok := h.circulationCapital(w, r)
	if !ok {
		return
	}
	resp, err := toCirculationCapitalResponse(c)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetCirculationChange handles
// GET /v1/circulation-capitals/{id}/change?circulation_period_minutes=.
func (h *Handler) GetCirculationChange(w http.ResponseWriter, r *http.Request) {
	minutes, err := strconv.ParseInt(r.URL.Query().Get("circulation_period_minutes"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "circulation_period_minutes must be an integer")
		return
	}
	c, ok := h.circulationCapital(w, r)
	if !ok {
		return
	}
	ch, err := c.ChangeCirculation(minutes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ch)
}
