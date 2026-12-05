package httpapi

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// GetVariableCapitalRevaluation handles GET
// /v1/profit/variable-capital-revaluation — Vol. III Ch. 6 §II, the release
// or tie-up of variable capital by a depreciation or appreciation of
// labour-power (#526, R-4f97ab). Pure compute, nothing stored; every query
// parameter is a required integer.
func (h *Handler) GetVariableCapitalRevaluation(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var vals [5]int64
	for i, name := range []string{"labourers", "constant_capital", "value_product", "original_variable_capital", "new_variable_capital"} {
		v, err := strconv.ParseInt(q.Get(name), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("%s must be an integer", name))
			return
		}
		vals[i] = v
	}
	res, err := profit.VariableCapitalRevaluation{
		Labourers:               vals[0],
		ConstantCapital:         profit.ConstantCapital(vals[1]),
		ValueProduct:            profit.LabourMinutes(vals[2]),
		OriginalVariableCapital: profit.VariableCapital(vals[3]),
		NewVariableCapital:      profit.VariableCapital(vals[4]),
	}.Compute()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
