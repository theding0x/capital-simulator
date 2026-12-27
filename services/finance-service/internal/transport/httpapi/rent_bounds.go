package httpapi

import "net/http"

// maxRentFigure bounds every money and output figure the rent arithmetic
// multiplies together, so that no product of two of them overflows int64.
const maxRentFigure = 1_000_000_000

// rejectOversize writes a 422 and reports true when a figure is beyond the bound.
func rejectOversize(w http.ResponseWriter, figures ...int64) bool {
	for _, f := range figures {
		if f > maxRentFigure || f < -maxRentFigure {
			writeError(w, http.StatusUnprocessableEntity, "a figure is too large: at most 1000000000")
			return true
		}
	}
	return false
}
