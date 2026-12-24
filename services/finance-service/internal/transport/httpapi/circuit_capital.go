package httpapi

import (
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/pkg/money"
	pkgturnover "github.com/theding0x/capital-simulator/pkg/turnover"
	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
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

// turnoverNumber reads the recorded turnover number of a turnover (#597,
// R-dee7fc) in tenths, writing the error response itself when it cannot.
func (h *Handler) turnoverNumber(w http.ResponseWriter, r *http.Request, turnoverID string) (profit.TurnoverTenths, bool) {
	reader, ok := h.PNode.(pnode.TurnoverReader)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "turnover_id needs simulation-engine, which is not configured")
		return 0, false
	}
	tn, err := reader.TurnoverNumberOf(r.Context(), turnoverID)
	switch {
	case errors.Is(err, pnode.ErrNoTurnoverNumber):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		h.Logger.Warn("read turnover number", "turnover_id", turnoverID, "err", err)
		writeError(w, http.StatusBadGateway, "could not read the turnover number from simulation-engine")
	default:
		year, err := pkgturnover.ParseYear(tn.YearMinutes)
		if err == nil {
			var n profit.TurnoverTenths
			if n, err = profit.TurnoverTenthsFromTime(year, tn.TurnoverTimeMinutes); err == nil {
				// As for n_basis_points: under half a tenth would read as none.
				if n > 0 {
					return n, true
				}
				err = errors.New("the recorded turnover number is under half a tenth of a turnover")
			}
		}
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	}
	return 0, false
}

// circuitPence expresses a circuit's labour-time in decimal pence, rounding
// down so that no surplus-value is overstated.
func circuitPence(m value.LabourMinutes) decpence.Pence {
	return decpence.Pence(int64(m) / (money.LabourMinutesPerPound / decpence.PerPound))
}
