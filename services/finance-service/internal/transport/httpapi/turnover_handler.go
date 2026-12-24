package httpapi

import (
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
	pkgturnover "github.com/theding0x/capital-simulator/pkg/turnover"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// turnoverRequest is the body for POST /v1/profit/turnover-analysis. Capital
// magnitudes are LabourMinutes: the total capital C and the variable capital
// advanced v (the v in C). SRate is the rate of surplus-value s' in basis points
// (100% = 10000 bp), and NTenths is the number of turnovers of the
// variable capital per year in tenths (85 = 8½). The annual rate of profit p' = s'·n·(v/C) is derived server-side.
//
// n can instead come from Vol. II (#526, R-0ff316): NBasisPoints is a Vol. II
// n in basis points (simulation-engine's turnover number, market-service's
// turnover record), or TurnoverTimeMinutes with YearMinutes (504000, Ch. 16's
// 50-week year, or 525600, Ch. 7's 365-day year) derives it. Give one source;
// any other must agree with it once converted to tenths (so n_tenths 42 agrees
// with n_basis_points 41667, 4⅙ turnovers). A positive n_basis_points below
// half a tenth (500) is refused rather than read as no turnover.
type turnoverRequest struct {
	C                   int64  `json:"c"`
	V                   int64  `json:"v"`
	SRate               int64  `json:"s_rate"`
	NTenths             *int64 `json:"n_tenths,omitempty"`
	NBasisPoints        *int64 `json:"n_basis_points,omitempty"`
	TurnoverTimeMinutes *int64 `json:"turnover_time_minutes,omitempty"`
	YearMinutes         *int64 `json:"year_minutes,omitempty"`
	// MoneyCircuitID takes C = c + v, v and s' = s/v from a money circuit
	// (#597, R-dee7fc); then none of them may be stated.
	MoneyCircuitID string `json:"money_circuit_id,omitempty"`
	// TurnoverID takes n from the recorded number of a simulation-engine
	// turnover; any n also stated must agree with it.
	TurnoverID string `json:"turnover_id,omitempty"`
}

// resolveN returns n in tenths from whichever source the request gives,
// refusing sources that disagree.
func (req turnoverRequest) resolveN() (profit.TurnoverTenths, error) {
	var sources []profit.TurnoverTenths
	if req.NTenths != nil {
		sources = append(sources, profit.TurnoverTenths(*req.NTenths))
	}
	if req.NBasisPoints != nil {
		if bp := *req.NBasisPoints; bp > 0 && bp < 500 {
			return 0, fmt.Errorf("n_basis_points %d is under half a tenth of a turnover and would read as none", bp)
		}
		n, err := profit.TurnoverTenthsFromBP(*req.NBasisPoints)
		if err != nil {
			return 0, err
		}
		sources = append(sources, n)
	}
	if req.TurnoverTimeMinutes != nil || req.YearMinutes != nil {
		if req.TurnoverTimeMinutes == nil || req.YearMinutes == nil {
			return 0, errors.New("turnover_time_minutes and year_minutes go together: name the year n is reckoned against")
		}
		year, err := pkgturnover.ParseYear(*req.YearMinutes)
		if err != nil {
			return 0, err
		}
		n, err := profit.TurnoverTenthsFromTime(year, *req.TurnoverTimeMinutes)
		if err != nil {
			return 0, err
		}
		sources = append(sources, n)
	}
	if len(sources) == 0 {
		return 0, nil
	}
	for _, n := range sources[1:] {
		if n != sources[0] {
			return 0, fmt.Errorf("the sources of n disagree: %d and %d tenths", sources[0], n)
		}
	}
	return sources[0], nil
}

// CreateTurnoverAnalysis handles POST /v1/profit/turnover-analysis — from a
// capital (total C, variable advanced v), a rate of surplus-value s' and a
// turnover count n, compute the annual rate of profit p' = s'·n·(v/C) together
// with the single-turnover rate, the annual rate of surplus-value S' = s'·n and
// the year's wage bill vn, then persist.
func (h *Handler) CreateTurnoverAnalysis(w http.ResponseWriter, r *http.Request) {
	var req turnoverRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	n, err := req.resolveN()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if req.TurnoverID != "" {
		recorded, ok := h.turnoverNumber(w, r, req.TurnoverID)
		if !ok {
			return
		}
		if (req.NTenths != nil || req.NBasisPoints != nil || req.TurnoverTimeMinutes != nil) && n != recorded {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf(
				"the sources of n disagree: %d tenths stated, %d recorded for the turnover", n, recorded))
			return
		}
		n = recorded
	}
	if req.MoneyCircuitID != "" {
		if req.C != 0 || req.V != 0 || req.SRate != 0 {
			writeError(w, http.StatusUnprocessableEntity, "give money_circuit_id or c, v and s_rate, not both")
			return
		}
		cp, ok := h.circuitCapital(w, r, req.MoneyCircuitID)
		if !ok {
			return
		}
		if cp.V <= 0 || int64(cp.S) > math.MaxInt64/10_000 || int64(cp.C) > math.MaxInt64-int64(cp.V) {
			writeError(w, http.StatusUnprocessableEntity, "the circuit's capital cannot be analysed")
			return
		}
		req.C, req.V = int64(cp.C+cp.V), int64(cp.V)
		req.SRate = surplusrate.RoundHalfUpDiv(10_000*int64(cp.S), int64(cp.V))
	}
	if req.C < 0 || req.V < 0 || req.SRate < 0 || n < 0 {
		writeError(w, http.StatusUnprocessableEntity, "c, v, s_rate and n_tenths must be non-negative")
		return
	}
	if req.V > req.C {
		writeError(w, http.StatusUnprocessableEntity, "variable capital v cannot exceed total capital c")
		return
	}
	// Every product the analysis forms must fit in int64; refuse rather than
	// return a wrapped rate (#526).
	if err := profit.CheckTurnoverInputs(profit.TotalCapital(req.C), profit.VariableCapitalPerTurnover(req.V),
		profit.RateOfSurplusValue(req.SRate), n); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	analysis := profit.ComputeTurnoverAnalysis(
		profit.TotalCapital(req.C),
		profit.VariableCapitalPerTurnover(req.V),
		profit.RateOfSurplusValue(req.SRate),
		n,
	)
	saved, err := h.Store.CreateTurnoverAnalysis(r.Context(), analysis)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/profit/turnover-analysis/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// GetTurnoverAnalysis handles GET /v1/profit/turnover-analysis/{id}.
func (h *Handler) GetTurnoverAnalysis(w http.ResponseWriter, r *http.Request) {
	id := profit.TurnoverAnalysisID(r.PathValue("id"))
	a, err := h.Store.GetTurnoverAnalysis(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// ListTurnoverAnalyses handles GET /v1/profit/turnover-analysis.
func (h *Handler) ListTurnoverAnalyses(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListTurnoverAnalyses(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []profit.TurnoverAnalysis{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
