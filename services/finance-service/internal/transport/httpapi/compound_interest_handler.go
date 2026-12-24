package httpapi

import (
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// compoundInterestRequest is the body for POST /v1/credit/compound-interest.
type compoundInterestRequest struct {
	Principal   decpence.Pence    `json:"principal"`
	RateBP      int64             `json:"rate_bp"`
	PeriodYears int64             `json:"period_years"`
	FetishForm  credit.FetishForm `json:"fetish_form"`
	// ProfitRateBP, when positive, asks that the rate be presupposed by that
	// rate of profit (Ch. 24 note 1): rate_bp < profit_rate_bp. Not persisted.
	ProfitRateBP int64 `json:"profit_rate_bp,omitempty"`
	// WorkdayMinutes, when non-zero, caps the last period's interest claim by
	// the surplus-labour of the period: (workday_minutes − necessary_minutes)
	// × labourers × working_days (zero labourers or days read as 1). Not
	// persisted.
	WorkdayMinutes   int64 `json:"workday_minutes,omitempty"`
	NecessaryMinutes int64 `json:"necessary_minutes,omitempty"`
	Labourers        int64 `json:"labourers,omitempty"`
	WorkingDays      int64 `json:"working_days,omitempty"`
}

// CreateCompoundInterestSchedule handles POST /v1/credit/compound-interest.
// Returns 400 on bad JSON, 422 on validation errors, 201 + Location on success.
func (h *Handler) CreateCompoundInterestSchedule(w http.ResponseWriter, r *http.Request) {
	var req compoundInterestRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	sched, err := credit.NewCompoundInterestSchedule(req.Principal, req.RateBP, req.PeriodYears, req.FetishForm)
	if err != nil {
		if errors.Is(err, credit.ErrNonPositivePrincipal) ||
			errors.Is(err, credit.ErrNonPositiveRateBP) ||
			errors.Is(err, credit.ErrNonPositivePeriodYears) ||
			errors.Is(err, credit.ErrInvalidFetishForm) ||
			errors.Is(err, credit.ErrCompoundOverflow) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := checkCompoundBounds(sched, req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	saved, err := h.Store.CreateCompoundInterestSchedule(r.Context(), sched)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/credit/compound-interest/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// ListCompoundInterestSchedules handles GET /v1/credit/compound-interest.
// Returns a JSON object with an "items" array — never null.
func (h *Handler) ListCompoundInterestSchedules(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListCompoundInterestSchedules(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []credit.CompoundInterestSchedule{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetCompoundInterestSchedule handles GET /v1/credit/compound-interest/{id}.
func (h *Handler) GetCompoundInterestSchedule(w http.ResponseWriter, r *http.Request) {
	id := credit.CompoundInterestID(r.PathValue("id"))
	sched, err := h.Store.GetCompoundInterestSchedule(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sched)
}

// checkCompoundBounds applies the optional real limits to a schedule: the
// profit rate that presupposes the interest rate (R-921eee) and the working
// day that caps the compound claim. Each applies only when its field is sent.
func checkCompoundBounds(sched credit.CompoundInterestSchedule, req compoundInterestRequest) error {
	if req.ProfitRateBP > 0 {
		if err := sched.CheckProfitPresupposed(req.ProfitRateBP); err != nil {
			return err
		}
	}
	limit := credit.AccumulationLimit{
		WorkdayMinutes:   req.WorkdayMinutes,
		NecessaryMinutes: req.NecessaryMinutes,
		Labourers:        req.Labourers,
		WorkingDays:      req.WorkingDays,
	}
	if limit != (credit.AccumulationLimit{}) {
		return limit.CheckClaim(sched)
	}
	return nil
}
