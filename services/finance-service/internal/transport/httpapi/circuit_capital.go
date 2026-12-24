package httpapi

import (
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
)

// circuitCapital reads the c, v and s of a money circuit (#597, R-dee7fc),
// writing the error response itself when it cannot.
func (h *Handler) circuitCapital(w http.ResponseWriter, r *http.Request, moneyCircuitID string) (pnode.Capital, bool) {
	reader, ok := h.PNode.(pnode.CapitalReader)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "money_circuit_id needs simulation-engine, which is not configured")
		return pnode.Capital{}, false
	}
	c, err := reader.CapitalOf(r.Context(), moneyCircuitID)
	switch {
	case err == nil:
		return c, true
	case errors.Is(err, pnode.ErrUnknownCircuit), errors.Is(err, pnode.ErrNoProduction):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		h.Logger.Warn("read money circuit", "money_circuit_id", moneyCircuitID, "err", err)
		writeError(w, http.StatusBadGateway, "could not read the money circuit from simulation-engine")
	}
	return pnode.Capital{}, false
}

// circuitPence expresses a circuit's labour-time in decimal pence, rounding
// down so that no surplus-value is overstated.
func circuitPence(m value.LabourMinutes) decpence.Pence {
	return decpence.Pence(int64(m) / (money.LabourMinutesPerPound / decpence.PerPound))
}
