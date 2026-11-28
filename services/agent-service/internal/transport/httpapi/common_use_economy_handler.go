package httpapi

import (
	"net/http"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// maxCommonUseEconomyBody caps the request: it is five numbers, well under 1 KiB
// when written out, and the endpoint is open to guests.
const maxCommonUseEconomyBody = 4 << 10

// The request uses pointers so an omitted (or null) field is told apart from a
// genuine zero: a missing worker count would otherwise be refused as "zero
// workers" with the wrong message, and a missing count as "no workplaces".
type commonUseEconomyRequest struct {
	Isolated      *workplaceRequest `json:"isolated"`
	IsolatedCount *int              `json:"isolated_count"`
	Common        *workplaceRequest `json:"common"`
}

type workplaceRequest struct {
	Workers    *int   `json:"workers"`
	MeansValue *int64 `json:"means_value"`
}

func (w *workplaceRequest) complete() bool {
	return w != nil && w.Workers != nil && w.MeansValue != nil
}

func (w *workplaceRequest) workplace() agent.Workplace {
	return agent.Workplace{
		Workers:    agent.CooperationSize(*w.Workers),
		MeansValue: agent.LabourMinutes(*w.MeansValue),
	}
}

// ComputeCommonUseEconomy handles POST /v1/cooperations/common-use-economy
// [Ch.13 §1] — stateless: the fall in constant capital when the same labourers
// consume their means of production in common rather than apart.
func (h *Handler) ComputeCommonUseEconomy(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCommonUseEconomyBody)
	var req commonUseEconomyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !req.Isolated.complete() || req.IsolatedCount == nil || !req.Common.complete() {
		writeError(w, http.StatusBadRequest,
			"isolated (workers, means_value), isolated_count and common (workers, means_value) are required")
		return
	}
	result, err := agent.CommonUseEconomy(req.Isolated.workplace(), *req.IsolatedCount, req.Common.workplace())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
