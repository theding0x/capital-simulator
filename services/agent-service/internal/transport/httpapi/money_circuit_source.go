package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/moneycircuit"
)

var errMoneyCircuitsUnavailable = errors.New("money_circuit_id needs simulation-engine, which is not configured")

// fromMoneyCircuit sources c's M and M′ from the completed circuit id (#601,
// R-ea04d6).
func (h *Handler) fromMoneyCircuit(ctx context.Context, c agent.CapitalCircuit, id string) (agent.CapitalCircuit, error) {
	if h.MoneyCircuits == nil {
		return agent.CapitalCircuit{}, errMoneyCircuitsUnavailable
	}
	m, err := h.MoneyCircuits.GetCompleted(ctx, id)
	if err != nil {
		return agent.CapitalCircuit{}, err
	}
	return c.FromMoneyCircuit(m)
}

func writeMoneyCircuitError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, moneycircuit.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, moneycircuit.ErrInvalidID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, agent.ErrMoneyCircuitOpen), errors.Is(err, agent.ErrMoneyCircuitMismatch):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, errMoneyCircuitsUnavailable):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	default:
		writeError(w, http.StatusBadGateway, "could not read the money circuit from simulation-engine")
	}
}
