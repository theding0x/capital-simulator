package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Ch. 32 — The Historical Tendency of Capitalist Accumulation.

type negationResponse struct {
	Stage       string `json:"stage"`
	Description string `json:"description"`
}

type negationOfNegationResponse struct {
	Stages   []negationResponse `json:"stages"`
	Negation negationResponse   `json:"negation"`
}

type runCentralisationRequest struct {
	Name              string  `json:"name,omitempty"`
	Firms             int64   `json:"firms"`
	TotalCapitalPence int64   `json:"total_capital_pence"`
	WageLabourers     int64   `json:"wage_labourers"`
	Steps             int64   `json:"steps"`
	AbsorptionRate    float64 `json:"absorption_rate"`
	CapitalGrowthRate float64 `json:"capital_growth_rate"`
	Persist           bool    `json:"persist,omitempty"`
	// HistoricalStageID optionally supplies default capital and labourers from
	// a Ch. 26 stage; explicit non-zero values must match the stage.
	HistoricalStageID string `json:"historical_stage_id,omitempty"`
	// InitialOrganicComposition and FinalOrganicComposition are c/(c+v) at the
	// start and end of the run. FinalOrganicComposition defaults to the
	// initial one (no labour released); the initial one is required when a
	// final one is given.
	InitialOrganicComposition *float64 `json:"initial_organic_composition,omitempty"`
	FinalOrganicComposition   *float64 `json:"final_organic_composition,omitempty"`
}

type centralisationStepResponse struct {
	StepIndex                int64 `json:"step_index"`
	FirmsAbsorbed            int64 `json:"firms_absorbed"`
	CapitalConcentratedPence int64 `json:"capital_concentrated_pence"`
}

type accumulationTrajectoryResponse struct {
	ID                  string                       `json:"id"`
	Name                string                       `json:"name"`
	InitialFirms        int64                        `json:"initial_firms"`
	InitialCapitalPence int64                        `json:"initial_capital_pence"`
	Steps               []centralisationStepResponse `json:"steps"`
	FinalFirms          int64                        `json:"final_firms"`
	FinalCapitalPence   int64                        `json:"final_capital_pence"`
	ReserveArmySize     int64                        `json:"reserve_army_size"`
	CreatedAt           string                       `json:"created_at,omitempty"`
	// HistoricalStageID echoes the stage the run was seeded from (stateless
	// compute; not persisted).
	HistoricalStageID string `json:"historical_stage_id,omitempty"`
}

func toCentralisationStepResponse(s simulation.CentralisationStep) centralisationStepResponse {
	return centralisationStepResponse{
		StepIndex:                s.StepIndex,
		FirmsAbsorbed:            s.FirmsAbsorbed,
		CapitalConcentratedPence: int64(s.CapitalConcentratedPence),
	}
}

func toAccumulationTrajectoryResponse(t simulation.AccumulationTrajectory) accumulationTrajectoryResponse {
	steps := make([]centralisationStepResponse, len(t.Steps))
	for i, s := range t.Steps {
		steps[i] = toCentralisationStepResponse(s)
	}
	resp := accumulationTrajectoryResponse{
		ID:                  string(t.ID),
		Name:                t.Name,
		InitialFirms:        t.InitialFirms,
		InitialCapitalPence: int64(t.InitialCapitalPence),
		Steps:               steps,
		FinalFirms:          t.FinalFirms,
		FinalCapitalPence:   int64(t.FinalCapitalPence),
		ReserveArmySize:     t.ReserveArmySize,
	}
	if !t.CreatedAt.IsZero() {
		resp.CreatedAt = t.CreatedAt.Format(time.RFC3339Nano)
	}
	return resp
}

// GetNegationOfNegation handles GET /v1/accumulation/negation-of-negation.
// Stateless: returns the three dialectical stages and the resolved
// third-stage negation.
func (h *Handler) GetNegationOfNegation(w http.ResponseWriter, _ *http.Request) {
	stages := simulation.DialecticalSequence()
	neg, err := simulation.NegationOfNegation(stages)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	respStages := make([]negationResponse, len(stages))
	for i, s := range stages {
		respStages[i] = negationResponse{Stage: s.Stage, Description: s.Description}
	}
	writeJSON(w, http.StatusOK, negationOfNegationResponse{
		Stages:   respStages,
		Negation: negationResponse{Stage: neg.Stage, Description: neg.Description},
	})
}

