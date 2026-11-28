package httpapi

import (
	"net/http"
	"strconv"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/surplus"
)

// maxThirdLawBody caps the request body (1 MiB, room for thousands of
// capitals). The endpoint is open to guests and echoes each capital's label
// back, so an unbounded body would be an unbounded response.
const maxThirdLawBody = 1 << 20

// thirdLawRequest uses pointers so an omitted (or null) field is told apart
// from a genuine zero: a missing variable part would otherwise read as "no
// variable capital" and silently produce no surplus-value.
type thirdLawRequest struct {
	Rate     *thirdLawRate     `json:"rate"`
	Capitals []thirdLawCapital `json:"capitals"`
}

type thirdLawRate struct {
	SurplusLabour   *int64 `json:"surplus_labour"`
	NecessaryLabour *int64 `json:"necessary_labour"`
}

type thirdLawCapital struct {
	Label    string `json:"label"`
	Constant *int64 `json:"constant"`
	Variable *int64 `json:"variable"`
}

// ProduceByCapitals handles POST /v1/surplus/third-law [Ch.11 §3] — stateless:
// at a common rate of surplus-value, the surplus-value each capital produces
// varies directly as its variable capital, whatever its constant capital.
func (h *Handler) ProduceByCapitals(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxThirdLawBody)
	var req thirdLawRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Rate == nil || req.Rate.SurplusLabour == nil || req.Rate.NecessaryLabour == nil {
		writeError(w, http.StatusBadRequest, "rate with surplus_labour and necessary_labour is required")
		return
	}
	outlays := make([]surplus.CapitalOutlay, 0, len(req.Capitals))
	for i, c := range req.Capitals {
		if c.Constant == nil || c.Variable == nil {
			writeError(w, http.StatusBadRequest, "every capital needs constant and variable (capital "+strconv.Itoa(i+1)+" is missing one)")
			return
		}
		outlays = append(outlays, surplus.CapitalOutlay{
			Label:    c.Label,
			Constant: surplus.ConstantCapital(*c.Constant),
			Variable: surplus.VariableCapital(*c.Variable),
		})
	}
	result, err := surplus.ProduceByCapitals(surplus.SurplusValueRate{
		SurplusLabour:   *req.Rate.SurplusLabour,
		NecessaryLabour: *req.Rate.NecessaryLabour,
	}, outlays)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
