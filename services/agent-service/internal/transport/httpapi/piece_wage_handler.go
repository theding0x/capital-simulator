package httpapi

import (
	"math"
	"net/http"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

type createPieceWageRequest struct {
	WageFormID     string          `json:"wage_form_id,omitempty"`
	PriceFarthings agent.Farthings `json:"price_farthings,omitempty"`
	NormalOutput   int64           `json:"normal_output"`
}

// pieceWageResponse: ImpliedDailyWage is in farthings, like the price.
type pieceWageResponse struct {
	agent.PieceWage
	ImpliedDailyWage agent.Farthings `json:"implied_daily_wage"`
}

func buildPieceWageResponse(pw agent.PieceWage) pieceWageResponse {
	return pieceWageResponse{
		PieceWage:        pw,
		ImpliedDailyWage: pw.PriceFarthings * agent.Farthings(pw.NormalOutput),
	}
}

type computePiecePriceRequest struct {
	DailyWageFarthings       agent.Farthings `json:"daily_wage_farthings"`
	DayValueProductFarthings agent.Farthings `json:"day_value_product_farthings"`
	NormalOutput             int64           `json:"normal_output"`
	PiecesProduced           int64           `json:"pieces_produced"`
	QualityOutcome           string          `json:"quality_outcome"`
}

type computePiecePriceResponse struct {
	PiecePrice     agent.Farthings `json:"piece_price"`
	PieceValue     agent.Farthings `json:"piece_value"`
	ActualEarnings agent.Farthings `json:"actual_earnings"`
}

type createSubContractRequest struct {
	HeadLabourerID         string          `json:"head_labourer_id"`
	AssistantIDs           []string        `json:"assistant_ids"`
	PieceRateFarthings     agent.Farthings `json:"piece_rate_farthings"`
	AssistantRateFarthings agent.Farthings `json:"assistant_rate_farthings"`
}

type subContractResponse struct {
	agent.SubContract
	Spread agent.Farthings `json:"spread"`
}

func buildSubContractResponse(sc agent.SubContract) subContractResponse {
	return subContractResponse{
		SubContract: sc,
		Spread:      agent.SubContractSpread(sc),
	}
}

// CreatePieceWage handles POST /v1/agents/{id}/piece-wages.
func (h *Handler) CreatePieceWage(w http.ResponseWriter, r *http.Request) {
	agentID := agent.AgentID(r.PathValue("id"))
	var req createPieceWageRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	pw := agent.PieceWage{
		AgentID:        agentID,
		WageFormID:     agent.WageFormID(req.WageFormID),
		PriceFarthings: req.PriceFarthings,
		NormalOutput:   req.NormalOutput,
	}
	if !pw.WageFormID.IsZero() {
		wf, err := h.WageFormStore.GetWageForm(r.Context(), agentID)
		if err != nil {
			writeAppError(w, err)
			return
		}
		if wf.ID != pw.WageFormID {
			writeError(w, http.StatusBadRequest, "wage_form_id does not match the agent's wage form")
			return
		}
		// The wage form is in pence, the piece price in farthings (#526,
		// R-a665bf); a remainder is refused, never truncated.
		price, err := agent.ExactPiecePrice(agent.PenceToFarthings(wf.Wage.DailyPence), req.NormalOutput)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		pw.PriceFarthings = price
	}
	if err := pw.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := h.PieceWageStore.CreatePieceWage(r.Context(), pw)
	if err != nil {
		writeAppError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/agents/"+string(agentID)+"/piece-wages")
	writeJSON(w, http.StatusCreated, buildPieceWageResponse(saved))
}

// GetPieceWage handles GET /v1/agents/{id}/piece-wages.
func (h *Handler) GetPieceWage(w http.ResponseWriter, r *http.Request) {
	agentID := agent.AgentID(r.PathValue("id"))
	pw, err := h.PieceWageStore.GetPieceWage(r.Context(), agentID)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, buildPieceWageResponse(pw))
}

// ComputePiecePrice handles POST /v1/piece-price — stateless computation.
func (h *Handler) ComputePiecePrice(w http.ResponseWriter, r *http.Request) {
	var req computePiecePriceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.DailyWageFarthings <= 0 {
		writeError(w, http.StatusBadRequest, "daily_wage_farthings must be positive")
		return
	}
	if req.DayValueProductFarthings <= 0 {
		writeError(w, http.StatusBadRequest, "day_value_product_farthings must be positive")
		return
	}
	if req.NormalOutput <= 0 {
		writeError(w, http.StatusBadRequest, "normal_output must be positive")
		return
	}
	piecePrice, err := agent.ExactPiecePrice(req.DailyWageFarthings, req.NormalOutput)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	pieceValue := agent.ComputePieceValue(req.DayValueProductFarthings, req.NormalOutput)

	var actualEarnings agent.Farthings
	if req.PiecesProduced > 0 && req.QualityOutcome != "" {
		if req.PiecesProduced > math.MaxInt64/int64(piecePrice) {
			writeError(w, http.StatusBadRequest, "pieces_produced is too large")
			return
		}
		pw := agent.PieceWage{PriceFarthings: piecePrice, NormalOutput: req.NormalOutput}
		s := agent.PieceSession{
			PiecesProduced: req.PiecesProduced,
			QualityOutcome: agent.QualityOutcome(req.QualityOutcome),
		}
		actualEarnings = agent.ComputePieceEarnings(s, pw)
	}

	writeJSON(w, http.StatusOK, computePiecePriceResponse{
		PiecePrice:     piecePrice,
		PieceValue:     pieceValue,
		ActualEarnings: actualEarnings,
	})
}

// CreateSubContract handles POST /v1/sub-contracts.
func (h *Handler) CreateSubContract(w http.ResponseWriter, r *http.Request) {
	var req createSubContractRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	assistantIDs := make([]agent.AgentID, len(req.AssistantIDs))
	for i, id := range req.AssistantIDs {
		assistantIDs[i] = agent.AgentID(id)
	}
	sc := agent.SubContract{
		HeadLabourerID:         agent.AgentID(req.HeadLabourerID),
		AssistantIDs:           assistantIDs,
		PieceRateFarthings:     req.PieceRateFarthings,
		AssistantRateFarthings: req.AssistantRateFarthings,
	}
	if err := sc.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := h.PieceWageStore.CreateSubContract(r.Context(), sc)
	if err != nil {
		writeAppError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/sub-contracts/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, buildSubContractResponse(saved))
}

// GetSubContract handles GET /v1/sub-contracts/{id}.
func (h *Handler) GetSubContract(w http.ResponseWriter, r *http.Request) {
	id := agent.SubContractID(r.PathValue("id"))
	sc, err := h.PieceWageStore.GetSubContract(r.Context(), id)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, buildSubContractResponse(sc))
}