// RunCentralisation handles POST /v1/accumulation/centralisation.
// Stateless compute: takes an initial CapitalistPrivateProperty plus
// simulation parameters and returns the resulting AccumulationTrajectory.
// If persist=true, the trajectory is also stored and the response carries
// its assigned id.
func (h *Handler) RunCentralisation(w http.ResponseWriter, r *http.Request) {
	var req runCentralisationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if msg := validateCentralisationParams(req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	initial, err := h.centralisationInitial(r, req)
	if err != nil {
		h.writeCentralisationError(w, err)
		return
	}
	comp, err := centralisationComposition(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	traj, err := simulation.RunCentralisationWithComposition(initial, req.Steps, req.AbsorptionRate, req.CapitalGrowthRate, comp)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Persist {
		if req.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required when persist=true")
			return
		}
		traj.Name = req.Name
		stored, err := h.Trajectories.CreateAccumulationTrajectory(r.Context(), traj)
		if err != nil {
			if errors.Is(err, store.ErrAlreadyExists) {
				writeError(w, http.StatusConflict, "trajectory with that name already exists")
				return
			}
			h.writeServerError(w, err)
			return
		}
		w.Header().Set("Location", fmt.Sprintf("/v1/accumulation/trajectories/%s", string(stored.ID)))
		resp := toAccumulationTrajectoryResponse(stored)
		resp.HistoricalStageID = req.HistoricalStageID
		writeJSON(w, http.StatusCreated, resp)
		return
	}

	resp := toAccumulationTrajectoryResponse(traj)
	resp.HistoricalStageID = req.HistoricalStageID
	writeJSON(w, http.StatusOK, resp)
}

// centralisationInitial builds the starting CapitalistPrivateProperty from the
// request, defaulting capital and labourers from the referenced stage.
func (h *Handler) centralisationInitial(r *http.Request, req runCentralisationRequest) (simulation.CapitalistPrivateProperty, error) {
	if req.HistoricalStageID == "" {
		return simulation.CapitalistPrivateProperty{
			Firms:             req.Firms,
			TotalCapitalPence: simulation.Pence(req.TotalCapitalPence),
			WageLabourers:     req.WageLabourers,
		}, nil
	}
	stage, err := h.HistoricalStages.GetHistoricalStage(r.Context(), simulation.HistoricalStageID(req.HistoricalStageID))
	if err != nil {
		return simulation.CapitalistPrivateProperty{}, err
	}
	if err := simulation.CheckTrajectoryAgainstStage(stage, simulation.Pence(req.TotalCapitalPence), req.WageLabourers); err != nil {
		return simulation.CapitalistPrivateProperty{}, err
	}
	initial := simulation.CapitalistPropertyFromStage(stage, req.Firms)
	if initial.TotalCapitalPence <= 0 {
		return simulation.CapitalistPrivateProperty{}, simulation.ErrCentralisationStageCapitalZero
	}
	return initial, nil
}

func (h *Handler) writeCentralisationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "historical stage not found")
	case errors.Is(err, simulation.ErrTrajectoryStageMismatch),
		errors.Is(err, simulation.ErrCentralisationStageCapitalZero):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		h.writeServerError(w, err)
	}
}

// validateCentralisationParams returns a 400 message for an invalid request,
// or "" when it is acceptable. With a historical_stage_id the capital is
// resolved from the stage, so total_capital_pence may be omitted.
func validateCentralisationParams(req runCentralisationRequest) string {
	switch {
	case req.Firms <= 0:
		return "firms must be positive"
	case req.HistoricalStageID == "" && req.TotalCapitalPence <= 0:
		return "total_capital_pence must be positive"
	case req.WageLabourers < 0:
		return "wage_labourers cannot be negative"
	case req.Steps <= 0:
		return "steps must be positive"
	case req.AbsorptionRate <= 0 || req.AbsorptionRate > 1:
		return "absorption_rate must be in (0, 1]"
	case req.CapitalGrowthRate < 0:
		return "capital_growth_rate must be >= 0"
	}
	return ""
}

// centralisationComposition resolves the optional organic-composition pair:
// no values means equal (zero) compositions and so no reserve army.
func centralisationComposition(req runCentralisationRequest) (simulation.CentralisationComposition, error) {
	if req.InitialOrganicComposition == nil {
		if req.FinalOrganicComposition != nil {
			return simulation.CentralisationComposition{}, errors.New("initial_organic_composition is required with final_organic_composition")
		}
		return simulation.CentralisationComposition{}, nil
	}
	initial := *req.InitialOrganicComposition
	final := initial
	if req.FinalOrganicComposition != nil {
		final = *req.FinalOrganicComposition
	}
	return simulation.CentralisationComposition{
		Initial: simulation.OrganicComposition{Ratio: initial},
		Final:   simulation.OrganicComposition{Ratio: final},
	}, nil
}

// ListAccumulationTrajectories handles GET /v1/accumulation/trajectories.
func (h *Handler) ListAccumulationTrajectories(w http.ResponseWriter, r *http.Request) {
	trajectories, err := h.Trajectories.ListAccumulationTrajectories(r.Context())
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	out := make([]accumulationTrajectoryResponse, len(trajectories))
	for i, t := range trajectories {
		out[i] = toAccumulationTrajectoryResponse(t)
	}
	writeJSON(w, http.StatusOK, out)
}

// GetAccumulationTrajectory handles GET /v1/accumulation/trajectories/{id}.
func (h *Handler) GetAccumulationTrajectory(w http.ResponseWriter, r *http.Request) {
	id := simulation.AccumulationTrajectoryID(r.PathValue("id"))
	if id.IsZero() {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	traj, err := h.Trajectories.GetAccumulationTrajectory(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "accumulation trajectory not found")
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toAccumulationTrajectoryResponse(traj))
}
